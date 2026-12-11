//go:build js && wasm

package web

import (
	"context"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

var (
	_ engine.EngineBinder     = (*surface)(nil)
	_ engine.BarrierReporter  = (*surface)(nil)
	_ engine.SharedMounter    = (*surface)(nil)
	_ engine.SequencedMounter = (*surface)(nil)
)

func TestWebWaitAppliedAndPresented(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-barrier-test")
	setStyle(mount, map[string]string{"width": "320px", "height": "180px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	var scope *core.Scope
	var label *core.Signal[string]
	s := open(func(cx *core.Scope) core.Node {
		scope = cx
		label = core.NewSignal(cx, "web-initial")
		return core.Text{ContentFunc: label.Get}
	}, Options{Mount: "#nsgo-barrier-test"}, nil)
	defer s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
	defer s.engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.surfaceEngine().WaitApplied(ctx, 0); err != nil {
		t.Fatalf("initial WaitApplied = %v, want nil", err)
	}
	if err := s.surfaceEngine().WaitPresented(ctx, 0); err != nil {
		t.Fatalf("initial WaitPresented = %v, want nil", err)
	}

	scope.Post(func() { label.Set("web-updated") })
	if err := s.surfaceEngine().WaitApplied(ctx, 0); err != nil {
		t.Fatalf("post-update WaitApplied = %v, want nil", err)
	}
	if err := s.surfaceEngine().WaitPresented(ctx, 0); err != nil {
		t.Fatalf("post-update WaitPresented = %v, want nil", err)
	}
}
