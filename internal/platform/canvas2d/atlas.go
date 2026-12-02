//go:build js && wasm

package canvas2d

import (
	"encoding/binary"
	"math"
	"sync"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/wasmhost"
)

var (
	atlasOnce sync.Once
	atlasFn   js.Value
)

// atlasPlayer finds the loader's batch helper on first use. Without a
// loader, the same drawing operations go through syscall/js.
func atlasPlayer() js.Value {
	atlasOnce.Do(func() { atlasFn = wasmhost.Field("drawAtlas") })
	return atlasFn
}

func (p *Player) atlas(op *driver.DrawOp) {
	imgSrc := p.Drawing.Image(op)
	sprites := p.Drawing.AtlasSprites(op)
	if imgSrc == nil || len(sprites) == 0 {
		return
	}
	img, density, ok := p.Image(*imgSrc, false)
	if !ok {
		return
	}
	p.Ctx.Set("imageSmoothingEnabled", op.Sampling != driver.ImageSamplingNearest)
	if draw := atlasPlayer(); draw.Type() == js.TypeFunction {
		data := make([]byte, 0, len(sprites)*36)
		for _, sprite := range sprites {
			b, t := sprite.Rect, sprite.Transform
			for _, v := range [9]float32{float32(b.Origin.X), float32(b.Origin.Y), float32(b.Size.Width), float32(b.Size.Height),
				t.SCos, t.SSin, t.TX, t.TY, sprite.Alpha} {
				data = binary.LittleEndian.AppendUint32(data, math.Float32bits(v))
			}
		}
		packet := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(packet, data)
		draw.Invoke(p.Ctx, img, packet, density)
		return
	}
	ctx := p.Ctx
	alpha := ctx.Get("globalAlpha").Float()
	for _, sprite := range sprites {
		b, t := sprite.Rect, sprite.Transform
		w, h := float64(b.Size.Width), float64(b.Size.Height)
		x, y := float64(b.Origin.X)*density, float64(b.Origin.Y)*density
		ctx.Set("globalAlpha", alpha*float64(sprite.Alpha))
		if t.SSin == 0 && t.SCos > 0 {
			ctx.Call("drawImage", img, x, y, w*density, h*density, t.TX, t.TY, w*float64(t.SCos), h*float64(t.SCos))
			continue
		}
		ctx.Call("save")
		ctx.Call("transform", t.SCos, t.SSin, -t.SSin, t.SCos, t.TX, t.TY)
		ctx.Call("drawImage", img, x, y, w*density, h*density, 0, 0, w, h)
		ctx.Call("restore")
	}
	ctx.Set("globalAlpha", alpha)
}
