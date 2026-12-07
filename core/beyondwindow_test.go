package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// beyondApp is a 320 × 480 root with a trigger whose bottom is at 460, and
// an anchored 360 × 200 overlay below it, wider and taller than the room
// it has there, plus an overlay without an anchor.
func beyondApp(positions *[]OverlayPosition) func(cx *Scope) Node {
	return func(cx *Scope) Node {
		var trigger Ref
		return View{Children: []Node{
			View{Ref: &trigger, Style: Style{Position: Absolute, Left: Pt(120), Top: Pt(420), Width: Pt(80), Height: Pt(40)}},
			Overlay{Anchor: &trigger, Placement: PlaceBottom, Align: AlignStart, Margin: 8, TestID: "menu",
				Style:      Style{Width: Pt(360), Height: Pt(200)},
				OnPosition: func(p OverlayPosition) { *positions = append(*positions, p) }},
			Overlay{TestID: "free", Style: Style{Position: Absolute, Left: Pt(10), Top: Pt(10), Width: Pt(20), Height: Pt(20)}},
		}}
	}
}

// sentPropsIn returns the last props batch b sends for n.
func sentPropsIn(b *driver.MountBatch, n *node) (driver.ViewProps, bool) {
	var p driver.ViewProps
	var ok bool
	for _, it := range b.Items {
		if it.Kind == driver.ItemViewProps && it.ID == n.id {
			p, ok = *it.ViewProps, true
		}
	}
	return p, ok
}

// An anchored overlay goes in the area the platform shows overlays in past
// the window, marked so, and back in the window when the platform takes
// the area away; one without an anchor stays in the window.
func TestAnchoredOverlaysGoPastTheWindowInTheAreaGiven(t *testing.T) {
	var positions []OverlayPosition
	h := newHost(t, Size{Width: 320, Height: 480}, beyondApp(&positions))
	h.commit()
	h.drain()
	menu := h.find("menu")
	inside := Bounds{Origin: Point{X: 8, Y: 220}, Size: Size{Width: 360, Height: 200}}
	if got := menu.frame; got != inside {
		t.Fatalf("in the window the menu is at %v, want %v", got, inside)
	}

	// A work area around the window, which starts 100 points from its left
	// and 50 from its top.
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea, Index: driver.OverlayArea,
		Point: Point{X: -100, Y: -50}, Size: Size{Width: 1280, Height: 800}})
	b := h.commit()
	h.drain()
	past := Bounds{Origin: Point{X: 120, Y: 460}, Size: Size{Width: 360, Height: 200}}
	if got := menu.frame; got != past {
		t.Fatalf("past the window the menu is at %v, want %v", got, past)
	}
	if p, ok := sentPropsIn(b, menu); !ok || !p.BeyondWindow {
		t.Fatalf("the menu's props %+v (sent %v), want it marked past the window", p, ok)
	}
	if !menu.sentProps().BeyondWindow || h.find("free").sentProps().BeyondWindow {
		t.Fatal("only the anchored overlay goes past the window")
	}
	if n := len(positions); n == 0 || positions[n-1].Available.Height != -50+800-8-460 {
		t.Fatalf("positions %+v, want the room below the trigger in the area", positions)
	}

	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea})
	b = h.commit()
	if got := menu.frame; got != inside {
		t.Fatalf("back in the window the menu is at %v, want %v", got, inside)
	}
	if p, ok := sentPropsIn(b, menu); !ok || p.BeyondWindow {
		t.Fatalf("the menu's props %+v (sent %v), want it no longer marked", p, ok)
	}
}

// Where the platform places overlays itself, the core places each on its
// side as if nothing were in the way, gives the platform the box to put
// it beside, and takes where it says it went and the room it had there.
func TestAPlatformPlacesOverlaysPastTheWindow(t *testing.T) {
	var positions []OverlayPosition
	h := newHost(t, Size{Width: 320, Height: 480}, beyondApp(&positions))
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea, Index: driver.OverlayPlacedByPlatform,
		Size: Size{Width: 1920, Height: 1080}})
	h.commit()
	h.drain()
	menu := h.find("menu")
	below := Bounds{Origin: Point{X: 120, Y: 460}, Size: Size{Width: 360, Height: 200}}
	if got := menu.frame; got != below {
		t.Fatalf("the menu is at %v, want %v", got, below)
	}
	p := menu.sentProps()
	box := Bounds{Origin: Point{X: 120, Y: 420}, Size: Size{Width: 360, Height: 40}}
	if !p.BeyondWindow || p.OverlayAnchor != box || p.OverlaySide != driver.OverlaySideBottom {
		t.Fatalf("props %+v, want the menu past the window below %v", p, box)
	}
	if n := len(positions); n == 0 || positions[n-1].Available != (Size{Width: 1904, Height: 1064}) {
		t.Fatalf("positions %+v, want the display's room less the margin", positions)
	}

	// The platform flipped it above the trigger to keep it on screen.
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayPlaced, ID: menu.id, Point: Point{X: 120, Y: 220},
		Index: driver.OverlaySideTop, Size: Size{Width: 360, Height: 200}})
	h.commit()
	h.drain()
	if got := menu.frame.Origin; got != (Point{X: 120, Y: 220}) {
		t.Fatalf("the menu is at %v, want where the platform put it", got)
	}
	if n := len(positions); n == 0 || positions[n-1].Placement != PlaceTop {
		t.Fatalf("positions %+v, want the side the platform put it on", positions)
	}
	if got := menu.sentProps().OverlaySide; got != driver.OverlaySideTop {
		t.Fatalf("the side sent is %d, want the platform's", got)
	}

	// The screen had room for only 120 points of it there: it is laid out
	// in that room.
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayPlaced, ID: menu.id, Point: Point{X: 120, Y: 300},
		Index: driver.OverlaySideTop, Size: Size{Width: 360, Height: 120}})
	h.commit()
	h.drain()
	if n := len(positions); n == 0 || positions[n-1].Available.Height != 120-16 {
		t.Fatalf("positions %+v, want the room the platform had, less the margin", positions)
	}

	// Elsewhere it is ignored.
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea, Index: driver.OverlayArea,
		Size: Size{Width: 1920, Height: 1080}})
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayPlaced, ID: menu.id, Point: Point{X: 5, Y: 5},
		Index: driver.OverlaySideTop, Size: Size{Width: 360, Height: 200}})
	h.commit()
	if got := menu.frame.Origin; got != (Point{X: 120, Y: 460}) {
		t.Fatalf("placed in the area the menu is at %v, want below its trigger", got)
	}
}

// The root view reaches its overlays past the window, so a press there
// finds them.
func TestTheRootReachesItsOverlaysPastTheWindow(t *testing.T) {
	var positions []OverlayPosition
	h := newHost(t, Size{Width: 320, Height: 480}, beyondApp(&positions))
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea, Index: driver.OverlayArea,
		Point: Point{X: -100, Y: -50}, Size: Size{Width: 1280, Height: 800}})
	h.commit()
	root := h.tree.view
	if got, want := root.sent.overflow, (Bounds{Size: Size{Width: 480, Height: 660}}); got != want {
		t.Fatalf("the root's overflow is %v, want %v", got, want)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea})
	h.commit()
	if got := root.sent.overflow; got.Size.Height > 480 {
		t.Fatalf("back in the window the root's overflow is %v", got)
	}
}

func TestOverlayRoomChangeRecomputesRootOverflow(t *testing.T) {
	h := newHost(t, Size{Width: 200, Height: 200}, func(cx *Scope) Node {
		return View{
			Style: Style{Width: Pt(200), Height: Pt(200)},
			Children: []Node{
				View{Style: Style{Width: Pt(320), Height: Pt(100)}},
			},
		}
	})
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventOverlayArea, Index: driver.OverlayArea,
		Point: Point{X: -100, Y: -50}, Size: Size{Width: 1280, Height: 800}})
	// Must send the root view's overflow area on this commit rather than
	// leaving it for checkCommit to flag as a missed ItemOverflow.
	h.commit()
	if got, want := h.tree.view.sent.overflow, (Bounds{Size: Size{Width: 320, Height: 200}}); got != want {
		t.Fatalf("root overflow after EventOverlayArea = %v, want %v", got, want)
	}
}
