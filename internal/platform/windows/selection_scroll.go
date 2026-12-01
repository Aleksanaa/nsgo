//go:build windows

package windows

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// selectionAutoScroll belongs to one press. Keep its original view so an area
// around several scroll views follows the one where the drag began.
type selectionAutoScroll struct {
	source  *view
	point   driver.Point
	ticking bool
}

func (w *window) autoScrollSelection(p driver.Point) {
	s := w.selectionAutoScroll
	if s == nil {
		return
	}
	s.point = p
	if s.ticking {
		return
	}
	if v, _ := w.selectionScrollTarget(s.source, p, frameInterval); v == nil {
		return
	}
	s.ticking = true
	last := time.Now()
	w.onFrame(func(now time.Time) bool {
		sl := w.textSelection
		if w.destroying || w.selectionAutoScroll != s || sl == nil || !sl.Dragging {
			s.ticking = false
			return false
		}
		dt := min(now.Sub(last), 50*time.Millisecond)
		last = now
		if dt <= 0 {
			return true
		}
		v, to := w.selectionScrollTarget(s.source, s.point, dt)
		if v == nil {
			s.ticking = false
			return false
		}
		w.interruptScroll(v)
		if w.scrollTo(v, to) {
			w.showBar(v)
		}
		// The pointer stayed put, but the text underneath it moved.
		w.listSelection()
		sl.Model.Drag(sl, s.point)
		w.showSelection()
		return true
	})
}

// selectionScrollTarget chooses the innermost ancestor that can move toward
// the pointer. A clipped inner view uses its visible port, and an exhausted
// one leaves an outer scroll view a chance to move at its own edge.
func (w *window) selectionScrollTarget(source *view, p driver.Point, dt time.Duration) (*view, driver.Point) {
	for v := source; v != nil; v = v.parent {
		if v.deleted || v.style.Hidden {
			return nil, driver.Point{}
		}
		if v.kind != driver.KindScroll || v.scroll.Behavior.NoScroll {
			continue
		}
		port, ok := w.selectionScrollPort(v)
		if !ok {
			continue
		}
		to := v.offset
		seconds := float32(dt.Seconds())
		if v.scroll.Horizontal || v.scroll.Zooms() {
			to.X += driver.Points(selectionEdgeSpeed(float32(p.X)-port.left, port.right-port.left) * seconds)
		}
		if !v.scroll.Horizontal || v.scroll.Zooms() {
			to.Y += driver.Points(selectionEdgeSpeed(float32(p.Y)-port.top, port.bottom-port.top) * seconds)
		}
		if to == v.offset {
			continue
		}
		to = v.clampOffset(to, false)
		if to != v.offset {
			return v, to
		}
	}
	return nil, driver.Point{}
}

// selectionScrollPort clips the viewport to the window and clipping ancestors.
// Its coordinates match the surface-space text boxes used by listSelection.
func (w *window) selectionScrollPort(v *view) (rectF, bool) {
	b, attached := w.surfaceBounds(v)
	if !attached {
		return rectF{}, false
	}
	r := rectF{float32(b.Origin.X), float32(b.Origin.Y), float32(b.Origin.X + b.Size.Width), float32(b.Origin.Y + b.Size.Height)}
	for a := v; a != nil; a = a.parent {
		if a.deleted || a.style.Hidden {
			return rectF{}, false
		}
		if a != v && a.parent != nil && a.kind != driver.KindScroll && !a.style.Clip {
			continue
		}
		b, _ := w.surfaceBounds(a)
		x, y, width, height, _ := a.style.ClipBox(b.Size)
		left, top := float32(b.Origin.X)+float32(x), float32(b.Origin.Y)+float32(y)
		r = r.intersect(rectF{left, top, left + float32(width), top + float32(height)})
	}
	return r, !r.empty()
}

// selectionEdgeSpeed follows the editor's edge-scroll shape: a 16-point band,
// increasing from 12 to 64 points per 16 ms tick, expressed per second so it
// follows the native frame clock independently of the display's refresh rate.
func selectionEdgeSpeed(at, length float32) float32 {
	if length <= 0 {
		return 0
	}
	inner := min(float32(16), length/4)
	past, direction := inner-at, float32(-1)
	if at > length-inner {
		past, direction = at-(length-inner), 1
	} else if at >= inner {
		return 0
	}
	return direction * (12 + min(past/(inner+80), 1)*52) * (1000 / 16.0)
}
