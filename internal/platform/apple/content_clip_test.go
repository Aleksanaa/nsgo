package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestNeedsClippedContentThresholds(t *testing.T) {
	cases := []struct {
		name  string
		size  driver.Size
		scale float64
		want  bool
	}{
		{"small paragraph 2x", driver.Size{Width: 680, Height: 400}, 2, false},
		{"exact 2048x2048 at 2x", driver.Size{Width: 1024, Height: 1024}, 2, false},
		{"over 2048x2048 area at 2x", driver.Size{Width: 1025, Height: 1024}, 2, true},
		{"wide code block 6264x753 at 2x", driver.Size{Width: 6264, Height: 753}, 2, true},
		{"single ultra-wide line 3000x20 at 2x", driver.Size{Width: 3000, Height: 20}, 2, true},
		{"exact 4096px dim at 2x", driver.Size{Width: 2048, Height: 20}, 2, false},
		{"1x monitor below threshold", driver.Size{Width: 1500, Height: 1500}, 1, false},
		{"3x iPhone short block below threshold", driver.Size{Width: 390, Height: 1000}, 3, false},
		{"3x iPhone tall block over 4096px dim", driver.Size{Width: 390, Height: 1400}, 3, true},
		{"3x iPhone text past Metal 16384px limit", driver.Size{Width: 390, Height: 5500}, 3, true},
		{"zero size", driver.Size{}, 2, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := NeedsClippedContent(driver.Bounds{Size: tc.size}, tc.scale)
			if got != tc.want {
				t.Fatalf("NeedsClippedContent(%+v, %v) = %v, want %v", tc.size, tc.scale, got, tc.want)
			}
		})
	}
}

func TestPlanTextContentFrameClipsAndFollowsScrollWithHysteresis(t *testing.T) {
	full := driver.Bounds{Size: driver.Size{Width: 6264, Height: 753}}
	viewSize := full.Size

	// Initial viewport at origin (680x320) pads only the far edges (+128pt).
	vis0 := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 680, Height: 320}}
	laid0, clipped, ok := PlanTextContentFrame(full, viewSize, 2, true, vis0, true, driver.Bounds{}, false, true)
	if !ok || !clipped {
		t.Fatalf("initial plan = (%+v, clipped=%v, ok=%v), want clipped+ok", laid0, clipped, ok)
	}
	want0 := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 808, Height: 448}}
	if laid0 != want0 {
		t.Fatalf("initial clipped frame = %+v, want %+v", laid0, want0)
	}

	// Scrolling 100pt right stays inside the 128pt buffer: zero frame change.
	vis1 := driver.Bounds{Origin: driver.Point{X: 100, Y: 0}, Size: driver.Size{Width: 680, Height: 320}}
	laid1, clipped, ok := PlanTextContentFrame(full, viewSize, 2, true, vis1, true, laid0, true, true)
	if !ok || !clipped || laid1 != laid0 {
		t.Fatalf("within-margin scroll = (%+v, clipped=%v, ok=%v), want unchanged %+v", laid1, clipped, ok, laid0)
	}

	// Scrolling 150pt right crosses the buffer edge and recenters a padded window.
	vis2 := driver.Bounds{Origin: driver.Point{X: 150, Y: 0}, Size: driver.Size{Width: 680, Height: 320}}
	laid2, clipped, ok := PlanTextContentFrame(full, viewSize, 2, true, vis2, true, laid0, true, true)
	want2 := driver.Bounds{Origin: driver.Point{X: 22, Y: 0}, Size: driver.Size{Width: 936, Height: 448}}
	if !ok || !clipped || laid2 != want2 {
		t.Fatalf("past-margin scroll = (%+v, clipped=%v, ok=%v), want %+v", laid2, clipped, ok, want2)
	}

	// Scrolling back 100pt left stays inside laid2 without redrawing.
	vis3 := driver.Bounds{Origin: driver.Point{X: 50, Y: 0}, Size: driver.Size{Width: 680, Height: 320}}
	laid3, _, _ := PlanTextContentFrame(full, viewSize, 2, true, vis3, true, laid2, true, true)
	if laid3 != laid2 {
		t.Fatalf("scroll back inside buffer = %+v, want unchanged %+v", laid3, laid2)
	}

	// Scrolling offscreen reports ok=false.
	_, clipped, ok = PlanTextContentFrame(full, viewSize, 2, true, driver.Bounds{}, false, laid2, true, true)
	if !clipped || ok {
		t.Fatalf("offscreen plan = (clipped=%v, ok=%v), want clipped=true ok=false", clipped, ok)
	}
}

func TestPlanTextContentFrameShrinksPreviouslyUnclippedAndPreservesTransforms(t *testing.T) {
	full := driver.Bounds{Size: driver.Size{Width: 6264, Height: 753}}
	vis := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 680, Height: 320}}

	// While transformed/zoomed (canClip=false), keep the full frame.
	unclipped, clipped, ok := PlanTextContentFrame(full, full.Size, 2, false, vis, true, driver.Bounds{}, false, true)
	if !ok || clipped || unclipped != full {
		t.Fatalf("transformed plan = (%+v, clipped=%v, ok=%v), want full %+v", unclipped, clipped, ok, full)
	}

	// Once clipping resumes, shrink the oversized full frame to the padded window.
	shrunk, clipped, ok := PlanTextContentFrame(full, full.Size, 2, true, vis, true, full, true, true)
	want := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 808, Height: 448}}
	if !ok || !clipped || shrunk != want {
		t.Fatalf("resumed clip plan = (%+v, clipped=%v, ok=%v), want %+v", shrunk, clipped, ok, want)
	}
}

func TestPlanTextContentFrameIncludesInkOverhangAtEdges(t *testing.T) {
	viewSize := driver.Size{Width: 5000, Height: 800}
	full := driver.Bounds{Origin: driver.Point{X: -4, Y: -3}, Size: driver.Size{Width: 5008, Height: 806}}
	vis := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 600, Height: 300}}

	got, clipped, ok := PlanTextContentFrame(full, viewSize, 2, true, vis, true, driver.Bounds{}, false, true)
	want := driver.Bounds{Origin: driver.Point{X: -4, Y: -3}, Size: driver.Size{Width: 732, Height: 431}}
	if !ok || !clipped || got != want {
		t.Fatalf("overhang plan = (%+v, clipped=%v, ok=%v), want %+v", got, clipped, ok, want)
	}
}

func TestPlanTextContentFrameSmallTextKeepsKeptContentBelowCap(t *testing.T) {
	laid := driver.Bounds{Size: driver.Size{Width: 400, Height: 40}}
	need := driver.Bounds{Size: driver.Size{Width: 320, Height: 40}}
	got, clipped, ok := PlanTextContentFrame(need, need.Size, 2, true, need, true, laid, true, true)
	if !ok || clipped || got != laid {
		t.Fatalf("small text kept = (%+v, clipped=%v, ok=%v), want kept %+v", got, clipped, ok, laid)
	}

	// Do not let KeptContent bloat a layer past the clipping threshold.
	hugeLaid := driver.Bounds{Size: driver.Size{Width: 2500, Height: 100}}
	near := driver.Bounds{Size: driver.Size{Width: 1800, Height: 100}}
	got, clipped, ok = PlanTextContentFrame(near, near.Size, 2, true, near, true, hugeLaid, true, true)
	if !ok || clipped || got != near {
		t.Fatalf("capped kept = (%+v, clipped=%v, ok=%v), want exact %+v", got, clipped, ok, near)
	}
}

func TestPlanTextContentFrame3xTallTextScrollsWithinMetalLimit(t *testing.T) {
	// 390x6000 pt at 3x scale = 1170x18000 px unclipped, which would exceed Metal's 16,384 px limit.
	const scale = 3.0
	const metalLimitPx = 16384.0
	full := driver.Bounds{Size: driver.Size{Width: 390, Height: 6000}}

	// Initial iPhone viewport [0, 844).
	vis0 := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 390, Height: 844}}
	laid0, clipped, ok := PlanTextContentFrame(full, full.Size, scale, true, vis0, true, driver.Bounds{}, false, true)
	if !ok || !clipped {
		t.Fatalf("3x initial plan = (%+v, clipped=%v, ok=%v), want clipped+ok", laid0, clipped, ok)
	}
	want0 := driver.Bounds{Origin: driver.Point{X: 0, Y: 0}, Size: driver.Size{Width: 390, Height: 972}}
	if laid0 != want0 {
		t.Fatalf("3x initial clipped frame = %+v, want %+v", laid0, want0)
	}
	if float64(laid0.Size.Height)*scale >= metalLimitPx {
		t.Fatalf("3x clipped height %v px >= Metal limit %v", float64(laid0.Size.Height)*scale, metalLimitPx)
	}

	// Small vertical scroll within the 128pt margin reuses laid0 without redraw.
	vis1 := driver.Bounds{Origin: driver.Point{X: 0, Y: 100}, Size: driver.Size{Width: 390, Height: 844}}
	laid1, clipped, ok := PlanTextContentFrame(full, full.Size, scale, true, vis1, true, laid0, true, true)
	if !ok || !clipped || laid1 != laid0 {
		t.Fatalf("3x within-margin scroll = (%+v, clipped=%v, ok=%v), want unchanged %+v", laid1, clipped, ok, laid0)
	}

	// Scrolling down to Y=2000 shifts the slice window around [2000, 2844).
	vis2 := driver.Bounds{Origin: driver.Point{X: 0, Y: 2000}, Size: driver.Size{Width: 390, Height: 844}}
	laid2, clipped, ok := PlanTextContentFrame(full, full.Size, scale, true, vis2, true, laid0, true, true)
	want2 := driver.Bounds{Origin: driver.Point{X: 0, Y: 1872}, Size: driver.Size{Width: 390, Height: 1100}}
	if !ok || !clipped || laid2 != want2 {
		t.Fatalf("3x mid-scroll frame = (%+v, clipped=%v, ok=%v), want %+v", laid2, clipped, ok, want2)
	}

	// Scrolling to the bottom clamps to full height.
	vis3 := driver.Bounds{Origin: driver.Point{X: 0, Y: 5156}, Size: driver.Size{Width: 390, Height: 844}}
	laid3, clipped, ok := PlanTextContentFrame(full, full.Size, scale, true, vis3, true, laid2, true, true)
	want3 := driver.Bounds{Origin: driver.Point{X: 0, Y: 5028}, Size: driver.Size{Width: 390, Height: 972}}
	if !ok || !clipped || laid3 != want3 {
		t.Fatalf("3x bottom-scroll frame = (%+v, clipped=%v, ok=%v), want %+v", laid3, clipped, ok, want3)
	}

	// Scrolling past the text signals eviction (ok=false).
	if _, clipped, ok := PlanTextContentFrame(full, full.Size, scale, true, driver.Bounds{}, false, laid3, true, true); !clipped || ok {
		t.Fatalf("3x offscreen plan = (clipped=%v, ok=%v), want clipped=true ok=false", clipped, ok)
	}
}
