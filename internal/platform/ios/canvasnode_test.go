//go:build ios

package ios

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCanvasNodesEqual(t *testing.T) {
	v := &view{}
	if !v.canvasNodesEqual(nil) {
		t.Fatal("empty view should match nil nodes")
	}
	n1 := driver.CanvasNode{ID: "jump", Label: "Jump", Role: driver.RoleButton}
	n2 := driver.CanvasNode{ID: "move", Label: "Move", Role: driver.RoleGroup}
	el1, el2 := objc.ID(101), objc.ID(102)
	v.axNodes = []objc.ID{el1, el2}
	axNodes[el1] = axNode{v: v, node: n1}
	axNodes[el2] = axNode{v: v, node: n2}
	defer func() {
		delete(axNodes, el1)
		delete(axNodes, el2)
	}()

	if !v.canvasNodesEqual([]driver.CanvasNode{n1, n2}) {
		t.Fatal("identical nodes should compare equal")
	}
	if v.canvasNodesEqual([]driver.CanvasNode{n1}) {
		t.Fatal("shorter node list should not compare equal")
	}
	n2Changed := n2
	n2Changed.Selected = true
	if v.canvasNodesEqual([]driver.CanvasNode{n1, n2Changed}) {
		t.Fatal("modified node state should not compare equal")
	}
	if v.canvasNodesEqual([]driver.CanvasNode{n2, n1}) {
		t.Fatal("reordered nodes should not compare equal")
	}
}
