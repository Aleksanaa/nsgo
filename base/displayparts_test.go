package base_test

import (
	"image"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestProgressPartsFillTheirRange(t *testing.T) {
	var value *core.Signal[float32]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignal[float32](cx, 25)
		return core.View{Children: []core.Node{
			base.Progress{TestID: "bar", Label: "Copy", Value: value.Get, Min: 0, Max: 50, Parts: true, Children: []core.Node{
				base.ProgressTrack{TestID: "track", Style: core.Style{Width: core.Pt(200), Height: core.Pt(4)}, Children: []core.Node{
					base.ProgressIndicator{TestID: "indicator"},
				}},
			}},
			base.Progress{TestID: "built", Value: value.Get, Min: 10, Max: 30, TrackStyle: core.Style{Width: core.Pt(100), Height: core.Pt(4)}},
		}}
	})
	if v := app.Find("id:bar").Props.Value; v.Min != 0 || v.Max != 50 || v.Now != 25 {
		t.Errorf("value %+v, want 25 of 0 to 50", v)
	}
	if w := app.FindMounted("id:indicator").Frame.Size.Width; w != 100 {
		t.Errorf("the indicator is %v wide, want half the track", w)
	}
	if n := len(app.Find("id:bar").Children); n != 1 {
		t.Errorf("a progress of parts holds %d views, want the app's track alone", n)
	}
	built := app.Find("id:built")
	if w := built.Children[0].Children[0].Frame.Size.Width; w != 75 {
		t.Errorf("25 of 10 to 30 fills %v of 100", w)
	}
	value.Set(80)
	app.Settle()
	if w := app.FindMounted("id:indicator").Frame.Size.Width; w != 200 {
		t.Errorf("past Max the indicator is %v wide", w)
	}
}

func TestAvatarPartsKeepThePreviousPicture(t *testing.T) {
	var src *core.Signal[string]
	var name *core.Signal[string]
	var statuses []base.AvatarStatus
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		src, name = core.NewSignal(cx, "a.png"), core.NewSignal(cx, "Ada Lovelace")
		return base.Avatar{TestID: "avatar", Name: "Ada Lovelace", LabelFunc: name.Get, KeepPrevious: true, Parts: true,
			SrcFunc:        func() core.ImageSource { return core.Src(src.Get()) },
			OnStatusChange: func(s base.AvatarStatus) { statuses = append(statuses, s) },
			Style:          core.Style{Width: core.Pt(40), Height: core.Pt(40)},
			Children: []core.Node{
				base.AvatarImage{TestID: "image"},
				base.AvatarFallback{TestID: "fallback"},
			}}
	})
	avatar := app.Find("id:avatar")
	if avatar.Props.Label != "Ada Lovelace" || avatar.Props.Role != core.RoleImage {
		t.Errorf("avatar props %+v", avatar.Props)
	}
	app.Find("text:AL")
	app.Load("id:image", core.Size{Width: 80, Height: 80})
	if app.Exists("id:fallback") {
		t.Error("the fallback shows over the loaded picture")
	}
	src.Set("b.png")
	app.Settle()
	if app.Exists("id:fallback") {
		t.Error("the fallback shows while the new picture loads, with KeepPrevious")
	}
	kept := 0
	for _, img := range app.Query("role:image") {
		if img.Props.TestID == "" && img.Style.Opacity == 1 {
			kept++
		}
	}
	if kept != 1 {
		t.Errorf("%d pictures kept while the new one loads, want the previous", kept)
	}
	app.Load("id:image", core.Size{Width: 80, Height: 80})
	if n := len(app.Query("role:image")); n != 2 {
		t.Errorf("%d images after the new one loaded, want the avatar and its picture", n)
	}
	if want := []base.AvatarStatus{base.AvatarLoaded, base.AvatarLoading, base.AvatarLoaded}; len(statuses) < 3 || statuses[len(statuses)-1] != want[2] {
		t.Errorf("statuses %v", statuses)
	}
	name.Set("Grace Hopper")
	app.Settle()
	if l := app.Find("id:avatar").Props.Label; l != "Grace Hopper" {
		t.Errorf("label %q, want LabelFunc's", l)
	}
}

func TestPaginationControlsAndFirstLast(t *testing.T) {
	var page *core.Signal[int]
	var went []int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		page = core.NewSignal(cx, 1)
		change := func(p int) {
			went = append(went, p)
			page.Set(p)
		}
		total := func() int { return 9 }
		sized := core.Style{Width: core.Pt(20), Height: core.Pt(20)}
		return core.View{Children: []core.Node{
			base.Pagination{TestID: "parts", Page: page.Get, TotalPages: total, OnChange: change, Parts: true, Children: []core.Node{
				base.PaginationControl{Kind: base.PaginationFirst, Label: "First page", TestID: "first", Style: sized},
				base.PaginationControl{Kind: base.PaginationPage, Page: 2, TestID: "two", Style: sized},
				base.PaginationControl{Kind: base.PaginationEllipsis, TestID: "gap", Style: sized},
				base.PaginationControl{Kind: base.PaginationLast, Label: "Last page", TestID: "last", Style: sized},
			}},
			base.Pagination{TestID: "row", Page: page.Get, TotalPages: total, OnChange: change, FirstLast: true, FirstLabel: "First", LastLabel: "Last", Boundaries: 2},
		}}
	})
	if !app.Find("id:first").Props.Disabled || app.Find("id:last").Props.Disabled {
		t.Error("on the first page First is enabled or Last disabled")
	}
	if app.Find("id:gap").Props.Role == core.RoleButton {
		t.Error("an ellipsis is a button")
	}
	app.Press("id:two")
	if !app.Find("id:two").Props.Selected {
		t.Error("the current page is not selected")
	}
	app.Press("id:last")
	app.Press("role:button First")
	if want := []int{2, 9, 1}; len(went) != 3 || went[0] != want[0] || went[1] != want[1] || went[2] != want[2] {
		t.Errorf("went to %v, want %v", went, want)
	}
}

func TestScrollbarThumbPartAndForceMount(t *testing.T) {
	var hovered *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		hovered = core.NewSignal(cx, false)
		short, long := new(core.Ref), new(core.Ref)
		bar := core.Style{Position: core.Absolute, Top: core.Pt(0), Bottom: core.Pt(0), Right: core.Pt(0), Width: core.Pt(12)}
		return core.View{Style: core.Style{Direction: core.Row, Width: core.Pt(400), Height: core.Pt(200)}, Children: []core.Node{
			core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.Scroll{Ref: short, HideIndicator: true, Style: core.Style{FlexGrow: 1},
					Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(100)}}}},
				base.Scrollbar{TestID: "forced", Scroll: func() *core.Ref { return short }, ForceMount: true, Style: bar,
					Class: "data-overflowing:bg-[#111111]", Parts: true, Children: []core.Node{base.ScrollbarThumb{TestID: "thumb"}}},
			}},
			core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
				core.Scroll{Ref: long, HideIndicator: true, Style: core.Style{FlexGrow: 1},
					Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(1000)}}}},
				base.Scrollbar{TestID: "area", Scroll: func() *core.Ref { return long }, AreaHovered: hovered.Get, Style: bar,
					Class: "data-overflowing:bg-[#111111] data-hovering:opacity-50"},
			}},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS}), nsgotest.Size(400, 200))
	forced := app.Find("id:forced")
	if op := forced.Animated.Opacity; math.Abs(float64(op)-1) > 1e-6 {
		t.Errorf("a force-mounted bar over content that fits is at opacity %v", op)
	}
	if forced.Style.Background != 0 {
		t.Error("a bar over content that fits shows overflowing")
	}
	if h := app.Find("id:thumb").Frame.Size.Height; h != 200 {
		t.Errorf("the thumb of content that fits is %v long, want the rail", h)
	}
	area := app.Find("id:area")
	if op := area.Animated.Opacity; op != 0 || area.Style.Background != core.RGB(0x111111) {
		t.Errorf("before the area is hovered: opacity %v, background %x", op, area.Style.Background)
	}
	hovered.Set(true)
	app.Settle()
	area = app.Find("id:area")
	if op := area.Animated.Opacity; math.Abs(float64(op)-1) > 1e-6 || area.Style.Opacity != 0.5 {
		t.Errorf("with the area hovered: opacity %v, style %v", op, area.Style.Opacity)
	}
}

func TestProgressIndicatorFillWins(t *testing.T) {
	var indeterminate *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		indeterminate = core.NewSignal(cx, false)
		track := core.Style{Width: core.Pt(200), Height: core.Pt(4)}
		width := core.Style{Width: core.Pt(50)}
		value := func() float32 { return 75 }
		return core.View{Children: []core.Node{
			base.Progress{Value: value, Indeterminate: indeterminate.Get, Parts: true, Children: []core.Node{
				base.ProgressTrack{Style: track, Children: []core.Node{base.ProgressIndicator{TestID: "fill", FillWins: true, Style: width}}},
			}},
			base.Progress{Value: value, Indeterminate: indeterminate.Get, Parts: true, Children: []core.Node{
				base.ProgressTrack{Style: track, Children: []core.Node{base.ProgressIndicator{TestID: "app", Style: width}}},
			}},
		}}
	})
	if w := app.FindMounted("id:fill").Frame.Size.Width; w != 150 {
		t.Errorf("with FillWins the indicator is %v wide, want the value's 150", w)
	}
	if w := app.FindMounted("id:app").Frame.Size.Width; w != 50 {
		t.Errorf("without FillWins the indicator is %v wide, want the app's 50", w)
	}
	indeterminate.Set(true)
	app.Settle()
	if w := app.FindMounted("id:fill").Frame.Size.Width; w != 50 {
		t.Errorf("an indeterminate indicator with FillWins is %v wide, want the app's 50", w)
	}
}

func TestAvatarImageTakesItsOwnSource(t *testing.T) {
	var photo *core.Signal[core.ImageSource]
	var statuses []base.AvatarStatus
	var loaded []core.Size
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		photo = core.NewSignalFunc(cx, core.ImageSource{Data: []byte{1, 2, 3}}, core.ImageSource.Same)
		return base.Avatar{TestID: "avatar", Name: "Ada Lovelace", Parts: true,
			OnStatusChange: func(s base.AvatarStatus) { statuses = append(statuses, s) },
			Style:          core.Style{Width: core.Pt(40), Height: core.Pt(40)},
			Children: []core.Node{
				base.AvatarImage{TestID: "image", SrcFunc: photo.Get, OnLoad: func(s core.Size) { loaded = append(loaded, s) }},
				base.AvatarFallback{TestID: "fallback"},
			}}
	})
	if !app.Exists("id:fallback") {
		t.Error("no fallback while the image's own source loads")
	}
	app.Load("id:image", core.Size{Width: 80, Height: 80})
	if app.Exists("id:fallback") {
		t.Error("the fallback shows over the image's own loaded source")
	}
	if len(loaded) != 1 || loaded[0].Width != 80 {
		t.Errorf("OnLoad heard %v", loaded)
	}
	photo.Set(core.ImageSource{Pixels: image.NewRGBA(image.Rect(0, 0, 2, 2))})
	app.Settle()
	if app.Exists("id:fallback") || statuses[len(statuses)-1] != base.AvatarLoaded {
		t.Errorf("pixels are not loaded as they are set: statuses %v", statuses)
	}
	if op := app.Find("id:image").Style.Opacity; op != 1 {
		t.Errorf("pixels show at opacity %v", op)
	}
	photo.Set(core.ImageSource{})
	app.Settle()
	if !app.Exists("id:fallback") || statuses[len(statuses)-1] != base.AvatarIdle {
		t.Errorf("no source shows no fallback: statuses %v", statuses)
	}
}
