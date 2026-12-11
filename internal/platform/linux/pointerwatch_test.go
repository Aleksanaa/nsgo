//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestDecodeX11RawPointer(t *testing.T) {
	var st driver.PointerWatchState
	pt := driver.Point{X: 320, Y: 180}

	// Left click, drag across own window, release.
	ev, ok := decodeX11RawPointer(&st, xiRawButtonPress, 1, pt, 100*time.Millisecond, false, 0)
	if !ok || ev.Kind != driver.PointerDown || ev.Button != driver.MouseButtonLeft || ev.Clicks != 1 || ev.Time != 100*time.Millisecond {
		t.Fatalf("left down = %+v, %v", ev, ok)
	}
	ev, ok = decodeX11RawPointer(&st, xiRawMotion, 0, driver.Point{X: 340, Y: 190}, 116*time.Millisecond, true, x11Button1Mask)
	if !ok || ev.Kind != driver.PointerDrag || ev.Button != driver.MouseButtonLeft {
		t.Fatalf("drag = %+v, %v", ev, ok)
	}
	ev, ok = decodeX11RawPointer(&st, xiRawButtonRelease, 1, driver.Point{X: 340, Y: 190}, 130*time.Millisecond, true, 0)
	if !ok || ev.Kind != driver.PointerUp || ev.Button != driver.MouseButtonLeft || ev.Clicks != 1 {
		t.Fatalf("left up = %+v, %v", ev, ok)
	}

	// Middle (2), right (3), back (8), forward (9).
	for _, tc := range []struct {
		detail int32
		want   driver.MouseButton
	}{
		{2, driver.MouseButtonMiddle},
		{3, driver.MouseButtonRight},
		{8, driver.MouseButtonBack},
		{9, driver.MouseButtonForward},
	} {
		ev, ok := decodeX11RawPointer(&st, xiRawButtonPress, tc.detail, pt, 200*time.Millisecond, false, 0)
		if !ok || ev.Kind != driver.PointerDown || ev.Button != tc.want {
			t.Fatalf("detail %d down = %+v, %v", tc.detail, ev, ok)
		}
		ev, ok = decodeX11RawPointer(&st, xiRawButtonRelease, tc.detail, pt, 210*time.Millisecond, false, 0)
		if !ok || ev.Kind != driver.PointerUp || ev.Button != tc.want {
			t.Fatalf("detail %d up = %+v, %v", tc.detail, ev, ok)
		}
	}

	// Scroll buttons 4/5/6/7 emit PointerScroll on press and are ignored on release.
	for _, tc := range []struct {
		detail int32
		delta  driver.Point
	}{
		{4, driver.Point{Y: 1}},
		{5, driver.Point{Y: -1}},
		{6, driver.Point{X: -1}},
		{7, driver.Point{X: 1}},
	} {
		ev, ok := decodeX11RawPointer(&st, xiRawButtonPress, tc.detail, pt, 300*time.Millisecond, false, 0)
		if !ok || ev.Kind != driver.PointerScroll || ev.Delta != tc.delta {
			t.Fatalf("scroll detail %d = %+v, %v", tc.detail, ev, ok)
		}
		if _, ok := decodeX11RawPointer(&st, xiRawButtonRelease, tc.detail, pt, 305*time.Millisecond, false, 0); ok {
			t.Fatalf("scroll detail %d release should be ignored", tc.detail)
		}
	}

	// Own-window events are excluded.
	if _, ok := decodeX11RawPointer(&st, xiRawButtonPress, 1, pt, 400*time.Millisecond, true, 0); ok {
		t.Fatal("own-window down was not excluded")
	}
	if _, ok := decodeX11RawPointer(&st, xiRawButtonRelease, 1, pt, 410*time.Millisecond, true, 0); ok {
		t.Fatal("own-window up was not excluded")
	}
	if _, ok := decodeX11RawPointer(&st, xiRawMotion, 0, pt, 420*time.Millisecond, true, 0); ok {
		t.Fatal("own-window move was not excluded")
	}
}

func TestCanWatchPointerFalseOnWayland(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if canWatchPointer() {
		t.Fatal("canWatchPointer = true when WAYLAND_DISPLAY is set")
	}
}

func TestPointerWatchDispatchConcurrentWithWindowClosing(t *testing.T) {
	var seen1, seen2 atomic.Int64
	eng1 := engine.Start(scanStubPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, e driver.Event) {
			if e.Kind == driver.EventPointerWatch {
				seen1.Add(1)
			}
		},
	})
	defer eng1.Close()
	eng2 := engine.Start(scanStubPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, e driver.Event) {
			if e.Kind == driver.EventPointerWatch {
				seen2.Add(1)
			}
		},
	})
	defer eng2.Close()

	w1 := &window{engine: eng1}
	w2 := &window{engine: eng2}

	coalescer := driver.NewPointerCoalescer(1000, dispatchLinuxPointerEvent)
	linuxPointerWatch.mu.Lock()
	origWatchers := linuxPointerWatch.watchers
	origCoalescer := linuxPointerWatch.coalescer
	linuxPointerWatch.watchers = map[*window]*engine.Engine{
		w1: eng1,
		w2: eng2,
	}
	linuxPointerWatch.coalescer = coalescer
	linuxPointerWatch.mu.Unlock()
	t.Cleanup(func() {
		coalescer.Stop()
		linuxPointerWatch.mu.Lock()
		linuxPointerWatch.watchers = origWatchers
		linuxPointerWatch.coalescer = origCoalescer
		linuxPointerWatch.mu.Unlock()
	})

	stopPush := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		var x float32
		for {
			select {
			case <-stopPush:
				return
			default:
				x++
				coalescer.Push(driver.PointerEvent{
					Kind:  driver.PointerMove,
					Point: driver.Point{X: driver.Points(x), Y: 10},
				})
				time.Sleep(100 * time.Microsecond)
			}
		}
	}()

	// Repeatedly close and re-register w1 while w2 stays watching so the
	// coalescer timer goroutine keeps firing concurrently with closing.Store.
	for range 20 {
		w1.closing.Store(true)
		w1.stopPointerWatch()
		time.Sleep(time.Millisecond)
		w1.closing.Store(false)
		linuxPointerWatch.mu.Lock()
		linuxPointerWatch.watchers[w1] = eng1
		linuxPointerWatch.mu.Unlock()
		time.Sleep(time.Millisecond)
	}
	w1.closing.Store(true)
	w1.stopPointerWatch()

	before2 := seen2.Load()
	deadline := time.Now().Add(2 * time.Second)
	for seen2.Load() <= before2 && time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
	}
	close(stopPush)
	wg.Wait()

	if seen2.Load() <= before2 {
		t.Fatalf("surviving watcher stopped receiving pointer events after sibling closed (before=%d after=%d)", before2, seen2.Load())
	}
}
