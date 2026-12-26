// Package single keeps one copy of a program running for a user: a copy
// started while another runs hands its command line to that one, which
// opens a window for it, and ends. One process then holds the program's
// windows, its files and whatever it runs beside it, as a backend, and an
// update replaces the one copy running, not one of several.
//
// The one running listens on the loopback address, on a port it writes
// in a file only the user can read, with a random token. Each side
// proves to the other that it knows the token before the command line
// is sent, with an HMAC of a random nonce from the other side, so the
// token itself never crosses the connection. Nothing else on the
// machine can open windows through the one running without reading
// that file, and a copy starting sends its command line to nothing
// that cannot prove it read the file: not to another user's program
// that listens on the port of a copy that crashed.
package single

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// File is where the one running says where it listens, in the
// program's own directory, which the caller passes as dir.
const File = "running.json"

// Handover is a command line handed to the one running: the arguments,
// and the folder it was started in. Take says whether the one running
// took it: one on its way out does not, and the copy handing it over
// then runs as the one.
//
// Answer takes it as Take(true) does, and gives a copy that handed it
// over with [Ask] a text back, as of what came of it. It reports whether
// that copy has the text. It is false where that copy had given up, as
// after [AskTime], and for one that used [Hand], which gets no text. It
// returns once that is known, so the one running may end right after it.
// What only the copy that asked wants, as that the one running ends, is
// to be done after Answer, and only where it reports true: otherwise it
// comes as a surprise to a user who was told it failed.
//
// A text longer than fits in 64 KiB as JSON is cut. An empty one cannot
// be told from none, as a version of the program from before there were
// answers gives.
//
// One of the two is called, once, for each handover.
type Handover struct {
	Args   []string          `json:"args"`
	Dir    string            `json:"dir"`
	Take   func(bool)        `json:"-"`
	Answer func(string) bool `json:"-"`
}

// handing is a Handover as it is sent. Ask says the copy handing it over
// waits for a text after the "ok".
type handing struct {
	Handover
	Ask bool `json:"ask,omitempty"`
}

// running is what the file says. Started is when the process numbered
// PID started, where the system tells it, so a copy starting can tell
// the one running from another process given its number after it
// ended. Zero is unknown.
type running struct {
	Addr    string `json:"addr"`
	Token   string `json:"token"`
	PID     int    `json:"pid"`
	Started int64  `json:"started,omitempty"`
}

// A handover goes in four steps, each a line:
//
//  1. The copy starting sends hello with a random nonce of its own:
//     {"hello":"<64 hex digits>"}.
//  2. The one running answers with the HMAC of that nonce under the
//     token, and a random nonce of its own: "<64 hex> <64 hex>".
//  3. The copy starting checks the HMAC, and only then sends the HMAC
//     of the second nonce under the token, "<64 hex>", and the
//     Handover as JSON.
//  4. The one running checks that HMAC, reads the Handover, and
//     answers "ok" once it has taken it. Where the Handover says
//     "ask", the text of its answer follows, as a line of JSON. A copy
//     running from before there were answers leaves that line out.
//  5. The copy that asked, if it has not given up, says it has the
//     text: "got".
//
// A copy that gives up closes the connection, and the one running then
// drops the handover if the program has not received it yet.
//
// Each HMAC is SHA-256 over a label of its own and the nonce, so what
// one side proves cannot be replayed as the other's proof. A copy
// running from before these steps drops the hello, and the copy
// starting then runs as the one.
const (
	helloStart  = `{"hello":"`
	helloEnd    = "\"}\n"
	nonceSize   = 32
	runningMark = "gunim single: the one running"
	handingMark = "gunim single: a copy handing over"
)

// helloSize is the length of the hello line, and answerSize of the
// answer to it, newlines included.
const (
	helloSize  = len(helloStart) + 2*nonceSize + len(helloEnd)
	answerSize = 2*sha256.Size + 1 + 2*nonceSize + 1
	proofSize  = 2*sha256.Size + 1
)

// mac is the HMAC that proves the token, in hex, of nonce under mark.
func mac(token, mark string, nonce []byte) []byte {
	m := hmac.New(sha256.New, []byte(token))
	m.Write([]byte(mark))
	m.Write([]byte{0})
	m.Write(nonce)
	return []byte(hex.EncodeToString(m.Sum(nil)))
}

// newNonce returns nonceSize random bytes.
func newNonce() ([]byte, error) {
	n := make([]byte, nonceSize)
	_, err := rand.Read(n)
	return n, err
}

// Running reports whether a copy of the program is running for dir.
func Running(dir string) bool {
	raw, err := os.ReadFile(filepath.Join(dir, File))
	if err != nil {
		return false
	}
	var r running
	return json.Unmarshal(raw, &r) == nil && alive(r.PID)
}

// handTime is how long a handover waits for the one running to answer.
const handTime = 3 * time.Second

// AskTime is how long [Ask] waits for the one running to answer, so one
// that first finishes something short, as a file it writes, still can.
// One that has more to finish answers that it is busy.
const AskTime = 15 * time.Second

// gotLine is what the copy that asked says once it has the text.
const gotLine = "got\n"

// Hand hands h to the copy running for dir, and reports whether one
// took it. With none running, or one that does not answer, it reports
// false, and the caller runs as the one. What listens on the port in
// the file but does not prove the token, such as a copy running from
// before the proof, gets nothing: Hand reports false with an error,
// and the caller runs as the one then too. A handover whose encoding is
// longer than maxLine is not sent, and Hand returns an error.
func Hand(dir string, h Handover) (bool, error) {
	_, taken, err := handOver(context.Background(), dir, handing{Handover: h}, handTime)
	return taken, err
}

// Ask is [Hand], and returns the text the one running answers with: what
// it gave [Handover.Answer]. It waits for it until ctx ends, and for no
// longer than [AskTime]. Once it has given up, the one running receives
// the handover no more, and the Answer of one it already has, or gets at
// that very moment, reports false.
//
// The answer is "" where the one running took the handover and gave no
// text, as one does that runs a version of the program from before it
// answered, and that may have taken the command line for something else.
func Ask(ctx context.Context, dir string, h Handover) (answer string, taken bool, err error) {
	return handOver(ctx, dir, handing{Handover: h, Ask: true}, askTime)
}

// handOver hands h over, and reads the answer where h asks for one. It
// gives the one running wait to take it, once it has proved the token.
func handOver(ctx context.Context, dir string, h handing, wait time.Duration) (answer string, taken bool, err error) {
	raw, err := os.ReadFile(filepath.Join(dir, File))
	if err != nil {
		return "", false, nil
	}
	var r running
	if json.Unmarshal(raw, &r) != nil || r.Addr == "" || !alive(r.PID) {
		// Left by a copy that ended without taking it with it: whatever
		// listens on that port now is not the program.
		return "", false, nil
	}
	if r.Started != 0 {
		if now := started(r.PID); now != 0 && now != r.Started {
			// The copy that wrote the file ended, and the system gave its
			// number to another process.
			return "", false, nil
		}
	}
	msg, err := json.Marshal(h)
	if err != nil {
		return "", false, err
	}
	if proofSize+len(msg)+1 > maxLine {
		return "", false, fmt.Errorf("the command line is %d bytes encoded, more than the %d a handover carries", len(msg)+1, maxLine-proofSize)
	}
	ours, err := newNonce()
	if err != nil {
		return "", false, err
	}
	d := net.Dialer{Timeout: handTime}
	conn, err := d.DialContext(ctx, "tcp", r.Addr)
	if err != nil {
		if ctx.Err() != nil {
			return "", false, ctx.Err()
		}
		// Gone without taking the file with it.
		return "", false, nil
	}
	defer func() { _ = conn.Close() }()
	// A ctx that ends closes the connection, which the one running sees.
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
	_ = conn.SetDeadline(time.Now().Add(handTime))
	if _, err := conn.Write([]byte(helloStart + hex.EncodeToString(ours) + helloEnd)); err != nil {
		return "", false, nil
	}
	// Only the two short lines are read back, and the answer asked for:
	// whatever answers has no way to make this copy hold more. The one running answers the hello
	// at once, so what is silent for proveTime is not it, and this copy
	// runs as the one without waiting the whole handTime.
	most := answerSize + len("ok\n")
	if h.Ask {
		most += maxAnswer
	}
	in := bufio.NewReader(io.LimitReader(conn, int64(most)))
	_ = conn.SetReadDeadline(time.Now().Add(min(proveTime, handTime)))
	proof, err := in.ReadString('\n')
	_ = conn.SetDeadline(time.Now().Add(wait))
	theirs, proven := checkAnswer(proof, r.Token, ours)
	if !proven {
		// A copy running from before the proof drops the hello, and
		// whatever else listens on the port cannot prove the token: the
		// command line goes to neither.
		if err != nil {
			return "", false, fmt.Errorf("what listens at %s did not prove it is the copy running: %w", r.Addr, err)
		}
		return "", false, fmt.Errorf("what listens at %s did not prove it is the copy running: it answered %q", r.Addr, proof)
	}
	letToFront(r.PID)
	out := slices.Concat(mac(r.Token, handingMark, theirs), []byte("\n"), msg, []byte("\n"))
	if _, err := conn.Write(out); err != nil {
		return "", false, nil
	}
	line, err := in.ReadString('\n')
	if ctx.Err() != nil {
		return "", false, ctx.Err()
	}
	if err != nil || line != "ok\n" {
		return "", false, fmt.Errorf("the copy already running did not take the command line: %q", line)
	}
	if h.Ask {
		// Taken all the same where no text comes.
		if line, err := in.ReadBytes('\n'); err == nil && json.Unmarshal(line, &answer) == nil {
			_, _ = conn.Write([]byte(gotLine))
		}
	}
	return answer, true, nil
}

// checkAnswer reports whether answer proves the token for the nonce
// ours, and returns the nonce the one running sent for the copy
// starting to prove the token in turn.
func checkAnswer(answer, token string, ours []byte) ([]byte, bool) {
	proof, theirs, ok := strings.Cut(strings.TrimSuffix(answer, "\n"), " ")
	if !ok || len(answer) != answerSize {
		return nil, false
	}
	if subtle.ConstantTimeCompare([]byte(proof), mac(token, runningMark, ours)) != 1 {
		return nil, false
	}
	nonce, err := hex.DecodeString(theirs)
	if err != nil || len(nonce) != nonceSize {
		return nil, false
	}
	return nonce, true
}

// maxLine is the longest handover line the one running reads,
// newline included. Linux's default 2 MiB of arguments fits in it even
// with every byte escaped to six, as JSON does with &, < and >.
const maxLine = 16 << 20

// maxAnswer is the longest line an answer's text goes in, newline
// included. A longer text is cut.
const maxAnswer = 64 << 10

// maxProving is how many connections the one running keeps while they
// have not proved the token: a new one closes the oldest.
const maxProving = 64

// proveTime is how long the one running waits for a connection to prove
// the token, and readTime how long it then waits for the whole line.
// askTime is how long a copy that asks waits for the answer.
// Listen reads them once, as it starts, so a test can change them while
// another test's connections are still being served.
var (
	proveTime = time.Second
	readTime  = handTime
	askTime   = AskTime
)

// proving holds the connections that have not proved the token yet,
// oldest first.
type proving struct {
	mu    sync.Mutex
	conns []net.Conn
}

// add keeps conn, closing the oldest kept when maxProving are.
func (p *proving) add(conn net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.conns) == maxProving {
		_ = p.conns[0].Close()
		p.conns = p.conns[1:]
	}
	p.conns = append(p.conns, conn)
}

// done lets conn go, if it is kept.
func (p *proving) done(conn net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if i := slices.Index(p.conns, conn); i >= 0 {
		p.conns = slices.Delete(p.conns, i, i+1)
	}
}

// Listen makes this the copy running for dir, and sends what later
// ones hand it on the channel, each to be answered with Take or Answer,
// until stop is called or ctx ends. stop takes the file away, unless
// another has written it since, before it returns.
//
// Whoever can read the file in dir can hand over a command line, so dir
// is to be a folder only the user can read. On Windows the file has the
// access rights its folder gives it.
//
// A handover whose copy gave up before it was received is dropped, so a
// program that was busy does not act on it long after.
func Listen(ctx context.Context, dir string) (handovers <-chan Handover, stop func(), err error) {
	token := make([]byte, 32)
	if _, err := rand.Read(token); err != nil {
		return nil, nil, err
	}
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	r := running{Addr: l.Addr().String(), Token: hex.EncodeToString(token), PID: os.Getpid(), Started: started(os.Getpid())}
	raw, err := json.Marshal(r)
	if err != nil {
		_ = l.Close()
		return nil, nil, err
	}
	path := filepath.Join(dir, File)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		_ = l.Close()
		return nil, nil, err
	}
	// Written whole, then moved into place, so a copy starting reads
	// all of it or none. Each copy writes a part of its own, so two
	// starting at once cannot mix their parts.
	if err := writeWhole(ctx, path, raw); err != nil {
		_ = l.Close()
		return nil, nil, err
	}
	out := make(chan Handover)
	limits := limits{prove: proveTime, read: readTime, ask: askTime}
	ctx, cancel := context.WithCancel(ctx)
	var once sync.Once
	stop = func() {
		once.Do(func() {
			cancel()
			_ = l.Close()
			if now, err := os.ReadFile(path); err == nil && bytes.Equal(now, raw) {
				_ = os.Remove(path)
			}
		})
	}
	go func() {
		<-ctx.Done()
		stop()
	}()
	go func() {
		var p proving
		for {
			conn, err := l.Accept()
			if err != nil {
				if errors.Is(err, net.ErrClosed) {
					return
				}
				continue
			}
			p.add(conn)
			go func() {
				defer p.done(conn)
				serve(ctx, conn, r.Token, limits, out, func() { p.done(conn) })
			}()
		}
	}()
	return out, stop, nil
}

// writeWhole writes raw to a new file only the user can read, next to
// path, and moves it to path.
func writeWhole(ctx context.Context, path string, raw []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.part")
	if err != nil {
		return err
	}
	part := f.Name()
	_, err = f.Write(raw)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = rename(ctx, part, path)
	}
	if err != nil {
		_ = os.Remove(part)
	}
	return err
}

// renameTime is how long rename keeps trying. On a busy disk one move can
// take seconds, 3.4 of them as measured on a Windows machine of GitHub's
// that built and tested at once, and every other is refused meanwhile.
const renameTime = 10 * time.Second

// rename moves from to to, trying again for up to renameTime, or until
// ctx ends. Windows refuses to replace a file while another process
// replaces it too, as when two copies start at once: the second gets
// "access is denied" until the first is done.
func rename(ctx context.Context, from, to string) error {
	until := time.Now().Add(renameTime)
	for {
		err := os.Rename(from, to)
		if err == nil || time.Now().After(until) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// limits are how long serve waits for the proof, for the line after it,
// and for what a copy that asks waits for.
type limits struct{ prove, read, ask time.Duration }

// serve takes one handover, from a copy that proves the token, and
// answers it. It drops a connection that does not prove the token
// within its limit, and one whose line is longer than maxLine or does not
// arrive within its own. It calls proven once the token is proved.
func serve(
	ctx context.Context, conn net.Conn, token string, limit limits, out chan<- Handover, proven func(),
) {
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(handTime))
	_ = conn.SetReadDeadline(time.Now().Add(limit.prove))
	hello := make([]byte, helloSize)
	if _, err := io.ReadFull(conn, hello); err != nil {
		return
	}
	nonce, ok := bytes.CutPrefix(hello, []byte(helloStart))
	nonce, ok2 := bytes.CutSuffix(nonce, []byte(helloEnd))
	if !ok || !ok2 {
		return
	}
	theirs := make([]byte, nonceSize)
	if n, err := hex.Decode(theirs, nonce); err != nil || n != nonceSize {
		return
	}
	ours, err := newNonce()
	if err != nil {
		return
	}
	answer := slices.Concat(mac(token, runningMark, theirs), []byte(" "+hex.EncodeToString(ours)+"\n"))
	if _, err := conn.Write(answer); err != nil {
		return
	}
	proof := make([]byte, proofSize)
	if _, err := io.ReadFull(conn, proof); err != nil ||
		subtle.ConstantTimeCompare(proof, append(mac(token, handingMark, ours), '\n')) != 1 {
		return
	}
	proven()
	_ = conn.SetReadDeadline(time.Now().Add(limit.read))
	line, err := bufio.NewReader(io.LimitReader(conn, int64(maxLine-proofSize))).ReadBytes('\n')
	if err != nil {
		return
	}
	var asked handing
	if json.Unmarshal(line, &asked) != nil {
		return
	}
	h := asked.Handover
	// Answered once the one running has taken it, or not: never before.
	taken := make(chan bool, 1)
	h.Take = func(ok bool) { taken <- ok }
	var text *string
	got, sent := false, make(chan struct{})
	defer func() {
		_ = conn.Close()
		close(sent)
	}()
	h.Answer = func(s string) bool {
		text = &s
		taken <- true
		<-sent
		return got
	}
	// The copy handing over keeps the connection open as long as it
	// waits, and says nothing more until it has an answer. Its own clock
	// closes it, and this one only a little later, for one that hangs.
	wait := handTime
	if asked.Ask {
		wait = limit.ask
	}
	_ = conn.SetDeadline(time.Now().Add(wait + handTime))
	gone, heard := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(gone)
		line := make([]byte, len(gotLine))
		if _, err := io.ReadFull(conn, line); err == nil && string(line) == gotLine {
			close(heard)
		}
	}()
	select {
	case <-gone:
		return
	default:
	}
	select {
	case out <- h:
	case <-gone:
		return
	case <-ctx.Done():
		return
	}
	select {
	case ok := <-taken:
		if !ok {
			return
		}
		reply := []byte("ok\n")
		if !asked.Ask || text == nil {
			_, _ = conn.Write(reply)
			return
		}
		if _, err := conn.Write(append(reply, answerLine(*text)...)); err != nil {
			return
		}
		// At once, from one that still waits.
		_ = conn.SetReadDeadline(time.Now().Add(handTime))
		<-gone
		select {
		case <-heard:
			got = true
		default:
		}
	case <-gone:
	case <-ctx.Done():
	}
}

// answerLine is text as a line of JSON no longer than maxAnswer, cut
// where it has to be.
func answerLine(text string) []byte {
	enc := func(n int) []byte {
		for range utf8.UTFMax - 1 {
			if n > 0 && n < len(text) && !utf8.RuneStart(text[n]) {
				n--
			}
		}
		line, _ := json.Marshal(text[:n])
		return append(line, '\n')
	}
	// A byte takes one of the line at least, quotes and newline aside.
	most := min(len(text), maxAnswer)
	if line := enc(most); most == len(text) && len(line) <= maxAnswer {
		return line
	}
	return enc(sort.Search(most, func(n int) bool { return len(enc(n+1)) > maxAnswer }))
}
