package nsgotest

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestCommitBarriersWaitAppliedAndPresented opens a window on the active test
// target, mutates reactive state, and verifies WaitApplied and WaitPresented
// complete promptly (or return errors.ErrUnsupported immediately on targets
// that cannot observe presentation).
func TestCommitBarriersWaitAppliedAndPresented(t *testing.T) {
	var label *core.Signal[string]
	app := Start(t, func(cx *core.Scope) core.Node {
		label = core.NewSignal(cx, "before-barrier")
		return core.Text{TestID: "barrier-label", ContentFunc: label.Get}
	})

	app.Find("text:before-barrier")
	app.Post(func() { label.Set("after-barrier") })

	if Target() == "" {
		app.Settle()
		app.Find("text:after-barrier")
		return
	}

	bs, ok := app.target.surface.(testhost.BarrierSurface)
	if !ok {
		t.Fatalf("target %q test surface %T does not implement testhost.BarrierSurface", Target(), app.target.surface)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	target := Target()
	appliedErr := bs.WaitApplied(ctx)
	if strings.HasPrefix(target, "watchos") {
		if !errors.Is(appliedErr, errors.ErrUnsupported) {
			t.Fatalf("target %q WaitApplied = %v, want ErrUnsupported", target, appliedErr)
		}
	} else if appliedErr != nil {
		t.Fatalf("target %q WaitApplied failed: %v", target, appliedErr)
	}

	presentedErr := bs.WaitPresented(ctx)
	expectPresentedUnsupported := strings.HasPrefix(target, "android") ||
		strings.HasPrefix(target, "harmonyos") ||
		strings.HasPrefix(target, "miniprogram") ||
		strings.HasPrefix(target, "watchos")
	if expectPresentedUnsupported {
		if !errors.Is(presentedErr, errors.ErrUnsupported) {
			t.Fatalf("target %q WaitPresented = %v, want ErrUnsupported", target, presentedErr)
		}
	} else if presentedErr != nil {
		t.Fatalf("target %q WaitPresented failed: %v", target, presentedErr)
	}

	app.Find("text:after-barrier")
}
