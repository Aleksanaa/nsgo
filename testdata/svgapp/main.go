// Command svgapp draws SVG icons through Icon, SVGView and Drawing.DrawSVG:
// linked_test.go checks that its web build links neither encoding/xml nor the
// Go SVG parser.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

var flagSVG = core.MustParseSVG([]byte(`<svg viewBox="0 0 30 20"><rect width="10" height="20" fill="#0055a4"/><rect x="10" width="10" height="20" fill="#ffffff"/><rect x="20" width="10" height="20" fill="#ef4135"/></svg>`))

func main() {
	nsgo.Run(func(*core.Scope) core.Node {
		return core.View{
			Children: []core.Node{
				core.Icon{SVG: lucide.Search()},
				core.SVGView{SVG: flagSVG},
				core.Canvas{
					Style: core.Style{Width: core.Pt(60), Height: core.Pt(40)},
					Draw: func(d *core.Drawing, size core.Size) {
						d.SetFillColor(core.RGB(0x0ea5e9)).DrawSVGIn(flagSVG, 0, 0, float32(size.Width), float32(size.Height))
					},
				},
			},
		}
	})
}
