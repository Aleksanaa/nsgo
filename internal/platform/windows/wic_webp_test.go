//go:build windows && !nsgo_noimagedecode

package windows

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

const wicComponentNotFound = 0x88982f50

func readWebPFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "imagedecode", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestWICWebPSelection(t *testing.T) {
	for _, name := range []string{"red-2x2.webp", "blue-half-2x2.webp", "green-half-lossy-16x16.webp"} {
		if !wicStill(readWebPFixture(t, name)) {
			t.Errorf("%s skipped WIC", name)
		}
	}
	animated := readWebPFixture(t, "animated-8x8.webp")
	if wicStill(animated) {
		t.Fatal("animated WebP selected the static WIC path")
	}
	// Keep the extended header and remove its animation flag.
	static := bytes.Clone(animated[:30])
	static[20] &^= 0x02
	if !wicStill(static) {
		t.Fatal("static extended WebP skipped WIC")
	}
	for n := range len(static) {
		if wicStill(static[:n]) {
			t.Fatalf("truncated extended WebP of %d bytes selected WIC", n)
		}
	}
	binary.LittleEndian.PutUint32(static[16:20], 9)
	if wicStill(static) {
		t.Fatal("invalid extended header size selected WIC")
	}
}

func TestWICWebPDecode(t *testing.T) {
	for _, name := range []string{"red-2x2.webp", "blue-half-2x2.webp", "green-half-lossy-16x16.webp"} {
		t.Run(name, func(t *testing.T) {
			data := readWebPFixture(t, name)
			want, err := imagedecode.Decode(data, imagedecode.Options{Layout: imagedecode.BGRA})
			if err != nil {
				t.Fatal(err)
			}
			probe, wicErr := decodeWIC(t.Context(), data, imageDecodeRequest{})
			probe.free()
			if wicErr != nil {
				if errHR(wicErr) != wicComponentNotFound {
					t.Fatal(wicErr)
				}
				t.Logf("checking Go fallback after WIC error: %v", wicErr)
			}
			for _, still := range []bool{false, true} {
				pic, err := decodeImage(t.Context(), data, still)
				if err != nil {
					t.Fatal(err)
				}
				defer pic.free()
				if (pic.native != 0) != (wicErr == nil) {
					t.Fatalf("native pixels = %#x, WIC error = %v", pic.native, wicErr)
				}
				if pic.width != want.Width || pic.height != want.Height || pic.size != want.Size || len(pic.frames) != 1 {
					t.Fatalf("WebP picture = %dx%d, size=%+v, frames=%d", pic.width, pic.height, pic.size, len(pic.frames))
				}
				tolerance := 0
				if name == "green-half-lossy-16x16.webp" {
					tolerance = 2
				}
				for i, got := range pic.frames[0].Pix {
					if difference := int(got) - int(want.Frames[0].Pix[i]); difference < -tolerance || difference > tolerance {
						t.Fatalf("BGRA byte %d = %d, want %d within %d", i, got, want.Frames[0].Pix[i], tolerance)
					}
				}
			}
		})
	}
}

func TestWICWebPResize(t *testing.T) {
	data := readWebPFixture(t, "blue-half-2x2.webp")
	probe, err := decodeWIC(t.Context(), data, imageDecodeRequest{})
	if err != nil {
		if errHR(err) != wicComponentNotFound {
			t.Fatal(err)
		}
		t.Skipf("WIC WebP codec unavailable: %v", err)
	}
	probe.free()
	for _, nearest := range []bool{false, true} {
		pic, err := decodeRequestedImage(t.Context(), data, imageDecodeRequest{
			mode: driver.Contain, view: driver.Size{Width: 1, Height: 1}, scale: 1, nearest: nearest})
		if err != nil {
			t.Fatal(err)
		}
		defer pic.free()
		wantSide := 1
		if nearest {
			wantSide = 2
		}
		if pic.native == 0 || pic.width != wantSide || pic.height != wantSide || pic.size != (driver.Size{Width: 2, Height: 2}) {
			t.Fatalf("nearest=%v: picture = %dx%d, native=%#x, size=%+v", nearest, pic.width, pic.height, pic.native, pic.size)
		}
		for i := 0; i < len(pic.frames[0].Pix); i += 4 {
			if got := pic.frames[0].Pix[i : i+4]; !bytes.Equal(got, []byte{128, 0, 0, 128}) {
				t.Fatalf("resized premultiplied BGRA = %v", got)
			}
		}
	}
}

func TestWICWebPAnimationCanvas(t *testing.T) {
	data := readWebPFixture(t, "animated-8x8.webp")
	// Enlarge the canvas to 12x12 and move the first 8x8 frame to (4,4).
	data[24], data[27] = 11, 11
	frame := bytes.Index(data, []byte("ANMF")) + 8
	data[frame], data[frame+3] = 2, 2
	for _, still := range []bool{false, true} {
		want, err := imagedecode.Decode(data, imagedecode.Options{Layout: imagedecode.BGRA, Still: still})
		if err != nil {
			t.Fatal(err)
		}
		pic, err := decodeImage(t.Context(), data, still)
		if err != nil {
			t.Fatal(err)
		}
		defer pic.free()
		if pic.native != 0 || pic.width != 12 || pic.height != 12 || pic.size != want.Size || pic.plays != want.Plays || len(pic.frames) != len(want.Frames) {
			t.Fatalf("still=%v: animation = %dx%d, native=%#x, plays=%d, frames=%d", still, pic.width, pic.height, pic.native, pic.plays, len(pic.frames))
		}
		for i, frame := range pic.frames {
			if !bytes.Equal(frame.Pix, want.Frames[i].Pix) || frame.Delay != want.Frames[i].Delay {
				t.Fatalf("still=%v: frame %d differs from the composited WebP", still, i)
			}
		}
		if !bytes.Equal(pic.frames[0].Pix[:4], []byte{0, 0, 0, 0}) || !bytes.Equal(pic.frames[0].Pix[(4*12+4)*4:][:4], []byte{0, 0, 255, 255}) {
			t.Fatalf("still=%v: first frame lost its offset or transparent canvas", still)
		}
	}
}

func TestWICWebPInvalidAndCancelled(t *testing.T) {
	data := readWebPFixture(t, "red-2x2.webp")
	for _, bad := range [][]byte{data[:12], data[:20]} {
		if pic, err := decodeImage(t.Context(), bad, false); err == nil {
			pic.free()
			t.Fatal("truncated WebP decoded")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if pic, err := decodeImage(ctx, data, false); err != context.Canceled {
		pic.free()
		t.Fatalf("cancelled WebP decode: %v", err)
	}
}
