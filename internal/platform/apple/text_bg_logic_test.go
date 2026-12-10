package apple

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPlanTextBackgroundGroupsMergesRunsAndPreservesOrder(t *testing.T) {
	pill := driver.RGB(0xF2F2F5)
	mark := driver.RGBA(0xFFF3A3, 0.8)
	clear := driver.RGBA(0xFF0000, 0)

	groups := PlanTextBackgroundGroups([]TextBgBox{
		{OriginX: 10, OriginY: 4, Width: 50, Height: 16, Radius: 4, Color: pill},
		{OriginX: 0, OriginY: 0, Width: 0, Height: 16, Radius: 4, Color: pill},    // empty: dropped
		{OriginX: 20, OriginY: 4, Width: 30, Height: 16, Radius: 4, Color: clear}, // transparent: dropped
		{OriginX: 80, OriginY: 24, Width: 40, Height: 16, Radius: 12, Color: pill},
		{OriginX: 140, OriginY: 24, Width: 20, Height: 16, Radius: 0, Color: mark},
		{OriginX: 180, OriginY: 24, Width: 6, Height: 16, Radius: 5, Color: pill},
	})
	if len(groups) != 3 {
		t.Fatalf("got %d groups, want 3 (pill, mark, pill)", len(groups))
	}

	// First group merges the two consecutive pill boxes into one tight frame.
	g0 := groups[0]
	if g0.Color != pill || len(g0.Boxes) != 2 {
		t.Fatalf("group 0 = %+v, want 2 pill boxes", g0)
	}
	wantB0 := [4]float64{10, 4, 110, 36}
	if g0.Bounds != wantB0 {
		t.Fatalf("group 0 bounds = %v, want %v", g0.Bounds, wantB0)
	}
	if g0.Boxes[0].OriginX != 0 || g0.Boxes[0].OriginY != 0 || g0.Boxes[0].Radius != 4 {
		t.Fatalf("group 0 box 0 = %+v, want local (0,0) r=4", g0.Boxes[0])
	}
	// Radius 12 on height 16 clamps to 8.
	if g0.Boxes[1].OriginX != 70 || g0.Boxes[1].OriginY != 20 || g0.Boxes[1].Radius != 8 {
		t.Fatalf("group 0 box 1 = %+v, want local (70,20) r=8", g0.Boxes[1])
	}

	// Second group is the intervening highlight color.
	if groups[1].Color != mark || len(groups[1].Boxes) != 1 {
		t.Fatalf("group 1 = %+v, want 1 mark box", groups[1])
	}

	// Third group stays separate to preserve paint order; narrow width 6 clamps radius 5 -> 3.
	g2 := groups[2]
	if g2.Color != pill || len(g2.Boxes) != 1 || g2.Boxes[0].Radius != 3 {
		t.Fatalf("group 2 = %+v, want 1 pill box with radius clamped to 3", g2)
	}
}

func TestTextBackgroundLayerZStaysStrictlyBelowSelection(t *testing.T) {
	const textBgZ, selectionZ = -3.0, -2.0
	selZ := selectionZ * 1e-5
	prev := TextBackgroundLayerZ(textBgZ, 0)
	if prev >= selZ {
		t.Fatalf("group 0 z=%g >= selection z=%g", prev, selZ)
	}
	for i := 1; i < 20; i++ {
		z := TextBackgroundLayerZ(textBgZ, i)
		if z <= prev || z >= selZ {
			t.Fatalf("group %d z=%g not strictly in (%g, %g)", i, z, prev, selZ)
		}
		prev = z
	}
	if zHigh := TextBackgroundLayerZ(textBgZ, 100000); zHigh >= selZ {
		t.Fatalf("high index z=%g >= selection z=%g", zHigh, selZ)
	}
}
