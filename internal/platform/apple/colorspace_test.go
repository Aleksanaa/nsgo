//go:build darwin && !ios && !watchos && !tvos

package apple

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCanvasDrawImageDisplayP3ColorManagement(t *testing.T) {
	// A mid-saturation patch whose Display P3 RGB values map inside sRGB gamut
	// without clipping, so CoreGraphics Display P3 -> sRGB conversion produces a
	// distinct, predictable sRGB result.
	patch := image.NewRGBA(image.Rect(0, 0, 8, 8))
	sample := color.RGBA{R: 180, G: 80, B: 40, A: 255}
	for y := range 8 {
		for x := range 8 {
			patch.SetRGBA(x, y, sample)
		}
	}

	render := func(d *driver.Drawing) color.RGBA {
		img, err := RenderDrawing(d, driver.Size{Width: 8, Height: 8}, 1)
		if err != nil {
			t.Fatalf("RenderDrawing: %v", err)
		}
		return img.RGBAAt(4, 4)
	}

	// 1. Zero-value ColorSpaceSRGB renders bit-identically.
	dSRGB := driver.NewDrawing(nil).DrawImageFrom(driver.ImageSource{Pixels: patch, Version: 1}, 0, 0, 8, 8, 0, 0, 8, 8)
	gotSRGB := render(dSRGB)
	if gotSRGB != sample {
		t.Fatalf("sRGB draw = %v, want %v", gotSRGB, sample)
	}

	// 2. Display P3 on ImageSource converts through CoreGraphics P3 -> sRGB.
	dP3 := driver.NewDrawing(nil).DrawImageFrom(driver.ImageSource{Pixels: patch, Version: 1, ColorSpace: driver.ImageColorSpaceDisplayP3}, 0, 0, 8, 8, 0, 0, 8, 8)
	gotP3 := render(dP3)
	// Exact analytical Display P3 (180, 80, 40) -> sRGB is approximately (197, 73, 21).
	diff := math.Abs(float64(gotP3.R)-float64(gotSRGB.R)) + math.Abs(float64(gotP3.G)-float64(gotSRGB.G)) + math.Abs(float64(gotP3.B)-float64(gotSRGB.B))
	if diff < 15 {
		t.Fatalf("Display P3 draw %v barely differed from sRGB %v (L1 diff %.1f), color space was not honored", gotP3, gotSRGB, diff)
	}
	if math.Abs(float64(gotP3.R)-197) > 4 || math.Abs(float64(gotP3.G)-73) > 4 || math.Abs(float64(gotP3.B)-21) > 4 {
		t.Errorf("Display P3 draw = %v, want approximately RGBA{197, 73, 21, 255}", gotP3)
	}

	// 3. Drawing.SetColorSpace overrides an sRGB source.
	dOverride := driver.NewDrawing(nil).SetColorSpace(driver.ImageColorSpaceDisplayP3).DrawImageFrom(driver.ImageSource{Pixels: patch, Version: 1}, 0, 0, 8, 8, 0, 0, 8, 8)
	gotOverride := render(dOverride)
	if gotOverride != gotP3 {
		t.Errorf("SetColorSpace(DisplayP3) = %v, want %v", gotOverride, gotP3)
	}

	// 4. DrawTintedImageFrom preserves Display P3 color space (white tint matches untinted P3).
	dTinted := driver.NewDrawing(nil).DrawTintedImageFrom(driver.ImageSource{Pixels: patch, Version: 1, ColorSpace: driver.ImageColorSpaceDisplayP3}, driver.RGBA(0xffffff, 1), 0, 0, 8, 8, 0, 0, 8, 8)
	gotTinted := render(dTinted)
	if gotTinted != gotP3 {
		t.Errorf("tinted Display P3 draw = %v, want %v", gotTinted, gotP3)
	}
}
