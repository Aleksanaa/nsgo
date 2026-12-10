//go:build darwin

package apple

import (
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	symCGPathAddRects uintptr
	selSetActions     = sel("setActions:")
)

func loadSelectionLayer(cg uintptr) {
	symCGPathAddRects = symbol(cg, "CGPathAddRects")
}

func cgPathAddRects(path uintptr, rects []CGRect) {
	if len(rects) == 0 {
		return
	}
	purego.SyscallN(symCGPathAddRects, path, 0, uintptr(unsafe.Pointer(unsafe.SliceData(rects))), uintptr(len(rects)))
	runtime.KeepAlive(rects)
}

// SelectionRectsPath builds a CGPath containing all non-empty rects shifted
// relative to their tight union bounding box, returning (0, zero) when empty.
// The caller releases a non-zero path with Release.
func SelectionRectsPath(rects []CGRect) (path uintptr, bounds CGRect) {
	has := false
	var minX, minY, maxX, maxY float64
	for _, r := range rects {
		if r.Size.Width <= 0 || r.Size.Height <= 0 {
			continue
		}
		if !has {
			minX, minY = r.Origin.X, r.Origin.Y
			maxX, maxY = r.Origin.X+r.Size.Width, r.Origin.Y+r.Size.Height
			has = true
		} else {
			minX = min(minX, r.Origin.X)
			minY = min(minY, r.Origin.Y)
			maxX = max(maxX, r.Origin.X+r.Size.Width)
			maxY = max(maxY, r.Origin.Y+r.Size.Height)
		}
	}
	if !has {
		return 0, CGRect{}
	}
	local := make([]CGRect, 0, len(rects))
	for _, r := range rects {
		if r.Size.Width <= 0 || r.Size.Height <= 0 {
			continue
		}
		local = append(local, Rect(r.Origin.X-minX, r.Origin.Y-minY, r.Size.Width, r.Size.Height))
	}
	path = cgPathCreateMutable()
	cgPathAddRects(path, local)
	return path, Rect(minX, minY, maxX-minX, maxY-minY)
}

// UpdateSelectionLayer creates or updates a CAShapeLayer highlighting rects
// with color without dirtying the text view's contentLayer. When rects is
// empty, any existing layer is removed.
func UpdateSelectionLayer(layer *objc.ID, attach func(objc.ID), actions objc.ID, z, scale float64, rects []CGRect, color uintptr) {
	path, bounds := SelectionRectsPath(rects)
	if path == 0 {
		DropSelectionLayer(layer)
		return
	}
	defer Release(path)
	l := *layer
	if l == 0 {
		l = objc.ID(Class("CAShapeLayer")).Send(selNew)
		if actions != 0 {
			Msg(l, selSetActions, uintptr(actions))
		}
		MsgSetFloat64(l, selSetContentsScale, scale)
		MsgSetFloat64(l, selSetZPos, Z(z))
		attach(l)
		Msg(l, selRelease)
		*layer = l
	} else {
		MsgSetFloat64(l, selSetContentsScale, scale)
	}
	MsgRect(l, selSetFrame, bounds)
	Msg(l, selSetPath, path)
	Msg(l, selSetFill, color)
}

// DropSelectionLayer removes a selection highlight CAShapeLayer from its
// superlayer and clears *layer.
func DropSelectionLayer(layer *objc.ID) {
	if *layer != 0 {
		Msg(*layer, selRemoveFromSuper)
		*layer = 0
	}
}
