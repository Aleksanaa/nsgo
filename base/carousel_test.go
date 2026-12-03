package base_test

import (
	"fmt"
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

// TestCarouselChangesTheAppCancels asks the app before each move, with
// what makes it, and takes a drag back when it says no.
func TestCarouselChangesTheAppCancels(t *testing.T) {
	var state *base.CarouselState
	var asked []string
	allow := true
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = base.NewCarouselState(cx)
		return core.View{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
			base.Carousel{TestID: "carousel", State: state, Children: []core.Node{
				base.CarouselContent{TestID: "track", Children: carouselSlides(4)},
				base.CarouselNext{Label: "On", Style: core.Style{Height: core.Pt(20)}},
			}, OnChanging: func(index int, r base.CarouselReason) bool {
				asked = append(asked, fmt.Sprintf("%d:%v", index, r))
				return allow
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
	app.Press("role:button On")
	app.Advance(time.Second)
	app.Focus("id:carousel")
	app.Key("right")
	app.Advance(time.Second)
	allow = false
	app.DragScroll("track", core.Point{X: 300}, 0)
	app.Advance(time.Second)
	if i, x := state.Index(), app.Find("track").Offset.X; i != 2 || x != 200 {
		t.Errorf("a canceled drag leaves slide %d at %v, want 2 at 200", i, x)
	}
	state.Previous()
	app.Advance(time.Second)
	if i := state.Index(); i != 2 {
		t.Errorf("a canceled Previous moved to %d", i)
	}
	if want := []string{"1:control", "2:key", "3:drag", "1:control"}; fmt.Sprint(asked) != fmt.Sprint(want) {
		t.Errorf("asked %v, want %v", asked, want)
	}
}

// TestCarouselOffsetProgressAndFitPages follows the content's offset and
// pages by the slides that fit the viewport.
func TestCarouselOffsetProgressAndFitPages(t *testing.T) {
	var state *base.CarouselState
	var progress float64
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		state = base.NewCarouselState(cx)
		cx.Effect(func() { progress = state.Progress() })
		var slides []core.Node
		for _, w := range []core.Points{60, 60, 120, 50, 50, 50} {
			slides = append(slides, base.CarouselItem{Style: core.Style{Width: core.Pt(w), Height: core.Pt(50)}})
		}
		return core.View{Style: core.Style{Width: core.Pt(130)}, Children: []core.Node{
			base.Carousel{State: state, FitPages: true, Children: []core.Node{
				base.CarouselContent{TestID: "track", Children: slides},
			}},
		}}
	})
	state.Next()
	app.Advance(time.Second)
	if i, x := state.Index(), app.Find("track").Offset.X; i != 2 || x != 120 {
		t.Errorf("a fitted page on is slide %d at %v, want 2 at 120", i, x)
	}
	if o := state.Offset(); o != 120 {
		t.Errorf("offset %v, want 120", o)
	}
	state.Next()
	app.Advance(time.Second)
	if i, x := state.Index(), app.Find("track").Offset.X; i != 3 || x != 240 || !state.Snapped(4) {
		t.Errorf("the next fitted page is slide %d at %v, want 3 and 4 at 240", i, x)
	}
	state.Next()
	app.Advance(time.Second)
	// The content is 390 long in a 130 viewport: the last rest is 260.
	if i, p := state.Index(), progress; i != 5 || p != 1 {
		t.Errorf("the last page is slide %d at progress %v, want 5 at 1", i, p)
	}
}

// TestCarouselPlayingIsTheApps runs autoplay only while the app's Playing
// says so, asking it to change through the State.
func TestCarouselPlayingIsTheApps(t *testing.T) {
	var state *base.CarouselState
	var playing *core.Signal[bool]
	var heard []bool
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		state = base.NewCarouselState(cx)
		playing = core.NewSignal(cx, false)
		return core.View{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
			base.Carousel{State: state, Autoplay: func() time.Duration { return time.Second }, Playing: playing.Get,
				OnPlayingChange: func(p bool) { heard = append(heard, p) },
				Children:        []core.Node{base.CarouselContent{Children: carouselSlides(3)}}},
		}}
	})
	app.Advance(3 * time.Second)
	if i := state.Index(); i != 0 || state.Playing() {
		t.Errorf("stopped autoplay moved to %d", i)
	}
	state.SetPlaying(true)
	app.Advance(3 * time.Second)
	if i := state.Index(); i != 0 || len(heard) != 1 || !heard[0] {
		t.Errorf("SetPlaying played on its own (slide %d), or was not heard: %v", i, heard)
	}
	playing.Set(true)
	app.Advance(time.Second)
	if i := state.Index(); i != 1 || !state.Playing() {
		t.Errorf("playing autoplay is on %d, want 1", i)
	}
}

// TestCarouselStatePages groups slides into pages as they rest: by
// SlidesPerPage, and at the end of one that does not loop.
func TestCarouselStatePages(t *testing.T) {
	var paged, single *base.CarouselState
	startDesktop(t, func(cx *core.Scope) core.Node {
		paged, single = base.NewCarouselState(cx), base.NewCarouselState(cx)
		return core.View{Style: core.Style{Width: core.Pt(200)}, Children: []core.Node{
			base.Carousel{State: paged, SlidesPerPage: 2, Children: []core.Node{
				base.CarouselContent{Children: carouselSlides(5)},
			}},
			base.Carousel{State: single, Children: []core.Node{
				base.CarouselContent{Children: carouselSlides(4)},
			}},
		}}
	})
	if got := paged.Pages(); fmt.Sprint(got) != "[0 2 4]" {
		t.Errorf("two slides a page: pages %v, want [0 2 4]", got)
	}
	if p := paged.PageOf(3); p != 1 {
		t.Errorf("slide 3 is on page %d, want 1", p)
	}
	// Four slides of 100 in 200: the last two rest at the end together.
	if got := single.Pages(); fmt.Sprint(got) != "[0 1 2]" {
		t.Errorf("one slide a page: pages %v, want [0 1 2]", got)
	}
	if p, none := single.PageOf(3), single.PageOf(4); p != 2 || none != -1 {
		t.Errorf("slide 3 is on page %d and slide 4 on %d, want 2 and -1", p, none)
	}
}

// TestCarouselContentTakesClassFuncAndPartStates styles the scroll view
// with classes and states that follow signals.
func TestCarouselContentTakesClassFuncAndPartStates(t *testing.T) {
	var on *core.Signal[bool]
	app := startDesktop(t, func(cx *core.Scope) core.Node {
		on = core.NewSignal(cx, false)
		return base.Carousel{Children: []core.Node{
			base.CarouselContent{TestID: "track", Class: "data-on:opacity-50",
				ClassFunc: func() string {
					if on.Get() {
						return "border-2"
					}
					return ""
				},
				PartStates: func() core.PartStates {
					if on.Get() {
						return core.PartStates{Data: []string{"on"}}
					}
					return core.PartStates{}
				},
				Children: carouselSlides(2)},
		}}
	})
	if s := app.Find("track").Style; s.Opacity == 0.5 || s.BorderWidth != 0 {
		t.Fatalf("before the signal: opacity %v, border %v", s.Opacity, s.BorderWidth)
	}
	on.Set(true)
	app.Advance(0)
	if s := app.Find("track").Style; s.Opacity != 0.5 || s.BorderWidth != 2 {
		t.Errorf("after the signal: opacity %v, padding %v, want 0.5 and 8", s.Opacity, s.BorderWidth)
	}
}

// TestCarouselDisabled takes no drag, key, press or autoplay while it is
// disabled, and moves again once it is not.
func TestCarouselDisabled(t *testing.T) {
	var state *base.CarouselState
	var disabled *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		state = base.NewCarouselState(cx)
		disabled = core.NewSignal(cx, true)
		return core.View{Style: core.Style{Width: core.Pt(100)}, Children: []core.Node{
			base.Carousel{TestID: "carousel", State: state, Disabled: disabled.Get, Autoplay: func() time.Duration { return time.Second }, Children: []core.Node{
				base.CarouselContent{TestID: "track", Children: carouselSlides(3)},
				base.CarouselNext{Label: "On", Style: core.Style{Height: core.Pt(20)}},
				base.CarouselPaginationItem{Index: 2, Label: "Third", Style: core.Style{Height: core.Pt(20)}},
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}))
	if !app.Find("role:button On").Props.Disabled || !app.Find("role:button Third").Props.Disabled || !state.Disabled() {
		t.Fatal("a disabled carousel's controls are enabled")
	}
	if !app.Find("track").Scroll.Behavior.NoScroll {
		t.Error("a disabled carousel's content scrolls")
	}
	state.Next()
	state.GoTo(2)
	app.Advance(3 * time.Second)
	if i := state.Index(); i != 0 {
		t.Errorf("a disabled carousel moved to %d", i)
	}
	disabled.Set(false)
	app.Advance(0)
	app.Press("role:button On")
	app.Advance(500 * time.Millisecond)
	if i := state.Index(); i != 1 || app.Find("track").Scroll.Behavior.NoScroll {
		t.Errorf("enabled again, On reached %d", i)
	}
}
