package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The approximate engine's characters are 6 points wide at size 10, and
// the lines below are 20 points high.
var hoverText = Style{FontSize: 10, LineHeight: 20}

func moveMouse(h *host, n *node, x, y Points) {
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseMove, ID: n.id, Point: Point{X: x, Y: y}})
	h.commit()
}

func TestSpanHoverStylesTheSpanAndTellsIt(t *testing.T) {
	var entered, left int
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		return Text{TestID: "text", Style: hoverText, Spans: []Span{
			{Content: "Read "},
			{Content: "docs", Style: Style{Color: RGB(0x0000ff), Hover: &Style{Color: RGB(0xff0000)}},
				OnMouseEnter: func(MouseEvent) { entered++ }, OnMouseLeave: func(MouseEvent) { left++ }},
			{Content: "."},
		}}
	})
	h.commit()
	n := h.find("text")
	if ev := n.events(); !ev.Has(driver.EventMouseMove) || !ev.Has(driver.EventMouseLeave) {
		t.Fatal("a text with a hovered span does not follow the mouse")
	}
	color := func() Color { return n.text.text.Spans[1].Style.Color }
	moveMouse(h, n, 10, 10) // on "Read "
	if entered != 0 || color() != RGB(0x0000ff) {
		t.Fatalf("off the span: entered %d, color %08x", entered, uint32(color()))
	}
	moveMouse(h, n, 33, 10)
	moveMouse(h, n, 50, 10)
	if entered != 1 || left != 0 || color() != RGB(0xff0000) {
		t.Fatalf("on the span: entered %d, left %d, color %08x", entered, left, uint32(color()))
	}
	moveMouse(h, n, 57, 10) // on "."
	if left != 1 || color() != RGB(0x0000ff) {
		t.Fatalf("past the span: left %d, color %08x", left, uint32(color()))
	}
	moveMouse(h, n, 40, 10)
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseLeave, ID: n.id})
	h.commit()
	if entered != 2 || left != 2 || color() != RGB(0x0000ff) {
		t.Fatalf("off the text: entered %d, left %d, color %08x", entered, left, uint32(color()))
	}
}

// A span that wraps is one run: the mouse moving between its lines stays on it.
func TestSpanHoverSpansItsLines(t *testing.T) {
	var entered, left int
	h := newHost(t, Size{Width: 60, Height: 100}, func(cx *Scope) Node {
		return Text{TestID: "text", Style: hoverText, Spans: []Span{
			{Content: "see "},
			{Content: "abcdef ghijkl", OnMouseEnter: func(MouseEvent) { entered++ }, OnMouseLeave: func(MouseEvent) { left++ }},
		}}
	})
	h.commit()
	n := h.find("text")
	moveMouse(h, n, 40, 10) // "abcdef", the first line
	moveMouse(h, n, 10, 30) // "ghijkl", the second
	if entered != 1 || left != 0 {
		t.Fatalf("across the lines: entered %d, left %d", entered, left)
	}
	moveMouse(h, n, 10, 10) // "see"
	moveMouse(h, n, 50, 30) // past "ghijkl"'s end
	if entered != 1 || left != 1 {
		t.Fatalf("off the span: entered %d, left %d", entered, left)
	}
}

// SpansFunc's spans follow the mouse as Spans' do; the span left hears
// it with the handler it took as the mouse came, whatever replaced it.
func TestSpansFuncHoverLeavesWithTheEnteringHandler(t *testing.T) {
	var version *Signal[int]
	var left []int
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		version = NewSignal(cx, 0)
		return Text{TestID: "text", Style: hoverText, SpansFunc: func() []Span {
			v := version.Get()
			return []Span{{Content: "see "}, {Content: "docs", OnMouseLeave: func(MouseEvent) { left = append(left, v) }}}
		}}
	})
	h.commit()
	n := h.find("text")
	moveMouse(h, n, 30, 10)
	version.Set(1)
	h.commit()
	h.tree.Dispatch(driver.Event{Kind: driver.EventMouseLeave, ID: n.id})
	h.commit()
	if len(left) != 1 || left[0] != 0 {
		t.Fatalf("left %v, want the handler of version 0 once", left)
	}
}

func TestSpanTooltipShowsAboveTheLineAfterADelay(t *testing.T) {
	h := newHost(t, Size{Width: 60, Height: 100}, func(cx *Scope) Node {
		return Text{TestID: "text", Style: hoverText, Spans: []Span{
			{Content: "see "},
			{Content: "abcdef ghijkl", Tooltip: Text{Content: "where", TestID: "tip"}, OnPress: func(PressEvent) {}},
		}}
	})
	h.tree.SetEnvironment(Environment{Idiom: IdiomDesktop})
	h.commit()
	n := h.find("text")
	shown := func() bool {
		if !h.exists("tip") {
			return false
		}
		for p := h.find("tip"); p != nil; p = p.parent {
			if p.style.Display == DisplayNone {
				return false
			}
		}
		return true
	}
	moveMouse(h, n, 10, 30) // the span's second line
	if shown() {
		t.Fatal("the tooltip shows before the delay")
	}
	h.clock.Advance(tooltipDelay)
	h.drain()
	h.commit()
	if !shown() {
		t.Fatal("the tooltip does not show once the mouse rested")
	}
	if a := n.text.spanTip().anchor.GetUntracked(); a.Origin.Y < 20 || a.Size.Height != 20 {
		t.Errorf("anchor %+v, want the box of the second line", a)
	}
	if !n.events().Has(driver.EventPressDown) {
		t.Fatal("a text with a span's tooltip does not hear presses go down")
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventPressDown, ID: n.id})
	h.commit()
	if shown() {
		t.Fatal("a press leaves the tooltip shown")
	}
	moveMouse(h, n, 10, 10) // "see"
	h.clock.Advance(tooltipDelay)
	h.drain()
	h.commit()
	if shown() {
		t.Fatal("the tooltip shows off the span")
	}
}

// Adding hover handlers to a span after initial mount must mark the text's
// parts dirty so ItemEvents is sent to the backend.
func TestSpansFuncAddingHoverEmitsMouseEvents(t *testing.T) {
	var interactive *Signal[bool]
	var entered int
	h := newHost(t, Size{Width: 300, Height: 100}, func(cx *Scope) Node {
		interactive = NewSignal(cx, false)
		return Text{TestID: "text", Style: hoverText, SpansFunc: func() []Span {
			sp := Span{Content: "docs", Style: Style{Color: RGB(0x0000ff)}}
			if interactive.Get() {
				sp.Style.Hover = &Style{Color: RGB(0xff0000)}
				sp.OnMouseEnter = func(MouseEvent) { entered++ }
			}
			return []Span{{Content: "see "}, sp}
		}}
	})
	h.commit()
	n := h.find("text")
	if n.sent.events.Has(driver.EventMouseMove) {
		t.Fatal("plain text unexpectedly subscribed to mouse move")
	}
	interactive.Set(true)
	h.commit()
	if !n.sent.events.Has(driver.EventMouseMove) || !n.sent.events.Has(driver.EventMouseLeave) {
		t.Fatalf("sent events = %v, want EventMouseMove and EventMouseLeave after SpansFunc adds hover", n.sent.events)
	}
	moveMouse(h, n, 30, 10)
	if entered != 1 || n.text.text.Spans[1].Style.Color != RGB(0xff0000) {
		t.Fatalf("after adding hover: entered=%d color=%08x", entered, uint32(n.text.text.Spans[1].Style.Color))
	}
}
