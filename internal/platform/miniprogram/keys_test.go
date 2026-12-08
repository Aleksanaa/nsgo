package miniprogram

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func keyLog(evs []driver.Event) string {
	var out []string
	for _, ev := range evs {
		var kind string
		switch {
		case ev.Kind == driver.EventKeyDown && (ev.ID != 0 || ev.Count == 0):
			kind = "down"
		case ev.Kind == driver.EventKeyUp:
			kind = "up"
		case ev.Kind == driver.EventKey:
			out = append(out, fmt.Sprintf("shortcut:%d", ev.Count))
			continue
		default:
			out = append(out, fmt.Sprintf("%d:%s", ev.ID, ev.Kind))
			continue
		}
		s := fmt.Sprintf("%s:%d:%s[%s]", kind, ev.ID, ev.Text, ev.KeyCode)
		var mods []string
		if ev.Modifiers.Control {
			mods = append(mods, "C")
		}
		if ev.Modifiers.Alt {
			mods = append(mods, "A")
		}
		if ev.Modifiers.Shift {
			mods = append(mods, "S")
		}
		if ev.Modifiers.Platform {
			mods = append(mods, "M")
		}
		if len(mods) > 0 {
			s += "+" + strings.Join(mods, "")
		}
		if ev.Repeat {
			s += "!"
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func TestPhysicalKeysDeliverDownRepeatAndUpToFocusedView(t *testing.T) {
	m, h := mounted()
	m.focusChanged = func(*view, bool) {}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 4, Parent: 2},
		{Kind: driver.ItemViewProps, ID: 4, ViewProps: &driver.ViewProps{Focusable: true}},
		{Kind: driver.ItemEvents, ID: 4, Events: 1<<driver.EventKeyDown | 1<<driver.EventFocus | 1<<driver.EventBlur},
		{Kind: driver.ItemFocus, ID: 4},
	}})
	if got := keyLog(h.events); got != "4:EventFocus" {
		t.Fatalf("focus events = %q, want 4:EventFocus", got)
	}
	h.events = nil

	// WASD down, repeat while held, up; AZERTY layout letter z at physical KeyW;
	// arrows, space and Option+W physical fallback.
	m.beginKeyDown("w", "KeyW", 100)
	m.beginKeyDown("w", "KeyW", 150)
	m.keyUp("w", "KeyW")
	m.beginKeyDown("z", "KeyW", 200)
	m.keyUp("z", "KeyW")
	m.beginKeyDown("ArrowUp", "ArrowUp", 250)
	m.keyUp("ArrowUp", "ArrowUp")
	m.beginKeyDown(" ", "Space", 300)
	m.keyUp(" ", "Space")
	m.beginKeyDown("∑", "KeyW", 350)
	m.keyUp("∑", "KeyW")
	m.beginKeyDown("a", "Unidentified", 400)
	m.keyUp("a", "Unidentified")

	want := strings.Join([]string{
		"down:4:w[KeyW]",
		"down:4:w[KeyW]!",
		"up:4:w[KeyW]",
		"down:4:z[KeyW]",
		"up:4:z[KeyW]",
		"down:4:up[ArrowUp]",
		"up:4:up[ArrowUp]",
		"down:4:space[Space]",
		"up:4:space[Space]",
		"down:4:w[KeyW]",
		"up:4:w[KeyW]",
		"down:4:a[]",
		"up:4:a[]",
	}, " ")
	if got := keyLog(h.events); got != want {
		t.Fatalf("events = %s\nwant     %s", got, want)
	}

	// Blurring stops delivery to the view.
	h.events = nil
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemBlur, ID: 4}}})
	m.beginKeyDown("d", "KeyD", 500)
	m.keyUp("d", "KeyD")
	if got := keyLog(h.events); got != "4:EventBlur" {
		t.Fatalf("after blur = %q, want 4:EventBlur", got)
	}
}

func TestPhysicalKeysTrackModifiersAndMacMetaRelease(t *testing.T) {
	m, h := mounted()
	m.apple = true
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 4, Parent: 2},
		{Kind: driver.ItemEvents, ID: 4, Events: 1 << driver.EventKeyDown},
		{Kind: driver.ItemFocus, ID: 4},
	}})
	h.events = nil

	// Two Shifts held together: releasing Left Shift keeps Shift active until Right Shift is released.
	m.beginKeyDown("Shift", "ShiftLeft", 10)
	m.beginKeyDown("Shift", "ShiftRight", 20)
	m.beginKeyDown("W", "KeyW", 30)
	m.keyUp("Shift", "ShiftLeft")
	m.keyUp("w", "KeyW")
	m.keyUp("Shift", "ShiftRight")

	want := "down:4:shift[ShiftLeft]+S down:4:shift[ShiftRight]+S down:4:w[KeyW]+S up:4:shift[ShiftLeft]+S up:4:w[KeyW]+S up:4:shift[ShiftRight]"
	if got := keyLog(h.events); got != want {
		t.Fatalf("shift events = %s\nwant           %s", got, want)
	}

	// On macOS, Meta coming up releases non-modifier keys held with it, leaving Shift recorded.
	h.events = nil
	m.beginKeyDown("Shift", "ShiftLeft", 100)
	m.beginKeyDown("Meta", "MetaLeft", 110)
	m.beginKeyDown("a", "KeyA", 120)
	m.keyUp("Meta", "MetaLeft")
	m.keyUp("Shift", "ShiftLeft")
	// A late up for KeyA after Meta released it reports nothing.
	m.keyUp("a", "KeyA")

	want = "down:4:shift[ShiftLeft]+S down:4:meta[MetaLeft]+SM down:4:a[KeyA]+SM up:4:meta[MetaLeft]+S up:4:a[KeyA]+S up:4:shift[ShiftLeft]"
	if got := keyLog(h.events); got != want {
		t.Fatalf("meta events = %s\nwant          %s", got, want)
	}
}

func TestPhysicalKeysHeldKeysAndLifecycleRelease(t *testing.T) {
	m, h := mounted()
	// No view is focused; ItemKeymap with HeldKeys asks for ID 0 down/repeat/up.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemKeymap, HeldKeys: true},
	}})
	h.events = nil

	m.beginKeyDown("w", "KeyW", 10)
	m.beginKeyDown("w", "KeyW", 60)
	m.beginKeyDown("d", "KeyD", 70)
	// App hides: all held keys come up in deterministic order and repeat state resets.
	m.releaseKeys(driver.Modifiers{}, true)
	m.beginKeyDown("w", "KeyW", 200)
	m.keyUp("w", "KeyW")

	want := "down:0:w[KeyW] down:0:w[KeyW]! down:0:d[KeyD] up:0:d[KeyD] up:0:w[KeyW] down:0:w[KeyW] up:0:w[KeyW]"
	if got := keyLog(h.events); got != want {
		t.Fatalf("events = %s\nwant     %s", got, want)
	}
}

func TestPhysicalKeysShortcutsAndTextFieldSuppression(t *testing.T) {
	m, h := mounted()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 5, View: driver.KindInput},
		{Kind: driver.ItemInsert, ID: 4, Parent: 2},
		{Kind: driver.ItemInsert, ID: 5, Parent: 2},
		{Kind: driver.ItemEvents, ID: 4, Events: 1 << driver.EventKeyDown},
		{Kind: driver.ItemInput, ID: 5, Payload: &driver.InputConfig{}},
		{Kind: driver.ItemKeymap, HeldKeys: true, Payload: []driver.KeyBinding{
			{Key: "space", ID: 10},
			{Key: "mod+k", ID: 11, InText: true},
			{Key: "g g", ID: 12},
		}},
		{Kind: driver.ItemFocus, ID: 4},
	}})
	h.events = nil

	// Focused view consumes Space -> shortcut 10 does not fire.
	p := m.beginKeyDown(" ", "Space", 100)
	if p == nil || p.ev.ID != 4 || p.ev.Text != "space" {
		t.Fatalf("pending = %+v, want view 4 space", p)
	}
	m.finishKeyDown(p, true)
	m.keyUp(" ", "Space")
	if got := keyLog(h.events); got != "up:4:space[Space]" {
		t.Fatalf("consumed space events = %q, want only up", got)
	}

	// Focused view declines Space -> shortcut 10 fires once; repeat does not re-fire it.
	h.events = nil
	p = m.beginKeyDown(" ", "Space", 200)
	m.finishKeyDown(p, false)
	p = m.beginKeyDown(" ", "Space", 250)
	m.finishKeyDown(p, false)
	m.keyUp(" ", "Space")
	if got := keyLog(h.events); got != "shortcut:10 up:4:space[Space]" {
		t.Fatalf("unconsumed space events = %q, want shortcut:10 and up", got)
	}

	// Multi-stroke shortcut uses timeStamp.
	h.events = nil
	p = m.beginKeyDown("g", "KeyG", 1000)
	m.finishKeyDown(p, false)
	m.keyUp("g", "KeyG")
	p = m.beginKeyDown("g", "KeyG", 1200)
	m.finishKeyDown(p, false)
	m.keyUp("g", "KeyG")
	if got := keyLog(h.events); got != "up:4:g[KeyG] shortcut:12 up:4:g[KeyG]" {
		t.Fatalf("multi-stroke events = %q", got)
	}

	// Focus text field: physical keys do not emit EventKeyDown/HeldKeys, ordinary shortcuts do not fire, InText shortcut fires.
	m.mount(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemFocus, ID: 5}}})
	h.events = nil
	if p := m.beginKeyDown(" ", "Space", 2000); p != nil {
		t.Fatalf("editing space returned pending %+v", p)
	}
	m.keyUp(" ", "Space")
	m.beginKeyDown("Control", "ControlLeft", 2100)
	m.beginKeyDown("k", "KeyK", 2110)
	m.keyUp("k", "KeyK")
	m.keyUp("Control", "ControlLeft")
	if got := keyLog(h.events); got != "shortcut:11" {
		t.Fatalf("editing events = %q, want shortcut:11 only", got)
	}
}

// End-to-end test through the real core engine: a stand-in mini game host that
// delivers onKeyDown / onKeyUp drives a focused view's OnKeyDown / OnKeyUp,
// core.KeyHeld / core.KeyCodeHeld, and cx.OnKey shortcuts.
func TestPhysicalKeysEndToEndWithEngine(t *testing.T) {
	var mu sync.Mutex
	var m *mounter
	var eng *engine.Engine
	var h *fakeHost

	var log []string
	var heldKeys, heldCodes []string
	var shortcuts []string
	var stage core.Ref
	var rootScope *core.Scope

	ep := &miniGameKeyTestPlatform{onMount: func(b *driver.MountBatch) {
		mu.Lock()
		defer mu.Unlock()
		driver.Apply(b, m.mount)
	}}
	h = &fakeHost{}
	m = newMounter(&engineDispatchHost{fakeHost: h, dispatchFn: func(ev driver.Event) { eng.Dispatch(ev) }})
	m.focusChanged = func(*view, bool) {}

	eng = engine.Start(ep, func(cx *core.Scope) core.Node {
		rootScope = cx
		cx.OnKey("space", func() {
			mu.Lock()
			shortcuts = append(shortcuts, "space")
			mu.Unlock()
		})
		cx.Effect(func() {
			k, c := core.KeysDown(cx), core.KeyCodesDown(cx)
			mu.Lock()
			heldKeys, heldCodes = k, c
			mu.Unlock()
		})
		return core.View{
			Ref:       &stage,
			Focusable: func() bool { return true },
			Style:     core.Style{Width: core.Pt(200), Height: core.Pt(200)},
			OnKeyDown: func(e core.KeyEvent) bool {
				mu.Lock()
				tag := "d:" + e.Key + "[" + e.Code + "]"
				if e.Repeat {
					tag += "!"
				}
				log = append(log, tag)
				mu.Unlock()
				return e.Key == "w"
			},
			OnKeyUp: func(e core.KeyEvent) {
				mu.Lock()
				log = append(log, "u:"+e.Key+"["+e.Code+"]")
				mu.Unlock()
			},
		}
	}, engine.Options{Size: driver.Size{Width: 200, Height: 200}})
	t.Cleanup(eng.Close)

	wait := func(what string, ready func() bool) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for !ready() {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	wait("root scope", func() bool { return rootScope != nil })
	rootScope.Post(stage.Focus)
	wait("stage focused", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return m.focused != nil && m.focused.events.Has(driver.EventKeyDown)
	})

	pressDown := func(key, code string, ts float64) {
		mu.Lock()
		p := m.beginKeyDown(key, code, ts)
		var done <-chan bool
		if p != nil {
			done = eng.DispatchKeyDownAsync(p.ev)
		}
		mu.Unlock()
		if done != nil {
			consumed := <-done
			mu.Lock()
			m.finishKeyDown(p, consumed)
			mu.Unlock()
		}
	}
	pressUp := func(key, code string) {
		mu.Lock()
		m.keyUp(key, code)
		mu.Unlock()
	}

	pressDown("w", "KeyW", 100)
	pressDown("w", "KeyW", 150)
	wait("w held", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Equal(heldKeys, []string{"w"}) && slices.Equal(heldCodes, []string{"KeyW"})
	})
	pressUp("w", "KeyW")
	pressDown(" ", "Space", 200)
	pressUp(" ", "Space")

	wait("all events", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(log) == 5 && len(shortcuts) == 1 && len(heldKeys) == 0 && len(heldCodes) == 0
	})

	mu.Lock()
	defer mu.Unlock()
	wantLog := []string{"d:w[KeyW]", "d:w[KeyW]!", "u:w[KeyW]", "d:space[Space]", "u:space[Space]"}
	if !slices.Equal(log, wantLog) {
		t.Fatalf("key log = %v, want %v", log, wantLog)
	}
	if !slices.Equal(shortcuts, []string{"space"}) {
		t.Fatalf("shortcuts = %v, want [space]", shortcuts)
	}
}

type miniGameKeyTestPlatform struct {
	core.ApproxTextEngine
	onMount func(*driver.MountBatch)
}

func (p *miniGameKeyTestPlatform) Mount(b *driver.MountBatch) { p.onMount(b) }
func (p *miniGameKeyTestPlatform) RequestFrame()              {}
func (p *miniGameKeyTestPlatform) SubmitGPU(driver.GPUFrame)  {}

type engineDispatchHost struct {
	*fakeHost
	dispatchFn func(driver.Event)
}

func (h *engineDispatchHost) dispatch(ev driver.Event) { h.dispatchFn(ev) }
func (h *engineDispatchHost) tick()                    {}
