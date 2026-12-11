//go:build android || nsgoandroidhost

package android

import (
	"context"
	"encoding/binary"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

var (
	_ engine.EngineBinder             = (*surface)(nil)
	_ engine.BarrierReporter          = (*surface)(nil)
	_ engine.SequencedMounter         = (*surface)(nil)
	_ engine.EngineBinder             = (*overlay)(nil)
	_ engine.BarrierReporter          = (*overlay)(nil)
	_ engine.SequencedFallibleMounter = (*overlay)(nil)
)

func TestAndroidWaitAppliedSucceedsAndWaitPresentedIsUnsupported(t *testing.T) {
	rt := newFakeJavaTextRuntime()
	s := newTestAndroidSurface(rt, true)
	defer s.textRPC.close()

	var scope *core.Scope
	var label *core.Signal[string]
	eng := engine.Start(s, func(cx *core.Scope) core.Node {
		scope = cx
		label = core.NewSignal(cx, "android-init")
		return core.Text{ContentFunc: label.Get}
	}, engine.Options{
		Size:        driver.Size{Width: 360, Height: 640},
		Environment: driver.Environment{OS: driver.OSAndroid, PixelRatio: 2, TypeScale: 1},
	})
	s.engine = eng
	t.Cleanup(eng.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := eng.WaitApplied(ctx, 0); err != nil {
		t.Fatalf("initial WaitApplied = %v, want nil", err)
	}
	if err := eng.WaitPresented(ctx, 0); !errors.Is(err, engine.ErrBarrierUnsupported) || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("WaitPresented = %v, want ErrBarrierUnsupported", err)
	}

	scope.Post(func() { label.Set("android-updated") })
	if err := eng.WaitApplied(ctx, 0); err != nil {
		t.Fatalf("post-update WaitApplied = %v, want nil", err)
	}
	if err := eng.WaitPresented(ctx, 0); !errors.Is(err, engine.ErrBarrierUnsupported) {
		t.Fatalf("post-update WaitPresented = %v, want ErrBarrierUnsupported", err)
	}
}

func TestAndroidOverlayPipeErrorIsolatesSurface(t *testing.T) {
	var failMu sync.Mutex
	failOverlayID := uint32(0)

	rt := newFakeJavaTextRuntime()
	var s *surface
	s = &surface{
		out: folderTestPipe{write: func(p []byte) (int, error) {
			failMu.Lock()
			target := failOverlayID
			failMu.Unlock()
			// Frame format: [kind:1][len:4][payload...] where msgBatch payload starts with big-endian surfaceID:u32.
			if target != 0 && len(p) >= 9 && p[0] == msgBatch {
				surfID := binary.BigEndian.Uint32(p[5:9])
				if surfID == target {
					return 0, errors.New("overlay pipe write failed")
				}
			}
			if err := rt.handleFrame(s, p); err != nil {
				return 0, err
			}
			return len(p), nil
		}},
		started:       make(chan struct{}),
		env:           driver.Environment{OS: driver.OSAndroid, PixelRatio: 2, TypeScale: 1},
		main:          treeView{images: map[driver.NodeID]*imageView{}},
		overlays:      map[uint32]*overlay{},
		pendingScenes: map[uint32]*overlay{},
		fence:         newSurfaceFence(),
		textCache:     newTextCache(defaultTextCacheMaxEntries),
	}
	s.textBatchCap.Store(true)
	s.textRPC = newTextRPC(func(payload []byte, deadline time.Time) error {
		return s.sendRawBefore(msgTextRequest, deadline, payload)
	})
	s.textRPC.setRecovery(s.recoverText)
	defer s.textRPC.close()

	errorsSeen := make(chan error, 8)
	var scope *core.Scope
	var label *core.Signal[string]
	eng := engine.Start(s, func(cx *core.Scope) core.Node {
		scope = cx
		label = core.NewSignal(cx, "init")
		cx.OpenOverlay(core.OverlayOptions{Width: 160, Height: 80}, func(*core.Scope) core.Node {
			return core.Text{ContentFunc: label.Get}
		})
		return core.Text{ContentFunc: label.Get}
	}, engine.Options{
		Size:        driver.Size{Width: 360, Height: 640},
		Environment: driver.Environment{OS: driver.OSAndroid, PixelRatio: 2, TypeScale: 1},
		Host: engine.HostOptions{
			Channel: engine.NewHost(),
			OnError: func(err error) { errorsSeen <- err },
		},
	})
	s.engine = eng
	t.Cleanup(eng.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := eng.WaitApplied(ctx, 0); err != nil {
		t.Fatalf("main surface WaitApplied = %v", err)
	}

	// Find the opened overlay and attach it.
	var ov *overlay
	s.omu.Lock()
	for _, candidate := range s.overlays {
		ov = candidate
		break
	}
	s.omu.Unlock()
	if ov == nil {
		t.Fatal("expected an overlay surface to be registered")
	}
	ovEng := eng.Attach(ov.view.id, ov)
	s.omu.Lock()
	ov.engine = ovEng
	s.omu.Unlock()
	ovEng.Resize(driver.Size{Width: 160, Height: 80}, driver.Geometry{})
	if err := eng.WaitApplied(ctx, ov.view.id); err != nil {
		t.Fatalf("overlay initial WaitApplied = %v", err)
	}

	// Inject a pipe write error specifically for the overlay surface.
	failMu.Lock()
	failOverlayID = ov.view.id
	failMu.Unlock()

	scope.Post(func() { label.Set("after-overlay-fault") })

	select {
	case err := <-errorsSeen:
		var sf *engine.SurfaceFault
		if !errors.As(err, &sf) || sf.Surface != ov.view.id {
			t.Fatalf("OnError got %T (%v), want *engine.SurfaceFault for overlay %d", err, err, ov.view.id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for overlay SurfaceFault")
	}

	if err := eng.WaitApplied(ctx, ov.view.id); !errors.Is(err, engine.ErrSurfaceClosed) {
		t.Fatalf("faulted overlay WaitApplied = %v, want ErrSurfaceClosed", err)
	}
	// Main surface stays alive and continues applying commits.
	if err := eng.WaitApplied(ctx, 0); err != nil {
		t.Fatalf("main surface WaitApplied after overlay fault = %v, want nil", err)
	}
}
