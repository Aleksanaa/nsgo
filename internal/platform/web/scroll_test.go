//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// List anchoring can precede the new content size in a mount batch. The browser must see that size before it clamps the relative scroll.
func TestAnchoringScrollWaitsForTheBatchContentSize(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-scroll-order")
	setStyle(mount, map[string]string{"width": "200px", "height": "100px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	s := open(func(*core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(200)}}}}
	}, Options{Mount: "#nsgo-scroll-order"}, nil)
	defer s.engine.Close()
	var v *view
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		for _, candidate := range s.views {
			if candidate != nil && candidate.kind == driver.KindScroll && candidate.scroll.Height == 200 {
				v = candidate
				break
			}
		}
		if v != nil {
			break
		}
	}
	if v == nil {
		t.Fatal("the scroll view never mounted")
	}
	apply := func(items ...driver.MountItem) { s.mount(&driver.MountBatch{Items: items}) }
	apply(driver.MountItem{Kind: driver.ItemScrollTo, ID: v.id, Point: driver.Point{Y: 100}})
	apply(
		driver.MountItem{Kind: driver.ItemScrollBy, ID: v.id, Point: driver.Point{Y: 200}},
		driver.MountItem{Kind: driver.ItemScrollContent, ID: v.id, Size: driver.Size{Width: 200, Height: 400}},
	)
	if got := v.offset().Y; got != 300 {
		t.Fatalf("anchored offset = %v, want 300", got)
	}
	// Absolute and relative commands still execute in protocol order.
	apply(
		driver.MountItem{Kind: driver.ItemScrollTo, ID: v.id, Point: driver.Point{Y: 40}},
		driver.MountItem{Kind: driver.ItemScrollBy, ID: v.id, Point: driver.Point{Y: 20}},
		driver.MountItem{Kind: driver.ItemScrollTo, ID: v.id, Point: driver.Point{Y: 120}},
		driver.MountItem{Kind: driver.ItemScrollBy, ID: v.id, Point: driver.Point{Y: 30}},
	)
	if got := v.offset().Y; got != 150 {
		t.Fatalf("ordered offset = %v, want 150", got)
	}
}

// Scroll views draw NSGo's own bar, not the browser's: the user's scrolls
// show it, the core's only move it, and dragging its thumb scrolls the view.
func TestScrollViewsDrawTheirOwnBar(t *testing.T) {
	doc := js.Global().Get("document")
	if !doc.Truthy() {
		t.Skip("run with nsgo test -target web")
	}
	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-scroll-bar")
	setStyle(mount, map[string]string{"width": "200px", "height": "100px"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	s := open(func(*core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(200), Height: core.Pt(100)},
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(400)}}}}
	}, Options{Mount: "#nsgo-scroll-bar"}, nil)
	defer s.engine.Close()
	var v *view
	for deadline := time.Now().Add(5 * time.Second); v == nil && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		for _, candidate := range s.views {
			if candidate != nil && candidate.kind == driver.KindScroll && candidate.sc.extent.Height == 400 {
				v = candidate
			}
		}
	}
	if v == nil {
		t.Fatal("the scroll view never mounted")
	}
	if w := js.Global().Call("getComputedStyle", v.el).Get("scrollbarWidth"); w.Truthy() && w.String() != "none" {
		t.Errorf("scrollbar-width = %q, want none", w.String())
	}
	if v.el.Get("offsetWidth").Int() != v.el.Get("clientWidth").Int() {
		t.Errorf("the browser's bar takes %d px", v.el.Get("offsetWidth").Int()-v.el.Get("clientWidth").Int())
	}
	box := v.el.Call("getBoundingClientRect")
	move := func(x float64) {
		v.el.Call("dispatchEvent", js.Global().Get("PointerEvent").New("pointermove", map[string]any{"bubbles": true,
			"pointerType": "mouse", "clientX": box.Get("left").Float() + x, "clientY": box.Get("top").Float() + 50}))
	}
	// As on macOS, the mouse shows the bar along the edge only.
	move(100)
	if v.bar != nil && v.bar.on {
		t.Fatal("the mouse inside the view showed the bar")
	}
	move(195)
	if v.bar == nil || !v.bar.on {
		t.Fatal("the mouse along the edge left the bar hidden")
	}
	s.hideBar(v)
	s.scrollTo(v, driver.Point{Y: 100}, false)
	s.scrolled(v)
	if v.bar.on {
		t.Fatal("the core's scroll showed the bar")
	}
	v.el.Set("scrollTop", 150)
	s.scrolled(v)
	if v.bar == nil || !v.bar.on {
		t.Fatal("the user's scroll left the bar hidden")
	}
	// Indicator: a 96-point track (2 off each end) showing a quarter of the
	// content is 24 long, but no shorter than 32; at half way, it starts at
	// 2 + (96-32)/2.
	if got := v.bar.thumbAt; got.Origin.Y != 34 || got.Size.Height != 32 || got.Size.Width != 6 {
		t.Errorf("thumb = %+v, want 6×32 at 34", got)
	}
	// The thumb lies in the viewport, pinned as the content scrolls.
	thumb := v.bar.thumb.Call("getBoundingClientRect")
	if top := thumb.Get("top").Float() - box.Get("top").Float(); top != 34 {
		t.Errorf("thumb top in the viewport = %v, want 34", top)
	}
	if right := box.Get("right").Float() - thumb.Get("right").Float(); right != 3 {
		t.Errorf("thumb inset from the right = %v, want 3", right)
	}
	// The edge away from the thumb is the content's.
	if hit := doc.Call("elementFromPoint", box.Get("right").Float()-5, box.Get("top").Float()+90); hit.Equal(v.bar.grab) {
		t.Error("a press on the edge away from the thumb takes it")
	}
	if hit := doc.Call("elementFromPoint", box.Get("right").Float()-5, box.Get("top").Float()+50); !hit.Equal(v.bar.grab) {
		t.Error("a press on the thumb does not take it")
	}
	// Dragging the thumb to the end scrolls to the end.
	x := thumb.Get("left").Float() + 3
	y := thumb.Get("top").Float() + 16
	pointer := func(kind string, y float64) js.Value {
		return js.Global().Get("PointerEvent").New(kind, map[string]any{"bubbles": true, "cancelable": true,
			"pointerId": 1, "pointerType": "mouse", "button": 0, "clientX": x, "clientY": y})
	}
	v.bar.grab.Call("dispatchEvent", pointer("pointerdown", y))
	if v.bar.drag == nil {
		t.Fatal("pressing the thumb did not take it")
	}
	v.bar.grab.Call("dispatchEvent", pointer("pointermove", y+200))
	v.bar.grab.Call("dispatchEvent", pointer("pointerup", y+200))
	if got := v.el.Get("scrollTop").Float(); got != 300 {
		t.Errorf("dragged to scrollTop %v, want 300", got)
	}
	if v.bar.drag != nil || v.sc.bar {
		t.Error("the drag outlived the pointer going up")
	}
	// A faded bar leaves presses on it to the content (#3089). Its last show is put a full hold back on the page's clock, which may have started under IndicatorHold ago.
	v.bar.shown = now() - float64(scrollbar.IndicatorHold.Milliseconds()) - 1
	s.fadeBar(v)
	if v.bar.on {
		t.Fatal("the bar held for IndicatorHold did not fade")
	}
	at := v.bar.thumb.Call("getBoundingClientRect")
	if hit := doc.Call("elementFromPoint", at.Get("left").Float()+3, at.Get("top").Float()+16); hit.Equal(v.bar.grab) {
		t.Error("a press on the faded thumb takes it")
	}
}
