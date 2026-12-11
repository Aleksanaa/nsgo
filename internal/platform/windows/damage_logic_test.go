package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMergedDamageRects(t *testing.T) {
	t.Run("drops empty and merges touching", func(t *testing.T) {
		in := []rect{
			{0, 0, 0, 10},
			{10, 10, 50, 30},
			{50, 10, 90, 30},
			{10, 30, 90, 50},
			{200, 200, 200, 200},
		}
		got := merged(append([]rect(nil), in...))
		if len(got) != 1 || got[0] != (rect{10, 10, 90, 50}) {
			t.Fatalf("merged = %v, want [{10 10 90 50}]", got)
		}
	})

	t.Run("caps at maxDamage while covering every input rect", func(t *testing.T) {
		var in []rect
		// 60 disjoint table cells across 12 rows x 5 columns.
		for row := range 12 {
			for col := range 5 {
				x := int32(col * 160)
				y := int32(row * 44)
				in = append(in, rect{x, y, x + 120, y + 24})
			}
		}
		got := merged(append([]rect(nil), in...))
		if len(got) > maxDamage {
			t.Fatalf("len(merged) = %d, want <= %d", len(got), maxDamage)
		}
		for _, want := range in {
			covered := false
			for _, g := range got {
				if g.Left <= want.Left && g.Top <= want.Top && g.Right >= want.Right && g.Bottom >= want.Bottom {
					covered = true
					break
				}
			}
			if !covered {
				t.Fatalf("input rect %v not covered by %v", want, got)
			}
		}
		// No two final rectangles should still touch.
		for i := range got {
			for j := i + 1; j < len(got); j++ {
				if got[i].touches(got[j]) {
					t.Fatalf("merged rects %v and %v still touch", got[i], got[j])
				}
			}
		}
	})
}

func TestClassifyInnerClip(t *testing.T) {
	cases := []struct {
		name       string
		style      driver.ViewStyle
		size       driver.Size
		wantKind   innerClipKind
		wantRadius float32
	}{
		{
			name:     "square bottom border row",
			style:    driver.ViewStyle{Borders: driver.Edges{Bottom: 1}, BorderColors: driver.EdgeColors{Bottom: 0x333333ff}},
			size:     driver.Size{Width: 800, Height: 36},
			wantKind: innerClipRect,
		},
		{
			name:       "uniform circular rounded container",
			style:      driver.ViewStyle{CornerRadius: 8, BorderWidth: 1, BorderColor: 0x333333ff},
			size:       driver.Size{Width: 800, Height: 600},
			wantKind:   innerClipUniformRounded,
			wantRadius: 7,
		},
		{
			name:     "border wider than radius collapses to rect",
			style:    driver.ViewStyle{CornerRadius: 2, BorderWidth: 4, BorderColor: 0x333333ff},
			size:     driver.Size{Width: 100, Height: 40},
			wantKind: innerClipRect,
		},
		{
			name:     "asymmetric borders on rounded corners stay path",
			style:    driver.ViewStyle{CornerRadius: 8, Borders: driver.Edges{Top: 1, Left: 2}},
			size:     driver.Size{Width: 200, Height: 100},
			wantKind: innerClipPath,
		},
		{
			name:     "continuous rounded corners stay path",
			style:    driver.ViewStyle{CornerRadius: 8, ContinuousCorners: true, BorderWidth: 1},
			size:     driver.Size{Width: 200, Height: 100},
			wantKind: innerClipPath,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, _, inner := tc.style.ClipBox(tc.size)
			r, kind := classifyInnerClip(inner, tc.style.ContinuousCorners && tc.style.Rounded())
			if kind != tc.wantKind || r != tc.wantRadius {
				t.Fatalf("classifyInnerClip = (%v, %v), want (%v, %v)", r, kind, tc.wantRadius, tc.wantKind)
			}
		})
	}
}

func TestGlassBlur(t *testing.T) {
	if got := glassBlur(driver.GlassClear, 300, 200); got != 1 {
		t.Fatalf("GlassClear blur = %v, want 1", got)
	}
	if got := glassBlur(driver.GlassRegular, 10, 10); got != 1 {
		t.Fatalf("small GlassRegular blur = %v, want 1", got)
	}
	if got := glassBlur(driver.GlassRegular, 300, 200); got != 7 {
		t.Fatalf("medium GlassRegular blur = %v, want 7", got)
	}
	if got := glassBlur(driver.GlassRegular, 800, 600); got != 10 {
		t.Fatalf("large GlassRegular blur = %v, want 10", got)
	}
}

func TestExpandBackdropRects(t *testing.T) {
	card1 := backdropRegion{
		write: rect{20, 20, 220, 140},
		read:  rect{0, 0, 240, 160},
	}
	card2 := backdropRegion{
		write: rect{400, 20, 600, 140},
		read:  rect{380, 0, 620, 160},
	}

	t.Run("partial child inside glass expands changed to write and drawn to read", func(t *testing.T) {
		child := []rect{{60, 50, 110, 70}}
		changed := expandBackdropRects(append([]rect(nil), child...), []backdropRegion{card1, card2}, false)
		if len(changed) != 1 || changed[0] != card1.write {
			t.Fatalf("changed = %v, want [%v]", changed, card1.write)
		}
		drawn := expandBackdropRects(append([]rect(nil), changed...), []backdropRegion{card1, card2}, true)
		if len(drawn) != 1 || drawn[0] != card1.read {
			t.Fatalf("drawn = %v, want [%v]", drawn, card1.read)
		}
		if drawn[0].intersects(card2.write) {
			t.Fatalf("drawn %v unexpectedly touched distant card2 %v", drawn[0], card2.write)
		}
	})

	t.Run("backdrop change inside blur halo outside write triggers changed and drawn", func(t *testing.T) {
		// In card1's read halo [0..20), outside card1.write [20..220).
		behind := []rect{{4, 40, 16, 60}}
		changed := expandBackdropRects(append([]rect(nil), behind...), []backdropRegion{card1, card2}, false)
		wantChanged := []rect{{4, 40, 16, 60}, card1.write}
		if len(changed) != 2 {
			t.Fatalf("changed = %v, want 2 rects covering behind and card1.write (%v)", changed, wantChanged)
		}
		drawn := expandBackdropRects(append([]rect(nil), changed...), []backdropRegion{card1, card2}, true)
		if len(drawn) != 1 || drawn[0] != card1.read {
			t.Fatalf("drawn = %v, want [%v]", drawn, card1.read)
		}
	})

	t.Run("chained neighboring and nested backdrop cards reach fixed point", func(t *testing.T) {
		// cardA's read halo overlaps cardB's write box; cardC is distant.
		cardA := backdropRegion{write: rect{20, 20, 120, 100}, read: rect{0, 0, 145, 125}}
		cardB := backdropRegion{write: rect{135, 20, 235, 100}, read: rect{110, 0, 260, 125}}
		cardC := backdropRegion{write: rect{500, 20, 600, 100}, read: rect{475, 0, 625, 125}}

		drawn := expandBackdropRects([]rect{{40, 40, 60, 60}}, []backdropRegion{cardC, cardB, cardA}, true)
		want := rect{0, 0, 260, 125}
		if len(drawn) != 1 || drawn[0] != want {
			t.Fatalf("drawn = %v, want [%v]", drawn, want)
		}
		if drawn[0].intersects(cardC.write) {
			t.Fatalf("drawn %v unexpectedly touched distant cardC", drawn[0])
		}
	})

	t.Run("merge-induced union reaching a glass card expands it", func(t *testing.T) {
		// Create >maxDamage tiny rects split around a glass card so merged()
		// bridges across the card, triggering expansion of that card.
		var in []rect
		for row := range 6 {
			for col := range 5 {
				x := int32(col * 100)
				y := int32(row * 100)
				in = append(in, rect{x, y, x + 10, y + 10})
			}
		}
		// Place a glass card strictly between two rects that merged() joins.
		bridgeCard := backdropRegion{
			write: rect{20, 0, 90, 10},
			read:  rect{10, 0, 100, 30},
		}
		got := expandBackdropRects(in, []backdropRegion{bridgeCard}, true)
		if len(got) > maxDamage {
			t.Fatalf("len(got) = %d, want <= %d", len(got), maxDamage)
		}
		for _, r := range got {
			if r.intersects(bridgeCard.write) && !r.contains(bridgeCard.read) {
				t.Fatalf("merged rect %v partially intersects bridgeCard.write %v without covering read %v", r, bridgeCard.write, bridgeCard.read)
			}
		}
	})
}

func BenchmarkMergedDamageRects(b *testing.B) {
	makeCells := func(rows, cols int) []rect {
		out := make([]rect, 0, rows*cols)
		for row := range rows {
			for col := range cols {
				x := int32(col * 140)
				y := int32(row * 34)
				out = append(out, rect{x, y, x + 110, y + 22})
			}
		}
		return out
	}
	for _, tc := range []struct {
		name       string
		rows, cols int
	}{
		{"DataTableTick40Cells", 10, 4},
		{"DataTableScroll100Cells", 20, 5},
	} {
		b.Run(tc.name, func(b *testing.B) {
			src := makeCells(tc.rows, tc.cols)
			scratch := make([]rect, len(src))
			b.ReportAllocs()
			for b.Loop() {
				copy(scratch, src)
				_ = merged(scratch)
			}
		})
	}
}

func BenchmarkClassifyInnerClip(b *testing.B) {
	rowStyle := driver.ViewStyle{Borders: driver.Edges{Bottom: 1}, BorderColors: driver.EdgeColors{Bottom: 0x333333ff}}
	size := driver.Size{Width: 960, Height: 34}
	b.ReportAllocs()
	for b.Loop() {
		_, _, _, _, inner := rowStyle.ClipBox(size)
		_, _ = classifyInnerClip(inner, false)
	}
}
