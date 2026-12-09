//go:build darwin

package apple

import (
	"math"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	maxCropsPerImage = 1024
	maxCropPixels    = 8 << 20
)

// cropPixels counts the pixels of the crops cached, by the main thread's canvas images and by RenderDrawing's, which run on goroutines of their own.
var cropPixels atomic.Int64

// untinted is the tint that leaves an image as it is.
const untinted = driver.Color(0xffffffff)

// cropKey names a cached crop: a part of the image, in its points, cut from the image itself or from its copy in a tint.
type cropKey struct {
	rect driver.Bounds
	tint driver.Color
}

func (im *loadedImage) release() {
	for _, crop := range im.crops {
		Release(crop)
	}
	cropPixels.Add(-int64(im.cropPixels))
	im.cropPixels, im.crops = 0, nil
	im.meshPixels = nil
	Release(im.image)
	im.image = 0
	for _, t := range im.tints {
		Release(t.image)
	}
	im.tints = nil
	if im.metal != 0 {
		im.metal.Send(selRelease)
		im.metal = 0
	}
}

// cropRect is b, in the image's points, in its pixels, with the pixels a crop of it holds.
func (im *loadedImage) cropRect(b driver.Bounds) (r CGRect, area int) {
	k := im.width / max(float64(im.points.Width), 1e-9)
	x, y := float64(b.Origin.X)*k, float64(b.Origin.Y)*k
	w, h := float64(b.Size.Width)*k, float64(b.Size.Height)*k
	return Rect(x, y, w, h), int((math.Ceil(x+w) - math.Floor(x)) * (math.Ceil(y+h) - math.Floor(y)))
}

// crop returns a retained tile of the part b of the image in tint, untinted for the image itself, or 0, with temporary true when the caller owns it. The cache shares the lifetime of its decoded source image, and a tint's crops that of the tint (#2814).
func (im *loadedImage) crop(b driver.Bounds, tint driver.Color) (tile uintptr, temporary bool) {
	src := im.image
	if tint != untinted {
		// Looked up at every draw, so the tints of cached crops stay the most recently drawn.
		if src = im.tinted(tint); src == 0 {
			return 0, false
		}
	}
	key := cropKey{b, tint}
	if tile = im.crops[key]; tile != 0 {
		return tile, false
	}
	r, area := im.cropRect(b)
	tile = cgImageCreateWithImageInRect(src, r)
	if tile == 0 || len(im.crops) >= maxCropsPerImage || int64(area) > maxCropPixels-cropPixels.Load() {
		return tile, true
	}
	if im.crops == nil {
		im.crops = map[cropKey]uintptr{}
	}
	im.crops[key] = tile
	im.cropPixels += area
	cropPixels.Add(int64(area))
	return tile, false
}

// dropCrops releases the crops cut from the image in tint, as the tint they hold goes.
func (im *loadedImage) dropCrops(tint driver.Color) {
	for key, crop := range im.crops {
		if key.tint != tint {
			continue
		}
		_, area := im.cropRect(key.rect)
		Release(crop)
		delete(im.crops, key)
		im.cropPixels -= area
		cropPixels.Add(-int64(area))
	}
}

func (p *player) atlas(op *driver.DrawOp) {
	imgSrc := p.drawing.Image(op)
	sprites := p.drawing.AtlasSprites(op)
	if imgSrc == nil || len(sprites) == 0 {
		return
	}
	effSrc := *imgSrc
	effSrc.ColorSpace = p.drawing.ImageColorSpace(op)
	if effSrc.Offscreen != nil {
		p.atlasImages(op, sprites)
		return
	}
	var im *loadedImage
	if p.host.image != nil {
		im = p.host.image(effSrc, p.host.Ratio)
		if !im.ready() {
			return
		}
	} else {
		im = canvasImage(effSrc, p.host)
		if !im.ready() {
			p.waited = p.waited || im == nil || !im.failed
			return
		}
	}
	if im.image == 0 && im.metal != 0 {
		p.drawCompressedMetal(op, im)
		return
	}
	if p.atlasFast(op, &effSrc, sprites, im) {
		return
	}
	p.atlasCG(op, sprites, im)
}

// atlasColorParts splits a sprite's Color into an opaque RGB tint (untinted
// when white or zero) and an opacity factor in [0, 1].
func atlasColorParts(c driver.Color) (rgbTint driver.Color, alpha float64) {
	if c == 0 {
		return untinted, 1
	}
	a := c & 0xff
	if a == 0 {
		return untinted, 0
	}
	return c | 0xff, float64(a) / 255
}

func (p *player) atlasCG(op *driver.DrawOp, sprites driver.AtlasSprites, im *loadedImage) {
	st := p.st()
	flat := !st.shadow && !st.composite.Unbounded()
	for _, sprite := range sprites {
		t := sprite.Transform
		flat = flat && t.B == 0 && t.C == 0 && t.A > 0 && t.D > 0
	}
	ctx := p.ctx
	if flat {
		// Flip the coordinate system once. Axis-aligned sprites can all be
		// drawn in it without changing the transform between them.
		cgContextSaveGState(ctx)
		cgContextScaleCTM(ctx, 1, -1)
		setImageSampling(ctx, op.Sampling)
		alpha := st.alpha
		p.draw(p.shares(paintShaded), func() {
			for _, sprite := range sprites {
				rgbTint, spriteAlpha := atlasColorParts(sprite.Color)
				if spriteAlpha == 0 {
					continue
				}
				tile, temporary := im.crop(sprite.Rect, rgbTint)
				if tile == 0 {
					continue
				}
				if next := st.alpha * spriteAlpha; next != alpha {
					alpha = next
					cgContextSetAlpha(ctx, alpha)
				}
				t := sprite.Transform
				w, h := float64(sprite.Rect.Size.Width)*float64(t.A), float64(sprite.Rect.Size.Height)*float64(t.D)
				cgContextDrawImage(ctx, Rect(float64(t.TX), -float64(t.TY)-h, w, h), tile)
				if temporary {
					Release(tile)
				}
			}
		})
		cgContextRestoreGState(ctx)
		return
	}
	for _, sprite := range sprites {
		rgbTint, spriteAlpha := atlasColorParts(sprite.Color)
		if spriteAlpha == 0 {
			continue
		}
		tile, temporary := im.crop(sprite.Rect, rgbTint)
		if tile == 0 {
			continue
		}
		w, h := float64(sprite.Rect.Size.Width), float64(sprite.Rect.Size.Height)
		t := sprite.Transform
		ta, tb, tc, td := float64(t.A), float64(t.B), float64(t.C), float64(t.D)
		cgContextSaveGState(ctx)
		cgContextSetAlpha(ctx, st.alpha*spriteAlpha)
		p.layered(false, paintShaded, false, func() {
			setImageSampling(ctx, op.Sampling)
			// Local sprite transform followed by the image's vertical flip.
			cgContextConcatCTM(ctx, affine{A: ta, B: tb, C: -tc, D: -td, X: float64(t.TX) + tc*h, Y: float64(t.TY) + td*h})
			cgContextDrawImage(ctx, Rect(0, 0, w, h), tile)
		})
		cgContextRestoreGState(ctx)
		if temporary {
			Release(tile)
		}
	}
}

// atlasImages draws each sprite as the DrawImageFrom it stands for, for sources the crop cache does not cover: offscreen drawings.
func (p *player) atlasImages(op *driver.DrawOp, sprites driver.AtlasSprites) {
	ctx, alpha := p.ctx, p.st().alpha
	for _, sprite := range sprites {
		rgbTint, spriteAlpha := atlasColorParts(sprite.Color)
		if spriteAlpha == 0 {
			continue
		}
		t, b := sprite.Transform, sprite.Rect
		cgContextSaveGState(ctx)
		cgContextConcatCTM(ctx, affine{A: float64(t.A), B: float64(t.B), C: float64(t.C), D: float64(t.D), X: float64(t.TX), Y: float64(t.TY)})
		cgContextSetAlpha(ctx, alpha*spriteAlpha)
		w, h := float32(b.Size.Width), float32(b.Size.Height)
		p.image(&driver.DrawOp{Kind: driver.DrawImage, ImageIndex: op.ImageIndex, Sampling: op.Sampling,
			Tinted: rgbTint != untinted, Color: rgbTint, W: w, H: h,
			X1: float32(b.Origin.X), Y1: float32(b.Origin.Y), X2: w, Y2: h})
		cgContextRestoreGState(ctx)
	}
}
