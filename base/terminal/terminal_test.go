package terminal

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/terminal/internal/vt"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// newTerminal makes a terminal of opts, skipping where none runs.
func newTerminal(t *testing.T, opts Options) *Terminal {
	t.Helper()
	if runtime.GOOS == "js" && opts.Conn == nil {
		t.Skip("the browser runs remote sessions only")
	}
	if runtime.GOOS == "windows" {
		t.Skip("runs /bin/sh")
	}
	term, err := New(opts)
	if err != nil {
		if !vt.Supported {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { term.Close() })
	return term
}

func TestViewRunsShell(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh"}, Env: []string{"PS1=$ "}})
	defer func() {
		if t.Failed() {
			t.Logf("terminal output: %q", term.Text())
		}
	}()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Label: "Terminal", AutoFocus: true, Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(640, 400))
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "$") })
	if cols, rows := term.Size(); cols < 40 || rows < 10 {
		t.Errorf("the view sized the screen %d×%d", cols, rows)
	}
	app.Type("label:Terminal", "echo hel")
	app.Type("label:Terminal", "lo")
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "\nhello") })

	// Control keys reach the program as their control characters.
	// The child reports that it has the foreground terminal before we
	// interrupt it. A fixed sleep races a busy runner starting the job.
	app.Type("label:Terminal", `sh -c 'printf "\nready\n"; exec sleep 30'`)
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "\nready") })
	app.Key("ctrl+c")
	app.WaitUntil(5*time.Second, func() bool { return strings.Count(term.Text(), "$") >= 3 })
	app.Type("label:Terminal", "echo done")
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "\ndone") })
}

func TestFeedAndExit(t *testing.T) {
	exited := make(chan int, 1)
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 3"}, OnExit: func(code int) { exited <- code }})
	term.Resize(40, 10)
	select {
	case code := <-exited:
		if code != 3 {
			t.Errorf("exit code %d, want 3", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the program never exited")
	}
	<-term.Done()
	term.Feed([]byte("\r\n\x1b[1mbold\x1b[0m"))
	if text := term.Text(); !strings.Contains(text, "[Process exited with code 3]") || !strings.Contains(text, "bold") {
		t.Errorf("text %q", text)
	}
}

func TestFindURL(t *testing.T) {
	for _, c := range []struct{ text, at, want string }{
		{"  Local   http://localhost:4321/nsgo/  ", "4321", "http://localhost:4321/nsgo/"},
		{"see https://a.b/c.", "a.b", "https://a.b/c"},
		{"(see https://a.b/c_(d)), then", "c_", "https://a.b/c_(d)"},
		{"[docs](https://a.b/c)", "https", "https://a.b/c"},
		{"访问https://a.b/路径，然后", "路径", "https://a.b/路径"},
		{"│ https://a.b│c", "a.b", "https://a.b"},
		{"HTTPS://A.B and mailto:a@b.c", "a@b", "mailto:a@b.c"},
		{"http://[::1]:3000/x", "::1", "http://[::1]:3000/x"},
		{"xhttp://a.b", "a.b", ""},
		{"https://a.b/c.", "b/c.", "https://a.b/c"},
		{"nothing here", "here", ""},
	} {
		start, end, ok := findURL(c.text, strings.Index(c.text, c.at))
		if got := c.text[start:end]; ok != (c.want != "") || got != c.want {
			t.Errorf("findURL(%q, %q) = %q", c.text, c.at, got)
		}
	}
	text := "https://a.b/c."
	if _, _, ok := findURL(text, len(text)-1); ok {
		t.Error("the period after a URL is not in it")
	}
}

func TestViewOpensLinks(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 0"}})
	<-term.Done()
	term.Feed([]byte("\x1b[2J\x1b[H"))
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "terminal", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(320, 240))
	app.WaitUntil(5*time.Second, func() bool { c, _ := term.Size(); return c > 0 && ref.v.cols > 0 })
	cols := ref.v.cols
	// A URL over two rows, and a program's hyperlink under them.
	url := "https://example.com/" + strings.Repeat("x", cols)
	term.Feed([]byte("\x1b[H" + url + "\r\n\x1b]8;;https://example.org\x1b\\named\x1b]8;;\x1b\\ plain\r\n"))
	app.Settle()

	v := ref.v
	at := func(col, row int) core.Point {
		return core.Point{X: core.Points(v.padX + (float32(col)+0.5)*v.cellW), Y: core.Points(float64(v.padY+(float32(row)+0.5)*v.cellH) + v.scrollY)}
	}
	var mods core.Modifiers
	mods.Control, mods.Platform = true, true
	move := func(col, row int, held core.Modifiers) {
		app.Post(func() { v.mouseMove(core.MouseEvent{Position: at(col, row), Modifiers: held}) })
		app.Settle()
	}
	click := func(col, row int, held core.Modifiers) {
		app.Post(func() {
			e := core.PressEvent{Position: at(col, row), Modifiers: held, Clicks: 1}
			v.pressDown(e)
			v.pressUp(e)
		})
		app.Settle()
	}

	// Hovering shows the link, whichever row of it, without arming it.
	move(1, 1, core.Modifiers{})
	want := []linkSpan{{0, 0, cols - 1}, {1, 0, len(url) - cols - 1}}
	if v.link.url != url || len(v.link.spans) != 2 || v.link.spans[0] != want[0] || v.link.spans[1] != want[1] {
		t.Errorf("hovered %+v", v.link)
	}
	if v.linkOn.GetUntracked() {
		t.Error("a hand without the key")
	}
	// The key alone, with no move, shows the hand.
	move(1, 1, mods)
	if !v.linkOn.GetUntracked() {
		t.Error("no hand with the key")
	}
	move(0, 2, mods)
	if v.link.url != "https://example.org" || len(v.link.spans) != 1 || v.link.spans[0] != (linkSpan{2, 0, 4}) {
		t.Errorf("hyperlink %+v", v.link)
	}
	// Past a link, nothing shows or opens.
	move(7, 2, mods)
	if v.link.url != "" || v.linkOn.GetUntracked() {
		t.Errorf("no link there: %+v", v.link)
	}

	click(1, 0, core.Modifiers{})
	if len(app.OpenedURLs) != 0 {
		t.Errorf("a plain click opened %v", app.OpenedURLs)
	}
	click(1, 0, mods)
	click(2, 2, mods)
	click(7, 2, mods)
	if got := strings.Join(app.OpenedURLs, " "); got != url+" https://example.org" {
		t.Errorf("opened %q", got)
	}
	// A press that leaves the link opens nothing.
	app.Post(func() {
		v.pressDown(core.PressEvent{Position: at(1, 0), Modifiers: mods, Clicks: 1})
		v.pressUp(core.PressEvent{Position: at(7, 2), Modifiers: mods, Clicks: 1})
	})
	app.Settle()
	if len(app.OpenedURLs) != 2 {
		t.Errorf("opened %v", app.OpenedURLs)
	}

	// Leaving the view hides the link.
	move(1, 0, core.Modifiers{})
	app.Post(func() { v.mouseLeave(core.MouseEvent{}) })
	app.Settle()
	if v.link.url != "" {
		t.Errorf("left %+v", v.link)
	}
}

func TestLinkPastViewport(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 0"}})
	<-term.Done()
	term.Resize(20, 4)
	url := "https://example.com/" + strings.Repeat("x", 25)
	term.Feed([]byte("\x1b[2J\x1b[H" + url + strings.Repeat("\r\nmore", 8)))
	term.mu.Lock()
	defer term.mu.Unlock()
	// The URL's middle row at the top of the viewport.
	y, ok := 0, false
	for r := range term.term.ScrollbackRows() + 4 {
		if text, _ := term.term.ScreenRowText(r); strings.HasPrefix(string(text), "https:") {
			y, ok = r, true
			break
		}
	}
	if !ok {
		t.Fatal("the URL is not in the scrollback")
	}
	term.term.ScrollToRow(y + 1)
	l := linkAt(term.term, 3, 0)
	if l.url != url || len(l.spans) != 2 || l.spans[0] != (linkSpan{0, 0, 19}) || l.spans[1] != (linkSpan{1, 0, 4}) {
		t.Errorf("link %+v", l)
	}
}

// The scroll layer stays between rows while the user scrolls it, which a
// move would stop, and goes to the row of a viewport that moved otherwise.
func TestViewKeepsAScrollGoing(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 0"}})
	<-term.Done()
	term.Feed([]byte(strings.Repeat("line\r\n", 200)))
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "terminal", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(320, 240))
	app.WaitUntil(5*time.Second, func() bool { return ref.v.cols > 0 && ref.v.content.GetUntracked() > 400 })
	app.Settle()

	v := ref.v
	viewportRow := func() int {
		term.mu.Lock()
		defer term.mu.Unlock()
		return int(term.term.Scrollbar().Offset)
	}
	cell := core.Points(v.cellH)
	applied := app.Find("id:terminal-scroll").Applied
	at := 10*cell + cell/4
	app.ScrollTo("id:terminal-scroll", core.Point{Y: at})
	app.WaitUntil(5*time.Second, func() bool { return viewportRow() == 10 })
	app.Settle()
	if layer := app.Find("id:terminal-scroll"); layer.Applied != applied || layer.Offset.Y != at {
		t.Errorf("the scroll moved: %d moves since %d, offset %v, want %v", layer.Applied, applied, layer.Offset.Y, at)
	}

	term.mu.Lock()
	term.term.ScrollToRow(20)
	term.mu.Unlock()
	term.redraw()
	app.Settle()
	if y := app.Find("id:terminal-scroll").Offset.Y; y != 20*cell {
		t.Errorf("the layer at %v, want the viewport's %v", y, 20*cell)
	}
}

// A report from before the scroll layer took the row it follows is not
// the user's scroll: the viewport stays at the end of the output.
func TestViewFollowsPastStaleReports(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 0"}})
	<-term.Done()
	term.Feed([]byte(strings.Repeat("line\r\n", 200)))
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "terminal", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(320, 240))
	app.WaitUntil(5*time.Second, func() bool { return ref.v.cols > 0 && ref.v.content.GetUntracked() > 400 })
	app.Settle()

	atEnd := func() bool {
		term.mu.Lock()
		defer term.mu.Unlock()
		sb := term.term.Scrollbar()
		return sb.Offset+sb.Len >= sb.Total
	}
	old := app.Find("id:terminal-scroll").Offset
	term.Feed([]byte(strings.Repeat("more\r\n", 50)))
	app.WaitUntil(5*time.Second, func() bool { return app.Find("id:terminal-scroll").Offset.Y > old.Y })
	app.Post(func() { ref.v.scrolled(core.ScrollEvent{Offset: old, Stale: true}) })
	app.Settle()
	if !atEnd() {
		t.Error("a stale report moved the viewport off the end")
	}
	if y := app.Find("id:terminal-scroll").Offset.Y; y <= old.Y {
		t.Errorf("the layer went back to %v", y)
	}
}

// Output that comes faster than frames keeps the viewport at its end.
func TestViewFollowsFastOutput(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 0"}})
	<-term.Done()
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "terminal", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(320, 240))
	app.WaitUntil(5*time.Second, func() bool { return ref.v.cols > 0 })
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 400 {
			term.Feed([]byte(strings.Repeat("line\r\n", 1+i%7)))
			time.Sleep(200 * time.Microsecond)
		}
	}()
	app.WaitUntil(10*time.Second, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	})
	app.Settle()
	term.mu.Lock()
	sb, bottom := term.term.Scrollbar(), term.term.AtBottom()
	term.mu.Unlock()
	if !bottom {
		t.Errorf("the viewport left the end: %+v", sb)
	}
}

// Scrolling back to the end follows the output again.
func TestViewFollowsAgainAtTheEnd(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "exit 0"}})
	<-term.Done()
	term.Feed([]byte(strings.Repeat("line\r\n", 200)))
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{Terminal: term, Ref: ref, TestID: "terminal", Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}}
	}, nsgotest.Size(320, 240))
	app.WaitUntil(5*time.Second, func() bool { return ref.v.cols > 0 && ref.v.content.GetUntracked() > 400 })
	app.Settle()
	atBottom := func() bool {
		term.mu.Lock()
		defer term.mu.Unlock()
		return term.term.AtBottom()
	}
	app.ScrollTo("id:terminal-scroll", core.Point{Y: 10 * core.Points(ref.v.cellH)})
	app.WaitUntil(5*time.Second, func() bool { return !atBottom() })
	app.ScrollTo("id:terminal-scroll", core.Point{Y: 1e6})
	app.WaitUntil(5*time.Second, atBottom)
	term.Feed([]byte(strings.Repeat("more\r\n", 50)))
	app.Settle()
	if !atBottom() {
		t.Error("the viewport stopped following at the end")
	}
}

type resizingConn struct {
	*recordingConn
	mu    sync.Mutex
	sizes [][2]int
}

func (c *resizingConn) Resize(cols, rows int) error {
	c.mu.Lock()
	c.sizes = append(c.sizes, [2]int{cols, rows})
	c.mu.Unlock()
	return nil
}

func (c *resizingConn) lastSize() ([2]int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.sizes) == 0 {
		return [2]int{}, false
	}
	return c.sizes[len(c.sizes)-1], true
}

func TestExplicitGridSizeOnMountedView(t *testing.T) {
	conn := &resizingConn{recordingConn: newRecordingConn()}
	term := protocolTerminal(t, Options{Conn: conn})
	ref := &Ref{}
	var mu sync.Mutex
	var reported [2]int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, TestID: "terminal",
			Cols: 96, Rows: 28,
			OnSizeChange: func(cols, rows int) {
				mu.Lock()
				reported = [2]int{cols, rows}
				mu.Unlock()
			},
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}
	}, nsgotest.Size(320, 200))

	app.WaitUntil(5*time.Second, func() bool {
		c, r := term.Size()
		last, ok := conn.lastSize()
		return c == 96 && r == 28 && ok && last == [2]int{96, 28}
	})
	mu.Lock()
	gotReported := reported
	mu.Unlock()
	if gotReported != [2]int{96, 28} {
		t.Fatalf("OnSizeChange = %v, want [96 28]", gotReported)
	}

	// Resizing the window keeps the explicit grid size intact.
	app.Resize(520, 320)
	app.Settle()
	if c, r := term.Size(); c != 96 || r != 28 {
		t.Fatalf("after window resize: size = %d×%d, want 96×28", c, r)
	}

	// Ref.SetGridSize updates both the mounted view and backing connection.
	app.Post(func() { ref.SetGridSize(64, 18) })
	app.WaitUntil(5*time.Second, func() bool {
		c, r := term.Size()
		last, ok := conn.lastSize()
		return c == 64 && r == 18 && ok && last == [2]int{64, 18}
	})

	// Partial override fixes columns while rows follow the view height automatically.
	app.Post(func() { ref.SetGridSize(103, 0) })
	app.WaitUntil(5*time.Second, func() bool {
		c, r := term.Size()
		last, ok := conn.lastSize()
		return c == 103 && r > 0 && r != 18 && ok && last == [2]int{103, r}
	})
	_, autoRows := term.Size()

	// Returning to (0, 0) restores automatic sizing on both axes.
	app.Post(func() { ref.SetGridSize(0, 0) })
	app.WaitUntil(5*time.Second, func() bool {
		c, r := term.Size()
		last, ok := conn.lastSize()
		return c != 103 && c > 0 && r == autoRows && ok && last == [2]int{c, r}
	})
}

func TestExplicitPTYGridSize(t *testing.T) {
	term := newTerminal(t, Options{Command: []string{"/bin/sh"}, Env: []string{"PS1=$ "}})
	ref := &Ref{}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return View{
			Terminal: term, Ref: ref, Label: "Terminal", AutoFocus: true,
			Cols: 73, Rows: 19,
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
		}
	}, nsgotest.Size(640, 400))
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "$") })

	// Verify the backing PTY started at the explicit size (73 cols × 19 rows).
	app.Type("label:Terminal", `echo "S1:$(stty size)"`)
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "S1:19 73") })

	// Window resize must not overwrite the backing PTY's explicit size.
	app.Resize(360, 220)
	app.Settle()
	app.Type("label:Terminal", `echo "S2:$(stty size)"`)
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "S2:19 73") })

	// Updating explicit dimensions resizes the backing PTY.
	app.Post(func() { ref.SetGridSize(91, 27) })
	app.WaitUntil(5*time.Second, func() bool { c, r := term.Size(); return c == 91 && r == 27 })
	app.Type("label:Terminal", `echo "S3:$(stty size)"`)
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), "S3:27 91") })

	// Clearing explicit dimensions returns the backing PTY to automatic view sizing.
	app.Post(func() { ref.SetGridSize(0, 0) })
	app.WaitUntil(5*time.Second, func() bool { c, r := term.Size(); return c != 91 && r != 27 })
	autoC, autoR := term.Size()
	wantAuto := fmt.Sprintf("S4:%d %d", autoR, autoC)
	app.Type("label:Terminal", `echo "S4:$(stty size)"`)
	app.Key("enter")
	app.WaitUntil(5*time.Second, func() bool { return strings.Contains(term.Text(), wantAuto) })
}

func TestTerminalSetCursorBlink(t *testing.T) {
	term := protocolTerminal(t, Options{Cursor: CursorBlock, CursorBlink: false})
	cursor := func() vt.Cursor {
		t.Helper()
		term.rsMu.Lock()
		defer term.rsMu.Unlock()
		term.mu.Lock()
		defer term.mu.Unlock()
		term.rs.Update(term.term)
		return term.rs.Cursor()
	}
	check := func(label string, wantStyle vt.CursorStyle, wantBlink bool) {
		t.Helper()
		c := cursor()
		if c.Style != wantStyle || c.Blinking != wantBlink {
			t.Fatalf("%s: cursor style=%d blinking=%v, want style=%d blinking=%v", label, c.Style, c.Blinking, wantStyle, wantBlink)
		}
	}

	check("initial", vt.CursorBlock, false)

	term.SetCursorBlink(true)
	check("after SetCursorBlink(true)", vt.CursorBlock, true)

	// Subsequent SetCursor must preserve the live blink state.
	term.SetCursor(CursorBar)
	check("after SetCursor(CursorBar)", vt.CursorBar, true)

	// Subsequent SetCursorBlink must preserve the live cursor style.
	term.SetCursorBlink(false)
	check("after SetCursorBlink(false)", vt.CursorBar, false)

	// Program overrides and resets via DECSCUSR 0 restore the latest live defaults.
	term.Feed([]byte("\x1b[3 q"))
	check("after program blinking underline", vt.CursorUnderline, true)
	term.Feed([]byte("\x1b[0 q"))
	check("after program reset", vt.CursorBar, false)

	// Live toggle overrides program DEC mode 12 changes as well.
	term.Feed([]byte("\x1b[?12h"))
	check("after DEC mode 12 on", vt.CursorBar, true)
	term.SetCursorBlink(false)
	check("after SetCursorBlink(false) over DEC mode 12", vt.CursorBar, false)

	term.SetCursor(CursorUnderline)
	check("after SetCursor(CursorUnderline)", vt.CursorUnderline, false)

	term.SetCursorBlink(true)
	check("after SetCursorBlink(true) with underline", vt.CursorUnderline, true)

	// Calling setters on a closed terminal must not panic.
	if err := term.Close(); err != nil {
		t.Fatal(err)
	}
	<-term.Done()
	term.SetCursorBlink(false)
	term.SetCursor(CursorBlock)
}

func TestTerminalSetCursorBlinkConcurrent(t *testing.T) {
	term := protocolTerminal(t, Options{Cursor: CursorBlock, CursorBlink: false})
	mirror, err := term.NewMirror()
	if err != nil {
		t.Fatal(err)
	}
	defer mirror.Close()

	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		for i := range 100 {
			term.SetCursorBlink(i%2 == 0)
		}
	}()
	go func() {
		defer wg.Done()
		styles := []CursorStyle{CursorBlock, CursorBar, CursorUnderline}
		for i := range 100 {
			term.SetCursor(styles[i%len(styles)])
		}
	}()
	go func() {
		defer wg.Done()
		for range 100 {
			term.Feed([]byte("a\x1b[0 q"))
		}
	}()
	go func() {
		defer wg.Done()
		for range 100 {
			_, _ = mirror.Frame()
		}
	}()
	wg.Wait()
}

func TestTerminalPid(t *testing.T) {
	connTerm := protocolTerminal(t, Options{})
	if got := connTerm.Pid(); got != 0 {
		t.Fatalf("Conn-backed terminal Pid() = %d, want 0", got)
	}

	term := newTerminal(t, Options{Command: []string{"/bin/sh", "-c", "printf 'PID=%d\\n' $$; sleep 5"}})
	if got := term.Pid(); got != 0 {
		t.Fatalf("unlaunched terminal Pid() = %d, want 0", got)
	}
	term.Resize(40, 10)

	deadline := time.Now().Add(5 * time.Second)
	var pid int
	for time.Now().Before(deadline) {
		pid = term.Pid()
		if pid > 0 && strings.Contains(term.Text(), fmt.Sprintf("PID=%d", pid)) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if pid <= 0 {
		t.Fatalf("launched terminal Pid() = %d, want > 0", pid)
	}
	wantLine := fmt.Sprintf("PID=%d", pid)
	if !strings.Contains(term.Text(), wantLine) {
		t.Fatalf("terminal output %q does not contain %q", term.Text(), wantLine)
	}
}
