//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"errors"
	"image"
	"image/png"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

// RasterizeSVG draws a parsed *driver.SVG into a width×height premultiplied bitmap in layout (BGRA or RGBA), painting currentColor with color (black when zero), fitted and centered while preserving aspect ratio.
func RasterizeSVG(s *driver.SVG, width, height int, color driver.Color, layout Layout) (*Image, error) {
	pix, err := svgdecode.Rasterize(s, width, height, color)
	if err != nil {
		return nil, err
	}
	if layout == BGRA {
		swapRB(pix)
	}
	pw, ph := s.Size()
	return &Image{
		Format: SVG,
		Width:  width,
		Height: height,
		Size:   driver.Size{Width: pw, Height: ph},
		Frames: []Frame{{Pix: pix}},
	}, nil
}

// FitPremultiplied fits a premultiplied 4-byte-per-pixel image (RGBA or BGRA) into a dstW×dstH buffer, centered with its aspect ratio preserved. Area averaging is used when downscaling and bilinear interpolation when upscaling.
func FitPremultiplied(pix []byte, srcW, srcH, dstW, dstH int) []byte {
	return svgdecode.FitPremultiplied(pix, srcW, srcH, dstW, dstH)
}

// TintPremultiplied replaces the RGB channels of a premultiplied bitmap with color scaled by each pixel's alpha, preserving alpha.
func TintPremultiplied(pix []byte, layout Layout, color driver.Color) {
	r := uint32((color >> 24) & 0xff)
	g := uint32((color >> 16) & 0xff)
	b := uint32((color >> 8) & 0xff)
	for i := 0; i+3 < len(pix); i += 4 {
		a := uint32(pix[i+3])
		if a == 0 {
			pix[i], pix[i+1], pix[i+2] = 0, 0, 0
			continue
		}
		pr := byte((r*a + 127) / 255)
		pg := byte((g*a + 127) / 255)
		pb := byte((b*a + 127) / 255)
		if layout == BGRA {
			pix[i], pix[i+1], pix[i+2] = pb, pg, pr
		} else {
			pix[i], pix[i+1], pix[i+2] = pr, pg, pb
		}
	}
}

// EncodePNG encodes a premultiplied RGBA or BGRA pixel buffer as a straight-alpha PNG.
func EncodePNG(pix []byte, width, height int, layout Layout) ([]byte, error) {
	if width <= 0 || height <= 0 || len(pix) < width*height*4 {
		return nil, errors.New("imagedecode: invalid bitmap for PNG")
	}
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < width*height*4; i += 4 {
		a := pix[i+3]
		if a == 0 {
			continue
		}
		var r, g, b byte
		if layout == BGRA {
			b, g, r = pix[i], pix[i+1], pix[i+2]
		} else {
			r, g, b = pix[i], pix[i+1], pix[i+2]
		}
		if a < 255 {
			r = byte(min(255, (uint32(r)*255+uint32(a)/2)/uint32(a)))
			g = byte(min(255, (uint32(g)*255+uint32(a)/2)/uint32(a)))
			b = byte(min(255, (uint32(b)*255+uint32(a)/2)/uint32(a)))
		}
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, b, a
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
