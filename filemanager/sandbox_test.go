package filemanager

import (
	"archive/zip"
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
)

func TestASaveNameIsOneSafeName(t *testing.T) {
	long := strings.Repeat("é", 150) + ".txt"
	for _, c := range []struct{ in, want string }{
		{"report.pdf", "report.pdf"},
		{`..\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup\report.bat`,
			`.._AppData_Roaming_Microsoft_Windows_Start Menu_Programs_Startup_report.bat`},
		{"../../etc/passwd", ".._.._etc_passwd"},
		{`C:\Windows\x.exe`, "C__Windows_x.exe"},
		{"a*b?c\"d<e>f|g", "a_b_c_d_e_f_g"},
		{"bill\u202Efdp.exe", "billfdp.exe"},
		{"x\u2066y\u2069\u200e\u200fz\ufeff", "xyz"},
		{"tab\there\x00", "tab_here_"},
		{"name. . ", "name"},
		{"CON", "_CON"},
		{"com1.txt", "_com1.txt"},
		{"Lpt9", "_Lpt9"},
		{"COM0", "COM0"},
		{"console", "console"},
		{"", "download"},
		{"..", "download"},
		{"\u202E", "download"},
	} {
		if got := safeSaveName(c.in); got != c.want {
			t.Errorf("safeSaveName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	got := safeSaveName(long)
	if len(got) > mostSaveName || !strings.HasSuffix(got, ".txt") || !strings.HasPrefix(got, "éé") {
		t.Errorf("a long name is cut to %q (%d bytes)", got, len(got))
	}
	if !strings.HasSuffix(zipName(SlashPaths, []string{"/x/CON.d", "/x/y"}), ".zip") ||
		zipName(SlashPaths, []string{"/x/a:b.txt"}) != "a_b.zip" || zipName(SlashPaths, []string{"/\u202e.c"}) != "Archive.zip" {
		t.Error("a zip's stem is not cleaned")
	}
}

// A far file named as a path, as a hostile host names one, is offered to
// the save dialog as one safe name.
func TestADownloadOffersTheSaveDialogASafeName(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps backslashes out of a name")
	}
	bad := `..\AppData\Roaming\Microsoft\Windows\Start Menu\Programs\Startup\report.bat`
	h := newHarnessWith(t, func(o *Options) { onBareFS(o); sandboxed(o) }, bad)
	// It starts with a dot, so it is hidden.
	h.do(Command{Name: CmdHidden})
	asked := make(chan driver.SaveOptions, 1)
	h.w.Offscreen().SetSaver(func(o driver.SaveOptions) (string, error) { asked <- o; return "", nil })
	h.until("the row arrives", func() bool { return len(h.shown()) == 1 })
	h.pick(bad)
	h.do(Command{Name: CmdDownload})
	var o driver.SaveOptions
	h.until("the dialog is asked", func() bool {
		select {
		case o = <-asked:
			return true
		default:
			return false
		}
	})
	if strings.ContainsAny(o.Name, `/\:`) || o.Name != safeSaveName(bad) {
		t.Errorf("the dialog was offered %q", o.Name)
	}
}

func TestAZipNamesItsItemsInsideTheFolder(t *testing.T) {
	for _, c := range []struct {
		ps           PathStyle
		top, p, want string
		refused      bool
	}{
		{ps: SlashPaths, top: "/srv", p: "/srv/a/b.txt", want: "a/b.txt"},
		{ps: SlashPaths, top: "/srv", p: `/srv/a\..\..\x:y.txt`, want: "a_.._.._x_y.txt"},
		{ps: SlashPaths, top: "/srv", p: "/srv/a/\u202eexe.txt", want: "a/exe.txt"},
		{ps: SlashPaths, top: "/srv", p: "/etc/passwd", refused: true},
		{ps: SlashPaths, top: "/srv", p: "/srv", refused: true},
		{ps: DrivePaths, top: "/C:/srv", p: "/C:/srv/a/b.txt", want: "a/b.txt"},
		{ps: DrivePaths, top: "/C:/srv", p: "/D:/x.txt", refused: true},
	} {
		got, err := zipRel(c.ps, c.top, c.p)
		if c.refused {
			if err == nil {
				t.Errorf("zipRel(%q, %q) = %q, not refused", c.top, c.p, got)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("zipRel(%q, %q) = %q, %v; want %q", c.top, c.p, got, err, c.want)
		}
	}
}

// A folder downloaded as a zip names what it holds safely, on a far file
// system that reads ahead and on one that does not.
func TestADownloadedZipHoldsSafeNames(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps backslashes out of a name")
	}
	h := newHarnessWith(t, func(o *Options) { onBareFS(o); sandboxed(o) }, "sub/")
	if err := os.WriteFile(filepath.Join(h.dir, "sub")+string(filepath.Separator)+`..\..\evil:1.bat`, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "got.zip")
	h.w.Offscreen().SetSaver(func(driver.SaveOptions) (string, error) { return out, nil })
	h.pick("sub")
	h.do(Command{Name: CmdDownload})
	h.until("the zip is saved", func() bool { return len(h.a.ops.running) == 0 && contents(t, out) != "missing" })
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	names := make([]string, 0, len(zr.File))
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	if want := []string{"sub/", "sub/.._.._evil_1.bat"}; !slices.Equal(names, want) {
		t.Errorf("the zip holds %q, want %q", names, want)
	}
}

// What a sandboxed window shows goes to no other file system through the
// program's own drops and pastes: a drag of its rows is kept, refused on a
// place or a window elsewhere, and its clipboard is pasted nowhere else.
func TestASandboxedWindowsItemsStayOnItsFileSystem(t *testing.T) {
	var transfers atomic.Int32
	transfer := func(context.Context, *Window, Transfer, *TransferProgress) error { transfers.Add(1); return nil }
	h := newHarnessWith(t, func(o *Options) { onBareFS(o); sandboxed(o); o.Transfer = transfer }, "a.txt", "sub/")
	if h.a.shell.Transfers {
		t.Error("a sandboxed window says the program transfers")
	}
	if !sandboxedFS("elsewhere") {
		t.Fatal("the file system is not counted as sandboxed")
	}
	h.until("the rows arrive", func() bool { return len(h.shown()) == 2 })
	i := slices.IndexFunc(h.a.nav.rows, func(e entry) bool { return e.Name == "a.txt" })
	data, _, _ := h.b.listing.cur.dragRows([][2]int{{i, i + 1}}, geom.Point{})
	fd, ok := data.(FileDrag)
	if !ok || !fd.kept || fd.fetch != nil {
		t.Fatalf("the drag is %+v", data)
	}
	away := dropTarget{fs: "", ps: SystemPaths, dir: t.TempDir(), name: "Home", own: false}
	if _, hint, ok := planDrop(away, true, fd, 0); ok || hint.Text != keptHint {
		t.Errorf("a kept drag on a place elsewhere: %v, %q", ok, hint.Text)
	}
	unkept := fd
	unkept.kept = false
	if _, hint, ok := planDrop(dropTarget{fs: "", ps: SystemPaths, dir: away.dir, name: "Home", own: true}, true, unkept, 0); ok ||
		hint.Text != keptHint {
		t.Errorf("a drag of a sandboxed file system on another window: %v, %q", ok, hint.Text)
	}
	if _, _, ok := planDrop(dropTarget{fs: "elsewhere", ps: SystemPaths, dir: filepath.Join(h.dir, "sub"), name: "sub", own: true},
		false, fd, 0); !ok {
		t.Error("a kept drag within its own window is refused")
	}

	// Another window, of another hub, on the computer's own file system.
	o := newHarnessWith(t, func(o *Options) { o.Transfer = transfer })
	o.do(DropFiles{Paths: fd.Paths, Into: o.dir, Copy: true, FS: "elsewhere", To: ""})
	h.a.ops.clip = []string{filepath.Join(h.dir, "a.txt")}
	h.a.clipChanged()
	o.do(Command{Name: CmdPaste})
	o.frames(10)
	if n := transfers.Load(); n != 0 || o.exists("a.txt") {
		t.Errorf("an item left through %d transfers", n)
	}
	if h.a.hub.last.fs == "elsewhere" {
		t.Error("the hub keeps the sandboxed window's clipboard for other file systems")
	}

	h.close()
	h.a.stopAll()
	if sandboxedFS("elsewhere") {
		t.Error("a closed window still counts")
	}
}

// Files copied in another program and pasted into a sandboxed window go
// up as Upload's do, not through the program's Transfer; read only, they
// are refused.
func TestFilesPastedIntoASandboxedWindowUpload(t *testing.T) {
	clip := useClip(t)
	var transfers atomic.Int32
	h := newHarnessWith(t, func(o *Options) {
		onBareFS(o)
		sandboxed(o)
		o.Transfer = func(context.Context, *Window, Transfer, *TransferProgress) error { transfers.Add(1); return nil }
	})
	src := t.TempDir()
	tree(t, src, "b.txt")
	clip.holdPaths(true, filepath.Join(src, "b.txt"))
	h.do(Command{Name: CmdPaste})
	h.until("the file arrives", func() bool { return h.exists("b.txt") && len(h.a.ops.running) == 0 })
	if _, err := os.Stat(filepath.Join(src, "b.txt")); err != nil || transfers.Load() != 0 {
		t.Errorf("a cut was moved (%v), or went through Transfer %d times", err, transfers.Load())
	}

	tree(t, src, "c.txt")
	clip.holdPaths(false, filepath.Join(src, "c.txt"))
	h.a.setReadOnly(true)
	h.do(Command{Name: CmdPaste})
	h.a.pastedSystem(h.a.fs.ID(), h.dir, systemFiles{paths: []string{filepath.Join(src, "c.txt")}}, nil)
	h.idle()
	if h.exists("c.txt") {
		t.Error("a read-only window took a paste")
	}
}

// A link in a document of a sandboxed window opens only once the user
// agrees, in a dialog that shows where it leads, over the text viewer.
func TestALinkInASandboxedWindowAsksFirst(t *testing.T) {
	h := newHarnessWith(t, sandboxed, "a.md")
	var opened []string
	h.w.Offscreen().SetLinkOpener(func(url string) error { opened = append(opened, url); return nil })
	url := "https://example.com/a?b=c"
	h.do(ReadingLink{URL: url})
	h.until("the dialog shows", func() bool { return len(h.a.ops.dialogs) == 1 })
	d := h.a.ops.dialogs[0]
	c, _ := d.state.(Confirm)
	if c.Body != url || d.over != gunim.Root || len(opened) != 0 {
		t.Fatalf("the dialog is %+v over %q, opened %v", c, d.over, opened)
	}
	h.answer(Confirmed{Token: c.Token, OK: true})
	h.until("the link opens", func() bool { return slices.Equal(opened, []string{url}) })

	h.do(ReadingLink{URL: url})
	h.until("the dialog shows again", func() bool { return len(h.a.ops.dialogs) == 1 })
	c, _ = h.a.ops.dialogs[0].state.(Confirm)
	h.answer(Confirmed{Token: c.Token})
	h.frames(5)
	if len(opened) != 1 {
		t.Errorf("a cancelled link opened: %v", opened)
	}
}

// endless is a file that never ends, as a pipe can be.
type endless struct{}

func (endless) Read(b []byte) (int, error) { return len(b), nil }

func TestADownloadStopsAFileThatGrowsOn(t *testing.T) {
	c := &cappedReader{r: endless{}, left: 10 + downloadSlack, size: 10, what: "pipe"}
	n, err := io.Copy(io.Discard, c)
	if err == nil || !strings.Contains(err.Error(), "grew past its size") || n != 10+downloadSlack {
		t.Errorf("read %d: %v", n, err)
	}
	c = &cappedReader{r: strings.NewReader("hello"), left: 5 + downloadSlack, size: 5}
	if b, err := io.ReadAll(c); err != nil || string(b) != "hello" {
		t.Errorf("a file of its size: %q, %v", b, err)
	}
}

// A folder double-clicked in a sandboxed window opens in it.
func TestASandboxedWindowGoesIntoAFolder(t *testing.T) {
	h := newHarnessWith(t, sandboxed, "sub/x.txt")
	h.until("the rows arrive", func() bool { return len(h.shown()) == 1 })
	h.activate("sub")
	h.until("the folder shows", func() bool {
		return SystemPaths.Same(h.a.nav.path, filepath.Join(h.dir, "sub")) && slices.Equal(h.shown(), []string{"x.txt"})
	})
	if h.a.reading.open || h.a.viewer.open {
		t.Error("a viewer opened")
	}
}
