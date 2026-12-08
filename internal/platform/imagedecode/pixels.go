//go:build !nsgo_noimagedecode

package imagedecode

import (
	"bytes"
	"image"
	"image/png"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

// FromPixels returns the pixels of an ImageSource, as the core copied them (driver.CopyPixels: at the origin, rows without padding), as a still image in layout: a copy, so the core's buffer stays as it was, and nothing decodes. Its size is a point a pixel.
func FromPixels(p *image.RGBA, layout Layout) *Image {
	pix, w, h := svgdecode.CopyPixels(p)
	if layout == BGRA {
		swapRB(pix)
	}
	return &Image{Width: w, Height: h, Size: driver.Size{Width: driver.Points(w), Height: driver.Points(h)},
		Frames: []Frame{{Pix: pix}}}
}

// FromCompressed decodes level 0 of c into a one-frame premultiplied Image in layout.
func FromCompressed(c *driver.CompressedImage, layout Layout) (*Image, error) {
	rgba, err := driver.DecodeCompressedImageToRGBA(c)
	if err != nil {
		return nil, err
	}
	w, h := rgba.Rect.Dx(), rgba.Rect.Dy()
	pix := rgba.Pix
	if layout == BGRA {
		swapRB(pix)
	}
	return &Image{
		Format: KTX2,
		Width:  w,
		Height: h,
		Size:   driver.Size{Width: driver.Points(w), Height: driver.Points(h)},
		Frames: []Frame{{Pix: pix}},
	}, nil
}

// AsPNG returns src with its Pixels, when it has them, as the Data of a PNG, for the backends that show images only from encoded bytes; it leaves any other source as it is. The PNG is written without compression, as it is decoded at once in the same process. Each call encodes anew: a backend keeps the PNG of the copy a view shows, which the core sends again when only the look changes.
func AsPNG(src driver.ImageSource) driver.ImageSource {
	if src.Pixels == nil {
		return src
	}
	p := src.Pixels
	src.Pixels, src.URI = nil, ""
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&b, p); err != nil {
		return src
	}
	src.Data = b.Bytes()
	return src
}
