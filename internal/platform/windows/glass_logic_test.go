package windows

import "testing"

func TestComputeGlassClip(t *testing.T) {
	const inf = float32(1e7)

	t.Run("unclipped leaves full target and texture bounds unchanged", func(t *testing.T) {
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 20, 40, -inf, -inf, inf, inf, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.cropped || gc.clipped {
			t.Fatalf("expected unclipped, got cropped=%v clipped=%v", gc.cropped, gc.clipped)
		}
		if gc.src != (rectU{0, 0, 320, 260}) {
			t.Fatalf("src = %v, want full target", gc.src)
		}
		if gc.sample != ([4]float32{0, 0, 199, 159}) {
			t.Fatalf("sample = %v, want [0 0 199 159]", gc.sample)
		}
	})

	t.Run("exact matching clip box counts as unclipped", func(t *testing.T) {
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 20, 40, 20, 40, 220, 200, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.cropped || gc.clipped {
			t.Fatalf("expected unclipped, got cropped=%v clipped=%v", gc.cropped, gc.clipped)
		}
		if gc.sample != ([4]float32{0, 0, 199, 159}) {
			t.Fatalf("sample = %v, want [0 0 199 159]", gc.sample)
		}
	})

	t.Run("scroll top clip crops top of target and clamps minY", func(t *testing.T) {
		// 200x160 card at (20, -110) inside scroll clip [20, 40, 280, 240] -> 10pt visible at y=40..50.
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 20, -110, 20, 40, 280, 240, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if !gc.cropped || !gc.clipped {
			t.Fatalf("expected cropped and clipped, got cropped=%v clipped=%v", gc.cropped, gc.clipped)
		}
		if gc.src != (rectU{0, 40, 320, 260}) {
			t.Fatalf("src = %v, want {0 40 320 260}", gc.src)
		}
		if gc.sample != ([4]float32{0, 150, 199, 159}) {
			t.Fatalf("sample = %v, want [0 150 199 159]", gc.sample)
		}
	})

	t.Run("scroll bottom clip crops bottom of target and clamps maxY", func(t *testing.T) {
		// 200x160 card at (20, 230) inside scroll clip [20, 40, 280, 240] -> 10pt visible at y=230..240.
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 20, 230, 20, 40, 280, 240, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if !gc.cropped || !gc.clipped {
			t.Fatalf("expected cropped and clipped, got cropped=%v clipped=%v", gc.cropped, gc.clipped)
		}
		if gc.src != (rectU{0, 0, 320, 240}) {
			t.Fatalf("src = %v, want {0 0 320 240}", gc.src)
		}
		if gc.sample != ([4]float32{0, 0, 199, 9}) {
			t.Fatalf("sample = %v, want [0 0 199 9]", gc.sample)
		}
	})

	t.Run("left window edge clip clamps minX", func(t *testing.T) {
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, -190, 40, -inf, -inf, inf, inf, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.cropped || !gc.clipped {
			t.Fatalf("expected clipped without target crop, got cropped=%v clipped=%v", gc.cropped, gc.clipped)
		}
		if gc.sample != ([4]float32{190, 0, 199, 159}) {
			t.Fatalf("sample = %v, want [190 0 199 159]", gc.sample)
		}
	})

	t.Run("right window edge clip clamps maxX", func(t *testing.T) {
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 310, 40, -inf, -inf, inf, inf, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.cropped || !gc.clipped {
			t.Fatalf("expected clipped without target crop, got cropped=%v clipped=%v", gc.cropped, gc.clipped)
		}
		if gc.sample != ([4]float32{0, 0, 9, 159}) {
			t.Fatalf("sample = %v, want [0 0 9 159]", gc.sample)
		}
	})

	t.Run("fractional slide-in rounds inward to avoid transparent edge texels", func(t *testing.T) {
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, -190.4, 40, -inf, -inf, inf, inf, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.sample != ([4]float32{191, 0, 199, 159}) {
			t.Fatalf("sample = %v, want [191 0 199 159]", gc.sample)
		}
	})

	t.Run("sub-pixel sliver collapses cleanly to one valid texel", func(t *testing.T) {
		gc, ok := computeGlassClip(200, 160, 200, 160, 1, 1, -199.4, 40, -inf, -inf, inf, inf, 320, 260, 1)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.sample != ([4]float32{199, 0, 199, 159}) {
			t.Fatalf("sample = %v, want [199 0 199 159]", gc.sample)
		}
	})

	t.Run("high DPI scaling maps DIP clips to target and texture pixels", func(t *testing.T) {
		// scale=1.5, target 480x390 px (320x260 DIPs), box 200x160 DIPs (300x240 px).
		gc, ok := computeGlassClip(200, 160, 300, 240, 1, 1, 20, -110, 20, 40, 280, 240, 480, 390, 1.5)
		if !ok {
			t.Fatal("expected visible")
		}
		if gc.src != (rectU{0, 60, 480, 390}) {
			t.Fatalf("src = %v, want {0 60 480 390}", gc.src)
		}
		if gc.sample != ([4]float32{0, 225, 299, 239}) {
			t.Fatalf("sample = %v, want [0 225 299 239]", gc.sample)
		}
	})

	t.Run("completely clipped outside scroll or window reports invisible", func(t *testing.T) {
		if _, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 20, -200, 20, 40, 280, 240, 320, 260, 1); ok {
			t.Fatal("expected invisible above scroll clip")
		}
		if _, ok := computeGlassClip(200, 160, 200, 160, 1, 1, -200, 40, -inf, -inf, inf, inf, 320, 260, 1); ok {
			t.Fatal("expected invisible left of window")
		}
		if _, ok := computeGlassClip(200, 160, 200, 160, 1, 1, 320, 40, -inf, -inf, inf, inf, 320, 260, 1); ok {
			t.Fatal("expected invisible right of window")
		}
	})
}
