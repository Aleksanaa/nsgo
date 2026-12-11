//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSurfaceCloseReleasesResourcesAndUnblocksRun(t *testing.T) {
	g := js.Global()
	// Install minimal JS helpers to track listener add/remove, observers, timers,
	// WebGL context loss, video release, MessagePort close, and IndexedDB close.
	helper := g.Get("Function").New(`
		const state = {
			activeListeners: 0,
			removedListeners: 0,
			observersDisconnected: 0,
			timersCleared: 0,
			intervalsCleared: 0,
			rafCanceled: 0,
			dbClosed: 0,
			glLost: 0,
			portClosed: 0,
			videoPaused: 0,
			videoLoaded: 0,
			imgCleared: 0,
			removedEls: 0,
			nextId: 1,
		};
		function makeTarget() {
			const map = new Map();
			return {
				ownerDocument: { pictureInPictureElement: null },
				style: { setProperty() {}, removeProperty() {} },
				addEventListener(name, fn, opt) {
					const cap = typeof opt === "boolean" ? opt : Boolean(opt && opt.capture);
					const key = name + ":" + cap;
					let set = map.get(key);
					if (!set) { set = new Set(); map.set(key, set); }
					if (!set.has(fn)) { set.add(fn); state.activeListeners++; }
				},
				removeEventListener(name, fn, opt) {
					const cap = typeof opt === "boolean" ? opt : Boolean(opt && opt.capture);
					const key = name + ":" + cap;
					const set = map.get(key);
					if (set && set.delete(fn)) {
						state.activeListeners--;
						state.removedListeners++;
					}
				},
				remove() { state.removedEls++; },
				removeAttribute(attr) { if (attr === "src") state.imgCleared++; },
				pause() { state.videoPaused++; },
				load() { state.videoLoaded++; },
			};
		}
		function makeObserver() {
			return {
				observe() {},
				disconnect() { state.observersDisconnected++; },
			};
		}
		function makeDB() {
			return { close() { state.dbClosed++; } };
		}
		function makeGL() {
			return {
				deleteTexture() {},
				getExtension(name) {
					if (name === "WEBGL_lose_context") {
						return { loseContext() { state.glLost++; } };
					}
					return null;
				},
			};
		}
		function makePort() {
			return {
				onmessage: null,
				close() { state.portClosed++; },
			};
		}
		return { state, makeTarget, makeObserver, makeDB, makeGL, makePort };
	`).Invoke()
	state := helper.Get("state")

	origClearTimeout := g.Get("clearTimeout")
	origClearInterval := g.Get("clearInterval")
	origCancelRAF := g.Get("cancelAnimationFrame")
	clearTimeoutFn := js.FuncOf(func(js.Value, []js.Value) any {
		state.Set("timersCleared", state.Get("timersCleared").Int()+1)
		return nil
	})
	clearIntervalFn := js.FuncOf(func(js.Value, []js.Value) any {
		state.Set("intervalsCleared", state.Get("intervalsCleared").Int()+1)
		return nil
	})
	cancelRAFFn := js.FuncOf(func(js.Value, []js.Value) any {
		state.Set("rafCanceled", state.Get("rafCanceled").Int()+1)
		return nil
	})
	g.Set("clearTimeout", clearTimeoutFn)
	g.Set("clearInterval", clearIntervalFn)
	g.Set("cancelAnimationFrame", cancelRAFFn)
	defer func() {
		g.Set("clearTimeout", origClearTimeout)
		g.Set("clearInterval", origClearInterval)
		g.Set("cancelAnimationFrame", origCancelRAF)
		clearTimeoutFn.Release()
		clearIntervalFn.Release()
		cancelRAFFn.Release()
	}()

	hostEl := helper.Call("makeTarget")
	probeEl := helper.Call("makeTarget")
	mediaQ := helper.Call("makeTarget")
	batteryObj := helper.Call("makeTarget")
	viewEl := helper.Call("makeTarget")
	videoEl := helper.Call("makeTarget")
	measureEl := helper.Call("makeTarget")
	parkedEl := helper.Call("makeTarget")
	liveEl := helper.Call("makeTarget")
	portObj := helper.Call("makePort")
	dbObj := helper.Call("makeDB")

	hostClosed := 0
	s := &surface{
		host:           hostEl,
		measure:        measureEl,
		parked:         parkedEl,
		live:           liveEl,
		done:           make(chan struct{}),
		indexedStorage: &indexedStorage{name: "nsgo:test", db: dbObj, pending: make(chan struct{})},
		hostObserver:   helper.Call("makeObserver"),
		hostObserverFn: js.FuncOf(func(js.Value, []js.Value) any { return nil }),
		frame:          js.FuncOf(func(js.Value, []js.Value) any { return nil }),
		frameID:        js.ValueOf(11),
		ticking:        true,
		timer:          js.ValueOf(12),
		longPress:      js.FuncOf(func(js.Value, []js.Value) any { return nil }),
		scrollTimer:    js.ValueOf(13),
		reportScrolls:  js.FuncOf(func(js.Value, []js.Value) any { return nil }),
		closeHost:      func() { hostClosed++ },
		wasmObj:        g.Get("Object").New(),
		unmountFn:      js.FuncOf(func(js.Value, []js.Value) any { return nil }),
	}
	s.wasmObj.Set("unmount", s.unmountFn)

	// Surface listeners (normal, capture, and passive/non-passive options).
	s.listeners.on(hostEl, "pointerdown", func(js.Value) {})
	s.listeners.add(hostEl, "keydown", true, func(js.Value) {})
	s.listeners.addOptions(hostEl, "wheel", map[string]any{"passive": false}, func(js.Value) {})

	// Gesture wheel timer & callback.
	s.gestures.wheelEnd = js.FuncOf(func(js.Value, []js.Value) any { return nil })
	s.gestures.wheel = &wheelPinch{timer: js.ValueOf(14)}

	// Environment watch resources: media queries, listeners, probe observer, tz timer, display rAF, battery.
	s.watch.dark = mediaQ
	s.watch.resolution = mediaQ
	s.watch.probe = probeEl
	s.watch.probeObserver = helper.Call("makeObserver")
	s.watch.changed = js.FuncOf(func(js.Value, []js.Value) any { return nil })
	mediaQ.Call("addEventListener", "change", s.watch.changed)
	s.watch.listeners.on(hostEl, "resize", func(js.Value) {})
	s.watch.listeners.on(hostEl, "pagehide", func(js.Value) {})
	s.watch.tzTick = js.FuncOf(func(js.Value, []js.Value) any { return nil })
	s.watch.tzTimer = js.ValueOf(15)
	s.watch.displayFrameFn = js.FuncOf(func(js.Value, []js.Value) any { return nil })
	s.watch.displayFrameID = js.ValueOf(16)
	s.watch.measuringDisplay = true
	s.watch.battery = batteryObj
	s.watch.batteryEvents = js.FuncOf(func(js.Value, []js.Value) any { return nil })
	batteryObj.Call("addEventListener", "levelchange", s.watch.batteryEvents)
	batteryObj.Call("addEventListener", "chargingchange", s.watch.batteryEvents)

	// Mounted view with listeners, scroll bar, WebGL shader, video, webview port, and image.
	barFade := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	videoProg := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	portFn := js.FuncOf(func(js.Value, []js.Value) any { return nil })
	portObj.Set("onmessage", portFn)
	imgEl := helper.Call("makeTarget")
	v := &view{
		id:    1,
		el:    viewEl,
		bar:   &webBar{timer: js.ValueOf(17), fade: barFade},
		gl:    &glShader{gl: helper.Call("makeGL")},
		video: &video{el: videoEl, pip: videoPictureInPicture{el: videoEl}, timer: js.ValueOf(18), progress: videoProg},
		web:   &webFrame{port: portObj, portFn: portFn},
		image: &image{source: picture{img: imgEl}},
	}
	v.listeners.on(viewEl, "click", func(js.Value) {})
	v.web.frameListeners.on(viewEl, "load", func(js.Value) {})
	s.views = []*view{nil, v}
	s.root = v

	if got := state.Get("activeListeners").Int(); got == 0 {
		t.Fatal("expected active listeners before teardown")
	}

	// Verify Run()-style waiter unblocks on driver.WindowDestroy.
	unblocked := make(chan struct{})
	go func() {
		<-s.done
		close(unblocked)
	}()

	s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})

	select {
	case <-unblocked:
	case <-time.After(2 * time.Second):
		t.Fatal("s.done did not close on WindowDestroy")
	}

	// Second WindowDestroy / close / unmount must be idempotent and not panic.
	s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
	s.close()
	s.unmount()

	if len(s.listeners) != 0 {
		t.Fatalf("s.listeners not empty after close: %d", len(s.listeners))
	}
	if len(s.watch.listeners) != 0 {
		t.Fatalf("s.watch.listeners not empty after close: %d", len(s.watch.listeners))
	}
	if got := state.Get("activeListeners").Int(); got != 0 {
		t.Fatalf("activeListeners = %d, want 0 (removed=%d)", got, state.Get("removedListeners").Int())
	}
	if got := state.Get("observersDisconnected").Int(); got != 2 {
		t.Fatalf("observersDisconnected = %d, want 2", got)
	}
	if got := state.Get("intervalsCleared").Int(); got != 2 {
		t.Fatalf("intervalsCleared = %d, want 2 (tzTimer + video progress)", got)
	}
	if got := state.Get("timersCleared").Int(); got != 4 {
		t.Fatalf("timersCleared = %d, want 4 (longPress + scrollTimer + wheelPinch + barFade)", got)
	}
	if got := state.Get("rafCanceled").Int(); got != 2 {
		t.Fatalf("rafCanceled = %d, want 2 (frame + displayRate)", got)
	}
	if got := state.Get("dbClosed").Int(); got != 1 {
		t.Fatalf("dbClosed = %d, want 1", got)
	}
	if got := state.Get("glLost").Int(); got != 1 {
		t.Fatalf("glLost = %d, want 1", got)
	}
	if got := state.Get("portClosed").Int(); got != 1 {
		t.Fatalf("portClosed = %d, want 1", got)
	}
	if got := state.Get("videoPaused").Int(); got != 1 || state.Get("videoLoaded").Int() != 1 {
		t.Fatalf("video cleanup counts paused=%d loaded=%d, want 1, 1", state.Get("videoPaused").Int(), state.Get("videoLoaded").Int())
	}
	if got := state.Get("imgCleared").Int(); got != 2 {
		t.Fatalf("imgCleared = %d, want 2 (video src + image src)", got)
	}
	if hostClosed != 1 {
		t.Fatalf("closeHost called %d times, want 1", hostClosed)
	}
	if len(s.views) != 0 || s.root != nil {
		t.Fatalf("views/root not cleared: len=%d root=%v", len(s.views), s.root)
	}
	if !s.watch.tzTimer.IsUndefined() || !s.watch.tzTick.IsUndefined() {
		t.Fatal("tzTimer/tzTick not cleared")
	}
	if !s.watch.probeObserver.IsUndefined() || !s.hostObserver.IsUndefined() {
		t.Fatal("ResizeObservers not cleared")
	}
	if !s.indexedStorage.db.IsUndefined() {
		t.Fatal("indexedStorage.db not cleared")
	}
	if err := s.indexedStorage.WriteErr(driver.StorageChange{Op: driver.StorageSet, Key: "k", Value: "v"}); err == nil {
		t.Fatal("WriteErr succeeded on closed indexedStorage")
	}
}

func TestOpenSurfaceTeardownInBrowser(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-teardown-test")
	setStyle(mount, map[string]string{"width": "320px", "height": "200px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	bridgeKey := "nsgoTestTeardownHost"
	bridge := js.Global().Get("Object").New()
	bridge.Set("params", "{}")
	bridge.Set("environment", `{"appearance":"system","locale":"","fontScale":0}`)
	bridge.Set("events", js.Global().Get("Array").New())
	js.Global().Set(bridgeKey, bridge)
	defer js.Global().Delete(bridgeKey)

	s := open(func(*core.Scope) core.Node {
		return core.Text{Content: "Mounted"}
	}, Options{Mount: "#nsgo-teardown-test", Host: bridgeKey}, nil)

	if len(s.listeners) == 0 {
		t.Fatal("expected surface listeners after open")
	}
	if len(s.watch.listeners) == 0 {
		t.Fatal("expected env watch listeners after open")
	}
	if bridge.Get("unmount").Type() != js.TypeFunction {
		t.Fatal("expected host bridge unmount callback")
	}

	// Trigger unmount via the host bridge, as player.unmount() does.
	bridge.Call("unmount")

	select {
	case <-s.done:
	case <-time.After(3 * time.Second):
		t.Fatal("s.done did not close after bridge.unmount()")
	}

	if !s.closed {
		t.Fatal("surface not marked closed")
	}
	if len(s.listeners) != 0 || len(s.watch.listeners) != 0 {
		t.Fatalf("listeners remained after unmount: surface=%d watch=%d", len(s.listeners), len(s.watch.listeners))
	}
	if len(s.views) != 0 || s.root != nil {
		t.Fatalf("views remained after unmount: len=%d root=%v", len(s.views), s.root)
	}
	if !s.hostObserver.IsUndefined() || !s.watch.probeObserver.IsUndefined() {
		t.Fatal("ResizeObservers remained after unmount")
	}
	if !s.watch.tzTimer.IsUndefined() {
		t.Fatal("tzTimer remained after unmount")
	}
	if mount.Get("childElementCount").Int() != 0 {
		t.Fatalf("mount element still has %d child elements after unmount", mount.Get("childElementCount").Int())
	}

	// Dispatching global events after teardown must not panic.
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("resize"))
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("blur"))
	doc.Call("dispatchEvent", js.Global().Get("Event").New("visibilitychange"))

	// Calling close/WindowDestroy again must remain idempotent.
	s.windowCommand(&driver.WindowCommand{Action: driver.WindowDestroy})
}
