//go:build windows

package windows

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

var (
	_ engine.EngineBinder             = (*window)(nil)
	_ engine.BarrierReporter          = (*window)(nil)
	_ engine.SequencedMounter         = (*window)(nil)
	_ engine.SequencedFallibleMounter = (*window)(nil)
)

func TestWindowsBarrierCapabilitiesAndLostWindowMountErr(t *testing.T) {
	w := &window{}
	caps := w.BarrierCapabilities()
	if !caps.Applied || !caps.Presented {
		t.Fatalf("BarrierCapabilities() = %+v, want Applied=true Presented=true", caps)
	}

	// Opened secondary window with windowLost returns a recoverable *engine.SurfaceFault.
	w.windowLost.Store(true)
	err := w.MountCommitErr(1, &driver.MountBatch{})
	var sf *engine.SurfaceFault
	if !errors.As(err, &sf) {
		t.Fatalf("MountCommitErr on lost secondary window = %v, want *engine.SurfaceFault", err)
	}
	if !sf.RecoverableSurface() {
		t.Fatal("SurfaceFault must be recoverable")
	}

	// WindowDestroy batch still passes through without returning a fault.
	destroy := &driver.MountBatch{Items: []driver.MountItem{{
		Kind:    driver.ItemWindow,
		Payload: &driver.WindowCommand{Action: driver.WindowDestroy},
	}}}
	if !isWindowDestroyBatch(destroy) {
		t.Fatal("isWindowDestroyBatch did not recognize WindowDestroy")
	}
}
