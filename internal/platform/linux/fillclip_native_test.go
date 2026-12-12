//go:build linux && !android

package linux

import (
	"testing"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestContinuousClipBoundsCoverShape checks that a continuous-corner clip
// keeps the bounds of its whole shape however little it holds. GSK bounds a
// fill node by its child and diffs frames only inside the old node's bounds,
// so a clip bounded by last frame's content leaves what grows past it
// unpainted on screen. The clip itself paints nothing.
func TestContinuousClipBoundsCoverShape(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	defer continuousPaths.clear(gskPathUnref)
	var getBounds func(uintptr, *grapheneRect)
	purego.RegisterLibFunc(&getBounds, gtkLib, "gsk_render_node_get_bounds")

	s := driver.DefaultViewStyle
	s.CornerRadius = 16
	s.ContinuousCorners = true
	s.Clip = true
	bordered := s
	bordered.BorderWidth = 2

	for _, tc := range []struct {
		name    string
		padding *driver.ViewStyle
		want    grapheneRect
	}{
		{"box", nil, grapheneRect{0, 0, 200, 300}},
		{"padding box", &bordered, grapheneRect{2, 2, 196, 296}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sh := newShape(&s, 200, 300)
			sh.padding = tc.padding
			snap := gtkSnapshotNew()
			sh.pushClip(snap)
			red := rgba(driver.RGB(0xff0000))
			gtkSnapshotAppendColor(snap, &red, &grapheneRect{20, 20, 10, 10})
			gtkSnapshotPop(snap)
			node := gtkSnapshotFreeToNode(snap)
			if node == 0 {
				t.Fatal("clip produced no node")
			}
			defer gskRenderNodeUnref(node)

			var got grapheneRect
			getBounds(node, &got)
			if got != tc.want {
				t.Fatalf("clip bounds = %v, want the shape's %v", got, tc.want)
			}

			pix, stride := renderNodePixels(t, node, 200, 300)
			if in := pix[25*stride+25*4 : 25*stride+25*4+4]; in[2] != 0xff || in[3] != 0xff {
				t.Fatalf("clipped content = %v, want opaque red", in)
			}
			if out := pix[150*stride+100*4 : 150*stride+100*4+4]; out[3] != 0 {
				t.Fatalf("empty clip area = %v, want transparent", out)
			}
		})
	}
}
