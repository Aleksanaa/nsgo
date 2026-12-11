package speechd

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// daemon is a fake speech-dispatcher: it answers SSIP's commands as the daemon does, records them, and ends a message when the test says.
type daemon struct {
	mu       sync.Mutex
	commands []string
	texts    []string
	w        *bufio.Writer
	msg      int
}

func (d *daemon) send(lines ...string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, l := range lines {
		d.w.WriteString(l + "\r\n")
	}
	d.w.Flush()
}

func (d *daemon) serve(t *testing.T, nc net.Conn) {
	r := bufio.NewReader(nc)
	d.mu.Lock()
	d.w = bufio.NewWriter(nc)
	d.mu.Unlock()
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.TrimRight(line, "\r\n")
		d.mu.Lock()
		d.commands = append(d.commands, cmd)
		d.mu.Unlock()
		switch {
		case cmd == "SPEAK":
			d.send("230 OK RECEIVING DATA")
			var text []string
			for {
				l, _ := r.ReadString('\n')
				l = strings.TrimRight(l, "\r\n")
				if l == "." {
					break
				}
				text = append(text, l)
			}
			d.mu.Lock()
			d.msg++
			msg := d.msg
			d.texts = append(d.texts, strings.Join(text, "\n"))
			d.mu.Unlock()
			d.send(fmt.Sprintf("225-%d", msg), "225 OK MESSAGE QUEUED")
		case cmd == "CANCEL self":
			d.mu.Lock()
			msg := d.msg
			d.mu.Unlock()
			d.send("210 OK CANCELED", fmt.Sprintf("703-%d", msg), "703-1", "703 CANCELED")
		case cmd == "LIST SYNTHESIS_VOICES":
			d.send("249-Alan\ten-GB\tnone", "249-kal\ten_US\tnone", "249 OK VOICE LIST SENT")
		case cmd == "SET self SYNTHESIS_VOICE nobody":
			d.send("409 ERR VOICE NOT FOUND")
		default:
			d.send("208 OK SET")
		}
	}
}

func TestSpeechDispatcher(t *testing.T) {
	// A socket's path is short: macOS's temporary directory is too long for one.
	dir, err := os.MkdirTemp("/tmp", "speechd")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "s")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Skip("no unix sockets here:", err)
	}
	defer l.Close()
	t.Setenv("SPEECHD_ADDRESS", "unix_socket:"+sock)
	d := &daemon{}
	connCh := make(chan net.Conn, 1)
	go func() {
		nc, err := l.Accept()
		if err != nil {
			return
		}
		defer nc.Close()
		connCh <- nc
		d.serve(t, nc)
	}()
	t.Cleanup(func() {
		select {
		case nc := <-connCh:
			nc.Close()
		default:
		}
	})
	if !Available() {
		t.Fatal("a listening daemon is not available")
	}
	events := make(chan driver.Event, 8)
	dispatch := func(ev driver.Event) { events <- ev }
	next := func() (uint32, driver.SpeakEvent) {
		t.Helper()
		select {
		case ev := <-events:
			return ev.Count, *ev.Data.(*driver.SpeakEvent)
		case <-time.After(5 * time.Second):
			t.Fatal("no report")
		}
		return 0, driver.SpeakEvent{}
	}

	Handle(1, driver.SpeakRequest{Command: driver.SpeakVoices}, dispatch)
	if id, e := next(); id != 1 || !slices.Equal(e.Voices, []driver.Voice{{ID: "Alan", Name: "Alan", Lang: "en-GB"}, {ID: "kal", Name: "kal", Lang: "en-US"}}) {
		t.Fatalf("voices %d %+v", id, e)
	}

	// An utterance ends as the daemon says; one line of a dot is doubled.
	Handle(2, driver.SpeakRequest{Command: driver.SpeakStart, Text: "Hello\n.\nworld", Lang: "en-US", Rate: 2, Pitch: 0.5}, dispatch)
	waitFor(t, d, "SPEAK")
	d.send("701-1", "701-1", "701 BEGIN", "702-1", "702-1", "702 END")
	if id, e := next(); id != 2 || e.Stopped || e.Error != "" {
		t.Fatalf("the first ended %d %+v", id, e)
	}
	d.mu.Lock()
	text, cmds := d.texts[0], slices.Clone(d.commands)
	d.mu.Unlock()
	if text != "Hello\n..\nworld" {
		t.Errorf("text %q", text)
	}
	for _, want := range []string{"SET self NOTIFICATION END on", "SET self LANGUAGE en-us", "SET self RATE 100", "SET self PITCH -100"} {
		if !slices.Contains(cmds, want) {
			t.Errorf("no %q among %q", want, cmds)
		}
	}

	// A second utterance stops the first, reported once, and a stop the second.
	Handle(3, driver.SpeakRequest{Command: driver.SpeakStart, Text: "one", Lang: "ja"}, dispatch)
	waitFor(t, d, "SPEAK")
	Handle(4, driver.SpeakRequest{Command: driver.SpeakStart, Text: "two", Lang: "ja"}, dispatch)
	if id, e := next(); id != 3 || !e.Stopped {
		t.Fatalf("the second ended %d %+v", id, e)
	}
	Handle(4, driver.SpeakRequest{Command: driver.SpeakStop}, dispatch)
	if id, e := next(); id != 4 || !e.Stopped {
		t.Fatalf("the third ended %d %+v", id, e)
	}

	Handle(5, driver.SpeakRequest{Command: driver.SpeakStart, Text: "x", Voice: "nobody"}, dispatch)
	if id, e := next(); id != 5 || e.Error != driver.SpeakVoiceUnavailable {
		t.Fatalf("an unknown voice ended %d %+v", id, e)
	}
	select {
	case ev := <-events:
		t.Fatalf("a late report %+v", ev)
	case <-time.After(300 * time.Millisecond):
	}
}

// waitFor waits for the daemon to hear cmd, which it marks heard.
func waitFor(t *testing.T, d *daemon, cmd string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		d.mu.Lock()
		i := slices.Index(d.commands, cmd)
		if i >= 0 {
			d.commands[i] = "(" + cmd + ")"
		}
		d.mu.Unlock()
		if i >= 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("the daemon heard no %s", cmd)
}

func TestAddress(t *testing.T) {
	t.Setenv("SPEECHD_ADDRESS", "inet_socket:localhost:7000")
	if n, a := address(); n != "tcp" || a != "localhost:7000" {
		t.Errorf("inet_socket: %s %s", n, a)
	}
	t.Setenv("SPEECHD_ADDRESS", "")
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/1000")
	if n, a := address(); n != "unix" || a != filepath.Join("/run/user/1000", "speech-dispatcher", "speechd.sock") {
		t.Errorf("runtime directory: %s %s", n, a)
	}
}

func tempUnixSocket(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "speechd")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return filepath.Join(dir, "s")
}

func listenUnixOrSkip(t *testing.T, sock string) net.Listener {
	t.Helper()
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Skip("no unix sockets here:", err)
	}
	return l
}

func waitConnDead(t *testing.T, c *conn) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		dead := c.live == nil
		c.mu.Unlock()
		if dead {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("reader did not mark dropped connection dead")
}

func TestReconnectAfterIdleDrop(t *testing.T) {
	sock := tempUnixSocket(t)
	l1 := listenUnixOrSkip(t, sock)
	t.Setenv("SPEECHD_ADDRESS", "unix_socket:"+sock)
	t.Setenv("PATH", t.TempDir())

	c := newConn()
	events := make(chan driver.Event, 8)
	dispatch := func(ev driver.Event) { events <- ev }
	next := func() (uint32, driver.SpeakEvent) {
		t.Helper()
		select {
		case ev := <-events:
			return ev.Count, *ev.Data.(*driver.SpeakEvent)
		case <-time.After(5 * time.Second):
			t.Fatal("no speak event")
		}
		return 0, driver.SpeakEvent{}
	}

	// Serve one Speak request on the first listener, then drop the connection while idle.
	d1 := &daemon{}
	conn1Ch := make(chan net.Conn, 1)
	go func() {
		nc, err := l1.Accept()
		if err != nil {
			return
		}
		conn1Ch <- nc
		d1.serve(t, nc)
	}()

	c.enqueue(1, driver.SpeakRequest{Command: driver.SpeakStart, Text: "before drop", Lang: "en-US"}, dispatch)
	waitFor(t, d1, "SPEAK")
	d1.send("701-1", "701-1", "701 BEGIN", "702-1", "702-1", "702 END")
	if id, e := next(); id != 1 || e.Stopped || e.Error != "" {
		t.Fatalf("first utterance ended %d %+v", id, e)
	}

	// Simulate speech-dispatcher exiting while idle and a new instance listening on the same path.
	nc1 := <-conn1Ch
	nc1.Close()
	l1.Close()
	os.Remove(sock)
	waitConnDead(t, c)

	l2 := listenUnixOrSkip(t, sock)
	defer l2.Close()
	d2 := &daemon{}
	conn2Ch := make(chan net.Conn, 1)
	go func() {
		nc, err := l2.Accept()
		if err != nil {
			return
		}
		defer nc.Close()
		conn2Ch <- nc
		d2.serve(t, nc)
	}()

	// The very next Speak must reconnect and succeed on the first try with no error event.
	c.enqueue(2, driver.SpeakRequest{Command: driver.SpeakStart, Text: "after drop", Lang: "en-US"}, dispatch)
	waitFor(t, d2, "SPEAK")
	d2.send("701-1", "701-1", "701 BEGIN", "702-1", "702-1", "702 END")
	if id, e := next(); id != 2 || e.Stopped || e.Error != "" {
		t.Fatalf("post-reconnect utterance ended %d %+v", id, e)
	}
	d2.mu.Lock()
	texts := slices.Clone(d2.texts)
	d2.mu.Unlock()
	if !slices.Equal(texts, []string{"after drop"}) {
		t.Fatalf("second daemon texts = %q, want [\"after drop\"]", texts)
	}

	// Drop again while idle and verify SpeakVoices also reconnects and returns voices.
	nc2 := <-conn2Ch
	nc2.Close()
	l2.Close()
	os.Remove(sock)
	waitConnDead(t, c)

	l3 := listenUnixOrSkip(t, sock)
	defer l3.Close()
	d3 := &daemon{}
	conn3Ch := make(chan net.Conn, 1)
	go func() {
		nc, err := l3.Accept()
		if err != nil {
			return
		}
		defer nc.Close()
		conn3Ch <- nc
		d3.serve(t, nc)
	}()
	t.Cleanup(func() {
		select {
		case nc := <-conn3Ch:
			nc.Close()
		default:
		}
	})

	c.enqueue(3, driver.SpeakRequest{Command: driver.SpeakVoices}, dispatch)
	wantVoices := []driver.Voice{{ID: "Alan", Name: "Alan", Lang: "en-GB"}, {ID: "kal", Name: "kal", Lang: "en-US"}}
	if id, e := next(); id != 3 || e.Error != "" || !slices.Equal(e.Voices, wantVoices) {
		t.Fatalf("post-reconnect voices = %d %+v, want %+v", id, e, wantVoices)
	}
}

func TestReconnectRetriesWhenDropHappensOnFirstCommand(t *testing.T) {
	sock := tempUnixSocket(t)
	l := listenUnixOrSkip(t, sock)
	defer l.Close()
	t.Setenv("SPEECHD_ADDRESS", "unix_socket:"+sock)
	t.Setenv("PATH", t.TempDir())

	// Accept connections in a loop: the first connection answers handshake + 1 voice list,
	// then immediately closes when the next command arrives (simulating a drop right as
	// the client writes, before the reader can observe EOF). Subsequent connections serve normally.
	d2 := &daemon{}
	d3 := &daemon{}
	conn3Ch := make(chan net.Conn, 1)
	go func() {
		// Connection 1: serves handshake + one LIST SYNTHESIS_VOICES, then drops on next line.
		nc1, err := l.Accept()
		if err != nil {
			return
		}
		r1 := bufio.NewReader(nc1)
		w1 := bufio.NewWriter(nc1)
		servedList := false
		for {
			line, err := r1.ReadString('\n')
			if err != nil {
				nc1.Close()
				break
			}
			cmd := strings.TrimRight(line, "\r\n")
			if servedList {
				// Drop mid-request without replying!
				nc1.Close()
				break
			}
			if cmd == "LIST SYNTHESIS_VOICES" {
				servedList = true
				w1.WriteString("249-Alan\ten-GB\tnone\r\n249 OK VOICE LIST SENT\r\n")
				w1.Flush()
			} else {
				w1.WriteString("208 OK SET\r\n")
				w1.Flush()
			}
		}

		// Connection 2: serves SpeakStart cleanly, then drops when LIST SYNTHESIS_VOICES arrives.
		nc2, err := l.Accept()
		if err != nil {
			return
		}
		r2 := bufio.NewReader(nc2)
		d2.mu.Lock()
		d2.w = bufio.NewWriter(nc2)
		d2.mu.Unlock()
		for {
			line, err := r2.ReadString('\n')
			if err != nil {
				nc2.Close()
				break
			}
			cmd := strings.TrimRight(line, "\r\n")
			if cmd == "LIST SYNTHESIS_VOICES" {
				nc2.Close()
				break
			}
			d2.mu.Lock()
			d2.commands = append(d2.commands, cmd)
			d2.mu.Unlock()
			switch cmd {
			case "SPEAK":
				d2.send("230 OK RECEIVING DATA")
				var text []string
				for {
					ln, _ := r2.ReadString('\n')
					ln = strings.TrimRight(ln, "\r\n")
					if ln == "." {
						break
					}
					text = append(text, ln)
				}
				d2.mu.Lock()
				d2.msg++
				msg := d2.msg
				d2.texts = append(d2.texts, strings.Join(text, "\n"))
				d2.mu.Unlock()
				d2.send(fmt.Sprintf("225-%d", msg), "225 OK MESSAGE QUEUED")
			default:
				d2.send("208 OK SET")
			}
		}

		// Connection 3: serves SpeakVoices normally.
		nc3, err := l.Accept()
		if err != nil {
			return
		}
		defer nc3.Close()
		conn3Ch <- nc3
		d3.serve(t, nc3)
	}()
	t.Cleanup(func() {
		select {
		case nc := <-conn3Ch:
			nc.Close()
		default:
		}
	})

	c := newConn()
	events := make(chan driver.Event, 8)
	dispatch := func(ev driver.Event) { events <- ev }
	next := func() (uint32, driver.SpeakEvent) {
		t.Helper()
		select {
		case ev := <-events:
			return ev.Count, *ev.Data.(*driver.SpeakEvent)
		case <-time.After(5 * time.Second):
			t.Fatal("no speak event")
		}
		return 0, driver.SpeakEvent{}
	}

	// Establish connection 1.
	c.enqueue(1, driver.SpeakRequest{Command: driver.SpeakVoices}, dispatch)
	if id, e := next(); id != 1 || len(e.Voices) != 1 || e.Voices[0].ID != "Alan" {
		t.Fatalf("initial voices = %d %+v", id, e)
	}

	// SpeakStart hits mid-command drop on conn1, must reconnect to conn2 and succeed.
	c.enqueue(2, driver.SpeakRequest{Command: driver.SpeakStart, Text: "retry ok", Lang: "en-US"}, dispatch)
	waitFor(t, d2, "SPEAK")
	d2.send("701-1", "701-1", "701 BEGIN", "702-1", "702-1", "702 END")
	if id, e := next(); id != 2 || e.Stopped || e.Error != "" {
		t.Fatalf("retried speak ended %d %+v", id, e)
	}

	// SpeakVoices hits mid-command drop on conn2, must reconnect to conn3 and succeed.
	c.enqueue(3, driver.SpeakRequest{Command: driver.SpeakVoices}, dispatch)
	if id, e := next(); id != 3 || e.Error != "" || len(e.Voices) != 2 {
		t.Fatalf("retried voices = %d %+v", id, e)
	}
}

func TestPlayingUtteranceReportsSpeakFailedOnceOnDrop(t *testing.T) {
	sock := tempUnixSocket(t)
	l1 := listenUnixOrSkip(t, sock)
	t.Setenv("SPEECHD_ADDRESS", "unix_socket:"+sock)
	t.Setenv("PATH", t.TempDir())

	d1 := &daemon{}
	conn1Ch := make(chan net.Conn, 1)
	go func() {
		nc, err := l1.Accept()
		if err != nil {
			return
		}
		conn1Ch <- nc
		d1.serve(t, nc)
	}()

	c := newConn()
	events := make(chan driver.Event, 8)
	dispatch := func(ev driver.Event) { events <- ev }
	next := func() (uint32, driver.SpeakEvent) {
		t.Helper()
		select {
		case ev := <-events:
			return ev.Count, *ev.Data.(*driver.SpeakEvent)
		case <-time.After(5 * time.Second):
			t.Fatal("no speak event")
		}
		return 0, driver.SpeakEvent{}
	}

	c.enqueue(1, driver.SpeakRequest{Command: driver.SpeakStart, Text: "playing", Lang: "en-US"}, dispatch)
	waitFor(t, d1, "SPEAK")
	// Wait until the utterance is registered as actively speaking before dropping.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		playing := c.speaking != nil && c.speaking.id == 1
		c.mu.Unlock()
		if playing {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	nc1 := <-conn1Ch
	nc1.Close()
	l1.Close()
	os.Remove(sock)

	if id, e := next(); id != 1 || e.Error != driver.SpeakFailed {
		t.Fatalf("playing utterance after drop = %d %+v, want SpeakFailed", id, e)
	}
	// Ensure SpeakFailed is not reported more than once.
	select {
	case ev := <-events:
		t.Fatalf("unexpected duplicate event after drop: %+v", ev)
	case <-time.After(150 * time.Millisecond):
	}

	// Restart listener and verify a subsequent Speak recovers cleanly.
	l2 := listenUnixOrSkip(t, sock)
	defer l2.Close()
	d2 := &daemon{}
	conn2Ch := make(chan net.Conn, 1)
	go func() {
		nc, err := l2.Accept()
		if err != nil {
			return
		}
		defer nc.Close()
		conn2Ch <- nc
		d2.serve(t, nc)
	}()
	t.Cleanup(func() {
		select {
		case nc := <-conn2Ch:
			nc.Close()
		default:
		}
	})

	c.enqueue(2, driver.SpeakRequest{Command: driver.SpeakStart, Text: "recovered", Lang: "en-US"}, dispatch)
	waitFor(t, d2, "SPEAK")
	d2.send("701-1", "701-1", "701 BEGIN", "702-1", "702-1", "702 END")
	if id, e := next(); id != 2 || e.Stopped || e.Error != "" {
		t.Fatalf("recovered utterance ended %d %+v", id, e)
	}
}

func TestReconnectFailsCleanlyWhenServerStaysDown(t *testing.T) {
	sock := tempUnixSocket(t)
	l := listenUnixOrSkip(t, sock)
	t.Setenv("SPEECHD_ADDRESS", "unix_socket:"+sock)
	t.Setenv("PATH", t.TempDir())

	d := &daemon{}
	connCh := make(chan net.Conn, 1)
	go func() {
		nc, err := l.Accept()
		if err != nil {
			return
		}
		connCh <- nc
		d.serve(t, nc)
	}()

	c := newConn()
	events := make(chan driver.Event, 8)
	dispatch := func(ev driver.Event) { events <- ev }
	next := func() (uint32, driver.SpeakEvent) {
		t.Helper()
		select {
		case ev := <-events:
			return ev.Count, *ev.Data.(*driver.SpeakEvent)
		case <-time.After(5 * time.Second):
			t.Fatal("no speak event")
		}
		return 0, driver.SpeakEvent{}
	}

	c.enqueue(1, driver.SpeakRequest{Command: driver.SpeakVoices}, dispatch)
	if id, e := next(); id != 1 || len(e.Voices) == 0 {
		t.Fatalf("initial voices = %d %+v", id, e)
	}

	// Shut down the server and leave the socket absent.
	nc := <-connCh
	nc.Close()
	l.Close()
	os.Remove(sock)
	waitConnDead(t, c)

	c.enqueue(2, driver.SpeakRequest{Command: driver.SpeakStart, Text: "no daemon", Lang: "en-US"}, dispatch)
	if id, e := next(); id != 2 || e.Error != driver.SpeakUnavailable {
		t.Fatalf("speak with server down = %d %+v, want SpeakUnavailable", id, e)
	}

	c.enqueue(3, driver.SpeakRequest{Command: driver.SpeakVoices}, dispatch)
	if id, e := next(); id != 3 || e.Error != driver.SpeakUnavailable || len(e.Voices) != 0 {
		t.Fatalf("voices with server down = %d %+v, want SpeakUnavailable", id, e)
	}
}
