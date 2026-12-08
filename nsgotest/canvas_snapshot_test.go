package nsgotest_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestCanvasDrawingSnapshotSurvivesRedraws(t *testing.T) {
	var frame *core.Signal[int]
	var alpha *core.AnimatedValue
	atlas := core.ImageSource{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"><rect width="1" height="1"/></svg>`)}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		frame = core.NewSignal(cx, 1)
		alpha = core.NewAnimatedValue(cx, 0.75)
		return core.Canvas{
			TestID: "hud",
			Style:  core.Style{Width: core.Pt(40), Height: core.Pt(40)},
			Draw: func(d *core.Drawing, _ core.Size) {
				n := frame.Get()
				d.SetAlpha(float32(n)/8).Bind(core.ArgA, alpha)
				src := atlas
				src.Version = uint64(n)
				d.DrawAtlas(src, []core.AtlasSprite{{
					Rect:      core.Bounds{Size: core.Size{Width: 1, Height: 1}},
					Transform: core.AtlasTransform{A: -1, D: 1, TX: float32(n)},
					Color:     core.RGBA(0xff4020, 0.5),
				}})
				d.Node(core.CanvasNode{TestID: "score", Value: float32(n), Max: 10,
					Bounds: core.Bounds{Size: core.Size{Width: 10, Height: 10}}})
			},
		}
	})

	check := func(d *core.Drawing, recorded, played []driver.DrawOp, node *core.CanvasNode, frame int) {
		t.Helper()
		if len(d.Ops) != 2 || d.Ops[0].A != float32(frame)/8 || recorded[0].A != float32(frame)/8 || played[0].A != 1-float32(frame)/4 {
			t.Fatalf("frame %d: drawing ops = %v, recorded ops = %v, played ops = %v", frame, d.Ops, recorded, played)
		}
		img := d.Image(&recorded[1])
		wantSprite := core.AtlasSprite{
			Rect:      core.Bounds{Size: core.Size{Width: 1, Height: 1}},
			Transform: core.AtlasTransform{A: -1, D: 1, TX: float32(frame)},
			Color:     core.RGBA(0xff4020, 0.5),
		}
		if img == nil || img.Version != uint64(frame) || len(d.Sprites) != 1 || d.Sprites[0] != wantSprite {
			t.Fatalf("frame %d: image = %+v; sprites = %+v, want %+v", frame, img, d.Sprites, wantSprite)
		}
		if len(d.Nodes) != 1 || d.Nodes[0].Value != float32(frame) || node.Value != float32(frame) {
			t.Fatalf("frame %d: drawing nodes = %+v; child node = %+v", frame, d.Nodes, node)
		}
	}
	v := app.Find("id:hud")
	before, recorded, played, node := v.Drawing, v.Drawing.Ops, v.Ops, app.Find("id:score").Node
	check(before, recorded, played, node, 1)
	for _, n := range []int{2, 3, 4} {
		app.Post(func() { frame.Set(n); alpha.Set(1 - float64(n)/4) })
		app.Settle()
		latest := app.Find("id:hud")
		check(latest.Drawing, latest.Drawing.Ops, latest.Ops, app.Find("id:score").Node, n)
	}
	check(before, recorded, played, node, 1)
}
