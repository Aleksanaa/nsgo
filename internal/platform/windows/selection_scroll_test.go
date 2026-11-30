//go:build windows

package windows

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func selectionScrollFixture() (*window, *view, *view) {
	root := &view{id: 1, frame: driver.Bounds{Size: driver.Size{Width: 400, Height: 300}}}
	sc := &view{id: 2, kind: driver.KindScroll, parent: root,
		frame: driver.Bounds{Origin: driver.Point{X: 20, Y: 30}, Size: driver.Size{Width: 200, Height: 120}},
		size:  driver.Size{Width: 200, Height: 800}, offset: driver.Point{Y: 200}}
	text := &view{id: 3, kind: driver.KindText, parent: sc}
	root.children, sc.children = []*view{sc}, []*view{text}
	return &window{root: 1, views: []*view{nil, root, sc, text}}, sc, text
}

func TestSelectionScrollTarget(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    driver.Point
		down bool
	}{
		{"top band", driver.Point{X: 100, Y: 31}, false},
		{"above", driver.Point{X: 100, Y: 10}, false},
		{"bottom band", driver.Point{X: 100, Y: 149}, true},
		{"below", driver.Point{X: 100, Y: 170}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, sc, text := selectionScrollFixture()
			v, to := w.selectionScrollTarget(text, tc.p, 16*time.Millisecond)
			if v != sc || (tc.down && to.Y <= sc.offset.Y) || (!tc.down && to.Y >= sc.offset.Y) || to.X != 0 {
				t.Fatalf("target = %p %v, want scroll %p moving down=%v from %v", v, to, sc, tc.down, sc.offset)
			}
			_, twice := w.selectionScrollTarget(text, tc.p, 32*time.Millisecond)
			if !closeTo(float64(twice.Y-sc.offset.Y), float64(2*(to.Y-sc.offset.Y))) {
				t.Errorf("32 ms moved %g, want twice 16 ms's %g", twice.Y-sc.offset.Y, to.Y-sc.offset.Y)
			}
		})
	}
	t.Run("interior and limits", func(t *testing.T) {
		w, sc, text := selectionScrollFixture()
		if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 90}, frameInterval); v != nil {
			t.Error("pointer in the middle starts scrolling")
		}
		sc.offset.Y = -100 // A touch pull must not start edge scrolling in the middle.
		if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 90}, frameInterval); v != nil {
			t.Error("interior pointer settles an overscrolled view")
		}
		sc.offset.Y = 1
		if v, to := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 0}, frameInterval); v != sc || to.Y != 0 {
			t.Fatalf("top clamp = %p %v, want scroll at zero", v, to)
		}
		sc.offset.Y = 0
		if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 0}, frameInterval); v != nil {
			t.Error("exhausted scroll keeps ticking")
		}
		sc.offset = sc.clampOffset(driver.Point{Y: 10000}, false)
		if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 200}, frameInterval); v != nil {
			t.Error("bottom limit keeps ticking")
		}
	})
	t.Run("insets and horizontal axis", func(t *testing.T) {
		w, sc, text := selectionScrollFixture()
		sc.scroll.Behavior.ContentInset.Top = 12
		sc.offset.Y = 0
		if v, to := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 0}, frameInterval); v != sc || to.Y != -12 {
			t.Fatalf("inset clamp = %p %v, want -12", v, to)
		}
		sc.scroll.Horizontal = true
		sc.scroll.Behavior.ContentInset = driver.Edges{}
		sc.size, sc.offset = driver.Size{Width: 800, Height: 120}, driver.Point{X: 200}
		for _, x := range []driver.Points{0, 240} {
			v, to := w.selectionScrollTarget(text, driver.Point{X: x, Y: 90}, frameInterval)
			if v != sc || to.Y != 0 || (x == 0 && to.X >= 200) || (x > 0 && to.X <= 200) {
				t.Errorf("horizontal pointer x=%g: target %p %v", x, v, to)
			}
		}
	})
	for _, state := range []string{"disabled", "hidden", "deleted", "detached"} {
		t.Run(state, func(t *testing.T) {
			w, sc, text := selectionScrollFixture()
			switch state {
			case "disabled":
				sc.scroll.Behavior.NoScroll = true
			case "hidden":
				sc.parent.style.Hidden = true
			case "deleted":
				text.deleted = true
			case "detached":
				sc.parent = nil
			}
			if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 0}, frameInterval); v != nil {
				t.Errorf("%s selection still scrolls", state)
			}
		})
	}
}

func TestSelectionScrollNestedPort(t *testing.T) {
	w, outer, text := selectionScrollFixture()
	outer.frame.Size.Height, outer.offset.Y = 200, 100
	inner := &view{id: 4, kind: driver.KindScroll, parent: outer,
		frame: driver.Bounds{Origin: driver.Point{Y: 50}, Size: driver.Size{Width: 200, Height: 160}},
		size:  driver.Size{Width: 200, Height: 600}, offset: driver.Point{Y: 100}}
	outer.children, inner.children, text.parent = []*view{inner}, []*view{text}, inner
	w.views = append(w.views, inner)
	port, ok := w.selectionScrollPort(inner)
	if !ok || port != (rectF{20, 30, 220, 140}) {
		t.Fatalf("clipped inner viewport = %v, %v", port, ok)
	}
	p := driver.Point{X: 100, Y: 31}
	if v, to := w.selectionScrollTarget(text, p, frameInterval); v != inner || to.Y >= inner.offset.Y {
		t.Fatalf("inner selection target = %p %v, want inner %p moving up", v, to, inner)
	}
	inner.offset.Y = 0
	if v, to := w.selectionScrollTarget(text, p, frameInterval); v != outer || to.Y >= outer.offset.Y {
		t.Fatalf("exhausted inner target = %p %v, want outer %p moving up", v, to, outer)
	}
	// Exhausting an inner view alone must not scroll an outer view whose
	// own visible edge the pointer has not reached.
	inner.frame.Origin.Y = 180
	if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 111}, frameInterval); v != nil {
		t.Errorf("inner top inside the outer viewport scrolls %p", v)
	}
}

func TestSelectionScrollClippedPort(t *testing.T) {
	w, sc, text := selectionScrollFixture()
	clip := &view{id: 4, parent: w.views[1], style: driver.ViewStyle{Clip: true, BorderWidth: 4},
		frame: driver.Bounds{Origin: driver.Point{X: 20, Y: 40}, Size: driver.Size{Width: 160, Height: 100}}}
	w.views[1].children = []*view{clip}
	clip.children, sc.parent = []*view{sc}, clip
	sc.frame = driver.Bounds{Origin: driver.Point{X: -20, Y: -30}, Size: driver.Size{Width: 200, Height: 200}}
	w.views = append(w.views, clip)
	port, ok := w.selectionScrollPort(sc)
	if !ok || port != (rectF{24, 44, 176, 136}) {
		t.Fatalf("clipped padding box = %v, %v", port, ok)
	}
	if v, to := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 45}, frameInterval); v != sc || to.Y >= sc.offset.Y {
		t.Errorf("visible clipping edge did not scroll up: %p %v", v, to)
	}
	clip.frame.Size.Height = 0
	if v, _ := w.selectionScrollTarget(text, driver.Point{X: 100, Y: 45}, frameInterval); v != nil {
		t.Error("invisible viewport still scrolls")
	}
}

func TestSelectionEdgeSpeed(t *testing.T) {
	if selectionEdgeSpeed(50, 100) != 0 || selectionEdgeSpeed(0, 0) != 0 || selectionEdgeSpeed(0, -1) != 0 {
		t.Error("interior or empty viewport has edge speed")
	}
	near, far := selectionEdgeSpeed(-1, 100), selectionEdgeSpeed(-1000, 100)
	if near >= 0 || far >= near || far != -4000 || selectionEdgeSpeed(101, 100) != -near {
		t.Errorf("edge ramp: near=%g far=%g opposite=%g", near, far, selectionEdgeSpeed(101, 100))
	}
}
