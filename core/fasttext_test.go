package core

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A text whose content changes alone commits through the fast path, which
// sends its text and nothing else while its size holds; once its size
// changes, the commit lays out again and moves the views that follow it.
func TestTextContentFastPath(t *testing.T) {
	var label *Signal[string]
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		label = NewSignal(cx, "a")
		return View{Style: Style{Direction: Row}, Children: []Node{
			Text{ContentFunc: label.Get},
			View{Style: Style{Width: Pt(20), Height: Pt(20)}, TestID: "after"},
		}}
	})
	h.commit()
	after := h.find("after")
	text := after.parent.children[0]

	label.Set("b")
	if len(h.tree.fastTexts) != 1 {
		t.Fatalf("fast texts = %d, want the changed text", len(h.tree.fastTexts))
	}
	b := h.commit()
	if k := kinds(b); k[driver.ItemText] != 1 || len(b.Items) != 1 {
		t.Fatalf("same-size change: kinds = %v, want one text item", k)
	}
	if len(h.tree.fastTexts) != 0 || text.hasFlag(flagFastText) {
		t.Fatal("the fast path leaves its texts marked")
	}

	x := after.frame.Origin.X
	label.Set("a much longer label")
	b = h.commit()
	if k := kinds(b); k[driver.ItemText] != 1 || k[driver.ItemFrame] == 0 {
		t.Fatalf("resizing change: kinds = %v, want the text and new frames", k)
	}
	if after.frame.Origin.X <= x {
		t.Fatalf("the view after the text stays at x %v, want past %v", after.frame.Origin.X, x)
	}
	if h.tree.Commit() != nil {
		t.Fatal("an unchanged tree commits again")
	}
}

// A text whose style changes with its content leaves the fast path, so its
// view style is sent too.
func TestTextContentWithStyleSendsBoth(t *testing.T) {
	var label *Signal[string]
	var bg *Signal[Color]
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		label, bg = NewSignal(cx, "a"), NewSignal(cx, RGB(0x000000))
		return View{Children: []Node{
			Text{ContentFunc: label.Get, StyleFunc: func() Style { return Style{Background: bg.Get()} }},
		}}
	})
	h.commit()
	label.Set("b")
	bg.Set(RGB(0xff0000))
	b := h.commit()
	k := kinds(b)
	if k[driver.ItemText] != 1 || k[driver.ItemViewStyle] != 1 {
		t.Fatalf("kinds = %v, want the text and its view style", k)
	}
	for _, it := range b.Items {
		if it.Kind == driver.ItemViewStyle && it.ViewStyle.Background != RGB(0xff0000) {
			t.Fatalf("background = %v, want red", it.ViewStyle.Background)
		}
	}
	label.Set("c")
	if k := kinds(h.commit()); k[driver.ItemText] != 1 || k[driver.ItemViewStyle] != 0 {
		t.Fatalf("content alone again: kinds = %v, want only the text", k)
	}
}

// More texts than the fast path tracks change at once: the commit falls
// back to the full round and still sends every one.
func TestManyTextContentsChangeAtOnce(t *testing.T) {
	const count = 80
	var tick *Signal[int]
	h := newHost(t, Size{Width: 300, Height: 2000}, func(cx *Scope) Node {
		tick = NewSignal(cx, 0)
		kids := make([]Node, count)
		for i := range kids {
			kids[i] = Text{ContentFunc: func() string { return fmt.Sprint(tick.Get() % 10) }}
		}
		return View{Children: kids}
	})
	h.commit()
	tick.Set(1)
	if !h.tree.fastTextsOverflow {
		t.Fatal("the fast path tracks more texts than it holds")
	}
	if k := kinds(h.commit()); k[driver.ItemText] != count {
		t.Fatalf("text items = %d, want %d", k[driver.ItemText], count)
	}
	tick.Set(2)
	if k := kinds(h.commit()); k[driver.ItemText] != count {
		t.Fatalf("after the fallback: text items = %d, want %d", k[driver.ItemText], count)
	}
}

// The window background follows the top of the content as a view along
// the top edge is removed or comes back, not only as styles change.
func TestWindowBackgroundFollowsRemovedViews(t *testing.T) {
	var open *Signal[bool]
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		open = NewSignal(cx, true)
		return View{Style: Style{FlexGrow: 1}, Children: []Node{
			Show{When: open.Get, Then: func(*Scope) Node {
				return View{Style: Style{Height: Pt(20), Background: RGB(0x202020)}}
			}},
		}}
	})
	backgrounds := func() []Color {
		var out []Color
		for _, it := range h.commit().Items {
			if it.Kind == driver.ItemWindow && it.Window().Action == driver.WindowSetBackground {
				out = append(out, it.Window().Color)
			}
		}
		return out
	}
	if got := backgrounds(); !slices.Equal(got, []Color{RGB(0x202020)}) {
		t.Fatalf("first: backgrounds = %v", got)
	}
	open.Set(false)
	if got := backgrounds(); !slices.Equal(got, []Color{0}) {
		t.Fatalf("removed: backgrounds = %v, want [0]", got)
	}
	open.Set(true)
	if got := backgrounds(); !slices.Equal(got, []Color{RGB(0x202020)}) {
		t.Fatalf("back: backgrounds = %v", got)
	}
}

// A resize that comes with a text's change lays the tree out anew rather
// than take the fast path, which lays nothing out.
func TestTextContentWithResizeLaysOut(t *testing.T) {
	var label *Signal[string]
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		label = NewSignal(cx, "a")
		return View{Style: Style{FlexGrow: 1}, Children: []Node{Text{ContentFunc: label.Get}}}
	})
	h.commit()
	label.Set("b")
	h.tree.Resize(Size{Width: 200, Height: 100}, Geometry{})
	h.commit()
	if w := h.tree.view.sent.frame.Size.Width; w != 200 {
		t.Fatalf("root width = %v, want 200", w)
	}
}
