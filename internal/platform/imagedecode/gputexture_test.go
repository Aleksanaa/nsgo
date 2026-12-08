package imagedecode

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDecodeStraightAndGPUTexture(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	src.SetNRGBA(0, 0, color.NRGBA{200, 100, 50, 128})
	src.SetNRGBA(1, 0, color.NRGBA{200, 100, 50, 0})
	src.SetNRGBA(2, 0, color.NRGBA{10, 20, 30, 255})
	src.SetNRGBA(3, 0, color.NRGBA{255, 255, 255, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}

	// Straight alpha preserves RGB where alpha == 0 and semi-transparent pixels.
	straightImg, err := Decode(buf.Bytes(), Options{Layout: RGBA, Straight: true})
	if err != nil {
		t.Fatalf("Decode straight: %v", err)
	}
	got := straightImg.Frames[0].Pix
	if !bytes.Equal(got[:16], src.Pix[:16]) {
		t.Fatalf("straight row 0 = %v, want %v", got[:16], src.Pix[:16])
	}

	// Premultiplied default zeroes RGB where alpha == 0 and scales semi-transparent pixels.
	premulImg, err := Decode(buf.Bytes(), Options{Layout: RGBA})
	if err != nil {
		t.Fatalf("Decode premul: %v", err)
	}
	if p := premulImg.Frames[0].Pix[4:8]; p[0] != 0 || p[1] != 0 || p[2] != 0 || p[3] != 0 {
		t.Fatalf("premul alpha=0 pixel = %v, want [0 0 0 0]", p)
	}
	if p := premulImg.Frames[0].Pix[0:4]; p[0] != 100 || p[1] != 50 || p[2] != 25 || p[3] != 128 {
		t.Fatalf("premul alpha=128 pixel = %v, want [100 50 25 128]", p)
	}

	// DecodeGPUTexture builds full mip chain and BGRA swizzle cleanly.
	td, code, imgErr, err := DecodeGPUTexture(buf.Bytes(), driver.GPUFormatBGRA8Unorm, driver.GPUAlphaStraight, 0, true, 4096)
	if err != nil || code != 0 || imgErr != "" {
		t.Fatalf("DecodeGPUTexture: code=%d imgErr=%q err=%v", code, imgErr, err)
	}
	if td.Width != 4 || td.Height != 4 || td.MipLevels != 3 || len(td.Levels) != 3 {
		t.Fatalf("DecodeGPUTexture metadata = %+v", td)
	}
	// Pixel (2, 0) was RGB(10, 20, 30, 255) -> BGRA(30, 20, 10, 255).
	if p := td.Levels[0][8:12]; p[0] != 30 || p[1] != 20 || p[2] != 10 || p[3] != 255 {
		t.Fatalf("BGRA pixel (2,0) = %v, want [30 20 10 255]", p)
	}

	// Corrupt bytes report driver.ImageDecode.
	_, code, imgErr, err = DecodeGPUTexture([]byte("corrupt"), driver.GPUFormatRGBA8Unorm, driver.GPUAlphaPremultiplied, 0, false, 4096)
	if err == nil || code != driver.GPUErrorFailed || imgErr != driver.ImageDecode {
		t.Fatalf("corrupt DecodeGPUTexture = code=%d imgErr=%q err=%v", code, imgErr, err)
	}

	// Oversized texture reports GPUErrorInvalidDescriptor.
	_, code, imgErr, err = DecodeGPUTexture(buf.Bytes(), driver.GPUFormatRGBA8Unorm, driver.GPUAlphaPremultiplied, 0, false, 2)
	if err == nil || code != driver.GPUErrorInvalidDescriptor || imgErr != "" {
		t.Fatalf("oversized DecodeGPUTexture = code=%d imgErr=%q err=%v", code, imgErr, err)
	}
}
