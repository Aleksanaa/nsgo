//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestBarPressWithHeldCapture presses a scroll bar while the window holds
// the mouse already: pressBar's SetCapture reports the change to the
// window itself, which must not end the drag it just started (#3272).
func TestBarPressWithHeldCapture(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	hwnd := startApp(t, "nsgo-bar-capture", func(cx *core.Scope) core.Node {
		rows := make([]core.Node, 40)
		for i := range rows {
			rows[i] = core.View{Style: core.Style{Height: driver.Pt(40)}}
		}
		return core.Scroll{Style: core.Style{Width: driver.Pt(300), Height: driver.Pt(200)}, Children: rows}
	}, 320, 240)
	windows[hwnd].engine.Sync()
	onMain(t, hwnd, func(w *window) {
		w.applyBatches()
		root := w.view(w.root)
		if root == nil {
			t.Fatal("no root view")
		}
		views := scrollsAt(root, driver.Point{X: 100, Y: 100}, nil)
		if len(views) == 0 {
			t.Fatal("no scroll view under the pointer")
		}
		v := views[len(views)-1]
		w.showBar(v)
		thumb, _, ok := v.bar().Indicator()
		if !ok {
			t.Fatal("no scroll bar thumb")
		}
		b, _ := w.surfaceBounds(v)
		at := driver.Point{X: b.Origin.X + thumb.Origin.X + thumb.Size.Width/2, Y: b.Origin.Y + thumb.Origin.Y + thumb.Size.Height/2}
		setCapture.Call(w.hwnd)
		defer releaseCapture.Call()
		if !w.pressBar(at) {
			t.Fatal("the press missed the thumb")
		}
		if w.barDrag == nil {
			t.Fatal("taking the held capture ended the drag")
		}
		at.Y += 50
		w.dragBar(at)
		if v.offset.Y == 0 {
			t.Error("dragging the thumb did not scroll")
		}
		w.releaseBar()
	})
}
