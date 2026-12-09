package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// A floating window centers on the viewport once its content's size is
// known, without a DefaultSize.
func TestFloatingWindowCentersAfterFirstLayout(t *testing.T) {
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			base.FloatingWindow{Children: []core.Node{
				core.View{TestID: "child", Style: core.Style{Width: core.Pt(100), Height: core.Pt(50)}},
			}},
		}}
	}, nsgotest.Size(200, 200))
	app.Settle()
	got := app.Find("id:child").Bounds().Origin
	want := core.Point{X: 50, Y: 75}
	if got != want {
		t.Fatalf("window at %v, want centered at %v", got, want)
	}
}
