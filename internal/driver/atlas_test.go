package driver

import (
	"math"
	"slices"
	"testing"
)

func TestDrawAtlasCopiesTheSpriteList(t *testing.T) {
	crop := Bounds{Origin: Point{4, 8}, Size: Size{12, 16}}
	placement := AtlasTransform{A: 2, D: 2, TX: 11, TY: 23}
	mirrored := AtlasTransform{A: -1, D: 1, TX: 24, TY: 8}
	tint := RGBA(0xff4040, 0.5)
	sprites := []AtlasSprite{
		{Rect: crop, Transform: placement, Color: tint},
		{Rect: Bounds{}, Transform: placement},                                // empty rect skipped
		{Rect: crop, Transform: AtlasTransform{}},                             // singular transform skipped
		{Rect: crop, Transform: AtlasTransform{A: 1, B: 2, C: 2, D: 4}},       // zero-det transform skipped
		{Rect: crop, Transform: AtlasTransform{A: float32(math.NaN()), D: 1}}, // non-finite skipped
		{Rect: crop, Transform: mirrored},                                     // mirrored + zero color kept
		{Rect: crop, Transform: placement, Color: RGBA(0xffffff, 0)},          // transparent kept
	}
	src := ImageSource{URI: "asset:atlas.png"}
	d := NewDrawing(nil).DrawAtlas(src, sprites)
	sprites[0] = AtlasSprite{}
	if len(d.Ops) != 1 || d.Ops[0].Kind != DrawAtlas || d.Image(&d.Ops[0]) == nil || d.Image(&d.Ops[0]).URI != src.URI {
		t.Fatalf("got %+v, want one atlas op", d.Ops)
	}
	got := d.AtlasSprites(&d.Ops[0])
	want := AtlasSprites{
		{Rect: crop, Transform: placement, Color: tint},
		{Rect: crop, Transform: mirrored},
		{Rect: crop, Transform: placement, Color: RGBA(0xffffff, 0)},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("recorded %+v, want %+v", got, want)
	}
}

func TestCanvasDamageIncludesAnAtlasUnderChangingTransform(t *testing.T) {
	at := Bounds{Origin: Point{5, 4}, Size: Size{2, 3}}
	d := NewDrawing(nil).Translate(3, 4).DrawAtlas(ImageSource{URI: "asset:atlas.png"}, []AtlasSprite{
		{Rect: at, Transform: AtlasTransform{B: 2, C: -2, TX: 11, TY: 7}},
	})
	after := append([]DrawOp(nil), d.Ops...)
	after[0].X = 6
	want := Bounds{Origin: Point{8, 11}, Size: Size{9, 4}}
	if got, ok := CanvasDamage(d, d.Ops, after); !ok || got != want {
		t.Fatalf("got %v, %v, want %v", got, ok, want)
	}
}

func TestCanvasDamageIncludesMirroredAtlasSprite(t *testing.T) {
	at := Bounds{Size: Size{Width: 10, Height: 6}}
	d := NewDrawing(nil).Translate(2, 3).DrawAtlas(ImageSource{URI: "asset:atlas.png"}, []AtlasSprite{
		{Rect: at, Transform: AtlasTransform{A: -1, D: 1, TX: 20, TY: 5}, Color: RGB(0xff0000)},
	})
	after := append([]DrawOp(nil), d.Ops...)
	after[0].X = 7
	// Before: local [0..10]x[0..6] -> [10..20]x[5..11] -> + (2,3) = [12..22]x[8..14]
	// After:  + (7,3) = [17..27]x[8..14]; union = [12..27]x[8..14] -> origin (12, 8), size (15, 6)
	want := Bounds{Origin: Point{12, 8}, Size: Size{15, 6}}
	if got, ok := CanvasDamage(d, d.Ops, after); !ok || got != want {
		t.Fatalf("got %v, %v, want %v", got, ok, want)
	}
}

func TestDrawAtlasKeepsSavedSampling(t *testing.T) {
	d := NewDrawing(nil)
	src := ImageSource{URI: "atlas.png"}
	sprites := []AtlasSprite{{
		Rect:      Bounds{Size: Size{Width: 16, Height: 16}},
		Transform: AtlasTransform{A: 8, D: 8},
	}}
	d.DrawAtlas(src, sprites)
	d.Save().SetImageSmoothing(false).DrawAtlas(src, sprites)
	d.Save().SetImageSmoothing(true).Restore().DrawAtlas(src, sprites)
	d.Restore().DrawAtlas(src, sprites)
	want := []ImageSampling{ImageSamplingSmooth, ImageSamplingNearest, ImageSamplingNearest, ImageSamplingSmooth}
	var got []ImageSampling
	for _, op := range d.Ops {
		if op.Kind == DrawAtlas {
			got = append(got, op.Sampling)
		}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("atlas sampling = %v, want %v", got, want)
	}
}

func TestConsecutiveImageOpsShareImageEntry(t *testing.T) {
	a := ImageSource{URI: "asset:atlas-a.png"}
	b := ImageSource{URI: "asset:atlas-b.png"}
	d := NewDrawing(nil)
	for i := range 50 {
		d.DrawImageFrom(a, 0, 0, 16, 16, float32(i*16), 0, 16, 16)
	}
	d.DrawImage(b, 0, 16)
	d.DrawTintedImageIn(b, RGB(0xff0000), 16, 16, 16, 16)
	if len(d.Images) != 2 {
		t.Fatalf("stored %d images, want 2 shared entries", len(d.Images))
	}
	if d.Image(&d.Ops[0]).URI != a.URI || d.Image(&d.Ops[49]).URI != a.URI || d.Image(&d.Ops[50]).URI != b.URI || d.Image(&d.Ops[51]).URI != b.URI {
		t.Fatalf("image lookup mismatch across shared entries")
	}
}

func drawSpriteFrame(d *Drawing, atlas, hud ImageSource, sprites []AtlasSprite, frame int) {
	d.Reset()
	shift := float32(frame % 64)
	for range 4 {
		d.DrawAtlas(atlas, sprites)
	}
	for i := range 256 {
		x := float32(i%32)*16 + shift
		y := float32(i/32) * 16
		d.DrawImageFrom(atlas, 0, 0, 32, 32, x, y, 16, 16)
	}
	for i := range 16 {
		d.DrawTintedImageFrom(hud, RGBA(0xffcc66, 0.75), 0, 0, 16, 16, float32(i*16), 0, 16, 16)
	}
}

func spriteFrameInputs() (atlas, hud ImageSource, sprites []AtlasSprite) {
	atlas = ImageSource{URI: "asset:sprites.png"}
	hud = ImageSource{URI: "asset:hud.png"}
	sprites = make([]AtlasSprite, 100)
	for i := range sprites {
		xform := AtlasTransform{A: 1, D: 1, TX: float32((i % 10) * 20), TY: float32((i / 10) * 20)}
		if i%2 == 1 {
			xform.A = -1
			xform.TX += 32
		}
		col := RGBA(0xffffff, 0.9)
		if i%4 == 0 {
			col = RGBA(0xff6040, 0.9)
		}
		sprites[i] = AtlasSprite{
			Rect:      Bounds{Origin: Point{X: Points((i % 8) * 32), Y: Points((i / 8) * 32)}, Size: Size{Width: 32, Height: 32}},
			Transform: xform,
			Color:     col,
		}
	}
	return
}

func TestDrawImageAndAtlasZeroAllocInReusedDrawing(t *testing.T) {
	atlas, hud, sprites := spriteFrameInputs()
	d := NewDrawing(nil)
	// Warm up buffers to steady-state capacity.
	drawSpriteFrame(d, atlas, hud, sprites, 0)
	if len(d.Ops) != 4+256+16 || len(d.Sprites) != 400 || len(d.Images) != 2 {
		t.Fatalf("unexpected frame counts: ops=%d sprites=%d images=%d", len(d.Ops), len(d.Sprites), len(d.Images))
	}
	frame := 1
	allocs := testing.AllocsPerRun(20, func() {
		drawSpriteFrame(d, atlas, hud, sprites, frame)
		frame++
	})
	if allocs != 0 {
		t.Fatalf("steady-state reused Drawing allocated %.2f times per run, want 0", allocs)
	}
}

func BenchmarkDrawImageAndAtlasReused(b *testing.B) {
	atlas, hud, sprites := spriteFrameInputs()
	d := NewDrawing(nil)
	drawSpriteFrame(d, atlas, hud, sprites, 0)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		drawSpriteFrame(d, atlas, hud, sprites, i+1)
	}
}
