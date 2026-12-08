// Command shaderir embeds a precompiled Kage shader IR and renders it with
// core.Shader and Canvas.DrawShader: linked_test.go checks that web builds
// link GLSL shader emission without go/parser, go/ast, go/scanner or internal/shader.
package main

import (
	_ "embed"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

//go:embed custom.nsgoir
var customIR []byte

func main() {
	prog := core.MustLoadShaderIR(customIR)
	nsgo.Run(func(cx *core.Scope) core.Node {
		return core.View{
			Children: []core.Node{
				core.Shader{
					Program:  prog,
					Uniforms: core.Uniforms{"Time": 1.0, "Tint": core.RGB(0x007aff)},
				},
				core.Canvas{Draw: func(d *core.Drawing, _ core.Size) {
					d.DrawShader(prog.Paint(core.Uniforms{"Time": 1.0, "Tint": core.RGB(0xff3b30)}), 0, 0, 64, 64)
				}},
			},
		}
	})
}
