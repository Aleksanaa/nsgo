//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The operation a destination took maps to the view's DragOperation, a copy winning over a move when a destination reports both, as Finder's Option-drag does.
func TestDragOperationMapsTheSessionsEnd(t *testing.T) {
	for op, want := range map[uint]int{
		0:                      driver.DragOperationNone,
		nsDragOperationCopy:    driver.DragOperationCopy,
		nsDragOperationLink:    driver.DragOperationLink,
		nsDragOperationMove:    driver.DragOperationMove,
		nsDragOperationGeneric: driver.DragOperationMove,
		nsDragOperationDelete:  driver.DragOperationMove,
		nsDragOperationCopy | nsDragOperationMove:    driver.DragOperationCopy,
		nsDragOperationMove | nsDragOperationLink:    driver.DragOperationMove,
		nsDragOperationGeneric | nsDragOperationLink: driver.DragOperationMove,
	} {
		if got := dragOperation(op); got != want {
			t.Errorf("dragOperation(%b) = %d, want %d", op, got, want)
		}
	}
}

// The source offers Copy and Link, and Move and Generic only when the view lets the files move.
func TestFileDragMaskFollowsDragFilesMove(t *testing.T) {
	const id = objc.ID(0x7f00_0000_2829)
	v := &view{native: id}
	views[id] = v
	defer delete(views, id)
	if got := fileDragMask(id, 0, 0, 0); got != nsDragOperationCopy|nsDragOperationLink {
		t.Errorf("mask %b without DragFilesMove", got)
	}
	v.props = &driver.ViewProps{DragFilesMove: true}
	if got := fileDragMask(id, 0, 0, 0); got != nsDragOperationCopy|nsDragOperationLink|nsDragOperationMove|nsDragOperationGeneric {
		t.Errorf("mask %b with DragFilesMove", got)
	}
}
