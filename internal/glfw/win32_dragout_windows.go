// SPDX-License-Identifier: Apache-2.0

package glfw

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// This file is a gunim change: dragging files out of a window, to other
// programs, through OLE. The shell makes the data object, from the
// files' item IDs, so Explorer and every other drop target read it the
// way they read a drag from Explorer itself. The drop source, which
// OLE asks whether to go on, is a COM object written here.
//
// DoDragDrop runs a message loop of its own until the drop, on the main
// thread, and GLFW's windows keep getting their messages through it.
// It swallows the button's release, so the release is reported once it
// returns. The drag is given up as the pointer comes back over one of
// the application's windows, which takes the pointer back.

var (
	ole32                  = windows.NewLazySystemDLL("ole32.dll")
	shell32dnd             = windows.NewLazySystemDLL("shell32.dll")
	procOleInitialize      = ole32.NewProc("OleInitialize")
	procDoDragDrop         = ole32.NewProc("DoDragDrop")
	procCoTaskMemFree      = ole32.NewProc("CoTaskMemFree")
	procSHParseDisplayName = shell32dnd.NewProc("SHParseDisplayName")
	procSHCreateDataObject = shell32dnd.NewProc("SHCreateDataObject")
	procILFindLastID       = shell32dnd.NewProc("ILFindLastID")
)

const (
	dragdropSDrop              = 0x00040100
	dragdropSCancel            = 0x00040101
	dragdropSUseDefaultCursors = 0x00040102
	dropEffectCopy             = 1
	mkLButton                  = 0x0001
	eNoInterface               = 0x80004002
	sOK                        = 0
)

// formatEtc is a FORMATETC, which names a format of a data object.
type formatEtc struct {
	cf     uint16
	ptd    uintptr
	aspect uint32
	index  int32
	tymed  uint32
}

// stgMedium is a STGMEDIUM, which holds a format's data.
type stgMedium struct {
	tymed uint32
	data  uintptr
	unk   uintptr
}

var (
	iidIUnknown    = windows.GUID{Data1: 0x00000000, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIDropSource = windows.GUID{Data1: 0x00000121, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIDataObject = windows.GUID{Data1: 0x0000010e, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// dropSource is an IDropSource: a pointer to its method table first,
// as COM lays an object out.
type dropSource struct {
	vtbl *dropSourceVtbl
	refs int32
}

type dropSourceVtbl struct {
	queryInterface    uintptr
	addRef            uintptr
	release           uintptr
	queryContinueDrag uintptr
	giveFeedback      uintptr
}

var (
	dropSourceMethods     dropSourceVtbl
	dropSourceMethodsOnce sync.Once
	oleOnce               sync.Once
	oleErr                error
	// dragOutBack says the drag out running was given up as the pointer came back over a window of the application.
	dragOutBack bool
)

func dropSourceTable() *dropSourceVtbl {
	dropSourceMethodsOnce.Do(func() {
		dropSourceMethods = dropSourceVtbl{
			queryInterface: syscall.NewCallback(func(this, riid, ppv uintptr) uintptr {
				id := (*windows.GUID)(unsafe.Pointer(riid))
				if *id != iidIUnknown && *id != iidIDropSource {
					*(*uintptr)(unsafe.Pointer(ppv)) = 0
					return eNoInterface
				}
				*(*uintptr)(unsafe.Pointer(ppv)) = this
				(*dropSource)(unsafe.Pointer(this)).refs++
				return sOK
			}),
			addRef: syscall.NewCallback(func(this uintptr) uintptr {
				s := (*dropSource)(unsafe.Pointer(this))
				s.refs++
				return uintptr(s.refs)
			}),
			release: syscall.NewCallback(func(this uintptr) uintptr {
				s := (*dropSource)(unsafe.Pointer(this))
				s.refs--
				return uintptr(s.refs)
			}),
			queryContinueDrag: syscall.NewCallback(func(this, escape, keys uintptr) uintptr {
				switch {
				case escape != 0:
					return dragdropSCancel
				case keys&mkLButton == 0:
					return dragdropSDrop
				case pointerOverApp():
					dragOutBack = true
					return dragdropSCancel
				}
				return sOK
			}),
			giveFeedback: syscall.NewCallback(func(this, effect uintptr) uintptr {
				return dragdropSUseDefaultCursors
			}),
		}
	})
	return &dropSourceMethods
}

func (w *Window) platformStartDragOut(paths []string, end func(taken, back bool)) error {
	if err := initOLE(); err != nil {
		return err
	}

	if len(paths) == 0 {
		return nil
	}
	data, err := dragOutData(paths)
	if err != nil {
		return err
	}
	defer comRelease(data)
	dragOutLog("the data object offers files (CF_HDROP): HRESULT %#x", queryHDrop(data))

	src := &dropSource{vtbl: dropSourceTable(), refs: 1}
	dragOutBack = false
	var effect uint32
	hr, _, _ := procDoDragDrop.Call(data, uintptr(unsafe.Pointer(src)), dropEffectCopy,
		uintptr(unsafe.Pointer(&effect)))
	dragOutLog("DoDragDrop: HRESULT %#x, effect %d", uint32(hr), effect)
	// OLE kept the source until here.
	src.refs = 0

	if dragOutBack {
		dragOutBack = false
		// The button is still down: the window takes the pointer back and goes on carrying the drag
		_SetCapture(w.platform.handle)
		dragOutLog("the pointer came back over the application")
		if end != nil {
			end(false, true)
		}
		return nil
	}

	// DoDragDrop took the button's release; report it, so the window
	// sees the button up.
	for b := MouseButton(0); b <= MouseButtonLast; b++ {
		if w.mouseButtons[b] == Press {
			w.inputMouseClick(b, Release, getKeyMods())
		}
	}
	_ = _ReleaseCapture()

	if end != nil {
		end(uint32(hr) == dragdropSDrop && effect != 0, false)
	}
	return nil
}

// dragOutData makes the data object a drag out of the files at paths
// carries. Files that share a folder go as the shell describes them,
// from the folder's item ID and theirs within it, the way Explorer
// describes a selection. Files of different folders, such as copies of
// another computer's files, each fetched to a folder of its own, go as
// a list of paths (CF_HDROP), which every drop target reads.
func dragOutData(paths []string) (uintptr, error) {
	dir := filepath.Dir(paths[0])
	for _, p := range paths[1:] {
		if filepath.Dir(p) != dir {
			dragOutLog("files of more than one folder go as a list of paths")
			return pathsDataObject(paths)
		}
	}
	return shellDataObject(dir, paths)
}

// shellDataObject has the shell make the data object of the files at
// paths, all in folder dir, from their item IDs.
func shellDataObject(dir string, paths []string) (uintptr, error) {
	var pidls []uintptr
	defer func() {
		for _, p := range pidls {
			_, _, _ = procCoTaskMemFree.Call(p)
		}
	}()
	parse := func(path string) (uintptr, error) {
		name, err := windows.UTF16PtrFromString(path)
		if err != nil {
			return 0, err
		}
		var pidl uintptr
		hr, _, _ := procSHParseDisplayName.Call(uintptr(unsafe.Pointer(name)), 0,
			uintptr(unsafe.Pointer(&pidl)), 0, 0)
		dragOutLog("SHParseDisplayName %s: HRESULT %#x", path, uint32(hr))
		if int32(hr) < 0 {
			return 0, fmt.Errorf("glfw: SHParseDisplayName %s: HRESULT %#x", path, uint32(hr))
		}
		pidls = append(pidls, pidl)
		return pidl, nil
	}
	folder, err := parse(dir)
	if err != nil {
		return 0, err
	}
	children := make([]uintptr, 0, len(paths))
	for _, path := range paths {
		abs, err := parse(path)
		if err != nil {
			return 0, err
		}
		// The last item of a file's full ID is its ID within its folder.
		child, _, _ := procILFindLastID.Call(abs)
		children = append(children, child)
	}
	var data uintptr
	hr, _, _ := procSHCreateDataObject.Call(folder, uintptr(len(children)), uintptr(unsafe.Pointer(&children[0])),
		0, uintptr(unsafe.Pointer(&iidIDataObject)), uintptr(unsafe.Pointer(&data)))
	dragOutLog("SHCreateDataObject: HRESULT %#x", uint32(hr))
	if int32(hr) < 0 {
		return 0, fmt.Errorf("glfw: SHCreateDataObject: HRESULT %#x", uint32(hr))
	}
	return data, nil
}

// pathsDataObject makes an empty data object of the shell's and sets
// the files at paths on it as a CF_HDROP, a list of their paths, which
// may be in any folders.
func pathsDataObject(paths []string) (uintptr, error) {
	var data uintptr
	hr, _, _ := procSHCreateDataObject.Call(0, 0, 0, 0,
		uintptr(unsafe.Pointer(&iidIDataObject)), uintptr(unsafe.Pointer(&data)))
	dragOutLog("SHCreateDataObject, empty: HRESULT %#x", uint32(hr))
	if int32(hr) < 0 {
		return 0, fmt.Errorf("glfw: SHCreateDataObject: HRESULT %#x", uint32(hr))
	}
	list, err := dropFiles(paths)
	if err != nil {
		comRelease(data)
		return 0, err
	}
	object, err := globalBytes(list)
	if err != nil {
		comRelease(data)
		return 0, err
	}
	format := formatEtc{cf: cfHDrop, aspect: dvAspectContent, index: -1, tymed: tymedHGlobal}
	medium := stgMedium{tymed: tymedHGlobal, data: object}
	// IDataObject::SetData, its eighth method; with fRelease set it
	// owns the memory once it takes it.
	vtbl := *(*[8]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(data))))
	hr, _, _ = syscall.SyscallN(vtbl[7], data, uintptr(unsafe.Pointer(&format)), uintptr(unsafe.Pointer(&medium)), 1)
	dragOutLog("SetData CF_HDROP, %d files: HRESULT %#x", len(paths), uint32(hr))
	if int32(hr) < 0 {
		_, _, _ = procGlobalFree.Call(object)
		comRelease(data)
		return 0, fmt.Errorf("glfw: IDataObject.SetData CF_HDROP: HRESULT %#x", uint32(hr))
	}
	return data, nil
}

// dropFiles lays the paths out as a DROPFILES: its 20-byte head, then
// each path in UTF-16 ending in a zero, and one more zero at the end.
func dropFiles(paths []string) ([]byte, error) {
	const head = 20
	b := make([]byte, head, head+64*len(paths))
	b[0] = head // pFiles: where the paths start
	b[16] = 1   // fWide: the paths are UTF-16
	for _, p := range paths {
		u, err := windows.UTF16FromString(p)
		if err != nil {
			return nil, err
		}
		for _, c := range u {
			b = append(b, byte(c), byte(c>>8))
		}
	}
	return append(b, 0, 0), nil
}

// pointerOverApp reports whether the pointer is over one of the application's windows.
func pointerOverApp() bool {
	p, err := _GetCursorPos()
	if err != nil {
		return false
	}
	h := _WindowFromPoint(p)
	for _, w := range _glfw.windows {
		if w.platform.handle == h {
			return true
		}
	}
	return false
}

// platformCancelDragOut does nothing on Windows, where DoDragDrop has
// returned by the time anything could ask.
func (w *Window) platformCancelDragOut() {}

// dragOutDebug is set by GUNIM_DEBUG_DRAGOUT=1, which logs each step of
// a drag out to standard error.
var dragOutDebug = os.Getenv("GUNIM_DEBUG_DRAGOUT") == "1"

func dragOutLog(format string, args ...any) {
	if dragOutDebug {
		fmt.Fprintf(os.Stderr, "gunim drag out: "+format+"\n", args...)
	}
}

// queryHDrop asks a data object whether it can give its files as a
// CF_HDROP, and returns its answer: 0 for yes.
func queryHDrop(obj uintptr) uint32 {
	format := formatEtc{cf: cfHDrop, aspect: dvAspectContent, index: -1, tymed: tymedHGlobal}
	vtbl := *(*[6]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(obj))))
	hr, _, _ := syscall.SyscallN(vtbl[5], obj, uintptr(unsafe.Pointer(&format)))
	return uint32(hr)
}

// comRelease calls Release on a COM object.
func comRelease(obj uintptr) {
	if obj == 0 {
		return
	}
	vtbl := *(*[3]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(obj))))
	_, _, _ = syscall.SyscallN(vtbl[2], obj)
}
