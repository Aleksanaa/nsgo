//go:build (darwin && !ios) || (linux && !android) || windows

package tui

import (
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/vt"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type spyScreen struct {
	tcell.Screen
	finiCalls atomic.Int32
	waitText  string
	readyOnce sync.Once
	ready     chan struct{}
}

func newSpyScreen(t *testing.T, waitText string) *spyScreen {
	t.Helper()
	mt := vt.NewMockTerm(vt.MockOptSize{X: 80, Y: 24})
	scr, err := tcell.NewTerminfoScreenFromTty(mt)
	if err != nil {
		t.Fatalf("NewTerminfoScreenFromTty: %v", err)
	}
	if err := scr.Init(); err != nil {
		scr.Fini()
		t.Fatalf("screen.Init: %v", err)
	}
	scr.EnableMouse()
	scr.EnablePaste()
	scr.EnableFocus()
	return &spyScreen{
		Screen:   scr,
		waitText: waitText,
		ready:    make(chan struct{}),
	}
}

func (s *spyScreen) Fini() {
	s.finiCalls.Add(1)
	s.Screen.Fini()
}

func (s *spyScreen) Show() {
	s.Screen.Show()
	if s.waitText == "" {
		return
	}
	w, h := s.Screen.Size()
	var line strings.Builder
	for y := range h {
		line.Reset()
		for x := range w {
			str, _, width := s.Screen.Get(x, y)
			if width > 0 {
				line.WriteString(str)
			}
		}
		if strings.Contains(line.String(), s.waitText) {
			s.readyOnce.Do(func() { close(s.ready) })
			return
		}
	}
}

func TestSurfaceWindowDestroyExitsLoopAndStopsFrameTimer(t *testing.T) {
	scr := newSpyScreen(t, "")
	w := newSurface(scr)

	// Schedule a pending RequestFrame timer before teardown so we verify stop()
	// cancels it cleanly without leaking or firing after exit.
	w.RequestFrame()
	if !w.frame.Load() {
		t.Fatal("RequestFrame did not mark frame pending")
	}

	done := make(chan error, 1)
	go func() {
		defer scr.Fini()
		done <- w.loop(nil)
	}()

	destroyBatch := &driver.MountBatch{Items: []driver.MountItem{{
		Kind:    driver.ItemWindow,
		Payload: &driver.WindowCommand{Action: driver.WindowDestroy},
	}}}
	w.Mount(destroyBatch)
	// Mounting a second WindowDestroy must remain idempotent.
	w.Mount(destroyBatch)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("surface.loop returned error: %v", err)
		}
	case <-time.After(time.Second):
		w.stop()
		t.Fatal("surface.loop did not exit within 1s after WindowDestroy")
	}

	if got := scr.finiCalls.Load(); got != 1 {
		t.Fatalf("screen.Fini() called %d times, want 1", got)
	}
	w.mu.Lock()
	timerLeft := w.frameTimer
	closed := w.closed
	w.mu.Unlock()
	if !closed || timerLeft != nil || w.frame.Load() || w.frameReady.Load() {
		t.Fatalf("frame state not cleared on teardown: closed=%v timer=%v frame=%v frameReady=%v", closed, timerLeft != nil, w.frame.Load(), w.frameReady.Load())
	}

	// RequestFrame after teardown must be a no-op and must not leak a timer.
	w.RequestFrame()
	w.mu.Lock()
	timerAfter := w.frameTimer
	w.mu.Unlock()
	if timerAfter != nil || w.frame.Load() {
		t.Fatalf("RequestFrame after stop scheduled a timer: timer=%v frame=%v", timerAfter != nil, w.frame.Load())
	}
}

func TestSurfaceWindowDestroyBeforeLoopStarts(t *testing.T) {
	scr := newSpyScreen(t, "")
	defer scr.Fini()
	w := newSurface(scr)

	w.Mount(&driver.MountBatch{Items: []driver.MountItem{{
		Kind:    driver.ItemWindow,
		Payload: &driver.WindowCommand{Action: driver.WindowDestroy},
	}}})

	done := make(chan error, 1)
	go func() {
		done <- w.loop(nil)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("surface.loop returned error: %v", err)
		}
	case <-time.After(time.Second):
		w.stop()
		t.Fatal("surface.loop did not exit within 1s when WindowDestroy arrived before loop start")
	}
}

func TestRunScreenRestoresTerminalOnEnginePanic(t *testing.T) {
	t.Run("startup fault", func(t *testing.T) {
		scr := newSpyScreen(t, "")
		errCh := make(chan error, 1)
		done := make(chan error, 1)

		go func() {
			done <- runScreen(scr, func(cx *core.Scope) core.Node {
				return core.Text{Content: "never"}
			}, "test", engine.Options{
				Environment: terminalEnvironment(),
				Thread: func() {
					panic("boom during startup")
				},
				Host: engine.HostOptions{
					OnError: func(err error) {
						select {
						case errCh <- err:
						default:
						}
					},
				},
			}, nil)
		}()

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("runScreen returned error: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("runScreen did not exit within 1s after startup fault")
		}

		if got := scr.finiCalls.Load(); got != 1 {
			t.Fatalf("screen.Fini() called %d times, want 1", got)
		}
		select {
		case err := <-errCh:
			var panicErr *core.PanicError
			if !errors.As(err, &panicErr) {
				t.Fatalf("Host.OnError got %T (%v), want *core.PanicError", err, err)
			}
		case <-time.After(time.Second):
			t.Fatal("Host.OnError did not report startup fault")
		}
	})

	t.Run("render fault", func(t *testing.T) {
		scr := newSpyScreen(t, "")
		errCh := make(chan error, 1)
		done := make(chan error, 1)

		go func() {
			done <- runScreen(scr, func(cx *core.Scope) core.Node {
				panic("boom during render")
			}, "test", engine.Options{
				Environment: terminalEnvironment(),
				Host: engine.HostOptions{
					OnError: func(err error) {
						select {
						case errCh <- err:
						default:
						}
						// Re-panic so the fault escapes core's nested guards into
						// engine.run's recovery boundary, which mounts WindowDestroy.
						panic(err)
					},
				},
			}, nil)
		}()

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("runScreen returned error: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("runScreen did not exit within 1s after render fault")
		}

		if got := scr.finiCalls.Load(); got != 1 {
			t.Fatalf("screen.Fini() called %d times, want 1", got)
		}
		select {
		case err := <-errCh:
			var panicErr *core.PanicError
			if !errors.As(err, &panicErr) {
				t.Fatalf("Host.OnError got %T (%v), want *core.PanicError", err, err)
			}
		case <-time.After(time.Second):
			t.Fatal("Host.OnError did not report render fault")
		}
	})

	t.Run("event handler fault", func(t *testing.T) {
		scr := newSpyScreen(t, "ready")
		errCh := make(chan error, 1)
		done := make(chan error, 1)

		go func() {
			done <- runScreen(scr, func(cx *core.Scope) core.Node {
				// Bind ctrl+c too so the test proves exit comes from
				// WindowDestroy rather than falling back to Ctrl+C.
				cx.OnKey("ctrl+c", func() {})
				cx.OnKey("x", func() {
					panic("boom during event")
				})
				return core.Text{Content: "ready"}
			}, "test", engine.Options{
				Environment: terminalEnvironment(),
				Host: engine.HostOptions{
					OnError: func(err error) {
						select {
						case errCh <- err:
						default:
						}
						panic(err)
					},
				},
			}, nil)
		}()

		select {
		case <-scr.ready:
		case err := <-done:
			t.Fatalf("runScreen exited early before initial render: %v", err)
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for initial render")
		}

		scr.EventQ() <- tcell.NewEventKey(tcell.KeyRune, "x", 0)

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("runScreen returned error: %v", err)
			}
		case <-time.After(time.Second):
			t.Fatal("runScreen did not exit within 1s after event handler fault")
		}

		if got := scr.finiCalls.Load(); got != 1 {
			t.Fatalf("screen.Fini() called %d times, want 1", got)
		}
		select {
		case err := <-errCh:
			var panicErr *core.PanicError
			if !errors.As(err, &panicErr) {
				t.Fatalf("Host.OnError got %T (%v), want *core.PanicError", err, err)
			}
		case <-time.After(time.Second):
			t.Fatal("Host.OnError did not report event handler fault")
		}
	})
}
