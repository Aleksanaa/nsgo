//go:build linux && !android

package linux

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

func needGlycin(t *testing.T) {
	t.Helper()
	if !glycinAvailable() {
		t.Skip("glycin or its loaders are not installed")
	}
}

func encodedPNG(t *testing.T, w, h int, c color.NRGBA) []byte {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestGlycinDecodesPremultipliedBGRAOutsideTheHeap(t *testing.T) {
	needGlycin(t)
	pic, err := glycinDecode(encodedPNG(t, 6, 4, color.NRGBA{255, 0, 0, 128}), decodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	defer pic.free()
	if pic.width != 6 || pic.height != 4 || pic.reduced() || pic.native == nil || pic.frames != nil {
		t.Fatalf("picture = %d×%d reduced %v native %v frames %d", pic.width, pic.height, pic.reduced(), pic.native != nil, len(pic.frames))
	}
	// Red at half alpha, premultiplied, blue first.
	if got := pic.pix[:4]; got[0] != 0 || got[1] != 0 || got[2] < 126 || got[2] > 129 || got[3] != 128 {
		t.Fatalf("first pixel = %v, want BGRA 0 0 128 128", got)
	}
}

func TestGlycinDecodesAtTheViewsSize(t *testing.T) {
	needGlycin(t)
	m := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for i := range m.Pix {
		m.Pix[i] = 200
	}
	var jb bytes.Buffer
	if err := jpeg.Encode(&jb, m, nil); err != nil {
		t.Fatal(err)
	}
	r := decodeRequest{view: driver.Size{Width: 100, Height: 75}, ratio: 2, mode: driver.Cover}
	for name, data := range map[string][]byte{"PNG": encodedPNG(t, 800, 600, color.NRGBA{1, 2, 3, 255}), "JPEG": jb.Bytes()} {
		pic, err := decodeImage(t.Context(), data, r)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sw, sh := pic.sourceSize()
		t.Logf("%s: 800×600 for a 200×150 pixel view decodes at %d×%d", name, pic.width, pic.height)
		if sw != 800 || sh != 600 {
			t.Errorf("%s: source size = %d×%d, want 800×600", name, sw, sh)
		}
		if pic.width != 200 || pic.height != 150 || pic.native == nil {
			t.Errorf("%s: decoded %d×%d native %v, want the view's 200×150 pixels outside the heap", name, pic.width, pic.height, pic.native != nil)
		}
		pic.free()
	}
}

func TestGlycinDecodesAnimations(t *testing.T) {
	needGlycin(t)
	pal := color.Palette{color.Black, color.White}
	g := &gif.GIF{LoopCount: 2}
	for i := range 3 {
		f := image.NewPaletted(image.Rect(0, 0, 4, 4), pal)
		f.Pix[0] = uint8(i % 2)
		g.Image = append(g.Image, f)
		g.Delay = append(g.Delay, 20)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, g); err != nil {
		t.Fatal(err)
	}
	pic, err := decodeImage(t.Context(), b.Bytes(), decodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	defer pic.free()
	if pic.native == nil {
		t.Fatal("glycin did not decode the GIF")
	}
	if len(pic.frames) != 3 || pic.plays != 3 {
		t.Fatalf("frames = %d, plays = %d; want 3 and 3", len(pic.frames), pic.plays)
	}
	for i, f := range pic.frames {
		if f.Delay != 200*time.Millisecond {
			t.Errorf("frame %d delay = %v, want 200ms", i, f.Delay)
		}
	}
	still, err := decodeImage(t.Context(), b.Bytes(), decodeRequest{still: true})
	if err != nil {
		t.Fatal(err)
	}
	defer still.free()
	if still.frames != nil {
		t.Errorf("a still request decoded %d frames", len(still.frames))
	}

	webp, err := os.ReadFile("../imagedecode/testdata/animated-8x8.webp")
	if err != nil {
		t.Fatal(err)
	}
	want, err := imagedecode.Decode(webp, imagedecode.Options{Layout: imagedecode.BGRA})
	if err != nil {
		t.Fatal(err)
	}
	wp, err := decodeImage(t.Context(), webp, decodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	defer wp.free()
	if wp.native == nil || len(wp.frames) != len(want.Frames) || wp.plays != want.Plays {
		t.Fatalf("WebP: native %v, %d frames playing %d; want %d frames playing %d",
			wp.native != nil, len(wp.frames), wp.plays, len(want.Frames), want.Plays)
	}
	for i := range wp.frames {
		if wp.frames[i].Delay != want.Frames[i].Delay {
			t.Errorf("WebP frame %d delay = %v, want %v", i, wp.frames[i].Delay, want.Frames[i].Delay)
		}
	}
}

func TestDecodeFallsBackWithoutGlycin(t *testing.T) {
	needGlycin(t)
	saved := glycinMimes
	glycinMimes = nil
	defer func() { glycinMimes = saved }()
	pic, err := decodeImage(t.Context(), encodedPNG(t, 3, 2, color.NRGBA{0, 0, 255, 255}), decodeRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if pic.native != nil || pic.width != 3 || pic.height != 2 {
		t.Fatalf("fallback picture = %d×%d native %v", pic.width, pic.height, pic.native != nil)
	}
}

func TestDecodeSize(t *testing.T) {
	for _, tc := range []struct {
		name   string
		r      decodeRequest
		w, h   int
		ww, wh int
	}{
		{"no view", decodeRequest{}, 800, 600, 800, 600},
		{"cover", decodeRequest{view: driver.Size{Width: 100, Height: 100}, ratio: 2, mode: driver.Cover}, 800, 600, 267, 200},
		{"contain", decodeRequest{view: driver.Size{Width: 100, Height: 100}, ratio: 2, mode: driver.Contain}, 800, 600, 200, 150},
		{"larger view", decodeRequest{view: driver.Size{Width: 1000, Height: 1000}, ratio: 1}, 800, 600, 800, 600},
		{"limit", decodeRequest{limit: 100}, 800, 600, 100, 75},
		{"center", decodeRequest{view: driver.Size{Width: 10, Height: 10}, ratio: 1, mode: driver.Center, density: 2}, 800, 600, 400, 300},
	} {
		if w, h := tc.r.decodeSize(tc.w, tc.h); w != tc.ww || h != tc.wh {
			t.Errorf("%s: decodeSize(%d, %d) = %d×%d, want %d×%d", tc.name, tc.w, tc.h, w, h, tc.ww, tc.wh)
		}
	}
}

func TestPlays(t *testing.T) {
	for _, loops := range []int{0, -1, 3} {
		pal := color.Palette{color.Black, color.White}
		g := &gif.GIF{LoopCount: loops}
		for range 2 {
			g.Image = append(g.Image, image.NewPaletted(image.Rect(0, 0, 2, 2), pal))
			g.Delay = append(g.Delay, 10)
		}
		var b bytes.Buffer
		if err := gif.EncodeAll(&b, g); err != nil {
			t.Fatal(err)
		}
		img, err := imagedecode.Decode(b.Bytes(), imagedecode.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got := imagedecode.Plays(b.Bytes()); got != img.Plays {
			t.Errorf("LoopCount %d: Plays = %d, Decode reports %d", loops, got, img.Plays)
		}
	}
}

// TestGlycinShrinksAnAnimationsFramesWithinItsBudget decodes a sticker's
// animation, whose whole frames would be over imagedecode's frame budget,
// with glycin at the size its view shows it.
func TestGlycinShrinksAnAnimationsFramesWithinItsBudget(t *testing.T) {
	needGlycin(t)
	pal := color.Palette{color.Black, color.White}
	g := &gif.GIF{}
	for i := range 60 {
		f := image.NewPaletted(image.Rect(0, 0, 512, 512), pal)
		f.Pix[i] = 1
		g.Image = append(g.Image, f)
		g.Delay = append(g.Delay, 4)
	}
	var b bytes.Buffer
	if err := gif.EncodeAll(&b, g); err != nil {
		t.Fatal(err)
	}
	if 60*512*512*4 <= imagedecode.MaxAnimationBytes {
		t.Fatal("the animation fits the budget whole")
	}
	pic, err := decodeImage(t.Context(), b.Bytes(), decodeRequest{view: driver.Size{Width: 80, Height: 80}, ratio: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer pic.free()
	if pic.native == nil || len(pic.frames) != 60 || pic.width != 160 || pic.height != 160 {
		t.Fatalf("decoded native %v, %d frames of %d×%d; want glycin's 60 frames of 160×160",
			pic.native != nil, len(pic.frames), pic.width, pic.height)
	}
}
