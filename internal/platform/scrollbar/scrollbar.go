// Package scrollbar is the scroll logic of the backends that keep scroll
// offsets of their own: where a scroll view's thumb is, whether a point is
// on its bar, and where dragging the thumb scrolls to; the offsets its
// content inset allows; and where a snapping view settles after a wheel
// or a thumb drag. The backends show a bar while its scroll view moves,
// while the pointer is over it, or while its thumb is dragged. macOS
// takes the motion too (motion.go): the rubber band, eased snaps, the
// indicator's geometry and fade, and trackpad events shown in step with
// the display.
package scrollbar

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	// Thickness is the thumb's, Inset its distance from the edge.
	Thickness driver.Points = 6
	Inset     driver.Points = 3
	// MinLength is the shortest a thumb gets on long content.
	MinLength driver.Points = 24
	// Grab is the widest the strip along the edge where a press takes the bar gets (GrabWidth).
	Grab driver.Points = 12
)

// Bar is a scroll view's scroll bar.
type Bar struct {
	Horizontal bool
	// RTL places a vertical scroll bar on the left edge instead of the right.
	RTL bool
	// Frame is the scroll view's size, Content its content's and Offset
	// how far the content is scrolled.
	Frame, Content driver.Size
	Offset         driver.Point
	// Inset is the content inset, which scrolls as part of the content.
	Inset driver.Edges
	// VirtualTotal, when greater than 0, maps the bar onto the logical
	// content length [0, VirtualTotal] with Offset 0 at VirtualOrigin.
	// While HasVirtualAt is set (an active thumb drag), the bar shows
	// VirtualAt instead of VirtualOrigin + Offset.
	VirtualTotal  float64
	VirtualOrigin float64
	VirtualAt     float64
	HasVirtualAt  bool
}

// along returns the bar's lengths along its axis: the view's, the
// content's, the offset and the thumb's.
func (b Bar) along() (frame, content, offset, thumb driver.Points) {
	frame, content, offset = b.Frame.Height, b.Content.Height+b.Inset.Top+b.Inset.Bottom, b.Offset.Y+b.Inset.Top
	if b.Horizontal {
		frame, content, offset = b.Frame.Width, b.Content.Width+b.Inset.Left+b.Inset.Right, b.Offset.X+b.Inset.Left
	}
	if content <= frame || frame <= 0 {
		return frame, content, offset, 0
	}
	return frame, content, offset, min(max(frame*frame/content, MinLength), frame)
}

// virtualAlong returns the bar's lengths in float64 for a virtual range:
// frame, total logical length, logical offset, and edge overscroll.
func (b Bar) virtualAlong() (frame, total, logical, over float64) {
	inStart, inEnd := b.Inset.Top, b.Inset.Bottom
	f, c, off := b.Frame.Height, b.Content.Height, b.Offset.Y
	if b.Horizontal {
		inStart, inEnd = b.Inset.Left, b.Inset.Right
		f, c, off = b.Frame.Width, b.Content.Width, b.Offset.X
	}
	frame = float64(f)
	content := float64(c + inStart + inEnd)
	offset := float64(off + inStart)
	total = b.VirtualTotal + float64(inStart+inEnd)
	if b.HasVirtualAt {
		logical = b.VirtualAt + float64(inStart)
		return frame, total, logical, 0
	}
	logical = b.VirtualOrigin + offset
	if b.VirtualOrigin <= 0 && offset < 0 {
		over = -offset
	} else if b.VirtualOrigin+content >= total-0.5 && offset > content-frame {
		over = offset - (content - frame)
	}
	return frame, total, logical, over
}

// Thumb returns the thumb's rectangle in the scroll view, or false when
// the content fits and there is nothing to scroll.
func (b Bar) Thumb() (driver.Bounds, bool) {
	var at, length driver.Points
	if b.VirtualTotal > 0 {
		frame, total, logical, _ := b.virtualAlong()
		if total <= frame || frame <= 0 {
			return driver.Bounds{}, false
		}
		l := min(max(frame*frame/total, float64(MinLength)), frame)
		t := min(max(logical/(total-frame), 0), 1)
		at, length = driver.Points(t*(frame-l)), driver.Points(l)
	} else {
		frame, content, offset, l := b.along()
		if l == 0 {
			return driver.Bounds{}, false
		}
		at, length = min(max(offset/(content-frame), 0), 1)*(frame-l), l
	}
	if b.Horizontal {
		return driver.Bounds{Origin: driver.Point{X: at, Y: b.Frame.Height - Inset - Thickness},
			Size: driver.Size{Width: length, Height: Thickness}}, true
	}
	x := b.Frame.Width - Inset - Thickness
	if b.RTL {
		x = Inset
	}
	return driver.Bounds{Origin: driver.Point{X: x, Y: at},
		Size: driver.Size{Width: Thickness, Height: length}}, true
}

// Indicator returns the overlay indicator's rectangle in the scroll
// view, how far it travels along its track, and false when the content
// fits. It is macOS's: IndicatorMargin at each end, no shorter than
// indicatorMin, and shrinking while the content is pulled past an edge.
func (b Bar) Indicator() (rect driver.Bounds, travel driver.Points, ok bool) {
	var frame, start, length driver.Points
	if b.VirtualTotal > 0 {
		f, total, logical, over := b.virtualAlong()
		if total <= f+0.5 || f <= float64(4*IndicatorMargin) {
			return driver.Bounds{}, 0, false
		}
		track := f - 2*float64(IndicatorMargin)
		l := min(max(track*f/total-over, float64(indicatorMin)), track)
		t := min(max(logical/(total-f), 0), 1)
		frame, start, length, ok = driver.Points(f), driver.Points(float64(IndicatorMargin)+(track-l)*t), driver.Points(l), true
	} else {
		var content, offset driver.Points
		frame, content, offset, _ = b.along()
		start, length, ok = Indicator(frame, content, offset)
	}
	if !ok {
		return driver.Bounds{}, 0, false
	}
	if b.Horizontal {
		rect = driver.Bounds{Origin: driver.Point{X: start, Y: b.Frame.Height - Inset - Thickness},
			Size: driver.Size{Width: length, Height: Thickness}}
	} else {
		x := b.Frame.Width - Inset - Thickness
		if b.RTL {
			x = Inset
		}
		rect = driver.Bounds{Origin: driver.Point{X: x, Y: start},
			Size: driver.Size{Width: Thickness, Height: length}}
	}
	return rect, frame - 2*IndicatorMargin - length, true
}

// GrabWidth returns how wide the strip along the bar's edge is: Grab, or a third of the view across the bar where that is less, so a short strip, such as a row of tabs that overflows, keeps most of its content pressable (#3089).
func (b Bar) GrabWidth() driver.Points {
	if b.Horizontal {
		return min(Grab, b.Frame.Height/3)
	}
	return min(Grab, b.Frame.Width/3)
}

// OnEdge reports whether p, in the scroll view, lies in the strip along the bar's edge, GrabWidth wide.
func (b Bar) OnEdge(p driver.Point) bool {
	if !(driver.Bounds{Size: b.Frame}).Contains(p) {
		return false
	}
	grab := b.GrabWidth()
	if b.Horizontal {
		return p.Y >= b.Frame.Height-grab
	}
	if b.RTL {
		return p.X <= grab
	}
	return p.X >= b.Frame.Width-grab
}

// Contains reports whether p, in the scroll view, is on the bar: in the
// strip along its edge, while there is something to scroll.
func (b Bar) Contains(p driver.Point) bool {
	if _, ok := b.Thumb(); !ok {
		return false
	}
	return b.OnEdge(p)
}

// Drag follows the pointer pressing a bar.
type Drag struct {
	bar     Bar
	from    driver.Points // where the pointer took the thumb, along the axis
	start   driver.Points // the offset then
	track   driver.Points // how far the thumb travels along its track
	span    driver.Points // how far the content can move
	virtual bool
	vStart  float64
	vSpan   float64
}

// Shift moves the drag along with the core moving the offset by d along
// the axis (ItemScrollBy), so it continues from the content it was on.
func (d *Drag) Shift(by driver.Points) { d.start += by }

// Press starts dragging the bar from p, in the scroll view. Off the
// thumb, the thumb first jumps to center under p.
func (b Bar) Press(p driver.Point) Drag {
	at := p.Y
	if b.Horizontal {
		at = p.X
	}
	if b.VirtualTotal > 0 {
		frame, total, logical, _ := b.virtualAlong()
		rect, ok := b.Thumb()
		if !ok {
			return Drag{bar: b, from: at, virtual: true, vStart: logical}
		}
		thumb, length := rect.Origin.Y, rect.Size.Height
		if b.Horizontal {
			thumb, length = rect.Origin.X, rect.Size.Width
		}
		d := Drag{bar: b, from: at, track: driver.Points(frame) - length, virtual: true, vStart: logical, vSpan: max(total-frame, 0)}
		if d.track > 0 && (at < thumb || at >= thumb+length) {
			d.vStart = float64(at-length/2) / float64(d.track) * d.vSpan
		}
		return d
	}
	frame, content, offset, length := b.along()
	d := Drag{bar: b, from: at, start: offset, track: frame - length, span: content - frame}
	if thumb := min(max(offset/(content-frame), 0), 1) * d.track; length > 0 && d.track > 0 &&
		(at < thumb || at >= thumb+length) {
		d.start = (at - length/2) / d.track * d.span
	}
	return d
}

// PressIndicator starts dragging the overlay indicator of Indicator from
// p, in the scroll view. Off the thumb, the thumb first jumps to center
// under p.
func (b Bar) PressIndicator(p driver.Point) Drag {
	at := p.Y
	if b.Horizontal {
		at = p.X
	}
	if b.VirtualTotal > 0 {
		frame, total, logical, _ := b.virtualAlong()
		if rect, travel, ok := b.Indicator(); ok {
			start, length := rect.Origin.Y, rect.Size.Height
			if b.Horizontal {
				start, length = rect.Origin.X, rect.Size.Width
			}
			d := Drag{bar: b, from: at, track: travel, virtual: true, vStart: logical, vSpan: max(total-frame, 0)}
			if travel > 0 && (at < start || at >= start+length) {
				d.vStart = float64(at-IndicatorMargin-length/2) / float64(travel) * d.vSpan
			}
			return d
		}
		return Drag{bar: b, from: at, virtual: true, vStart: logical}
	}
	frame, content, offset, _ := b.along()
	var start, length driver.Points
	if rect, travel, ok := b.Indicator(); ok {
		start, length = rect.Origin.Y, rect.Size.Height
		if b.Horizontal {
			start, length = rect.Origin.X, rect.Size.Width
		}
		d := Drag{bar: b, from: at, start: offset, track: travel, span: content - frame}
		if travel > 0 && (at < start || at >= start+length) {
			d.start = (at - IndicatorMargin - length/2) / travel * d.span
		}
		return d
	}
	return Drag{bar: b, from: at, start: offset}
}

// VirtualOffset returns the requested logical offset in [0, VirtualTotal-frame]
// when the drag is over a virtual range, or false for an ordinary scroll bar.
func (d Drag) VirtualOffset(p driver.Point) (float64, bool) {
	if !d.virtual {
		return 0, false
	}
	if d.track <= 0 || d.vSpan <= 0 {
		return 0, true
	}
	at := p.Y
	if d.bar.Horizontal {
		at = p.X
	}
	inStart := float64(d.bar.Inset.Top)
	if d.bar.Horizontal {
		inStart = float64(d.bar.Inset.Left)
	}
	to := min(max(d.vStart+float64(at-d.from)*d.vSpan/float64(d.track), 0), d.vSpan)
	return max(to-inStart, 0), true
}

// Offset returns where the content scrolls to with the pointer at p, in
// the scroll view, clamped to what it can show.
func (d Drag) Offset(p driver.Point) driver.Point {
	out := d.bar.Offset
	if d.track <= 0 || d.span <= 0 {
		return out
	}
	at := p.Y
	if d.bar.Horizontal {
		at = p.X
	}
	to := min(max(d.start+(at-d.from)*d.span/d.track, 0), d.span)
	if d.bar.Horizontal {
		out.X = to - d.bar.Inset.Left
	} else {
		out.Y = to - d.bar.Inset.Top
	}
	return out
}
