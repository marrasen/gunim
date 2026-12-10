// SPDX-License-Identifier: Apache-2.0

package glfw

import (
	"encoding/binary"
	"runtime"
	"slices"
	"testing"
	"unicode/utf16"
)

// TestDropFilesLaysPathsOut checks the DROPFILES a drag of files of
// different folders carries: its head says where the paths start and
// that they are UTF-16, and the paths follow, each ending in a zero,
// with one more zero at the end.
func TestDropFilesLaysPathsOut(t *testing.T) {
	paths := []string{`C:\Temp\a\one.txt`, `C:\Temp\b\två.txt`}
	b, err := dropFiles(paths)
	if err != nil {
		t.Fatal(err)
	}
	if at := binary.LittleEndian.Uint32(b[0:]); at != 20 {
		t.Fatalf("pFiles = %d, want 20", at)
	}
	if wide := binary.LittleEndian.Uint32(b[16:]); wide != 1 {
		t.Fatalf("fWide = %d, want 1", wide)
	}
	u := make([]uint16, (len(b)-20)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[20+2*i:])
	}
	var got []string
	for len(u) > 0 && u[0] != 0 {
		end := slices.Index(u, 0)
		got = append(got, string(utf16.Decode(u[:end])))
		u = u[end+1:]
	}
	if !slices.Equal(got, paths) || !slices.Equal(u, []uint16{0}) {
		t.Fatalf("paths %q, rest %v; want %q then one zero", got, u, paths)
	}
}

// TestDragOutDataTakesFilesOfManyFolders checks that files of different
// folders make a data object that offers them as CF_HDROP, where they
// once made no drag at all.
func TestDragOutDataTakesFilesOfManyFolders(t *testing.T) {
	// OLE belongs to the thread that starts it, so it starts here, on
	// this test's own thread, whichever thread initOLE ran on before.
	// The thread stays locked, so it ends with the test instead of
	// going back to Go with OLE still set up on it.
	runtime.LockOSThread()
	if hr, _, _ := procOleInitialize.Call(0); int32(hr) < 0 {
		t.Fatalf("OleInitialize: HRESULT %#x", uint32(hr))
	}
	dir := t.TempDir()
	paths := []string{dir + `\a.txt`, dir + `\sub\b.txt`}
	data, err := dragOutData(paths)
	if err != nil {
		t.Fatal(err)
	}
	defer comRelease(data)
	if hr := queryHDrop(data); hr != 0 {
		t.Fatalf("QueryGetData CF_HDROP: HRESULT %#x", hr)
	}
	if got := filesOf(data); !slices.Equal(got, paths) {
		t.Fatalf("files %q, want %q", got, paths)
	}
}
