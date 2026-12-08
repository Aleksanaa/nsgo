package canvastest

import (
	"image"
	"image/color"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// AtlasBatchWidth and AtlasBatchHeight are the dimensions in points of the
// 1,000-sprite batch parity pair returned by AtlasBatchPair.
const AtlasBatchWidth, AtlasBatchHeight = 320, 180

// atlasBatchSheet builds a 32×32 premultiplied RGBA sprite sheet of four
// asymmetric 16×16 tiles so horizontal and vertical mirroring and per-sprite
// color multiplication produce distinct pixels across every tile.
func atlasBatchSheet() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	for y := range 32 {
		for x := range 32 {
			tile := (x / 16) + (y/16)*2
			lx, ly := x%16, y%16
			var c color.RGBA
			switch tile {
			case 0: // asymmetric warm tile with a bright left edge and clear top-right corner
				if lx >= 12 && ly < 4 {
					c = color.RGBA{}
				} else if lx < 4 {
					c = color.RGBA{R: 250, G: 220, B: 60, A: 255}
				} else {
					a := uint8(180 + (lx*3+ly*2)%76)
					c = color.RGBA{
						R: uint8(int(a) * (200 + lx*3) / 255),
						G: uint8(int(a) * (40 + ly*6) / 255),
						B: uint8(int(a) * 30 / 255),
						A: a,
					}
				}
			case 1: // asymmetric cool tile with green top-left and deep blue bottom-right
				if lx < 6 && ly < 6 {
					c = color.RGBA{R: 40, G: 230, B: 120, A: 255}
				} else if lx >= 10 && ly >= 10 {
					c = color.RGBA{R: 20, G: 60, B: 220, A: 255}
				} else {
					a := uint8(200)
					c = color.RGBA{
						R: uint8(int(a) * (30 + lx*6) / 255),
						G: uint8(int(a) * (120 + ly*5) / 255),
						B: uint8(int(a) * 210 / 255),
						A: a,
					}
				}
			case 2: // asymmetric magenta stripes with transparent bottom-left corner
				if lx < 4 && ly >= 12 {
					c = color.RGBA{}
				} else if ly%3 == 0 {
					c = color.RGBA{R: 230, G: 50, B: 210, A: 255}
				} else {
					a := uint8(160)
					c = color.RGBA{
						R: uint8(int(a) * (100 + lx*8) / 255),
						G: uint8(int(a) * (50 + ly*8) / 255),
						B: uint8(int(a) * 200 / 255),
						A: a,
					}
				}
			case 3: // asymmetric light neutral gradient for clear tint visibility
				v := uint8(160 + (lx*4 + ly*2))
				if lx < 3 {
					v = 255
				}
				c = color.RGBA{R: v, G: v, B: v, A: 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

var atlasBatchTints = [...]driver.Color{
	driver.RGB(0xff4040),
	driver.RGBA(0x40ff60, 0.75),
	driver.RGBA(0x4080ff, 0.5),
	driver.RGB(0xffcc20),
}

// AtlasBatchSprites returns 1,000 sprites over the 32×32 sheet: half mirrored
// on X (with a subset also mirrored on Y), a quarter tinted with sRGB and
// partial-alpha colors, plus faded-only and transparent entries.
func AtlasBatchSprites() []driver.AtlasSprite {
	sprites := make([]driver.AtlasSprite, 1000)
	for i := range sprites {
		tile := i % 4
		rect := driver.Bounds{
			Origin: driver.Point{X: driver.Points((tile % 2) * 16), Y: driver.Points((tile / 2) * 16)},
			Size:   driver.Size{Width: 16, Height: 16},
		}
		tx := float32((i*37)%304) + 4
		ty := float32((i*53)%164) + 4
		xform := driver.AtlasTransform{A: 0.5, D: 0.5, TX: tx, TY: ty}
		if i%2 == 1 {
			xform.A = -0.5
			xform.TX = tx + 8
			if i%8 == 7 {
				xform.D = -0.5
				xform.TY = ty + 8
			}
		}
		var col driver.Color
		switch {
		case i%4 == 0:
			col = atlasBatchTints[(i/4)%len(atlasBatchTints)]
		case i%200 == 199:
			col = driver.RGBA(0xffffff, 0)
		case i%10 == 3:
			col = driver.RGBA(0xffffff, 0.6)
		}
		sprites[i] = driver.AtlasSprite{Rect: rect, Transform: xform, Color: col}
	}
	return sprites
}

// AtlasBatchPair returns a pair whose Got draws 1,000 sprites (half mirrored
// on X, a quarter tinted) in a single DrawAtlas call and whose Want draws the
// exact same sprites one by one with DrawImageFrom and DrawTintedImageFrom.
func AtlasBatchPair(text driver.TextEngine) Pair {
	src := driver.ImageSource{
		Pixels:  atlasBatchSheet(),
		Size:    driver.Size{Width: 32, Height: 32},
		Version: 1,
	}
	sprites := AtlasBatchSprites()

	got := driver.NewDrawing(text)
	got.SetFillColor(driver.RGB(0x162030)).FillRect(0, 0, AtlasBatchWidth, AtlasBatchHeight)
	got.Save().SetImageSmoothing(false).DrawAtlas(src, sprites).Restore()

	want := driver.NewDrawing(text)
	want.SetFillColor(driver.RGB(0x162030)).FillRect(0, 0, AtlasBatchWidth, AtlasBatchHeight)
	want.Save().SetImageSmoothing(false)
	for _, sp := range sprites {
		t, r := sp.Transform, sp.Rect
		sx, sy, sw, sh := float32(r.Origin.X), float32(r.Origin.Y), float32(r.Size.Width), float32(r.Size.Height)
		want.Save()
		want.Transform(t.A, t.B, t.C, t.D, t.TX, t.TY)
		if sp.Color == 0 || sp.Color == 0xffffffff {
			want.DrawImageFrom(src, sx, sy, sw, sh, 0, 0, sw, sh)
		} else {
			want.DrawTintedImageFrom(src, sp.Color, sx, sy, sw, sh, 0, 0, sw, sh)
		}
		want.Restore()
	}
	want.Restore()

	return Pair{
		Name:      "atlas-batch-1000-mirror-tint",
		Width:     AtlasBatchWidth,
		Height:    AtlasBatchHeight,
		Want:      want,
		Got:       got,
		Tolerance: 3,
		Slack:     0,
	}
}
