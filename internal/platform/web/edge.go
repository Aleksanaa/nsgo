//go:build js && wasm

package web

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// A scroll view's edge effect at a side is a band over the content that
// sticks where it is as the browser scrolls (position: sticky, offset
// from the top left, since the content beside it is absolutely placed).
// A soft band stacks backdrop blurs that double toward the side, each
// fading in along the band (driver.SoftEdgeLevels), each blurring what
// those before it show, under the tint fading out; a hard band blurs
// evenly under the tint, with the hairline past it.

// edgeDirections are the CSS gradient directions across a band from each
// side.
var edgeDirections = [4]string{"to bottom", "to left", "to top", "to right"}

type edgeBand struct {
	el     js.Value
	effect driver.EdgeEffect
}

// placeEdges shows the scroll view's edge effects at its size.
func (s *surface) placeEdges(v *view) {
	sc := v.sc
	inner := driver.Size{Width: max(v.size.Width-v.border.Left-v.border.Right, 0),
		Height: max(v.size.Height-v.border.Top-v.border.Bottom, 0)}
	for side := range sc.edges {
		e := &sc.config.Edges[side]
		edge := &sc.edges[side]
		band := e.Band()
		if band <= 0 || inner.Width <= 0 || inner.Height <= 0 {
			if edge.el.Truthy() {
				edge.el.Call("remove")
				*edge = edgeBand{}
			}
			continue
		}
		el := edge.el
		effect := e.Drawn()
		if !el.Truthy() {
			el = s.doc.Call("createElement", "div")
			el.Call("setAttribute", "aria-hidden", "true")
			// After the content, which it shows over without a z-index
			// of its own, so views after the scroll view show over it.
			v.el.Call("appendChild", el)
		} else if edge.effect != effect {
			el.Call("replaceChildren")
		}
		*edge = edgeBand{el: el, effect: effect}
		r := driver.BandRect(driver.Side(side), inner, band)
		setStyle(el, map[string]string{"position": "sticky", "left": webstyle.Px(r.Origin.X), "top": webstyle.Px(r.Origin.Y),
			"width": webstyle.Px(r.Size.Width), "height": webstyle.Px(r.Size.Height), "margin-bottom": webstyle.Px(-r.Size.Height),
			"pointer-events": "none"})
		s.drawEdge(el, e, driver.Side(side), r.Size)
	}
}

// drawEdge applies declarations through CSSOM; HTML style attributes would
// be blocked by a policy disallowing inline styles.
func (s *surface) drawEdge(el js.Value, e *driver.ScrollEdge, side driver.Side, size driver.Size) {
	next := el.Get("firstElementChild")
	layer := func() js.Value {
		if child := next; child.Truthy() {
			next = child.Get("nextElementSibling")
			return child
		}
		child := s.element("div")
		el.Call("appendChild", child)
		return child
	}
	fullLayer := func(blur, mask, background string) {
		setStyle(layer(), map[string]string{"width": "100%", "height": "100%", "background": background,
			"backdrop-filter": blur, "-webkit-backdrop-filter": blur, "mask-image": mask, "-webkit-mask-image": mask})
	}
	if e.Drawn() == driver.EdgeEffectSoft {
		dir := edgeDirections[side]
		for _, l := range driver.SoftEdgeLevels() {
			mask := fmt.Sprintf("linear-gradient(%s, #000 %g%%, transparent %g%%)", dir, l.Full*100, l.Gone*100)
			fullLayer("blur("+webstyle.Px(l.Blur)+")", mask, "")
		}
		var gradient strings.Builder
		gradient.WriteString("linear-gradient(" + dir)
		for _, st := range e.SoftTint(driver.EdgeTint) {
			fmt.Fprintf(&gradient, ", %s %g%%", webstyle.Color(st.Color), st.Offset*100)
		}
		gradient.WriteByte(')')
		fullLayer("", "", gradient.String())
		return
	}
	fullLayer("blur("+webstyle.Px(driver.HardEdgeBlur)+")", "", webstyle.Color(e.Tint.Faded(driver.EdgeTint)))
	line := driver.HairlineRect(side, size)
	setStyle(layer(), map[string]string{"left": webstyle.Px(line.Origin.X), "top": webstyle.Px(line.Origin.Y),
		"width": webstyle.Px(line.Size.Width), "height": webstyle.Px(line.Size.Height), "background": webstyle.Color(e.Line)})
}
