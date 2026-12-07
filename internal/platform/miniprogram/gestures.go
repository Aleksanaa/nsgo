package miniprogram

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A mini game reports raw touches on the whole screen, and nothing recognizes them as a mini program's render layer does. screenInput does it in Go: it hands every touch to the mounter's touch handling (pans, pinches, EventTouch), recognizes taps, long presses and presses going in and out on the views under the finger, and scrolls scroll views as the finger drags them, gliding on with inertia when it lets go and springing back from past an edge. It is plain Go over the mounter, so tests drive it with touches and times.

const (
	// pressSlop is how far a finger moves before it is a drag, no longer a press.
	pressSlop = 10
	// longPressDelay is how long a finger stays down for a long press.
	longPressDelay = 500 * time.Millisecond
	// scrollDecay is how much of a fling's speed is kept per millisecond, as iOS's normal deceleration.
	scrollDecay = 0.998
	// scrollRest is the speed, in points per second, a fling stops below.
	scrollRest = 20
	// scrollReturn is how long a scroll view takes to come back from past its edge, or to scroll where the app asked with animation.
	scrollReturn = 300 * time.Millisecond
	// refreshPull is how far past its top a refreshable scroll view is pulled for a refresh, and refreshHold how far open it is held while the app refreshes.
	refreshPull = 64
	refreshHold = 48
)

type screenInput struct {
	m   *mounter
	seq int
	// press is the finger being recognized as a press, nil for none.
	press *pressing
	// drag is the finger scrolling a scroll view, nil for none.
	drag *scrollDrag
	// moving are the scroll views gliding, springing back or scrolling to where the app asked.
	moving map[*view]*scrollMotion
	// tapField, when set, is told of a tap on a text field: the keyboard's seam.
	tapField func(v *view)
	// changed are the scroll views whose content size, frame or refreshing changed, brought to rest at the next frame.
	changed map[*view]bool
}

type pressing struct {
	finger    int
	start, at driver.Point
	began     time.Duration
	// tap, inOut and long take the press, its going in and out and its long press: the nearest of the views under the finger that ask for each.
	tap, inOut, long *view
	// field is the text field under the finger.
	field             *view
	pressedIn, longed bool
}

type scrollDrag struct {
	finger int
	view   *view
	// candidates are the scroll views under the finger, innermost first, until a drag picks one.
	candidates []*view
	start      driver.Point
	from       driver.Point
	dragging   bool
}

type scrollMotion struct {
	// velocity is the glide's, in points per second; to and from, with start and dur, a timed move's.
	velocity driver.Point
	timed    bool
	from, to driver.Point
	start    time.Duration
	dur      time.Duration
	last     time.Duration
	// settle reports EventScrollEnd when the motion ends.
	settle bool
}

func newScreenInput(m *mounter) *screenInput {
	return &screenInput{m: m, moving: map[*view]*scrollMotion{}, changed: map[*view]bool{}}
}

// touch handles a raw touch event: phase, the fingers that changed and every finger still down, at now.
func (in *screenInput) touch(phase driver.GesturePhase, changed, all []finger, now time.Duration) {
	m := in.m
	if len(changed) == 0 {
		return
	}
	in.seq++
	target := m.root
	if phase == driver.GestureBegan {
		if h := m.hitAt(changed[0].page); h != nil {
			target = h.id
		}
	}
	switch phase {
	case driver.GestureBegan:
		m.touch(target, in.seq, phase, changed, all, now)
		in.began(changed, all, now)
	case driver.GestureChanged:
		m.touch(target, in.seq, phase, changed, all, now)
		in.moved(changed)
	default:
		// Before the mounter forgets the fingers, whose samples give a glide its speed.
		in.ended(phase, changed, now)
		m.touch(target, in.seq, phase, changed, all, now)
	}
	m.flush()
}

func (in *screenInput) began(changed, all []finger, now time.Duration) {
	m := in.m
	if len(all) > 1 || len(changed) > 1 {
		// A second finger is no press and no scroll.
		in.cancelPress()
		in.endDrag(now)
		return
	}
	f := changed[0]
	hit := m.hitAt(f.page)
	if hit == nil {
		return
	}
	p := &pressing{finger: f.id, start: f.page, at: f.page, began: now,
		tap: m.nearest(hit, driver.EventPress), inOut: m.nearest(hit, driver.EventPressDown, driver.EventPressUp),
		long: m.nearest(hit, driver.EventLongPress)}
	for v := hit; v != nil && v.kind != driver.KindModal; v = v.parent {
		if p.long == nil && isSelectionTrigger(v) {
			p.long = v
		}
		if p.field == nil && v.kind == driver.KindInput && !v.inputDisabled {
			p.field = v
		}
	}
	in.press = p
	if p.inOut != nil {
		p.pressedIn = true
		m.press(p.inOut.id, driver.EventPressDown, f.page)
	}
	if p.long != nil {
		m.startTicking()
	}
	var scrolls []*view
	for v := hit; v != nil; v = v.parent {
		if v.kind == driver.KindScroll && !v.scrollBehavior.NoScroll && v.props.PointerEvents != driver.PointerEventsNone {
			scrolls = append(scrolls, v)
		}
		if v.kind == driver.KindModal {
			break
		}
	}
	if len(scrolls) > 0 {
		in.drag = &scrollDrag{finger: f.id, candidates: scrolls, start: f.page}
		// A finger on a gliding view stops it.
		for _, v := range scrolls {
			if mv := in.moving[v]; mv != nil && !mv.timed {
				delete(in.moving, v)
			}
		}
	}
}

func (in *screenInput) moved(changed []finger) {
	for _, f := range changed {
		if p := in.press; p != nil && p.finger == f.id {
			p.at = f.page
			if math.Hypot(float64(f.page.X-p.start.X), float64(f.page.Y-p.start.Y)) > pressSlop || in.panning(f.id) {
				in.cancelPress()
			}
		}
		if d := in.drag; d != nil && d.finger == f.id {
			in.dragTo(d, f.page)
		}
	}
}

func (in *screenInput) ended(phase driver.GesturePhase, changed []finger, now time.Duration) {
	m := in.m
	for _, f := range changed {
		if p := in.press; p != nil && p.finger == f.id {
			in.press = nil
			if p.pressedIn {
				m.press(p.inOut.id, driver.EventPressUp, f.page)
			}
			if phase == driver.GestureEnded && !p.longed {
				if p.tap != nil {
					m.press(p.tap.id, driver.EventPress, f.page)
				}
				if p.field != nil && in.tapField != nil && m.view(p.field.id) == p.field {
					in.tapField(p.field)
				}
			}
		}
		if d := in.drag; d != nil && d.finger == f.id {
			in.endDrag(now)
		}
	}
}

// panning reports whether finger's pan has begun, which takes the drag from presses and scroll views.
func (in *screenInput) panning(finger int) bool {
	p := in.m.touches.pointer(finger)
	return p != nil && p.pan != nil && p.panState == 1
}

// capturing reports whether finger may still start a pan that keeps its drags, as a mini program's touchCapture does.
func (in *screenInput) capturing(finger int) bool {
	p := in.m.touches.pointer(finger)
	if p == nil || p.pan == nil || p.panState < 0 {
		return false
	}
	pa := p.pan.props.PanActivation
	return p.panState == 1 || pa.FailOffsetY == 0 && pa.ActiveOffsetX == 0
}

// cancelPress gives up the press under way: it went out, and no tap or long press follows.
func (in *screenInput) cancelPress() {
	p := in.press
	if p == nil {
		return
	}
	in.press = nil
	if p.pressedIn {
		in.m.press(p.inOut.id, driver.EventPressUp, p.at)
	}
}

// dragTo scrolls the drag's scroll view for the finger at page, picking the innermost that scrolls along the drag once it passes pressSlop.
func (in *screenInput) dragTo(d *scrollDrag, page driver.Point) {
	m := in.m
	dx, dy := float64(page.X-d.start.X), float64(page.Y-d.start.Y)
	if !d.dragging {
		if math.Hypot(dx, dy) <= pressSlop || in.capturing(d.finger) {
			return
		}
		horizontal := math.Abs(dx) > math.Abs(dy)
		for _, v := range d.candidates {
			if m.view(v.id) == v && v.horizontal == horizontal {
				d.view = v
				break
			}
		}
		if d.view == nil {
			in.drag = nil
			return
		}
		d.dragging = true
		d.from = d.view.offset
		delete(in.moving, d.view)
		in.cancelPress()
		m.scrollPhase(d.view.id, driver.EventScrollDragStart)
	}
	v := d.view
	if m.view(v.id) != v {
		in.drag = nil
		return
	}
	to := v.offset
	if v.horizontal {
		to.X = driver.Points(in.rubber(v, float64(d.from.X)-dx, true))
	} else {
		to.Y = driver.Points(in.rubber(v, float64(d.from.Y)-dy, false))
	}
	if to != v.offset {
		m.scrolled(v.id, to)
	}
}

// endDrag lets the drag's scroll view go at now: it glides on at the finger's speed, pages or springs back.
func (in *screenInput) endDrag(now time.Duration) {
	d := in.drag
	in.drag = nil
	if d == nil || !d.dragging || in.m.view(d.view.id) != d.view {
		return
	}
	m, v := in.m, d.view
	m.scrollPhase(v.id, driver.EventScrollDragEnd)
	var vel driver.Point
	if p := m.touches.pointer(d.finger); p != nil {
		vx, vy := velocity(p.samples)
		vel = driver.Point{X: driver.Points(-vx), Y: driver.Points(-vy)}
	}
	if v.horizontal {
		vel.Y = 0
	} else {
		vel.X = 0
	}
	if v.refreshable && !v.horizontal && !v.refreshing && v.offset.Y <= -refreshPull {
		// Pulled far enough to refresh: the app is told, and holds the view open by reporting it refreshing.
		m.send(v, driver.Event{Kind: driver.EventRefresh})
		vel = driver.Point{}
	}
	if v.scrollBehavior.Paging {
		in.moveTo(v, in.page(v, vel), now)
		return
	}
	if math.Hypot(float64(vel.X), float64(vel.Y)) < scrollRest {
		if to := in.rest(v, v.offset); to != v.offset {
			in.moveTo(v, to, now)
			return
		}
		m.scrollPhase(v.id, driver.EventScrollEnd)
		return
	}
	in.moving[v] = &scrollMotion{velocity: vel, last: now, settle: true}
	m.startTicking()
}

// scrollChanged takes a scroll view whose content size, frame or refreshing changed, which the next frame brings to rest.
func (in *screenInput) scrollChanged(v *view) {
	in.changed[v] = true
	in.m.startTicking()
}

// settle brings the scroll views whose scrolling changed to rest at now, as a render layer clamps a scroll view's offset when its content shrinks: one the finger holds or that glides is left to come to rest by itself, a move the app asked for kept within the new scrolling, a view refreshing or done refreshing opened or closed over scrollReturn, and any other put back within its scrolling at once.
func (in *screenInput) settle(now time.Duration) {
	m := in.m
	for v := range in.changed {
		delete(in.changed, v)
		if m.view(v.id) != v || in.drag != nil && in.drag.view == v {
			continue
		}
		hold := v.refreshing && !v.horizontal
		if mv := in.moving[v]; mv != nil {
			if !mv.timed {
				continue
			}
			to := in.rest(v, mv.to)
			if hold && v.offset.Y < 0 {
				to.Y = -refreshHold
			}
			if to != mv.to {
				if mv.start >= 0 {
					mv.from, mv.start = v.offset, now
				}
				mv.to = to
			}
			continue
		}
		to := in.rest(v, v.offset)
		if hold && v.offset.Y <= 0 {
			to.Y = -refreshHold
		}
		switch {
		case to == v.offset:
		case v.offset.Y < 0 || to.Y < 0:
			in.moveTo(v, to, now)
		default:
			m.scrolled(v.id, to)
		}
	}
}

// scrollTo takes a scroll the app asked for, applied at the next frame.
func (in *screenInput) scrollTo(v *view, to driver.Point, animated bool) {
	to = in.clamp(v, to)
	if animated && !in.m.reduce {
		in.moving[v] = &scrollMotion{timed: true, to: to, start: -1, dur: scrollReturn}
	} else {
		in.moving[v] = &scrollMotion{timed: true, to: to, start: -1}
	}
	in.m.startTicking()
}

// scrollBy moves v by d at once, unclamped, carrying the finger's drag, a glide or a timed move along, so content the engine anchors stays under the finger; the view comes back within its scrolling as when its content changes.
func (in *screenInput) scrollBy(v *view, d driver.Point) {
	if dr := in.drag; dr != nil && dr.dragging && dr.view == v {
		dr.from.X += d.X
		dr.from.Y += d.Y
	}
	if mv := in.moving[v]; mv != nil && mv.timed {
		mv.to.X += d.X
		mv.to.Y += d.Y
		if mv.start >= 0 {
			mv.from.X += d.X
			mv.from.Y += d.Y
		}
	}
	in.m.scrolled(v.id, driver.Point{X: v.offset.X + d.X, Y: v.offset.Y + d.Y})
	in.scrollChanged(v)
}

// moveTo moves v to to over scrollReturn from now.
func (in *screenInput) moveTo(v *view, to driver.Point, now time.Duration) {
	in.moving[v] = &scrollMotion{timed: true, from: v.offset, to: to, start: now, dur: scrollReturn, settle: true}
	in.m.startTicking()
}

// step moves on what moves by itself at now: the long press under way and the scroll views in motion. It reports whether it needs another frame.
func (in *screenInput) step(now time.Duration) bool {
	m := in.m
	more := false
	in.settle(now)
	if p := in.press; p != nil && p.long != nil && !p.longed {
		if now-p.began >= longPressDelay {
			p.longed = true
			if p.pressedIn {
				p.pressedIn = false
				m.press(p.inOut.id, driver.EventPressUp, p.at)
			}
			if m.view(p.long.id) == p.long {
				m.press(p.long.id, driver.EventLongPress, p.at)
			}
		} else {
			more = true
		}
	}
	for v, mv := range in.moving {
		if m.view(v.id) != v {
			delete(in.moving, v)
			continue
		}
		if in.stepMotion(v, mv, now) {
			more = true
			continue
		}
		delete(in.moving, v)
		if mv.settle {
			m.scrollPhase(v.id, driver.EventScrollEnd)
		}
	}
	m.flush()
	return more
}

// stepMotion moves v at now, reporting whether it moves on.
func (in *screenInput) stepMotion(v *view, mv *scrollMotion, now time.Duration) bool {
	m := in.m
	if mv.timed {
		if mv.start < 0 {
			mv.start, mv.from = now, v.offset
		}
		t := 1.0
		if mv.dur > 0 {
			t = math.Min(float64(now-mv.start)/float64(mv.dur), 1)
		}
		e := driver.EaseInOut.At(t)
		if mv.dur > 0 && mv.settle {
			e = driver.EaseOut.At(t)
		}
		to := driver.Point{X: mv.from.X + driver.Points(e)*(mv.to.X-mv.from.X), Y: mv.from.Y + driver.Points(e)*(mv.to.Y-mv.from.Y)}
		if to != v.offset {
			m.scrolled(v.id, to)
		}
		return t < 1
	}
	dt := now - mv.last
	mv.last = now
	if dt <= 0 {
		return true
	}
	ms := float64(dt) / float64(time.Millisecond)
	keep := math.Pow(scrollDecay, ms)
	to := v.offset
	to.X += driver.Points(float64(mv.velocity.X) * dt.Seconds())
	to.Y += driver.Points(float64(mv.velocity.Y) * dt.Seconds())
	mv.velocity.X = driver.Points(float64(mv.velocity.X) * keep)
	mv.velocity.Y = driver.Points(float64(mv.velocity.Y) * keep)
	inside := in.rest(v, to)
	if inside != to {
		if v.scrollBehavior.NoBounces {
			to = inside
			mv.velocity = driver.Point{}
		} else {
			// Past the edge the glide is held back hard, then springs back.
			past := math.Hypot(float64(to.X-inside.X), float64(to.Y-inside.Y))
			hold := math.Pow(0.9, ms) / (1 + past/50)
			mv.velocity.X = driver.Points(float64(mv.velocity.X) * hold)
			mv.velocity.Y = driver.Points(float64(mv.velocity.Y) * hold)
		}
	}
	if to != v.offset {
		m.scrolled(v.id, to)
	}
	if math.Hypot(float64(mv.velocity.X), float64(mv.velocity.Y)) >= scrollRest {
		return true
	}
	if back := in.rest(v, v.offset); back != v.offset {
		*mv = scrollMotion{timed: true, from: v.offset, to: back, start: now, dur: scrollReturn, settle: mv.settle}
		return true
	}
	return false
}

// limit is how far v scrolls along each axis.
func (in *screenInput) limit(v *view) driver.Point {
	b := v.border()
	w := v.frame.Size.Width - b.Left - b.Right
	h := v.frame.Size.Height - b.Top - b.Bottom
	return driver.Point{X: max(0, v.contentSize.Width-w), Y: max(0, v.contentSize.Height-h)}
}

// clamp returns to within v's scrolling.
func (in *screenInput) clamp(v *view, to driver.Point) driver.Point {
	l := in.limit(v)
	return driver.Point{X: min(max(to.X, 0), l.X), Y: min(max(to.Y, 0), l.Y)}
}

// rest returns where v comes to rest from to: within its scrolling, or held open above its top while it refreshes.
func (in *screenInput) rest(v *view, to driver.Point) driver.Point {
	r := in.clamp(v, to)
	if v.refreshing && !v.horizontal && to.Y < 0 {
		r.Y = -refreshHold
	}
	return r
}

// rubber returns where a drag to offset puts v along one axis: as far within its scrolling, and less and less past an edge, as iOS's rubber band; not past it for a view that does not bounce.
func (in *screenInput) rubber(v *view, offset float64, horizontal bool) float64 {
	l := in.limit(v)
	end, size := float64(l.Y), float64(v.frame.Size.Height)
	if horizontal {
		end, size = float64(l.X), float64(v.frame.Size.Width)
	}
	if v.scrollBehavior.NoBounces || size <= 0 {
		return math.Min(math.Max(offset, 0), end)
	}
	band := func(past float64) float64 { return (1 - 1/(past*0.55/size+1)) * size }
	switch {
	case offset < 0:
		return -band(-offset)
	case offset > end:
		return end + band(offset-end)
	}
	return offset
}

// page is the page a paging scroll view settles on, let go at its offset with vel: the nearest, or the next one along a fling.
func (in *screenInput) page(v *view, vel driver.Point) driver.Point {
	b := v.border()
	size := driver.Size{Width: v.frame.Size.Width - b.Left - b.Right, Height: v.frame.Size.Height - b.Top - b.Bottom}
	snap := func(offset, speed, page driver.Points) driver.Points {
		if page <= 0 {
			return offset
		}
		n := math.Round(float64(offset / page))
		if speed > 300 {
			n = math.Floor(float64(offset/page)) + 1
		} else if speed < -300 {
			n = math.Ceil(float64(offset/page)) - 1
		}
		return driver.Points(n) * page
	}
	to := v.offset
	if v.horizontal {
		to.X = snap(v.offset.X, vel.X, size.Width)
	} else {
		to.Y = snap(v.offset.Y, vel.Y, size.Height)
	}
	return in.clamp(v, to)
}
