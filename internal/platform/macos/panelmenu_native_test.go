//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func inPanelMenuTestProcess(t *testing.T) bool {
	t.Helper()
	if os.Getenv("NSGO_TEST_PANEL_MENU_PROCESS") == t.Name() {
		t.Setenv("HOME", t.TempDir())
		return true
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), "NSGO_TEST_PANEL_MENU_PROCESS="+t.Name(), "GOTRACEBACK=all")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return false
}

// TestPanelDefaultMenuCmdQQuitsNative verifies that an unhandled Cmd+Q reaching
// a non-activating key panel's sendEvent: in a HideDock app (while another app
// owns the system menu bar) dispatches defaultMenu's Quit (terminate:), asks
// OnQuitRequest, ignores repeats and extra modifiers, runs OnQuit, and returns
// cleanly from Run even under ShutdownOnExplicit (#3791).
func TestPanelDefaultMenuCmdQQuitsNative(t *testing.T) {
	if !inPanelMenuTestProcess(t) {
		return
	}
	var (
		appScope *core.Scope
		panelRef *core.Window
		requests atomic.Int32
		quits    atomic.Int32
		appReady = make(chan struct{})
	)
	app := core.AppRoot(func(cx *core.Scope) {
		appScope = cx
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OnQuitRequest(func(q *core.QuitRequest) {
			if q.Forced() {
				t.Error("default menu Cmd+Q reported a forced quit")
			}
			if requests.Add(1) == 1 {
				q.Cancel()
			}
		})
		cx.OnQuit(func(context.Context) { quits.Add(1) })
		panelRef = cx.OpenPanel(core.PanelOptions{
			Width:  320,
			Height: 160,
		}, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.Input{DefaultValue: "hello", Style: core.Style{Height: core.Pt(30)}},
			}}
		})
		close(appReady)
	})

	errCh := make(chan error, 1)
	go func() {
		<-appReady
		main := func(fn func()) {
			done := make(chan struct{})
			apple.OnMain(func() {
				defer close(done)
				fn()
			})
			<-done
		}
		var panelSurf *surface
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			main(func() {
				for s := range surfaces {
					if s.kind == driver.SurfacePanel && s.window != 0 && !s.closed {
						panelSurf = s
					}
				}
			})
			if panelSurf != nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if panelSurf == nil {
			errCh <- fmt.Errorf("panel surface did not mount")
			apple.OnMain(finish)
			return
		}
		appScope.Post(func() { panelRef.Show() })
		deadline = time.Now().Add(5 * time.Second)
		var visible bool
		for time.Now().Before(deadline) {
			main(func() {
				visible = objc.Send[bool](panelSurf.window, sel("isVisible"))
			})
			if visible {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !visible {
			errCh <- fmt.Errorf("panel did not become visible")
			apple.OnMain(finish)
			return
		}

		sendPanelKey := func(chars string, flags uint, code uint16, repeat bool) {
			main(func() {
				winNum := objc.Send[int](panelSurf.window, sel("windowNumber"))
				ev := apple.KeyEvent(evKeyDown, flags, uptime(), winNum, chars, chars, repeat, code)
				if out := panelSurf.filter(ev); out != 0 {
					panelSurf.window.Send(sel("sendEvent:"), out)
				}
			})
		}

		// Ensure this test does not own the system menu bar (HideDock accessory app).
		var ownsBar bool
		main(func() { ownsBar = macAppOwnsMenuBar() })
		if ownsBar {
			errCh <- fmt.Errorf("HideDock panel test unexpectedly owns the system menu bar")
			apple.OnMain(finish)
			return
		}

		// 1. Auto-repeat Cmd+Q and Cmd+Shift+Q must not trigger Quit.
		sendPanelKey("q", flagCommand, 12, true)
		sendPanelKey("Q", flagCommand|flagShift, 12, false)
		time.Sleep(50 * time.Millisecond)
		if got := requests.Load(); got != 0 {
			errCh <- fmt.Errorf("repeat or Cmd+Shift+Q triggered %d quit requests, want 0", got)
			apple.OnMain(finish)
			return
		}

		// 2. First Cmd+Q through NsgoPanel.sendEvent: reaches OnQuitRequest and is canceled.
		sendPanelKey("q", flagCommand, 12, false)
		deadline = time.Now().Add(5 * time.Second)
		for requests.Load() < 1 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if got := requests.Load(); got != 1 {
			errCh <- fmt.Errorf("first Cmd+Q triggered %d quit requests, want 1", got)
			apple.OnMain(finish)
			return
		}
		// Wait for the cancel ItemQuitResponse to clear quitPending.
		deadline = time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			var pending bool
			main(func() { pending = quitPending })
			if !pending {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}

		// 3. Second Cmd+Q through NsgoPanel.sendEvent: is approved and exits Run.
		sendPanelKey("q", flagCommand, 12, false)
		errCh <- nil
	}()

	watchdog := time.AfterFunc(20*time.Second, func() { panic("Run did not return after panel Cmd+Q") })
	defer watchdog.Stop()
	onMain(func() {
		Run(app, Options{Title: "PanelCmdQ", HideDock: true})
	})
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("OnQuitRequest ran %d times, want 2", got)
	}
	if got := quits.Load(); got != 1 {
		t.Errorf("OnQuit ran %d times, want 1", got)
	}
}

// TestPanelCustomModQOverrideAndTextShortcutsNative verifies that on a
// non-activating key panel in a HideDock app:
//   - a custom OnKey("mod+q") handler gets first refusal and does not quit;
//   - custom MenuNotEditing (NotInText) items are disabled while a text field is
//     focused and enabled when focus moves to a non-text view;
//   - Disabled menu items never run;
//   - enabled custom menu items and field editing shortcuts (Cmd+A, Cmd+Z) work.
func TestPanelCustomModQOverrideAndTextShortcutsNative(t *testing.T) {
	if !inPanelMenuTestProcess(t) {
		return
	}
	var (
		appScope      *core.Scope
		panelRef      *core.Window
		fieldRef      core.Ref
		buttonRef     core.Ref
		customModQ    atomic.Int32
		menuAutoCount atomic.Int32
		disabledCount atomic.Int32
		alwaysCount   atomic.Int32
		quitRequests  atomic.Int32
		fieldFocused  atomic.Bool
		buttonFocused atomic.Bool
		appReady      = make(chan struct{})
	)
	app := core.AppRoot(func(cx *core.Scope) {
		appScope = cx
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OnQuitRequest(func(q *core.QuitRequest) {
			quitRequests.Add(1)
			q.Cancel()
		})
		cx.SetApplicationMenu([]core.MenuItem{
			{Label: "App", Items: []core.MenuItem{
				{Role: core.MenuQuit},
			}},
			{Label: "Edit", Items: []core.MenuItem{
				{Role: core.MenuUndo},
				{Role: core.MenuSelectAll},
				{Label: "NotEditing Action", Shortcut: "mod+k", When: core.MenuNotEditing, OnSelect: func() { menuAutoCount.Add(1) }},
				{Label: "Disabled Action", Shortcut: "mod+d", Disabled: true, OnSelect: func() { disabledCount.Add(1) }},
				{Label: "Always Action", Shortcut: "mod+p", OnSelect: func() { alwaysCount.Add(1) }},
			}},
		})
		panelRef = cx.OpenPanel(core.PanelOptions{
			Width:  320,
			Height: 160,
		}, func(pcx *core.Scope) core.Node {
			pcx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, func() {
				customModQ.Add(1)
			})
			return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.Input{
					Ref:          &fieldRef,
					DefaultValue: "hello",
					Style:        core.Style{Height: core.Pt(30)},
					OnFocus:      func() { fieldFocused.Store(true) },
					OnBlur:       func() { fieldFocused.Store(false) },
				},
				core.View{
					Ref:     &buttonRef,
					Style:   core.Style{Width: core.Pt(100), Height: core.Pt(30)},
					OnFocus: func() { buttonFocused.Store(true) },
					OnBlur:  func() { buttonFocused.Store(false) },
					OnPress: func(core.PressEvent) {},
				},
			}}
		})
		close(appReady)
	})

	errCh := make(chan error, 1)
	go func() {
		<-appReady
		defer apple.OnMain(finish)
		main := func(fn func()) {
			done := make(chan struct{})
			apple.OnMain(func() {
				defer close(done)
				fn()
			})
			<-done
		}
		var panelSurf *surface
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			main(func() {
				for s := range surfaces {
					if s.kind == driver.SurfacePanel && s.window != 0 && !s.closed {
						panelSurf = s
					}
				}
			})
			if panelSurf != nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if panelSurf == nil {
			errCh <- fmt.Errorf("panel surface did not mount")
			return
		}
		appScope.Post(func() { panelRef.Show() })
		deadline = time.Now().Add(5 * time.Second)
		var visible bool
		for time.Now().Before(deadline) {
			main(func() { visible = objc.Send[bool](panelSurf.window, sel("isVisible")) })
			if visible {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !visible {
			errCh <- fmt.Errorf("panel did not become visible")
			return
		}

		// Focus the text field.
		appScope.Post(func() { fieldRef.Focus() })
		deadline = time.Now().Add(5 * time.Second)
		for !fieldFocused.Load() && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if !fieldFocused.Load() {
			errCh <- fmt.Errorf("field did not take focus")
			return
		}

		sendPanelKey := func(chars string, flags uint, code uint16) {
			main(func() {
				winNum := objc.Send[int](panelSurf.window, sel("windowNumber"))
				ev := apple.KeyEvent(evKeyDown, flags, uptime(), winNum, chars, chars, false, code)
				if out := panelSurf.filter(ev); out != 0 {
					panelSurf.window.Send(sel("sendEvent:"), out)
				}
			})
		}

		// 1. Custom mod+q override consumes the key in filterEvent and never quits.
		sendPanelKey("q", flagCommand, 12)
		deadline = time.Now().Add(5 * time.Second)
		for customModQ.Load() < 1 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if customModQ.Load() != 1 || quitRequests.Load() != 0 {
			errCh <- fmt.Errorf("custom mod+q = %d, quitRequests = %d; want 1 and 0", customModQ.Load(), quitRequests.Load())
			return
		}

		// 2. While field is focused: MenuNotEditing (Cmd+K) and Disabled (Cmd+D) must not run; Always (Cmd+P) must run.
		sendPanelKey("k", flagCommand, 40)
		sendPanelKey("d", flagCommand, 2)
		sendPanelKey("p", flagCommand, 35)
		deadline = time.Now().Add(5 * time.Second)
		for alwaysCount.Load() < 1 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if alwaysCount.Load() != 1 || menuAutoCount.Load() != 0 || disabledCount.Load() != 0 {
			errCh <- fmt.Errorf("in field: always=%d auto=%d disabled=%d; want 1, 0, 0",
				alwaysCount.Load(), menuAutoCount.Load(), disabledCount.Load())
			return
		}

		// 3. Field editing shortcuts Cmd+A and Cmd+Z still work via panel sendEvent:.
		main(func() {
			ed := panelSurf.window.Send(sel("firstResponder"))
			ed.Send(sel("setSelectedRange:"), apple.NSRange{Location: uint(len("hello"))})
			ed.Send(sel("insertText:"), apple.NSString(" world"))
		})
		sendPanelKey("a", flagCommand, 0)
		var selLen uint
		main(func() {
			ed := panelSurf.window.Send(sel("firstResponder"))
			selLen = objc.Send[apple.NSRange](ed, sel("selectedRange")).Length
		})
		if selLen != uint(len("hello world")) {
			errCh <- fmt.Errorf("Cmd+A selected %d chars, want %d", selLen, len("hello world"))
			return
		}
		sendPanelKey("z", flagCommand, 6)
		var textAfterUndo string
		main(func() {
			ed := panelSurf.window.Send(sel("firstResponder"))
			textAfterUndo = apple.GoString(ed.Send(sel("string")))
		})
		if textAfterUndo != "hello" {
			errCh <- fmt.Errorf("Cmd+Z left %q, want %q", textAfterUndo, "hello")
			return
		}

		// 4. Move focus to button: MenuNotEditing (Cmd+K) now runs.
		appScope.Post(func() { buttonRef.Focus() })
		deadline = time.Now().Add(5 * time.Second)
		for !buttonFocused.Load() && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if !buttonFocused.Load() {
			errCh <- fmt.Errorf("button did not take focus")
			return
		}
		sendPanelKey("k", flagCommand, 40)
		deadline = time.Now().Add(5 * time.Second)
		for menuAutoCount.Load() < 1 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		if menuAutoCount.Load() != 1 {
			errCh <- fmt.Errorf("on button: auto=%d, want 1", menuAutoCount.Load())
			return
		}

		errCh <- nil
	}()

	watchdog := time.AfterFunc(20*time.Second, func() { panic("Run did not return in override test") })
	defer watchdog.Stop()
	onMain(func() {
		Run(app, Options{Title: "PanelOverride", HideDock: true})
	})
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

// TestPanelDefaultMenuCmdQNoDoubleFireNative verifies that when AppKit's own
// NSApp.sendEvent: handles Cmd+Q via mainMenu.performKeyEquivalent:, the
// NsgoPanel.sendEvent: fallback is not invoked and OnQuitRequest runs once.
func TestPanelDefaultMenuCmdQNoDoubleFireNative(t *testing.T) {
	if !inPanelMenuTestProcess(t) {
		return
	}
	var (
		appScope *core.Scope
		panelRef *core.Window
		requests atomic.Int32
		appReady = make(chan struct{})
	)
	app := core.AppRoot(func(cx *core.Scope) {
		appScope = cx
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OnQuitRequest(func(q *core.QuitRequest) {
			requests.Add(1)
			q.Cancel()
		})
		panelRef = cx.OpenPanel(core.PanelOptions{
			Width:  280,
			Height: 140,
		}, func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexGrow: 1}}
		})
		close(appReady)
	})

	errCh := make(chan error, 1)
	go func() {
		<-appReady
		defer apple.OnMain(finish)
		main := func(fn func()) {
			done := make(chan struct{})
			apple.OnMain(func() {
				defer close(done)
				fn()
			})
			<-done
		}
		var panelSurf *surface
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			main(func() {
				for s := range surfaces {
					if s.kind == driver.SurfacePanel && s.window != 0 && !s.closed {
						panelSurf = s
					}
				}
			})
			if panelSurf != nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if panelSurf == nil {
			errCh <- fmt.Errorf("panel surface did not mount")
			return
		}
		appScope.Post(func() { panelRef.Show() })
		deadline = time.Now().Add(5 * time.Second)
		var visible bool
		for time.Now().Before(deadline) {
			main(func() { visible = objc.Send[bool](panelSurf.window, sel("isVisible")) })
			if visible {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !visible {
			errCh <- fmt.Errorf("panel did not become visible")
			return
		}
		main(func() {
			winNum := objc.Send[int](panelSurf.window, sel("windowNumber"))
			ev := apple.KeyEvent(evKeyDown, flagCommand, uptime(), winNum, "q", "q", false, 12)
			nsApp().Send(sel("sendEvent:"), ev)
		})
		deadline = time.Now().Add(5 * time.Second)
		for requests.Load() < 1 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		time.Sleep(80 * time.Millisecond)
		if got := requests.Load(); got != 1 {
			errCh <- fmt.Errorf("NSApp.sendEvent(Cmd+Q) triggered %d quit requests, want 1", got)
			return
		}
		errCh <- nil
	}()

	watchdog := time.AfterFunc(20*time.Second, func() { panic("Run did not return in no-double-fire test") })
	defer watchdog.Stop()
	onMain(func() {
		Run(app, Options{Title: "PanelNoDoubleFire", HideDock: true})
	})
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}
