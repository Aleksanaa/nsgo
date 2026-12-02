package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	nsgo.Run(func(cx *core.Scope) core.Node {
		text := core.NewSignal(cx, "Atlas batch")
		cx.OnHostEvent("rename", func(data any) { text.Set(data.(string)) })
		atlas := cx.NewOffscreenImage(core.Size{Width: 16, Height: 8}, 2, func(d *core.Drawing) {
			d.SetFillColor(core.RGB(0xff0000)).FillRect(0, 0, 8, 8)
			d.SetFillColor(core.RGB(0x0000ff)).FillRect(8, 0, 8, 8)
		})
		return core.View{Children: []core.Node{
			core.Text{TestID: "batch-label", ContentFunc: text.Get},
			core.Canvas{TestID: "atlas", Style: core.Style{Width: core.Pt(48), Height: core.Pt(32)}, Draw: func(d *core.Drawing, _ core.Size) {
				d.SetImageSmoothing(false).SetAlpha(0.5).DrawAtlas(atlas.Source(), []core.Bounds{
					{Size: core.Size{Width: 8, Height: 8}},
					{Origin: core.Point{X: 8}, Size: core.Size{Width: 8, Height: 8}},
				}, []core.RSXform{
					{SCos: 1, TX: 2, TY: 2},
					{SSin: 1, TX: 22, TY: 2},
				}, []float32{1, 0.5})
				d.SetFillColor(core.RGB(0x00ff00)).FillRect(26, 2, 8, 8)
			}},
		}}
	})
}
