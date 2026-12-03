package base

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// PopupPosition is where an anchored popup (Popover, HoverCard, Tooltip)
// went against its anchor.
type PopupPosition struct {
	// Side and Align are the side of the anchor it took, the other one
	// when only that had room, and where along it it ended up.
	Side  core.Placement
	Align core.Align
	// Bounds is its frame in its host, Anchor the anchor's size, and
	// Available the room on its side inside the safe area less its
	// margin.
	Bounds    core.Bounds
	Anchor    core.Size
	Available core.Size
	// TransformOrigin is the point of the popup nearest the anchor's
	// middle, in the popup, for a transition that grows it from there.
	TransformOrigin core.Point
	// ArrowOffset is where the arrow (ArrowRef) starts along the popup's
	// side facing the anchor, centered on the anchor, and ArrowClamped
	// whether ArrowPadding kept it off the popup's corners instead.
	ArrowOffset  core.Points
	ArrowClamped bool
	// AnchorHidden reports an anchor gone, out of the window or
	// scrolled out of sight, which closes the popup.
	AnchorHidden bool
}

// states are the part states the popup's view shows of p: side-top,
// side-bottom, side-left or side-right, and align-start, align-center or
// align-end.
func (p PopupPosition) states() []string {
	side := map[core.Placement]string{core.PlaceTop: "side-top", core.PlaceBottom: "side-bottom",
		core.PlaceLeft: "side-left", core.PlaceRight: "side-right"}[p.Side]
	if side == "" {
		return nil
	}
	align := map[core.Align]string{core.AlignStart: "align-start", core.AlignEnd: "align-end"}[p.Align]
	if align == "" {
		align = "align-center"
	}
	return []string{side, align}
}

// anchoring is how an anchored popup reads where it went: the alignment
// it asked for and its arrow.
type anchoring struct {
	align        core.Align
	arrow        *core.Ref
	arrowPadding core.Points
	rtl          bool
}

// position is where the popup went, p.
func (a anchoring) position(p core.OverlayPosition) PopupPosition {
	out := PopupPosition{Side: p.Placement, Align: a.align, Bounds: p.Bounds, Anchor: p.Anchor.Size,
		Available: p.Available, AnchorHidden: p.AnchorHidden}
	if out.Align == 0 {
		out.Align = core.AlignCenter
	}
	box, anchor := p.Bounds, p.Anchor
	vertical := p.Placement == core.PlaceLeft || p.Placement == core.PlaceRight
	// Along the side: where the popup and the anchor start and how long.
	at, length, start, size := box.Origin.X, box.Size.Width, anchor.Origin.X, anchor.Size.Width
	if vertical {
		at, length, start, size = box.Origin.Y, box.Size.Height, anchor.Origin.Y, anchor.Size.Height
	}
	near := func(x, y core.Points) bool { return math.Abs(float64(x-y)) < 0.5 }
	switch {
	case near(at+length/2, start+size/2):
		out.Align = core.AlignCenter
	case near(at, start):
		out.Align = core.AlignStart
		if a.rtl && !vertical {
			out.Align = core.AlignEnd
		}
	case near(at+length, start+size):
		out.Align = core.AlignEnd
		if a.rtl && !vertical {
			out.Align = core.AlignStart
		}
	}
	middle := max(min(start+size/2-at, length), 0)
	switch p.Placement {
	case core.PlaceTop:
		out.TransformOrigin = core.Point{X: middle, Y: box.Size.Height}
	case core.PlaceLeft:
		out.TransformOrigin = core.Point{X: box.Size.Width, Y: middle}
	case core.PlaceRight:
		out.TransformOrigin = core.Point{Y: middle}
	default:
		out.TransformOrigin = core.Point{X: middle}
	}
	var arrow core.Points
	if a.arrow != nil {
		if b, ok := a.arrow.Bounds(); ok {
			arrow = b.Size.Width
			if vertical {
				arrow = b.Size.Height
			}
		}
	}
	offset := start + size/2 - at - arrow/2
	lo, hi := a.arrowPadding, length-a.arrowPadding-arrow
	if hi < lo {
		hi = lo
	}
	out.ArrowOffset = max(min(offset, hi), lo)
	out.ArrowClamped = !near(out.ArrowOffset, offset)
	return out
}

// hoverIntent opens a popup once the pointer rested on its trigger or
// the focus came to it for the open delay, keeps it while the pointer or
// the focus is on the trigger or the popup, and closes it the close delay
// after both left, as a HoverCard and a Popover that opens on hover do.
type hoverIntent struct {
	cx                    *core.Scope
	st                    *popup
	openDelay, closeDelay time.Duration
	// Where the pointer and the focus are, read only by the timer.
	onTrigger, onPopup, focused bool
	// pending is the one open or close waiting: a new one replaces it.
	pending func() bool
	// pressed: a press opened it, which only a press or a dismissal closes.
	pressed bool
}

func newHoverIntent(cx *core.Scope, st *popup, openDelay, closeDelay time.Duration) *hoverIntent {
	if openDelay == 0 {
		openDelay = hoverOpenDelay
	}
	if closeDelay == 0 {
		closeDelay = hoverCloseDelay
	}
	h := &hoverIntent{cx: cx, st: st, openDelay: openDelay, closeDelay: closeDelay}
	cx.Cleanup(h.stop)
	cx.Effect(func() {
		if !st.open() {
			h.pressed = false
		}
	})
	return h
}

func (h *hoverIntent) holds() bool { return h.onTrigger || h.onPopup || h.focused }

func (h *hoverIntent) stop() {
	if h.pending != nil {
		h.pending()
		h.pending = nil
	}
}

// after opens or closes the popup for r after its delay.
func (h *hoverIntent) after(open bool, r Reason) {
	h.stop()
	if core.Untracked(h.cx, h.st.open) == open || !open && h.pressed {
		return
	}
	delay := h.closeDelay
	if open {
		delay = h.openDelay
	}
	if delay == HoverNever {
		return
	}
	fire := func() {
		h.pending = nil
		if open || !h.holds() {
			h.st.set(open, r)
		}
	}
	if delay < 0 {
		fire()
		return
	}
	h.pending = h.cx.AfterFunc(delay, fire)
}

// press opens or closes the popup for a press on its trigger.
func (h *hoverIntent) press() {
	h.stop()
	open := !core.Untracked(h.cx, h.st.open)
	h.st.set(open, ReasonTriggerPress)
	h.pressed = open
}

// leave closes the popup after its delay once nothing holds it.
func (h *hoverIntent) leave(r Reason) {
	if !h.holds() {
		h.after(false, r)
	}
}

func (h *hoverIntent) enterTrigger() {
	h.onTrigger = true
	h.after(true, ReasonHover)
}

func (h *hoverIntent) leaveTrigger() {
	h.onTrigger = false
	h.leave(ReasonHover)
}

func (h *hoverIntent) focus() {
	h.focused = true
	h.after(true, ReasonFocus)
}

func (h *hoverIntent) blur() {
	h.focused = false
	h.leave(ReasonFocus)
}

// enterPopup keeps a popup the pointer reached in time open.
func (h *hoverIntent) enterPopup() {
	h.onPopup = true
	if core.Untracked(h.cx, h.st.open) {
		h.stop()
	}
}

func (h *hoverIntent) leavePopup() {
	h.onPopup = false
	h.leave(ReasonHover)
}
