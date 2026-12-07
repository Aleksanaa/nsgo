package terminal

import (
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func protocolTerminal(t *testing.T, opts Options) *Terminal {
	t.Helper()
	if opts.Conn == nil {
		opts.Conn = newPipe()
	}
	term, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { term.Close() })
	return term
}

func TestPromptDistance(t *testing.T) {
	for _, tc := range []struct {
		name, input          string
		cols, col, row, want int
	}{
		{"ascii", "abc", 20, 2, 0, -3},
		{"prompt prefix", "abc", 20, 0, 0, -3},
		{"past end", "abc", 20, 18, 0, 0},
		{"wide tail", "a界b", 20, 4, 0, -2},
		{"graphemes", "e\u0301👍🏽z", 20, 3, 0, -2},
		{"wrapped", "abcdefghijkl", 10, 3, 0, -11},
		{"wrapped second row", "abcdefghijkl", 10, 2, 1, -2},
		{"space", "a b ", 20, 3, 0, -3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := protocolTerminal(t, Options{})
			term.Resize(tc.cols, 6)
			term.Feed([]byte("\x1b]133;A\a$ \x1b]133;B\a" + tc.input))
			term.mu.Lock()
			got, ok := term.promptDistance(tc.col, tc.row)
			term.mu.Unlock()
			if !ok || got != tc.want {
				t.Fatalf("distance %d,%v, want %d,true", got, ok, tc.want)
			}
		})
	}
}

func TestPromptRejectsOutputAndOtherScreens(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, suffix string
		scroll               bool
	}{
		{name: "unmarked", prefix: "$ abc"},
		{name: "output starts", prefix: "\x1b]133;A\a$ \x1b]133;B\aabc", suffix: "\x1b]133;C\a"},
		{name: "command ends", prefix: "\x1b]133;A\a$ \x1b]133;B\aabc", suffix: "\x1b]133;D;0\a"},
		{name: "new prompt before input", prefix: "\x1b]133;A\a$ \x1b]133;B\aabc", suffix: "\x1b]133;A\a$ "},
		{name: "alternate screen", prefix: "\x1b]133;A\a$ \x1b]133;B\aabc", suffix: "\x1b[?1049h"},
		{name: "scrollback", prefix: strings.Repeat("out\r\n", 20) + "\x1b]133;A\a$ \x1b]133;B\aabc", scroll: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			term := protocolTerminal(t, Options{})
			term.Resize(20, 5)
			term.Feed([]byte(tc.prefix + tc.suffix))
			term.mu.Lock()
			if tc.scroll {
				term.term.ScrollToRow(0)
			}
			_, ok := term.promptDistance(2, 0)
			term.mu.Unlock()
			if ok {
				t.Fatal("accepted a click outside active command input")
			}
		})
	}
}

func TestOptionClickPrompt(t *testing.T) {
	conn := newRecordingConn()
	term := protocolTerminal(t, Options{Conn: conn})
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "term", AutoFocus: true, NoKeyBar: true, Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(480, 240))
	term.Feed([]byte("\x1b]133;A\a$ \x1b]133;B\aa界b"))
	app.Settle()
	v := ref.v
	at := func(x, y int) core.Point {
		return core.Point{X: core.Points(v.padX + (float32(x)+0.5)*v.cellW), Y: core.Points(v.padY + (float32(y)+0.5)*v.cellH)}
	}
	sent := func(want string) {
		t.Helper()
		var got string
		app.WaitUntil(2*time.Second, func() bool { got += conn.take(); return got == want })
	}
	app.PressAtWith("id:term-screen", at(4, 0), core.Modifiers{Alt: true})
	sent(strings.Repeat("\x1b[D", 2))
	// Application cursor mode is respected, and a cursor moved back by the shell can move right again without counting wide spacers as editable characters.
	term.Feed([]byte("\x1b[?1h\x1b[1;3H"))
	app.Settle()
	app.PressAtWith("id:term-screen", at(5, 0), core.Modifiers{Alt: true})
	sent(strings.Repeat("\x1bOC", 2))
	// A drag, an outside release, and output between press and release send none.
	for _, mode := range []string{"drag", "outside", "output"} {
		app.Post(func() {
			e := core.PressEvent{Position: at(3, 0), Modifiers: core.Modifiers{Alt: true}, Clicks: 1}
			v.pressDown(e)
			switch mode {
			case "drag":
				v.mouseMove(core.MouseEvent{Position: at(5, 0)})
				v.mouseMove(core.MouseEvent{Position: at(3, 0)})
			case "outside":
				e.Position.X = -10
			case "output":
				term.Feed([]byte("\x1b]133;C\a"))
			}
			v.pressUp(e)
		})
		app.Settle()
		if got := conn.take(); got != "" {
			t.Errorf("%s sent %q", mode, got)
		}
	}
	app.Screenshot("terminal-option-click")
}

func TestCommandMarksAndCallbacks(t *testing.T) {
	var mu sync.Mutex
	var got []CommandMark
	term := protocolTerminal(t, Options{
		OnCommandMark: func(m CommandMark) {
			mu.Lock()
			got = append(got, m)
			mu.Unlock()
		},
	})
	term.Resize(20, 6)

	// Command 1: captured from input cells, wraps across two rows, exit 0.
	term.Feed([]byte(
		"\x1b]133;A\a$ \x1b]133;B\aecho 0123456789abcdef\r\n" +
			"\x1b]133;C\a0123456789abcdef\r\n" +
			"\x1b]133;D;0\a",
	))
	// Command 2: explicit cmdline parameter and non-zero exit code; includes a right prompt (k=r) that should not create an extra mark.
	term.Feed([]byte(
		"\x1b]133;A\a$ \x1b]133;A;k=r\a\x1b]133;B\afalse\r\n" +
			"\x1b]133;C;cmdline=custom-cmd\aerr\r\n" +
			"\x1b]133;D;42\a",
	))
	// Command 3: multiline continuation (k=c) and OSC 133;D without exit status.
	term.Feed([]byte(
		"\x1b]133;A\a$ \x1b]133;B\aecho a\r\n" +
			"\x1b]133;A;k=c\a> \x1b]133;B\ab\r\n" +
			"\x1b]133;C\aa\r\nb\r\n" +
			"\x1b]133;D\a",
	))
	// Prompt 4: waiting for input.
	term.Feed([]byte("\x1b]133;A\a$ \x1b]133;B\a"))

	mu.Lock()
	events := slices.Clone(got)
	mu.Unlock()

	type wantEvent struct {
		kind        CommandMarkKind
		cmd         string
		hasExitCode bool
		exitCode    int
	}
	want := []wantEvent{
		{CommandPromptStart, "", false, 0},
		{CommandInputStart, "", false, 0},
		{CommandOutputStart, "echo 0123456789abcdef", false, 0},
		{CommandEnd, "echo 0123456789abcdef", true, 0},

		{CommandPromptStart, "", false, 0},
		{CommandInputStart, "", false, 0},
		{CommandOutputStart, "custom-cmd", false, 0},
		{CommandEnd, "custom-cmd", true, 42},

		{CommandPromptStart, "", false, 0},
		{CommandInputStart, "", false, 0},
		{CommandInputStart, "", false, 0},
		{CommandOutputStart, "echo a\nb", false, 0},
		{CommandEnd, "echo a\nb", false, 0},

		{CommandPromptStart, "", false, 0},
		{CommandInputStart, "", false, 0},
	}
	if len(events) != len(want) {
		t.Fatalf("got %d OnCommandMark events, want %d:\n%+v", len(events), len(want), events)
	}
	for i, w := range want {
		e := events[i]
		if e.Kind != w.kind || e.Command != w.cmd || e.HasExitCode != w.hasExitCode || e.ExitCode != w.exitCode {
			t.Errorf("event[%d] = %+v, want %+v", i, e, w)
		}
	}

	marks := term.CommandMarks()
	if len(marks) != 4 {
		t.Fatalf("CommandMarks() len = %d, want 4: %+v", len(marks), marks)
	}
	if marks[0].Command != "echo 0123456789abcdef" || !marks[0].HasExitCode || marks[0].ExitCode != 0 || marks[0].Kind != CommandEnd {
		t.Errorf("mark[0] = %+v", marks[0])
	}
	if marks[1].Command != "custom-cmd" || !marks[1].HasExitCode || marks[1].ExitCode != 42 || marks[1].Kind != CommandEnd {
		t.Errorf("mark[1] = %+v", marks[1])
	}
	if marks[2].Command != "echo a\nb" || marks[2].HasExitCode || marks[2].Kind != CommandEnd {
		t.Errorf("mark[2] = %+v", marks[2])
	}
	if marks[3].Kind != CommandInputStart || marks[3].Command != "" {
		t.Errorf("mark[3] = %+v", marks[3])
	}
	for i := 1; i < len(marks); i++ {
		if marks[i].Row <= marks[i-1].Row {
			t.Errorf("marks rows not strictly increasing: %+v", marks)
		}
	}

	// Reflow updates live row indices while preserving command metadata.
	term.Resize(10, 6)
	reflowed := term.CommandMarks()
	if len(reflowed) != 4 || reflowed[1].Row <= marks[1].Row || reflowed[1].Command != "custom-cmd" || reflowed[1].ExitCode != 42 {
		t.Fatalf("after reflow: %+v (before: %+v)", reflowed, marks)
	}

	// Alternate screen hides marks without discarding the main screen's marks.
	term.Feed([]byte("\x1b[?1049h"))
	if alt := term.CommandMarks(); len(alt) != 0 {
		t.Fatalf("alternate screen marks = %+v, want empty", alt)
	}
	term.Feed([]byte("\x1b[?1049l"))
	if restored := term.CommandMarks(); len(restored) != 4 {
		t.Fatalf("restored marks len = %d, want 4", len(restored))
	}

	// ClearScreen keeps only the active prompt mark.
	if !term.ClearScreen() {
		t.Fatal("ClearScreen returned false")
	}
	cleared := term.CommandMarks()
	if len(cleared) != 1 || cleared[0].Row != 0 || cleared[0].Kind != CommandInputStart {
		t.Fatalf("after ClearScreen: %+v", cleared)
	}
}

func TestCommandMarkNavigation(t *testing.T) {
	term := protocolTerminal(t, Options{})
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "term", AutoFocus: true, NoKeyBar: true,
			Cols: 40, Rows: 6,
			Keybinds: []Keybind{
				{Key: "ctrl+shift+up", Action: PreviousCommandMark},
				{Key: "ctrl+shift+down", Action: NextCommandMark},
			},
			Style: core.Style{Width: core.Pt(400), Height: core.Pt(160)},
		}
	}, nsgotest.Size(400, 160))
	app.WaitUntil(5*time.Second, func() bool { c, r := term.Size(); return c == 40 && r == 6 })

	// Create 4 commands separated by enough output to populate scrollback.
	for i := range 3 {
		term.Feed([]byte(
			"\x1b]133;A\a$ \x1b]133;B\acmd" + string(rune('1'+i)) + "\r\n" +
				"\x1b]133;C\a" + strings.Repeat("out\r\n", 5) +
				"\x1b]133;D;0\a",
		))
	}
	term.Feed([]byte("\x1b]133;A\a$ \x1b]133;B\a"))
	app.Settle()

	marks := term.CommandMarks()
	if len(marks) != 4 {
		t.Fatalf("marks len = %d, want 4", len(marks))
	}
	viewportOffset := func() int {
		term.mu.Lock()
		defer term.mu.Unlock()
		return int(term.term.Scrollbar().Offset)
	}
	atBottom := func() bool {
		term.mu.Lock()
		defer term.mu.Unlock()
		return term.term.AtBottom()
	}

	if !atBottom() {
		t.Fatal("expected viewport at bottom initially")
	}
	if term.NextCommandMark() {
		t.Fatal("NextCommandMark moved while already at bottom")
	}

	// Walk upward through marks 2, 1, 0 via API, Ref.Perform, and Keybind.
	if !term.PreviousCommandMark() {
		t.Fatal("PreviousCommandMark to mark 2 returned false")
	}
	app.Settle()
	if got := viewportOffset(); got != marks[2].Row {
		t.Fatalf("offset = %d, want mark[2] row %d", got, marks[2].Row)
	}
	cellH := core.Points(ref.v.cellH)
	if y := app.Find("id:term-scroll").Offset.Y; y != core.Points(marks[2].Row)*cellH {
		t.Fatalf("scroll layer Y = %v, want %v", y, core.Points(marks[2].Row)*cellH)
	}

	var performed bool
	app.Post(func() { performed = ref.Perform(PreviousCommandMark, 0) })
	app.Settle()
	if !performed || viewportOffset() != marks[1].Row {
		t.Fatalf("Ref.Perform(PreviousCommandMark): performed=%v offset=%d, want row %d", performed, viewportOffset(), marks[1].Row)
	}

	app.Key("ctrl+shift+up")
	app.Settle()
	if got := viewportOffset(); got != marks[0].Row {
		t.Fatalf("Keybind PreviousCommandMark: offset=%d, want row %d", got, marks[0].Row)
	}

	// Past oldest mark does not move.
	if term.PreviousCommandMark() {
		t.Fatal("PreviousCommandMark moved past oldest mark")
	}

	// Walk back down to marks 1, 2, and bottom (mark 3).
	app.Key("ctrl+shift+down")
	app.Settle()
	if got := viewportOffset(); got != marks[1].Row {
		t.Fatalf("Keybind NextCommandMark: offset=%d, want row %d", got, marks[1].Row)
	}

	app.Post(func() { performed = ref.Perform(NextCommandMark, 0) })
	app.Settle()
	if !performed || viewportOffset() != marks[2].Row {
		t.Fatalf("Ref.Perform(NextCommandMark): performed=%v offset=%d, want row %d", performed, viewportOffset(), marks[2].Row)
	}

	if !term.NextCommandMark() {
		t.Fatal("NextCommandMark to bottom returned false")
	}
	app.Settle()
	if !atBottom() {
		t.Fatalf("expected at bottom after advancing to latest mark, offset=%d", viewportOffset())
	}
	if term.NextCommandMark() {
		t.Fatal("NextCommandMark moved again while already at bottom")
	}

	// Alternate screen rejects mark navigation.
	term.Feed([]byte("\x1b[?1049h"))
	if term.PreviousCommandMark() || term.NextCommandMark() {
		t.Fatal("command mark navigation succeeded in alternate screen")
	}
}
