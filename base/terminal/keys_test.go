package terminal

import (
	"bytes"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEncodeKey(t *testing.T) {
	if err := Load(); err != nil {
		t.Skip(err)
	}
	appCursor := KeyModes{ApplicationCursor: true}
	kitty := KeyModes{KittyFlags: 1}
	mok := KeyModes{ModifyOtherKeys: true}

	cases := []struct {
		name  string
		modes KeyModes
		want  string
	}{
		// Arrows: normal and application cursor mode.
		{"up", KeyModes{}, "\x1b[A"},
		{"down", KeyModes{}, "\x1b[B"},
		{"right", KeyModes{}, "\x1b[C"},
		{"left", KeyModes{}, "\x1b[D"},
		{"up", appCursor, "\x1bOA"},
		{"down", appCursor, "\x1bOB"},
		{"right", appCursor, "\x1bOC"},
		{"left", appCursor, "\x1bOD"},

		// Navigation & editing keys.
		{"home", KeyModes{}, "\x1b[H"},
		{"end", KeyModes{}, "\x1b[F"},
		{"home", appCursor, "\x1bOH"},
		{"end", appCursor, "\x1bOF"},
		{"pageup", KeyModes{}, "\x1b[5~"},
		{"pagedown", KeyModes{}, "\x1b[6~"},
		{"delete", KeyModes{}, "\x1b[3~"},
		{"enter", KeyModes{}, "\r"},
		{"return", KeyModes{}, "\r"},
		{"tab", KeyModes{}, "\t"},
		{"shift+tab", KeyModes{}, "\x1b[Z"},
		{"backspace", KeyModes{}, "\x7f"},
		{"escape", KeyModes{}, "\x1b"},
		{"esc", KeyModes{}, "\x1b"},
		{"space", KeyModes{}, " "},
		{" ", KeyModes{}, " "},

		// Function keys F1-F12.
		{"f1", KeyModes{}, "\x1bOP"},
		{"f2", KeyModes{}, "\x1bOQ"},
		{"f3", KeyModes{}, "\x1bOR"},
		{"f4", KeyModes{}, "\x1bOS"},
		{"f5", KeyModes{}, "\x1b[15~"},
		{"f6", KeyModes{}, "\x1b[17~"},
		{"f7", KeyModes{}, "\x1b[18~"},
		{"f8", KeyModes{}, "\x1b[19~"},
		{"f9", KeyModes{}, "\x1b[20~"},
		{"f10", KeyModes{}, "\x1b[21~"},
		{"f11", KeyModes{}, "\x1b[23~"},
		{"f12", KeyModes{}, "\x1b[24~"},

		// Printable characters and shifted variants.
		{"a", KeyModes{}, "a"},
		{"A", KeyModes{}, "A"},
		{"shift+a", KeyModes{}, "A"},
		{"+", KeyModes{}, "+"},
		{"0", KeyModes{}, "0"},

		// Ctrl, Alt and Shift combinations.
		{"ctrl+c", KeyModes{}, "\x03"},
		{"Ctrl+C", KeyModes{}, "\x03"},
		{"control+d", KeyModes{}, "\x04"},
		{"ctrl+space", KeyModes{}, "\x00"},
		{"ctrl+left", KeyModes{}, "\x1b[1;5D"},
		{"ctrl+shift+left", KeyModes{}, "\x1b[1;6D"},
		{"shift+up", KeyModes{}, "\x1b[1;2A"},
		{"alt+left", KeyModes{}, "\x1b[1;3D"},
		{"alt+b", KeyModes{}, "\x1bb"},
		{"option+b", KeyModes{}, "\x1bb"},
		{"alt+shift+b", KeyModes{}, "\x1bB"},
		{"alt+shift+.", KeyModes{}, "\x1b>"},
		{"ctrl+alt+a", KeyModes{}, "\x1b\x01"},
		{"alt+enter", KeyModes{}, "\x1b\r"},

		// ModifyOtherKeys mode 2.
		{"ctrl+p", mok, "\x1b[27;5;112~"},

		// Kitty keyboard protocol (disambiguate).
		{"escape", kitty, "\x1b[27u"},
		{"ctrl+c", kitty, "\x1b[99;5u"},
		{"alt+b", kitty, "\x1b[98;3u"},
		{"a", kitty, "a"},
		{"A", kitty, "A"},
	}
	for _, c := range cases {
		got := string(EncodeKey(c.name, c.modes))
		if got != c.want {
			t.Errorf("EncodeKey(%q, %+v) = %q, want %q", c.name, c.modes, got, c.want)
		}
	}

	// Unknown or malformed names return nil.
	for _, bad := range []string{"", "unknown", "bogus+a", "ctrl+", "f13"} {
		if got := EncodeKey(bad, KeyModes{}); got != nil {
			t.Errorf("EncodeKey(%q) = %q, want nil", bad, got)
		}
	}
}

func TestEncodeKeyMatchesView(t *testing.T) {
	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{
			Terminal: term, Label: "Terminal", AutoFocus: true, OptionAsMeta: true,
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)},
		}
	}, nsgotest.Size(400, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.Settle()

	checkKeys := func(label string, names ...string) {
		t.Helper()
		km := term.Modes().KeyModes()
		for _, name := range names {
			want := term.EncodeKey(name)
			fromModes := EncodeKey(name, km)
			if !bytes.Equal(want, fromModes) {
				t.Errorf("%s %q: Terminal.EncodeKey=%q != EncodeKey(Modes)=%q", label, name, want, fromModes)
			}
			app.Key(name)
			actionInput(t, app, term, conn, string(want))
		}
	}

	checkKeys("default", "up", "home", "f1", "ctrl+c", "ctrl+shift+left", "alt+b", "enter", "tab", "backspace", "escape")

	term.Feed([]byte("\x1b[?1h"))
	app.Settle()
	checkKeys("app-cursor", "up", "down", "left", "right", "home", "end")
	term.Feed([]byte("\x1b[?1l"))

	term.Feed([]byte("\x1b[>4;2m"))
	app.Settle()
	checkKeys("modifyOtherKeys", "ctrl+p", "ctrl+c")
	term.Feed([]byte("\x1b[>4;0m"))

	term.Feed([]byte("\x1b[>1u"))
	app.Settle()
	checkKeys("kitty", "escape", "ctrl+c", "alt+b", "up")
}

func TestTerminalEncodeKeyAndSendKey(t *testing.T) {
	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})
	term.Resize(40, 5)
	term.Feed([]byte(strings.Repeat("line\r\n", 20)))

	// Scroll up and select all so we can verify SendKey scrolls to bottom and clears selection.
	term.mu.Lock()
	term.term.ScrollToTop()
	if s, ok := term.term.SelectAll(); ok {
		term.term.SetSelection(&s)
	}
	term.mu.Unlock()

	if !term.SendKey("up") {
		t.Fatal("SendKey(up) = false, want true")
	}
	term.Feed([]byte("\x1b[?1h"))
	if !term.SendKey("up") {
		t.Fatal("SendKey(up) in app cursor = false, want true")
	}
	if term.SendKey("notakey") {
		t.Fatal("SendKey(notakey) = true, want false")
	}

	// Verify selection cleared and viewport returned to bottom.
	term.mu.Lock()
	atBottom := term.term.AtBottom()
	sel, hasSel := term.term.SelectionText()
	term.mu.Unlock()
	if !atBottom {
		t.Error("SendKey did not scroll viewport to bottom")
	}
	if hasSel && sel != "" {
		t.Errorf("SendKey did not clear selection: %q", sel)
	}

	// Wait for sent bytes on conn.
	const marker = "\x00end\x00"
	term.Send([]byte(marker))
	deadline := time.Now().Add(5 * time.Second)
	var got string
	for !strings.Contains(got, marker) && time.Now().Before(deadline) {
		got += conn.take()
		time.Sleep(5 * time.Millisecond)
	}
	if want := "\x1b[A\x1bOA"; strings.TrimSuffix(got, marker) != want {
		t.Fatalf("conn received %q, want %q", strings.TrimSuffix(got, marker), want)
	}

	// After Close, EncodeKey and SendKey return nil/false without panicking.
	term.Close()
	<-term.Done()
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if term.EncodeKey("up") == nil && !term.SendKey("up") {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("EncodeKey/SendKey did not become nil/false after Close")
}

func TestTerminalOnOutputAndOnDir(t *testing.T) {
	var mu sync.Mutex
	var chunks [][]byte
	var dirs []string
	var term *Terminal

	conn := newRecordingConn()
	term = protocolTerminal(t, Options{
		Conn: conn,
		OnOutput: func(p []byte) {
			// Calling Terminal methods inside OnOutput must not deadlock.
			_ = term.Modes()
			_ = term.Title()
			mu.Lock()
			chunks = append(chunks, append([]byte(nil), p...))
			mu.Unlock()
			// Mutating p must not affect the caller's slice.
			for i := range p {
				p[i] = 'X'
			}
		},
		OnDir: func(dir string) {
			// Calling Terminal.Dir inside OnDir must not deadlock.
			if got := term.Dir(); got != dir {
				t.Errorf("Dir() inside OnDir = %q, want %q", got, dir)
			}
			mu.Lock()
			dirs = append(dirs, dir)
			mu.Unlock()
		},
	})

	raw := []byte("hello \x1b]7501;running\x07\x1b]7;file://host/tmp/my%20dir\x07")
	orig := append([]byte(nil), raw...)
	term.Feed(raw)
	if !bytes.Equal(raw, orig) {
		t.Fatal("OnOutput mutation leaked into caller's Feed slice")
	}

	// Repeating the exact same OSC 7 directory does not fire OnDir again.
	term.Feed([]byte("\x1b]7;file://host/tmp/my%20dir\x07"))
	// Changing to a new directory fires OnDir.
	term.Feed([]byte("\x1b]7;file://host/var/tmp\x07"))

	// Reset clears the tracked directory so reporting /var/tmp again fires OnDir.
	term.Reset()
	term.Feed([]byte("\x1b]7;file://host/var/tmp\x07"))

	mu.Lock()
	defer mu.Unlock()
	if len(chunks) != 4 || !bytes.Equal(chunks[0], orig) {
		t.Fatalf("OnOutput chunks = %q, want 4 chunks with first %q", chunks, orig)
	}
	wantDirs := []string{"/tmp/my dir", "/var/tmp", "/var/tmp"}
	if strings.Join(dirs, "|") != strings.Join(wantDirs, "|") {
		t.Fatalf("OnDir = %q, want %q", dirs, wantDirs)
	}
}

func TestTerminalOnNotification(t *testing.T) {
	type note struct{ title, body, text string }
	var mu sync.Mutex
	var got []note
	var term *Terminal

	term = protocolTerminal(t, Options{
		Conn: newRecordingConn(),
		OnNotification: func(title, body string) {
			// Calling Terminal methods inside OnNotification must not deadlock.
			text := term.Text()
			mu.Lock()
			got = append(got, note{title: title, body: body, text: text})
			mu.Unlock()
		},
	})

	term.Feed([]byte("hello\x1b]9;hi\a\x1b]777;notify;T;B\a"))

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("got %d notifications, want 2: %+v", len(got), got)
	}
	if got[0].title != "" || got[0].body != "hi" || got[0].text != "hello" {
		t.Errorf("notification[0] = %+v, want title=\"\" body=\"hi\" text=\"hello\"", got[0])
	}
	if got[1].title != "T" || got[1].body != "B" || got[1].text != "hello" {
		t.Errorf("notification[1] = %+v, want title=\"T\" body=\"B\" text=\"hello\"", got[1])
	}

	// Omitting OnNotification silently ignores OSC 9 and OSC 777.
	silent := protocolTerminal(t, Options{Conn: newRecordingConn()})
	silent.Feed([]byte("\x1b]9;ignored\a\x1b]777;notify;Title;Body\a"))
}

func TestTerminalInBandResize(t *testing.T) {
	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})

	drain := func(tag string) string {
		t.Helper()
		marker := "\x00" + tag + "\x00"
		term.Send([]byte(marker))
		deadline := time.Now().Add(5 * time.Second)
		var out string
		for !strings.Contains(out, marker) && time.Now().Before(deadline) {
			out += conn.take()
			time.Sleep(5 * time.Millisecond)
		}
		got, ok := strings.CutSuffix(out, marker)
		if !ok {
			t.Fatalf("%s: timed out waiting for marker, got %q", tag, out)
		}
		return got
	}

	if term.Modes().InBandResize {
		t.Fatal("fresh terminal reported InBandResize=true")
	}

	// Resizing while mode 2048 is off writes nothing.
	term.ResizePixels(20, 10, 8, 16)
	if got := drain("disabled-initial"); got != "" {
		t.Fatalf("disabled ResizePixels wrote %q, want empty", got)
	}

	// Enabling DEC mode 2048 updates Modes().InBandResize and reports current size.
	term.Feed([]byte("\x1b[?2048h"))
	if !term.Modes().InBandResize {
		t.Fatal("InBandResize = false after CSI ? 2048 h")
	}
	if got, want := drain("enable"), "\x1b[48;10;20;160;160t"; got != want {
		t.Fatalf("enable wrote %q, want %q", got, want)
	}

	// Resizing to 5×3 cells of 10×20 pixels emits \x1b[48;3;5;60;50t.
	term.ResizePixels(5, 3, 10, 20)
	if got, want := drain("resize-5x3"), "\x1b[48;3;5;60;50t"; got != want {
		t.Fatalf("ResizePixels(5,3,10,20) wrote %q, want %q", got, want)
	}

	// Repeating the same size is deduplicated.
	term.ResizePixels(5, 3, 10, 20)
	if got := drain("dedup"); got != "" {
		t.Fatalf("duplicate ResizePixels wrote %q, want empty", got)
	}

	// Pixel-only ResizePixels reports the new pixel dimensions.
	term.ResizePixels(5, 3, 12, 24)
	if got, want := drain("pixels-only"), "\x1b[48;3;5;72;60t"; got != want {
		t.Fatalf("pixel-only ResizePixels(5,3,12,24) wrote %q, want %q", got, want)
	}

	// Cell-only Resize keeps the cell pixel dimensions and reports.
	term.Resize(6, 4)
	if got, want := drain("cells-only"), "\x1b[48;4;6;96;72t"; got != want {
		t.Fatalf("Resize(6,4) wrote %q, want %q", got, want)
	}

	// Disabling mode 2048 stops further reports.
	term.Feed([]byte("\x1b[?2048l"))
	if term.Modes().InBandResize {
		t.Fatal("InBandResize = true after CSI ? 2048 l")
	}
	term.ResizePixels(8, 5, 10, 20)
	if got := drain("disabled-after"); got != "" {
		t.Fatalf("disabled resize wrote %q, want empty", got)
	}

	// Reset also clears mode 2048.
	term.Feed([]byte("\x1b[?2048h"))
	if !term.Modes().InBandResize {
		t.Fatal("InBandResize = false after re-enable")
	}
	_ = drain("reenable")
	term.Reset()
	if term.Modes().InBandResize {
		t.Fatal("InBandResize = true after Reset")
	}
	term.ResizePixels(9, 6, 10, 20)
	if got := drain("after-reset"); got != "" {
		t.Fatalf("resize after Reset wrote %q, want empty", got)
	}
}

func TestTerminalResetAltScreenVTAndModes(t *testing.T) {
	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})
	term.Resize(40, 6)

	if term.AltScreen() {
		t.Fatal("fresh terminal reported AltScreen=true")
	}
	if m := term.Modes(); m != (Modes{}) {
		t.Fatalf("fresh Modes = %+v, want zero value", m)
	}

	// Enable modes and verify Modes() and AltScreen().
	term.Feed([]byte(
		"line 1\r\n\x1b[32mgreen\x1b[0m\r\n" +
			"\x1b]133;A\a$ \x1b]133;B\als\x1b]133;C\a\r\n" +
			"\x1b[?2004h\x1b[?1h\x1b[?66h\x1b[?1000h\x1b[?1004h\x1b[>4;2m\x1b[>5u",
	))
	m := term.Modes()
	if m.AltScreen || !m.BracketedPaste || !m.ApplicationCursor || !m.ApplicationKeypad ||
		!m.MouseTracking || !m.FocusEvents || !m.ModifyOtherKeys || m.KittyKeyboardFlags != 5 {
		t.Fatalf("Modes = %+v", m)
	}

	// Synchronized output mode (2026).
	term.Feed([]byte("\x1b[?2026h"))
	if !term.Modes().SynchronizedOutput {
		t.Fatal("SynchronizedOutput = false, want true")
	}
	term.Feed([]byte("\x1b[?2026l"))

	// VT snapshot restores text and modes in another terminal of the same size.
	snap := term.VT()
	if len(snap) == 0 {
		t.Fatal("VT() returned empty snapshot")
	}
	clone := protocolTerminal(t, Options{Conn: newRecordingConn()})
	clone.Resize(40, 6)
	clone.Feed(snap)
	if clone.Text() != term.Text() {
		t.Errorf("restored Text = %q, want %q", clone.Text(), term.Text())
	}
	if cm := clone.Modes(); !cm.BracketedPaste || !cm.ApplicationCursor || !cm.ApplicationKeypad || cm.KittyKeyboardFlags != 5 {
		t.Errorf("restored Modes = %+v", cm)
	}

	// Alternate screen toggles cleanly.
	term.Feed([]byte("\x1b[?1049hALT"))
	if !term.AltScreen() || !term.Modes().AltScreen {
		t.Fatal("AltScreen = false after CSI ? 1049 h")
	}
	term.Feed([]byte("\x1b[?1049l"))
	if term.AltScreen() {
		t.Fatal("AltScreen = true after CSI ? 1049 l")
	}

	// Reset clears screen, scrollback, marks, modes and alt screen while keeping session alive.
	term.Feed([]byte("\x1b[?1049hALT"))
	term.Reset()
	if term.AltScreen() {
		t.Error("AltScreen = true after Reset")
	}
	if got := term.Modes(); got != (Modes{}) {
		t.Errorf("Modes after Reset = %+v, want zero value", got)
	}
	if got := strings.TrimSpace(term.Text()); got != "" {
		t.Errorf("Text after Reset = %q, want empty", got)
	}
	if marks := term.CommandMarks(); len(marks) != 0 {
		t.Errorf("CommandMarks after Reset = %+v, want empty", marks)
	}
	term.Feed([]byte("alive"))
	if !strings.Contains(term.Text(), "alive") {
		t.Errorf("terminal did not accept output after Reset: %q", term.Text())
	}
}

func TestViewportScrollMethodsAndActions(t *testing.T) {
	// Nil Ref is a safe no-op.
	var nilRef *Ref
	nilRef.ScrollToTop()
	nilRef.ScrollToBottom()
	nilRef.ScrollLines(-5)
	nilRef.ScrollPages(-1)

	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})
	term.Feed([]byte(strings.Repeat("scrollback line\r\n", 120)))

	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "term", AutoFocus: true,
			Keybinds: []Keybind{
				{Key: "ctrl+shift+home", Action: ScrollToTop},
				{Key: "ctrl+shift+end", Action: ScrollToBottom},
				{Key: "ctrl+shift+u", Action: ScrollPageUp},
				{Key: "ctrl+shift+d", Action: ScrollPageDown},
			},
			Style: core.Style{Width: core.Pt(320), Height: core.Pt(200)},
		}
	}, nsgotest.Size(320, 200), nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	app.WaitUntil(5*time.Second, func() bool { return ref.v != nil && ref.v.rows > 0 && ref.v.content.GetUntracked() > 250 })
	app.Settle()

	offset := func() int {
		term.mu.Lock()
		defer term.mu.Unlock()
		return int(term.term.Scrollbar().Offset)
	}
	atBottom := func() bool {
		term.mu.Lock()
		defer term.mu.Unlock()
		return term.term.AtBottom()
	}

	bottomOffset := offset()
	if !atBottom() || bottomOffset <= 0 {
		t.Fatalf("expected scrollback at bottom, offset=%d atBottom=%v", bottomOffset, atBottom())
	}

	// Ref.ScrollToTop moves viewport and scroll layer to row 0.
	app.Post(ref.ScrollToTop)
	app.Settle()
	if got := offset(); got != 0 {
		t.Fatalf("after ScrollToTop offset = %d, want 0", got)
	}
	if y := app.Find("id:term-scroll").Offset.Y; y != 0 {
		t.Fatalf("scroll layer Y = %v, want 0", y)
	}

	// Ref.ScrollLines down 5 rows, then up 2 rows.
	app.Post(func() { ref.ScrollLines(5) })
	app.Settle()
	if got := offset(); got != 5 {
		t.Fatalf("after ScrollLines(5) offset = %d, want 5", got)
	}
	app.Post(func() { ref.ScrollLines(-2) })
	app.Settle()
	if got := offset(); got != 3 {
		t.Fatalf("after ScrollLines(-2) offset = %d, want 3", got)
	}

	// Ref.ScrollPages down 1 page, then up 1 page.
	rows := ref.v.rows
	app.Post(func() { ref.ScrollPages(1) })
	app.Settle()
	if got := offset(); got != 3+rows {
		t.Fatalf("after ScrollPages(1) offset = %d, want %d", got, 3+rows)
	}
	app.Post(func() { ref.ScrollPages(-1) })
	app.Settle()
	if got := offset(); got != 3 {
		t.Fatalf("after ScrollPages(-1) offset = %d, want 3", got)
	}

	// Ref.ScrollToBottom returns to the active screen.
	app.Post(ref.ScrollToBottom)
	app.Settle()
	if !atBottom() {
		t.Fatal("after ScrollToBottom AtBottom() = false")
	}

	// Keybinds and Ref.Perform drive the same viewport actions.
	app.Key("ctrl+shift+home")
	app.Settle()
	if got := offset(); got != 0 {
		t.Fatalf("keybind ScrollToTop offset = %d, want 0", got)
	}
	app.Key("ctrl+shift+d")
	app.Settle()
	if got := offset(); got != rows {
		t.Fatalf("keybind ScrollPageDown offset = %d, want %d", got, rows)
	}
	app.Key("ctrl+shift+u")
	app.Settle()
	if got := offset(); got != 0 {
		t.Fatalf("keybind ScrollPageUp offset = %d, want 0", got)
	}
	app.Key("ctrl+shift+end")
	app.Settle()
	if !atBottom() {
		t.Fatal("keybind ScrollToBottom did not reach bottom")
	}

	// Perform with explicit page count and NaN/Inf rejection.
	app.Post(func() {
		if !ref.Perform(ScrollToTop, 0) {
			t.Error("Perform(ScrollToTop) = false")
		}
		if !ref.Perform(ScrollPageDown, 2) {
			t.Error("Perform(ScrollPageDown, 2) = false")
		}
		if ref.Perform(ScrollPageUp, core.Points(math.NaN())) || ref.Perform(ScrollPageDown, core.Points(math.Inf(1))) {
			t.Error("nonfinite ScrollPage amount accepted")
		}
	})
	app.Settle()
	if got := offset(); got != 2*rows {
		t.Fatalf("Perform(ScrollPageDown, 2) offset = %d, want %d", got, 2*rows)
	}

	// Alternate screen rejects scroll actions.
	term.Feed([]byte("\x1b[?1049hALT"))
	app.Settle()
	app.Post(func() {
		if ref.Perform(ScrollToTop, 0) || ref.Perform(ScrollToBottom, 0) || ref.Perform(ScrollPageUp, 0) || ref.Perform(ScrollPageDown, 0) {
			t.Error("scroll actions succeeded on alternate screen")
		}
		ref.ScrollToTop()
		ref.ScrollToBottom()
		ref.ScrollLines(-3)
		ref.ScrollPages(-1)
	})
	app.Settle()
}
