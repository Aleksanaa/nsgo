package svgdecode

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestImageSizeHeaders(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 17, 29))

	var pngBuf, jpgBuf, gifBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(&jpgBuf, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifBuf, img, nil); err != nil {
		t.Fatal(err)
	}

	// Minimal WebP VP8X header: 320x240.
	vp8x := make([]byte, 30)
	copy(vp8x[0:4], "RIFF")
	binary.LittleEndian.PutUint32(vp8x[4:8], 22)
	copy(vp8x[8:12], "WEBP")
	copy(vp8x[12:16], "VP8X")
	binary.LittleEndian.PutUint32(vp8x[16:20], 10)
	w, h := uint32(320-1), uint32(240-1)
	vp8x[24], vp8x[25], vp8x[26] = byte(w), byte(w>>8), byte(w>>16)
	vp8x[27], vp8x[28], vp8x[29] = byte(h), byte(h>>8), byte(h>>16)

	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="32"></svg>`)

	cases := []struct {
		name string
		data []byte
		want driver.Size
	}{
		{"png", pngBuf.Bytes(), driver.Size{Width: 17, Height: 29}},
		{"jpeg", jpgBuf.Bytes(), driver.Size{Width: 17, Height: 29}},
		{"gif", gifBuf.Bytes(), driver.Size{Width: 17, Height: 29}},
		{"webp_vp8x", vp8x, driver.Size{Width: 320, Height: 240}},
		{"svg", svg, driver.Size{Width: 48, Height: 32}},
	}
	for _, tc := range cases {
		got, err := ImageSize(tc.data)
		if err != nil {
			t.Errorf("%s: ImageSize error: %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: ImageSize = %v, want %v", tc.name, got, tc.want)
		}
	}
	if _, err := ImageSize([]byte("not an image")); err == nil {
		t.Error("expected error for invalid data")
	}
}
