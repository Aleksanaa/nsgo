//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDragBarWithoutDrag(t *testing.T) {
	w := &window{}
	w.dragBar(driver.Point{X: 95, Y: 40})
	if w.barDrag != nil {
		t.Fatal("dragging without a pressed bar started a drag")
	}
}

func TestDragBarAfterRelease(t *testing.T) {
	v := &view{deleted: true, offset: driver.Point{Y: 30}}
	w := &window{barDrag: &barDrag{v: v}}
	// Capture loss can release the bar before pressBar's first dragBar.
	// A deleted view needs no engine or animator to finish its drag.
	w.releaseBar()
	w.dragBar(driver.Point{X: 95, Y: 80})
	if w.barDrag != nil || v.offset.Y != 30 {
		t.Fatalf("released drag resumed: drag=%v offset=%v", w.barDrag, v.offset)
	}
}

func TestDragBarWithDeletedView(t *testing.T) {
	v := &view{deleted: true, offset: driver.Point{Y: 30}}
	w := &window{barDrag: &barDrag{v: v}}
	w.dragBar(driver.Point{X: 95, Y: 80})
	if w.barDrag != nil || v.offset.Y != 30 {
		t.Fatalf("deleted view dragged: drag=%v offset=%v", w.barDrag, v.offset)
	}
}
