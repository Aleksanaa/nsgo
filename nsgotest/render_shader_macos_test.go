//go:build darwin && !ios

package nsgotest

import (
	"image/color"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestWindowlessShaderDraw renders a drawing that shades with a program the process has not compiled yet: Render enables the backend's canvas shading itself, as core does before an ItemRenderDrawing, and waits for the program, so the rectangle takes the program's color rather than drawing plain.
func TestWindowlessShaderDraw(t *testing.T) {
	requireWindowlessHost(t)
	prog, err := core.CompileShader(canvastest.SolidShader)
	if err != nil {
		t.Fatal(err)
	}
	d := &core.Drawing{}
	d.DrawShader(prog.Paint(core.Uniforms{"Color": core.RGB(0x0000ff)}), 2, 2, 8, 8)
	img, err := Render(d, core.Size{Width: 12, Height: 12}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if c := img.RGBAAt(12, 12); c.B < 200 || c.R > 60 || c.G > 60 || c.A < 200 {
		t.Errorf("shaded rectangle = %v, want blue", c)
	}
	if c := img.RGBAAt(1, 1); c != (color.RGBA{}) {
		t.Errorf("outside the rectangle = %v, want transparent", c)
	}
}
