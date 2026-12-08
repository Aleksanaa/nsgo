//go:build nsgo_noimagedecode

package imagedecode

import (
	"context"
	"errors"
	"image"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	MaxBytes           = 4 << 20
	MaxSide            = 4096
	MaxPixels          = 16 << 20
	MaxBitmapPixels    = 1 << 26
	Oversample         = 2
	MaxOversampledSide = 1600
	MaxFrames          = 600
	MaxAnimationBytes  = 48 << 20
)

var (
	ErrFormat     = errors.New("imagedecode: unknown image format")
	ErrTooLarge   = errors.New("imagedecode: image too large")
	ErrTooComplex = errors.New("imagedecode: image too complex")
)

type Format uint8

const (
	Unknown Format = iota
	PNG
	JPEG
	GIF
	WebP
	SVG
	KTX2
)

type Layout uint8

const (
	BGRA Layout = iota
	RGBA
)

type Options struct {
	Layout Layout
	Cover  int
	Scale  float32
}

type Image struct {
	Format        Format
	Width, Height int
	Size          driver.Size
	Frames        []Frame
	Plays         int
}

type Frame struct {
	Pix   []byte
	Delay time.Duration
}

func Sniff([]byte) Format                                            { return Unknown }
func Decode([]byte, Options) (*Image, error)                         { return nil, ErrFormat }
func Size([]byte) (driver.Size, error)                               { return driver.Size{}, ErrFormat }
func SVGSize([]byte) (driver.Size, error)                            { return driver.Size{}, ErrFormat }
func Wait(context.Context) (func(), error)                           { return func() {}, nil }
func FromPixels(*image.RGBA, Layout) *Image                          { return nil }
func FromCompressed(*driver.CompressedImage, Layout) (*Image, error) { return nil, ErrFormat }
func AsPNG(src driver.ImageSource) driver.ImageSource                { return src }
func RasterizeSVG(*driver.SVG, int, int, driver.Color, Layout) (*Image, error) {
	return nil, ErrFormat
}
func FitPremultiplied([]byte, int, int, int, int) []byte { return nil }
func TintPremultiplied([]byte, Layout, driver.Color)     {}
func EncodePNG([]byte, int, int, Layout) ([]byte, error) { return nil, ErrFormat }
