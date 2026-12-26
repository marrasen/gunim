package single

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// startOne makes this the one running for dir, taking each handover with
// take, and returns what it took.
func startOne(t *testing.T, dir string, take bool) (took <-chan Handover, stop func()) {
	t.Helper()
	in, stop, err := Listen(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan Handover, 8)
	go func() {
		for h := range in {
			h.Take(take)
			got <- h
		}
	}()
	t.Cleanup(stop)
	return got, stop
}

// A copy started while one runs hands its command line over, and the
// one running hears it.
func TestACommandLineIsHandedOver(t *testing.T) {
	dir := t.TempDir()
	if ok, err := Hand(dir, Handover{Args: []string{"-ssh", "x"}}); ok || err != nil {
		t.Fatalf("with none running, the handover was taken %v, %v", ok, err)
	}
	got, _ := startOne(t, dir, true)
	ok, err := Hand(dir, Handover{Args: []string{"-ssh", "x"}, Dir: "/srv"})
	if !ok || err != nil {
		t.Fatalf("the handover was taken %v, %v", ok, err)
	}
	select {
	case h := <-got:
		if !slices.Equal(h.Args, []string{"-ssh", "x"}) || h.Dir != "/srv" {
			t.Fatalf("the one running heard %+v", h)
		}
	case <-time.After(time.Second):
		t.Fatal("the one running heard nothing")
	}
	// Windows reports every writable file as rw-rw-rw-: there the file
	// is private by being in the user's own profile.
	if fi, err := os.Stat(filepath.Join(dir, File)); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("the file is %v, %v", fi.Mode(), err)
	}
}

// A handover the one running does not take, as on its way out, is not
// said to be taken: the copy handing it over runs as the one.
func TestAHandoverNotTakenIsSaidSo(t *testing.T) {
	dir := t.TempDir()
	startOne(t, dir, false)
	if ok, _ := Hand(dir, Handover{Args: []string{"-e", "x"}}); ok {
		t.Fatal("a handover not taken was said to be")
	}
}

// A copy that says hello but cannot prove the token is not heard.
func TestAWrongProofIsRefused(t *testing.T) {
	dir := t.TempDir()
	got, _ := startOne(t, dir, true)
	conn := dialOne(t, dir)
	if _, err := conn.Write([]byte(helloStart + strings.Repeat("ab", nonceSize) + helloEnd)); err != nil {
		t.Fatal(err)
	}
	answer := make([]byte, answerSize)
	if _, err := io.ReadFull(conn, answer); err != nil {
		t.Fatal(err)
	}
	_, theirs, _ := strings.Cut(strings.TrimSpace(string(answer)), " ")
	nonce, _ := hex.DecodeString(theirs)
	// The proof under another token, and then a handover.
	_, _ = conn.Write(slices.Concat(mac("wrong", handingMark, nonce), []byte("\n"+`{"args":["-e","rm"]}`+"\n")))
	if !dropped(conn, time.Second) {
		t.Fatal("a wrong proof was not dropped")
	}
	select {
	case h := <-got:
		t.Fatalf("a wrong proof was heard: %+v", h)
	case <-time.After(100 * time.Millisecond):
	}
}

// helloOn says hello on conn with the nonce ours, and returns the
// proof and the nonce the one running answers with.
func helloOn(t *testing.T, conn net.Conn, ours []byte) (proof, theirs []byte) {
	t.Helper()
	if _, err := conn.Write([]byte(helloStart + hex.EncodeToString(ours) + helloEnd)); err != nil {
		t.Fatal(err)
	}
	answer := make([]byte, answerSize)
	if _, err := io.ReadFull(conn, answer); err != nil {
		t.Fatal(err)
	}
	p, n, _ := strings.Cut(strings.TrimSpace(string(answer)), " ")
	theirs, err := hex.DecodeString(n)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(p), theirs
}

// The one running's answer to a hello cannot stand in for the proof of
// a copy handing over. Without the two labels a program that has not
// read the file could say hello on one connection, take the nonce the
// one running answers with, say hello with that nonce on another, and
// pass off the answer as its proof on the first.
func TestTheAnswerToAHelloIsNoProof(t *testing.T) {
	dir := t.TempDir()
	got, _ := startOne(t, dir, true)
	first, second := dialOne(t, dir), dialOne(t, dir)
	_, theirs := helloOn(t, first, bytes.Repeat([]byte{1}, nonceSize))
	answer, _ := helloOn(t, second, theirs)
	_, _ = first.Write(slices.Concat(answer, []byte("\n"+`{"args":["-e","rm"]}`+"\n")))
	if !dropped(first, time.Second) {
		t.Fatal("the answer to a hello, passed off as the proof, was not dropped")
	}
	select {
	case h := <-got:
		t.Fatalf("the answer to a hello was taken as the proof: %+v", h)
	case <-time.After(100 * time.Millisecond):
	}
}

// A copy starting from before the proof sends the token first, as its
// line's start. The one running drops it: the token is no proof, as it
// may come from a program that reads the file of a copy that crashed.
func TestAnOldCopyStartingIsDropped(t *testing.T) {
	dir := t.TempDir()
	got, _ := startOne(t, dir, true)
	conn := dialOne(t, dir)
	_, _ = conn.Write([]byte(`{"token":"` + runningOf(t, dir).Token + `","args":["-e","x"],"dir":"/srv"}` + "\n"))
	if !dropped(conn, time.Second) {
		t.Fatal("an old copy's line was not dropped")
	}
	select {
	case h := <-got:
		t.Fatalf("an old copy's line was heard: %+v", h)
	case <-time.After(100 * time.Millisecond):
	}
}

// A program that listens on the port in the file and is silent costs
// a copy starting proveTime, not the whole handTime.
func TestASilentListenerIsLeftSoon(t *testing.T) {
	dir := t.TempDir()
	fake(t, dir, func(c net.Conn) { _, _ = io.ReadAll(c) })
	begun := time.Now()
	if ok, _ := Hand(dir, Handover{}); ok {
		t.Fatal("a silent listener took the handover")
	}
	if took := time.Since(begun); took > proveTime+time.Second/2 {
		t.Fatalf("a silent listener held the copy starting for %v", took)
	}
}

// Copies starting at once each write the file whole, and it names one
// of them, which takes a handover. With one part for all, one copy
// could move another's part into place, and then find its own gone.
func TestCopiesStartingAtOnceWriteTheFileWhole(t *testing.T) {
	dir := t.TempDir()
	const copies = 16
	var wg sync.WaitGroup
	for range copies {
		wg.Go(func() {
			in, stop, err := Listen(t.Context(), dir)
			if err != nil {
				t.Errorf("a copy starting with others could not write the file: %v", err)
				return
			}
			t.Cleanup(stop)
			go func() {
				for h := range in {
					h.Take(true)
				}
			}()
		})
	}
	wg.Wait()
	if ok, err := Hand(dir, Handover{}); !ok || err != nil {
		t.Fatalf("the file names %s, which took the handover %v, %v", runningOf(t, dir).Addr, ok, err)
	}
	if parts, _ := filepath.Glob(filepath.Join(dir, "*.part")); len(parts) != 0 {
		t.Fatalf("parts were left: %v", parts)
	}
}

// fake listens on the loopback address, as another user's program can
// on the port of a copy that crashed, and answers each connection with
// answer. It writes a file that points at it, under a process that is
// alive, and returns what the one connection Hand makes heard, and how
// many connections came.
func fake(t *testing.T, dir string, answer func(net.Conn)) (heard func() []byte, conns func() int) {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	var (
		mu       sync.Mutex
		n        int
		finished = make(chan []byte, 16)
	)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			n++
			mu.Unlock()
			go func() {
				defer func() { _ = c.Close() }()
				_ = c.SetDeadline(time.Now().Add(2 * time.Second))
				answer(c)
				// Hear the rest, until the copy handing over closes.
				b, _ := io.ReadAll(c)
				finished <- b
			}()
		}
	}()
	// The test's own process is alive, as a process given the number of
	// a copy that crashed is.
	raw, _ := json.Marshal(running{Addr: l.Addr().String(), Token: strings.Repeat("0", 64), PID: os.Getpid()})
	if err := os.WriteFile(filepath.Join(dir, File), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	heard = func() []byte {
		select {
		case b := <-finished:
			return b
		case <-time.After(5 * time.Second):
			t.Fatal("Hand did not connect to the listener")
			return nil
		}
	}
	conns = func() int {
		mu.Lock()
		defer mu.Unlock()
		return n
	}
	return heard, conns
}

// A program that listens on the port in the file, under a process
// number that is alive, but cannot prove the token, gets no command
// line, whatever it answers, and the copy starting runs as the one.
func TestAListenerWithoutTheProofGetsNothing(t *testing.T) {
	answers := map[string]func(net.Conn){
		"ok": func(c net.Conn) {
			_, _ = c.Write([]byte("ok\n"))
		},
		"ok after the hello": func(c net.Conn) {
			_, _ = io.ReadFull(c, make([]byte, helloSize))
			_, _ = c.Write([]byte("ok\n"))
		},
		"a made-up proof": func(c net.Conn) {
			_, _ = io.ReadFull(c, make([]byte, helloSize))
			_, _ = c.Write([]byte(strings.Repeat("a", 64) + " " + strings.Repeat("b", 64) + "\nok\n"))
		},
		// One that echoes the hello's nonce, as if the proof were the nonce.
		"the nonce back": func(c net.Conn) {
			hello := make([]byte, helloSize)
			_, _ = io.ReadFull(c, hello)
			nonce := hello[len(helloStart) : len(helloStart)+2*nonceSize]
			_, _ = c.Write(slices.Concat(nonce, []byte(" "), nonce, []byte("\nok\n")))
		},
		"nothing": func(net.Conn) {},
	}
	for name, answer := range answers {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			heard, _ := fake(t, dir, answer)
			ok, _ := Hand(dir, Handover{Args: []string{"-e", "secret"}, Dir: "/home/someone"})
			if ok {
				t.Fatal("the handover was said to be taken")
			}
			if b := heard(); bytes.Contains(b, []byte("secret")) || bytes.Contains(b, []byte("someone")) {
				t.Fatalf("the listener heard %q", b)
			}
		})
	}
}

// A copy running from before the proof drops a hello, as it drops any
// line that does not start with its token, and the copy starting then
// runs as the one, at once, without sending its command line.
func TestAnOldCopyRunningIsNotHandedOver(t *testing.T) {
	dir := t.TempDir()
	token := strings.Repeat("0", 64)
	heard, _ := fake(t, dir, func(c net.Conn) {
		want := []byte(`{"token":"` + token + `"`)
		start := make([]byte, len(want))
		if _, err := io.ReadFull(c, start); err != nil || !bytes.Equal(start, want) {
			_ = c.Close()
			return
		}
		_, _ = c.Write([]byte("ok\n"))
	})
	begun := time.Now()
	ok, _ := Hand(dir, Handover{Args: []string{"-e", "secret"}})
	if ok {
		t.Fatal("the handover was said to be taken by an old copy")
	}
	if took := time.Since(begun); took > time.Second {
		t.Errorf("the copy starting waited %v to run as the one", took)
	}
	if b := heard(); bytes.Contains(b, []byte("secret")) {
		t.Fatalf("the old copy heard %q", b)
	}
}

// Where the system tells when a process started, a file whose process
// number now belongs to a process started at another time is not
// believed, and nothing connects to its port.
func TestAProcessNumberGivenAgainIsNotBelieved(t *testing.T) {
	if started(os.Getpid()) == 0 {
		t.Skip("this system does not tell when a process started")
	}
	dir := t.TempDir()
	_, conns := fake(t, dir, func(c net.Conn) { _, _ = c.Write([]byte("ok\n")) })
	r := runningOf(t, dir)
	r.Started = started(os.Getpid()) - 1
	raw, _ := json.Marshal(r)
	if err := os.WriteFile(filepath.Join(dir, File), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if ok, err := Hand(dir, Handover{Args: []string{"-e", "secret"}}); ok || err != nil {
		t.Fatalf("a process given the number again took the handover %v, %v", ok, err)
	}
	if n := conns(); n != 0 {
		t.Fatalf("the copy starting connected %d times to the port in the file", n)
	}
	// The real one running writes when it started, and is still handed over to.
	dir = t.TempDir()
	got, _ := startOne(t, dir, true)
	if r := runningOf(t, dir); r.Started != started(os.Getpid()) {
		t.Fatalf("the file says the one running started at %d, not %d", r.Started, started(os.Getpid()))
	}
	if ok, err := Hand(dir, Handover{Args: []string{"x"}}); !ok || err != nil {
		t.Fatalf("the handover was taken %v, %v", ok, err)
	}
	<-got
}

// A handover without the token is not heard.
func TestAHandoverWithoutTheTokenIsRefused(t *testing.T) {
	dir := t.TempDir()
	got, _ := startOne(t, dir, true)
	raw, _ := os.ReadFile(filepath.Join(dir, File))
	var r running
	_ = json.Unmarshal(raw, &r)
	var d net.Dialer
	conn, err := d.DialContext(t.Context(), "tcp", r.Addr)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = conn.Write([]byte(`{"token":"wrong","args":["-e","rm"]}` + "\n"))
	buf := make([]byte, 8)
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	n, _ := conn.Read(buf)
	_ = conn.Close()
	if n != 0 {
		t.Fatalf("a wrong token was answered %q", buf[:n])
	}
	select {
	case h := <-got:
		t.Fatalf("a wrong token was heard: %+v", h)
	case <-time.After(100 * time.Millisecond):
	}
}

// The file is gone by the time stop returns, and a copy starting then
// runs as the one.
func TestTheFileGoesWithTheOneRunning(t *testing.T) {
	dir := t.TempDir()
	_, stop := startOne(t, dir, true)
	stop()
	if _, err := os.Stat(filepath.Join(dir, File)); !os.IsNotExist(err) {
		t.Fatalf("stopped, the file is still there: %v", err)
	}
	if ok, _ := Hand(dir, Handover{}); ok {
		t.Fatal("a handover was taken with none running")
	}
}

// A file left by a copy that ended is not believed, whatever listens
// on its port now.
func TestAFileLeftBehindIsNotBelieved(t *testing.T) {
	dir := t.TempDir()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_, _ = c.Write([]byte("ok\n"))
			_ = c.Close()
		}
	}()
	raw, _ := json.Marshal(running{Addr: l.Addr().String(), Token: "x", PID: 1 << 30})
	if err := os.WriteFile(filepath.Join(dir, File), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if ok, _ := Hand(dir, Handover{Args: []string{"-e", "secret"}}); ok {
		t.Fatal("a handover went to whatever holds the port of a copy that ended")
	}
}

// A copy that asks hears the text the one running answers with, and one
// that only hands its command line over is told it was taken.
func TestAnAnswerReachesTheCopyThatAsks(t *testing.T) {
	dir := t.TempDir()
	in, stop, err := Listen(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	want := "busy\nwith \"two\" things"
	heard := make(chan bool, 2)
	go func() {
		for h := range in {
			heard <- h.Answer(want)
		}
	}()
	if got, taken, err := Ask(t.Context(), dir, Handover{Args: []string{"-quit"}}); got != want || !taken || err != nil {
		t.Errorf("asking got %q, %v, %v", got, taken, err)
	}
	if taken, err := Hand(dir, Handover{Args: []string{"-quit"}}); !taken || err != nil {
		t.Errorf("handing over got %v, %v", taken, err)
	}
	if asked, handed := <-heard, <-heard; !asked || handed {
		t.Errorf("the one running is told the text arrived: %v where asked, %v where not", asked, handed)
	}
}

// One that takes the handover with no text, as a version from before
// there were answers does, answers "", at once.
func TestAskingOneThatGivesNoAnswer(t *testing.T) {
	dir := t.TempDir()
	if got, taken, err := Ask(t.Context(), dir, Handover{}); got != "" || taken || err != nil {
		t.Errorf("with none running, asking got %q, %v, %v", got, taken, err)
	}
	startOne(t, dir, true)
	start := time.Now()
	if got, taken, err := Ask(t.Context(), dir, Handover{}); got != "" || !taken || err != nil {
		t.Errorf("asking got %q, %v, %v", got, taken, err)
	}
	if took := time.Since(start); took > handTime/2 {
		t.Errorf("no answer took %v to notice", took)
	}
}

// The one running may end right after its answer: it is sent by then.
func TestAnAnswerIsSentBeforeTheOneRunningEnds(t *testing.T) {
	dir := t.TempDir()
	in, stop, err := Listen(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	go func() {
		h := <-in
		h.Answer("going")
		stop()
	}()
	if got, taken, err := Ask(t.Context(), dir, Handover{}); got != "going" || !taken || err != nil {
		t.Errorf("asking got %q, %v, %v", got, taken, err)
	}
}

// asking sets askTime for one test.
func asking(t *testing.T, d time.Duration) {
	was := askTime
	askTime = d
	t.Cleanup(func() { askTime = was })
}

// A request whose copy gave up is not received later, by one that was
// busy meanwhile, whether its time ran out or its user left.
func TestARequestEndsWithTheCopyThatAsked(t *testing.T) {
	asking(t, 50*time.Millisecond)
	dir := t.TempDir()
	in, stop, err := Listen(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	if _, taken, err := Ask(t.Context(), dir, Handover{Args: []string{"-quit"}}); taken || err == nil {
		t.Errorf("asking one that is busy got %v, %v", taken, err)
	}
	askTime = AskTime
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, taken, err := Ask(ctx, dir, Handover{Args: []string{"-quit"}}); taken || !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("asking until the user left got %v, %v", taken, err)
	}
	// Time for the one running to see both connections close.
	time.Sleep(time.Second)
	select {
	case h := <-in:
		t.Errorf("the one running received %q after the copy gave up", h.Args)
	case <-time.After(200 * time.Millisecond):
	}
}

// One that received the request in time and answers too late is told so,
// and one that takes a while in which the copy still waits is heard.
func TestAnAnswerSaysWhetherItArrived(t *testing.T) {
	dir := t.TempDir()
	in, stop, err := Listen(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	ctx, cancel := context.WithCancel(t.Context())
	asked := make(chan struct{})
	go func() {
		defer close(asked)
		_, _, _ = Ask(ctx, dir, Handover{})
	}()
	h := <-in
	cancel()
	<-asked
	if h.Answer("going") {
		t.Error("an answer to a copy that had given up is said to have arrived")
	}

	late := make(chan bool, 1)
	go func() {
		h := <-in
		time.Sleep(handTime + 500*time.Millisecond)
		late <- h.Answer("after a short write")
	}()
	if got, taken, err := Ask(t.Context(), dir, Handover{}); got != "after a short write" || !taken || err != nil {
		t.Errorf("a slow answer came as %q, %v, %v", got, taken, err)
	}
	if !<-late {
		t.Error("a slow answer that arrived is said not to have")
	}
}

// A text too long is cut where a character ends, not dropped.
func TestALongAnswerIsCut(t *testing.T) {
	for _, s := range []string{strings.Repeat("a", maxAnswer), strings.Repeat("<", 11000), strings.Repeat("å", maxAnswer), strings.Repeat("\"", maxAnswer)} {
		line := answerLine(s)
		var got string
		if err := json.Unmarshal(line, &got); err != nil {
			t.Fatal(err)
		}
		if len(line) > maxAnswer || len(line) < maxAnswer-6 || !strings.HasPrefix(s, got) {
			t.Errorf("%.3q…: a line of %d bytes, with %d of %d", s, len(line), len(got), len(s))
		}
	}
	for _, s := range []string{"", "short", strings.Repeat("a", maxAnswer-3)} {
		var got string
		if err := json.Unmarshal(answerLine(s), &got); err != nil || got != s {
			t.Errorf("%.5q came as %.5q, %v", s, got, err)
		}
	}
}
