//go:build darwin

package apple

import "testing"

func TestDrawImageFillingFillsTheContext(t *testing.T) {
	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	bitmap := func(side int) uintptr {
		ctx := cgBitmapContextCreate(0, uintptr(side), uintptr(side), 8, uintptr(side*4), srgb, premultipliedFirst|byteOrder32Little)
		if ctx == 0 {
			t.Fatal("no bitmap context")
		}
		return ctx
	}
	src := bitmap(4)
	red := cgColorCreateSRGB(1, 0, 0, 1)
	cgContextSetFillColor(src, red)
	Release(red)
	cgContextFillRect(src, Rect(0, 0, 4, 4))
	image := cgBitmapContextCreateImage(src)
	Release(src)
	defer Release(image)
	// A context in pixels, as QuickLook hands a reply, and one in points
	// of 2 pixels each.
	for _, scale := range []float64{1, 2} {
		ctx := bitmap(16)
		cgContextScaleCTM(ctx, scale, scale)
		DrawImageFilling(ctx, image)
		out := cgBitmapContextCreateImage(ctx)
		Release(ctx)
		img := readCGImageRGBA(out)
		Release(out)
		for _, p := range [][2]int{{0, 0}, {15, 0}, {0, 15}, {15, 15}, {8, 8}} {
			if c := img.RGBAAt(p[0], p[1]); c.R < 0xf0 || c.A < 0xf0 {
				t.Errorf("scale %v: pixel %v = %v, want the image's red", scale, p, c)
			}
		}
	}
}

func TestDrawImageFillingWithoutShaderOrAtlasInit(t *testing.T) {
	// cgContextGetClipBoundingBox must be registered by loadSharedCG during
	// package init so QuickLook thumbnails work without initializing canvas
	// shaders or atlases first (#4017).
	if cgContextGetClipBoundingBox == nil {
		t.Fatal("cgContextGetClipBoundingBox is nil before canvas shader/atlas init")
	}

	// Zero context or image must be a safe no-op rather than dereferencing nil.
	DrawImageFilling(0, 0)
	DrawImage(0, Rect(0, 0, 4, 4), 0)

	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	src := cgBitmapContextCreate(0, 4, 4, 8, 16, srgb, premultipliedFirst|byteOrder32Little)
	if src == 0 {
		t.Fatal("no source bitmap context")
	}
	blue := cgColorCreateSRGB(0, 0, 1, 1)
	cgContextSetFillColor(src, blue)
	Release(blue)
	cgContextFillRect(src, Rect(0, 0, 4, 4))
	img := cgBitmapContextCreateImage(src)
	Release(src)
	defer Release(img)

	DrawImageFilling(0, img)
	DrawImage(0, Rect(0, 0, 4, 4), img)

	dst := cgBitmapContextCreate(0, 8, 8, 8, 32, srgb, premultipliedFirst|byteOrder32Little)
	if dst == 0 {
		t.Fatal("no destination bitmap context")
	}
	defer Release(dst)
	DrawImageFilling(dst, 0)
	DrawImage(dst, Rect(0, 0, 8, 8), 0)
	DrawImageFilling(dst, img)

	out := cgBitmapContextCreateImage(dst)
	defer Release(out)
	rgba := readCGImageRGBA(out)
	if c := rgba.RGBAAt(4, 4); c.B < 0xf0 || c.A < 0xf0 {
		t.Fatalf("center pixel = %v, want blue fill", c)
	}
}
