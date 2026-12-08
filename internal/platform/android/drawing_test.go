//go:build android

package android

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCanvasAtlasWire(t *testing.T) {
	src := driver.ImageSource{URI: "asset:atlas.png"}
	tile := driver.Bounds{Origin: driver.Point{X: 12, Y: 24}, Size: driver.Size{Width: 8, Height: 4}}
	tint := driver.RGBA(0xff4020, 0.25)
	d := driver.NewDrawing(nil).SetImageSmoothing(false).
		DrawAtlas(src, []driver.AtlasSprite{
			{Rect: tile, Transform: driver.AtlasTransform{A: -2, D: 2, TX: 16, TY: 32}, Color: tint},
			{Rect: tile, Transform: driver.AtlasTransform{B: -2, C: 2, TX: 6, TY: 4}},
		}).
		SetAlpha(0.5)
	var w writer
	writeDrawing(&w, d)
	r := reader{buf: w.buf}
	length := r.u32()
	before := len(r.buf)
	if kind := r.byte(); kind != 41 {
		t.Fatalf("atlas kind = %d, want 41", kind)
	}
	if key, nearest, count := r.str(), r.byte(), r.u32(); key != src.Key() || nearest != 1 || count != 2 {
		t.Fatalf("encoded atlas is %q with sampling %d and %d sprites", key, nearest, count)
	}
	wantFloats := [][]float32{
		{12, 24, 8, 4, -2, 0, 0, 2, 16, 32},
		{12, 24, 8, 4, 0, -2, 2, 0, 6, 4},
	}
	wantColors := []uint32{uint32(tint), 0}
	for i := range wantFloats {
		got := make([]float32, len(wantFloats[i]))
		for j := range got {
			got[j] = r.float()
		}
		if !slices.Equal(got, wantFloats[i]) {
			t.Errorf("sprite %d floats = %v, want %v", i, got, wantFloats[i])
		}
		if col := r.u32(); col != wantColors[i] {
			t.Errorf("sprite %d color = %#x, want %#x", i, col, wantColors[i])
		}
	}
	if kind, alpha := r.byte(), r.float(); kind != byte(driver.DrawAlpha) || alpha != 0.5 {
		t.Errorf("op following the atlas is %d with alpha %v", kind, alpha)
	}
	if got := uint32(before - len(r.buf)); got != length {
		t.Errorf("read %d bytes of operations, want %d", got, length)
	}
}

// CanvasNode has no GPU path, so a DrawShader goes unwritten (#2260).
func TestCanvasLeavesShaderOpsOut(t *testing.T) {
	paint := driver.NewShaderPaint(&driver.Shader{Program: &driver.ShaderProgram{}, Lanes: []float64{1}})
	var empty, shaded writer
	writeDrawing(&empty, driver.NewDrawing(nil))
	writeDrawing(&shaded, driver.NewDrawing(nil).DrawShader(paint, 0, 0, 10, 10))
	if !slices.Equal(empty.buf, shaded.buf) {
		t.Errorf("a shader op wrote %v, an empty drawing %v", shaded.buf, empty.buf)
	}
}

// The resolution scale and its sampling follow the accessibility nodes.
func TestCanvasResolutionWire(t *testing.T) {
	for _, c := range []struct {
		resolution float32
		sampling   driver.ImageSampling
		want       float32
		nearest    byte
	}{{0, driver.ImageSamplingSmooth, 1, 0}, {0.5, driver.ImageSamplingNearest, 0.5, 1}, {1.5, driver.ImageSamplingSmooth, 1, 0}} {
		d := driver.NewDrawing(nil).FillRect(0, 0, 4, 4)
		d.Resolution, d.Upscale = c.resolution, c.sampling
		var w writer
		writeDrawing(&w, d)
		r := reader{buf: w.buf}
		n := int(r.u32())
		r.buf = r.buf[n:]
		if slots, nodes := r.u32(), r.u32(); slots != 0 || nodes != 0 {
			t.Fatalf("%d slots and %d nodes", slots, nodes)
		}
		if got, nearest := r.float(), r.byte(); got != c.want || nearest != c.nearest || len(r.buf) != 0 {
			t.Errorf("resolution %v: wrote %v nearest %d, %d bytes left; want %v nearest %d", c.resolution, got, nearest, len(r.buf), c.want, c.nearest)
		}
	}
}
