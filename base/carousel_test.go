package base_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// carouselSlides are n slides 100 points wide.
func carouselSlides(n int) []core.Node {
	var slides []core.Node
	for range n {
		slides = append(slides, base.CarouselItem{Style: core.Style{Width: core.Pt(100), Height: core.Pt(50)}})
	}
	return slides
}

// TestCarouselStateDrivesItFromOutside moves a carousel with controls
// made before it, outside it, through its State.
func TestCarouselStateDrivesItFromOutside(t *testing.T) {
	var state *base.CarouselState
	var index int
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		state = base.NewCarouselState(cx)
		cx.Effect(func() { index = state.Index() })
		return core.View{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
			base.CarouselPrevious{State: state, Label: "Back", Style: core.Style{Height: core.Pt(20)}},
			base.CarouselNext{State: state, Label: "On", Style: core.Style{Height: core.Pt(20)}},
			base.Carousel{State: state, Children: []core.Node{
				base.CarouselContent{TestID: "track", Children: carouselSlides(3)},
			}},
			base.CarouselPaginationItem{State: state, Index: 2, Label: "Third", Style: core.Style{Height: core.Pt(20)}},
		}}
	})
	if !app.Find("role:button Back").Props.Disabled || state.Count() != 3 {
		t.Fatalf("on the first slide Back is enabled, or the state counts %d slides", state.Count())
	}
	app.Press("role:button On")
	app.Advance(time.Second)
	if index != 1 || app.Find("track").Offset.X != 100 || !state.CanPrevious() {
		t.Errorf("after On: index %d, offset %v", index, app.Find("track").Offset.X)
	}
	app.Press("role:button Third")
	app.Advance(time.Second)
	if index != 2 || state.CanNext() || !app.Find("role:button Third").Props.Selected {
		t.Errorf("after the third's item: index %d, can go on %v", index, state.CanNext())
	}
	state.GoTo(0)
	app.Advance(time.Second)
	if index != 0 || app.Find("track").Offset.X != 0 {
		t.Errorf("GoTo(0) reached %d at %v", index, app.Find("track").Offset.X)
	}
}

// TestCarouselPagesAndAlignment moves two slides a page and rests them in
// the viewport's middle.
func TestCarouselPagesAndAlignment(t *testing.T) {
	var paged, centered *base.CarouselState
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		paged, centered = base.NewCarouselState(cx), base.NewCarouselState(cx)
		return core.View{Style: core.Style{Width: core.Pt(200)}, Children: []core.Node{
			base.Carousel{State: paged, SlidesPerPage: 2, Children: []core.Node{
				base.CarouselContent{TestID: "paged", Children: carouselSlides(6)},
			}},
			base.Carousel{State: centered, Align: base.CarouselAlignCenter, Children: []core.Node{
				base.CarouselContent{TestID: "centered", Children: carouselSlides(4)},
			}},
		}}
	})
	paged.Next()
	app.Advance(time.Second)
	if i, x := paged.Index(), app.Find("paged").Offset.X; i != 2 || x != 200 {
		t.Errorf("a page on is slide %d at %v, want 2 at 200", i, x)
	}
	if !paged.Snapped(3) || paged.Snapped(1) {
		t.Error("the slides of the page shown are not the snapped ones")
	}
	centered.Next()
	app.Advance(time.Second)
	if x := app.Find("centered").Offset.X; x != 50 {
		t.Errorf("the second slide centered at %v, want 50", x)
	}
	centered.GoTo(3)
	app.Advance(time.Second)
	if x := app.Find("centered").Offset.X; x != 200 {
		t.Errorf("the last slide rests at %v, want the end", x)
	}
}

// TestCarouselDragFreeAndSkipSnaps lets a drag rest between slides, and a
// flick carry past several.
func TestCarouselDragFreeAndSkipSnaps(t *testing.T) {
	var free, skipping *base.CarouselState
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		free, skipping = base.NewCarouselState(cx), base.NewCarouselState(cx)
		return core.View{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
			base.Carousel{State: free, DragFree: true, Children: []core.Node{
				base.CarouselContent{TestID: "free", Children: carouselSlides(5)},
			}},
			base.Carousel{State: skipping, SkipSnaps: true, Children: []core.Node{
				base.CarouselContent{TestID: "skipping", Children: carouselSlides(8)},
			}},
		}}
	})
	app.DragScroll("free", core.Point{X: 130}, 0)
	app.Advance(time.Second)
	if x, i := app.Find("free").Offset.X, free.Index(); x != 130 || i != 1 {
		t.Errorf("a free drag rests at %v on slide %d, want 130 on 1", x, i)
	}
	app.DragScroll("skipping", core.Point{X: 40}, 3000)
	app.Advance(time.Second)
	if i := skipping.Index(); i < 2 {
		t.Errorf("a flick that skips snaps rests on slide %d, want past the next", i)
	}
}

// TestCarouselAutoplay moves on by itself, waiting while the pointer is
// over it.
func TestCarouselAutoplay(t *testing.T) {
	var state *base.CarouselState
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = base.NewCarouselState(cx)
		return core.View{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
			base.Carousel{TestID: "carousel", State: state, Autoplay: func() time.Duration { return 2 * time.Second }, Children: []core.Node{
				base.CarouselContent{Children: carouselSlides(3)},
			}},
			core.View{TestID: "elsewhere", Style: core.Style{Height: core.Pt(20)}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
	for _, want := range []int{1, 2, 0} {
		app.Advance(2 * time.Second)
		if i := state.Index(); i != want {
			t.Fatalf("autoplay reached %d, want %d", i, want)
		}
	}
	app.Hover("id:carousel")
	app.Advance(5 * time.Second)
	if i := state.Index(); i != 0 {
		t.Errorf("autoplay moved to %d under the pointer", i)
	}
	app.Hover("id:elsewhere")
	app.Advance(2 * time.Second)
	if i := state.Index(); i != 1 {
		t.Errorf("autoplay is on %d once the pointer left, want 1", i)
	}
}
