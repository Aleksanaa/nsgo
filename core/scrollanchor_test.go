package core_test

import (
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// anchorStage is a scroll view of 40-point rows, keyed so rows keep their views as others come before them.
type anchorStage struct {
	app  *nsgotest.App
	rows *core.Signal[[]int]
	ref  *core.Ref
}

func startAnchorStage(t *testing.T, anchored bool) *anchorStage {
	t.Helper()
	s := &anchorStage{ref: &core.Ref{}}
	s.app = nsgotest.Start(t, func(cx *core.Scope) core.Node {
		first := make([]int, 30)
		for i := range first {
			first[i] = 100 + i
		}
		s.rows = core.NewSignalFunc(cx, first, nil)
		return core.Scroll{TestID: "page", Ref: s.ref, AnchorContent: anchored, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}, Children: []core.Node{
			core.View{Style: core.Style{Padding: core.All(8)}, Children: []core.Node{
				core.Each(s.rows.Get, func(n int) int { return n }, func(cx *core.Scope, n func() int, _ func() int) core.Node {
					return core.View{TestID: "row-" + strconv.Itoa(n()), Style: core.Style{Height: core.Pt(40)}}
				}),
			}},
		}}
	}, nsgotest.Size(300, 400))
	return s
}

// prepend puts n rows before the first.
func (s *anchorStage) prepend(n int) {
	s.app.Post(func() {
		s.rows.Update(func(rows []int) []int {
			older := make([]int, 0, n+len(rows))
			for i := n; i > 0; i-- {
				older = append(older, rows[0]-i)
			}
			return append(older, rows...)
		})
	})
	s.app.Settle()
}

// Rows prepended above the viewport leave the row read in place, and leave it to move without AnchorContent.
func TestScrollAnchorContentKeepsTheVisibleRow(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 500)
	before := s.app.Find("id:row-112").WindowFrame()
	s.prepend(5)
	if got := s.app.Find("id:row-112").WindowFrame(); got.Origin.Y != before.Origin.Y {
		t.Fatalf("row 112 moved from %v to %v as rows came before it", before.Origin.Y, got.Origin.Y)
	}
	if got := s.app.Find("id:page").Offset.Y; got != 700 {
		t.Fatalf("offset %v, want 700: 500 and the 200 points prepended", got)
	}

	plain := startAnchorStage(t, false)
	plain.app.Scroll("id:page", 500)
	plain.prepend(5)
	if got := plain.app.Find("id:page").Offset.Y; got != 500 {
		t.Fatalf("without AnchorContent the offset moved to %v", got)
	}
}

// Rows removed above the viewport and rows added after it leave the row read in place too.
func TestScrollAnchorContentFollowsRemovalsAndIgnoresGrowthBelow(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 500)
	before := s.app.Find("id:row-112").WindowFrame()
	s.app.Post(func() { s.rows.Update(func(rows []int) []int { return append(rows[3:], 200, 201) }) })
	s.app.Settle()
	if got := s.app.Find("id:row-112").WindowFrame(); got.Origin.Y != before.Origin.Y {
		t.Fatalf("row 112 moved from %v to %v", before.Origin.Y, got.Origin.Y)
	}
	if got := s.app.Find("id:page").Offset.Y; got != 380 {
		t.Fatalf("offset %v, want 380", got)
	}
}

// A scroll to an offset in the same commit as the change decides where the view is.
func TestScrollAnchorContentYieldsToScrollTo(t *testing.T) {
	s := startAnchorStage(t, true)
	s.app.Scroll("id:page", 500)
	s.app.Post(func() {
		s.rows.Update(func(rows []int) []int { return append([]int{1, 2, 3}, rows...) })
		s.ref.ScrollTo(core.Point{Y: 40}, false)
	})
	s.app.Settle()
	if got := s.app.Find("id:page").Offset.Y; got != 40 {
		t.Fatalf("offset %v, want the 40 scrolled to", got)
	}
}
