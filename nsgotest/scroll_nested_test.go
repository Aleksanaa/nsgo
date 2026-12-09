package nsgotest

import (
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func TestNestedScrollDragOwnership(t *testing.T) {
	if Target() != "ios_simulator" {
		t.Skip("requires UIKit with simulator touch input")
	}
	const width, height = 240, 180
	const swipe = width * 0.7
	for _, tc := range []struct {
		name       string
		zoom       float32 // zero is a non-zoomable horizontal child
		childX, dx core.Points
		pages      bool
	}{
		{name: "unzoomed", zoom: 1, dx: -swipe, pages: true},
		{name: "zoomed left edge", zoom: 2, dx: swipe, pages: true},
		{name: "zoomed right edge", zoom: 2, childX: width, dx: -swipe, pages: true},
		{name: "zoomed room toward the drag", zoom: 2, childX: width / 4, dx: -swipe},
		{name: "ordinary child at edge", childX: width, dx: -swipe, pages: true},
		{name: "ordinary child with room", dx: -swipe},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var pager, child core.Ref
			var pagerStarts, childStarts atomic.Int32
			page := core.Style{Width: core.Pt(width), Height: core.Pt(height), FlexShrink: core.NoShrink}
			app := Start(t, func(*core.Scope) core.Node {
				inner := core.Scroll{
					Ref: &child, TestID: "child", Style: page,
					OnScrollDragStart: func(core.ScrollEvent) { childStarts.Add(1) },
				}
				content := page
				if tc.zoom == 0 {
					inner.Horizontal = true
					content.Width = core.Pt(2 * width)
				} else {
					inner.MinZoomScale, inner.MaxZoomScale = 1, 4
				}
				inner.Children = []core.Node{core.View{Style: content}}
				return core.Scroll{
					Ref: &pager, TestID: "pager", Style: page, Horizontal: true,
					Behavior:          core.ScrollBehavior{Paging: true},
					OnScrollDragStart: func(core.ScrollEvent) { pagerStarts.Add(1) },
					Children:          []core.Node{core.View{Style: page}, inner, core.View{Style: page}},
				}
			}, Size(width, height))
			if tc.zoom > 1 {
				app.Post(func() { child.ZoomTo(tc.zoom, nil, false) })
				app.WaitUntil(time.Second, func() bool { return app.FindMounted("id:child").ZoomScale == tc.zoom })
			}
			app.Post(func() {
				pager.ScrollTo(core.Point{X: width}, false)
				child.ScrollTo(core.Point{X: tc.childX}, false)
			})
			at := func(id string, x core.Points) bool {
				return math.Abs(float64(app.FindMounted(id).Offset.X-x)) < 0.5
			}
			app.WaitUntil(time.Second, func() bool { return at("id:pager", width) && at("id:child", tc.childX) })

			// Begin over the middle page, clear of the handle and screen edges,
			// and travel more than half a page so UIKit settles to the next one.
			start := core.Point{X: width * 0.85, Y: height / 2}
			wantPage := core.Points(2 * width)
			if tc.dx > 0 {
				start.X = width * 0.15
				wantPage = 0
			}
			app.DragAt("id:pager", start, core.Point{X: tc.dx})
			if tc.pages {
				if p, c := pagerStarts.Load(), childStarts.Load(); p != 1 || c != 0 {
					t.Fatalf("drag starts: pager %d, child %d; want only pager", p, c)
				}
				app.WaitUntil(time.Second, func() bool { return at("id:pager", wantPage) })
				if !at("id:child", tc.childX) {
					t.Fatal("child moved while the pager took the drag")
				}
				return
			}
			if p, c := pagerStarts.Load(), childStarts.Load(); p != 0 || c != 1 {
				t.Fatalf("drag starts: pager %d, child %d; want only child", p, c)
			}
			if x := app.Find("id:child").Offset.X; x <= tc.childX+20 || !at("id:pager", width) {
				t.Fatalf("drag did not stay with the child: pager offset %g, child offset %g from %g", app.Find("id:pager").Offset.X, x, tc.childX)
			}
		})
	}
}
