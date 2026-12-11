//go:build (darwin && !ios) || (linux && !android) || windows

package tui

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

var (
	_ engine.EngineBinder     = (*surface)(nil)
	_ engine.BarrierReporter  = (*surface)(nil)
	_ engine.SequencedMounter = (*surface)(nil)
)

func TestTUIWaitAppliedAndPresented(t *testing.T) {
	scr := newSpyScreen(t, "")
	w := newSurface(scr)

	var scope *core.Scope
	var label *core.Signal[string]
	w.start(func(cx *core.Scope) core.Node {
		scope = cx
		label = core.NewSignal(cx, "tui-initial")
		return core.Text{ContentFunc: label.Get}
	}, engine.Options{})

	done := make(chan error, 1)
	go func() { done <- w.loop(nil) }()
	t.Cleanup(func() {
		w.stop()
		<-done
		w.engine.Close()
		scr.Fini()
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := w.engine.WaitApplied(ctx, 0); err != nil {
		t.Fatalf("initial WaitApplied = %v, want nil", err)
	}
	if err := w.engine.WaitPresented(ctx, 0); err != nil {
		t.Fatalf("initial WaitPresented = %v, want nil", err)
	}

	scope.Post(func() { label.Set("tui-updated") })
	if err := w.engine.WaitApplied(ctx, 0); err != nil {
		t.Fatalf("post-update WaitApplied = %v, want nil", err)
	}
	if err := w.engine.WaitPresented(ctx, 0); err != nil {
		t.Fatalf("post-update WaitPresented = %v, want nil", err)
	}

	// Read back rendered cells from the terminal loop goroutine.
	rendered := make(chan string, 1)
	w.post(func() {
		var b strings.Builder
		sw, sh := scr.Size()
		for y := range sh {
			for x := range sw {
				str, _, width := scr.Get(x, y)
				if width > 0 {
					b.WriteString(str)
				}
			}
		}
		rendered <- b.String()
	})
	select {
	case text := <-rendered:
		if !strings.Contains(text, "tui-updated") {
			t.Fatalf("rendered terminal text does not contain %q: %q", "tui-updated", text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out reading rendered terminal cells")
	}
}
