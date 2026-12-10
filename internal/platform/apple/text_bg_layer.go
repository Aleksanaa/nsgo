//go:build darwin

package apple

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var symCGPathAddPath uintptr

func loadTextBackgroundLayer(cg uintptr) {
	symCGPathAddPath = symbol(cg, "CGPathAddPath")
}

func cgPathAddPath(path, sub uintptr) {
	if path != 0 && sub != 0 {
		purego.SyscallN(symCGPathAddPath, path, 0, sub)
	}
}

func textBackgroundPath(boxes []TextBgBox) uintptr {
	path := cgPathCreateMutable()
	var plain []CGRect
	for _, b := range boxes {
		r := Rect(b.OriginX, b.OriginY, b.Width, b.Height)
		if b.Radius > 0 {
			if len(plain) > 0 {
				cgPathAddRects(path, plain)
				plain = plain[:0]
			}
			rr := cgPathCreateWithRoundedRect(r, b.Radius, b.Radius, 0)
			cgPathAddPath(path, rr)
			Release(rr)
		} else {
			plain = append(plain, r)
		}
	}
	if len(plain) > 0 {
		cgPathAddRects(path, plain)
	}
	return path
}

// UpdateTextBackgroundLayers syncs vector CAShapeLayers for l's inline span
// backgrounds at baseZ (below selection highlights and text glyphs). When l
// has no span backgrounds, any existing layers are removed without calling
// scale.
func UpdateTextBackgroundLayers(layers *[]objc.ID, l *Layout, box CGRect, attach func(objc.ID), actions objc.ID, baseZ float64, scale func() float64) {
	if l == nil || len(l.under) == 0 {
		DropTextBackgroundLayers(layers)
		return
	}
	boxes := make([]TextBgBox, 0, len(l.under))
	for _, b := range l.under {
		boxes = append(boxes, TextBgBox{
			OriginX: box.Origin.X + b.rect.Origin.X,
			OriginY: box.Origin.Y + b.rect.Origin.Y,
			Width:   b.rect.Size.Width,
			Height:  b.rect.Size.Height,
			Radius:  b.radius,
			Color:   b.color,
		})
	}
	groups := PlanTextBackgroundGroups(boxes)
	if len(groups) == 0 {
		DropTextBackgroundLayers(layers)
		return
	}
	contentScale := scale()
	cur := *layers
	for i := len(groups); i < len(cur); i++ {
		if cur[i] != 0 {
			Msg(cur[i], selRemoveFromSuper)
		}
	}
	if len(cur) > len(groups) {
		cur = cur[:len(groups)]
	}
	for i, g := range groups {
		z := TextBackgroundLayerZ(baseZ, i)
		var layer objc.ID
		if i < len(cur) && cur[i] != 0 {
			layer = cur[i]
			MsgSetFloat64(layer, selSetContentsScale, contentScale)
			MsgSetFloat64(layer, selSetZPos, z)
		} else {
			layer = objc.ID(Class("CAShapeLayer")).Send(selNew)
			if actions != 0 {
				Msg(layer, selSetActions, uintptr(actions))
			}
			MsgSetFloat64(layer, selSetContentsScale, contentScale)
			MsgSetFloat64(layer, selSetZPos, z)
			attach(layer)
			Msg(layer, selRelease)
			if i < len(cur) {
				cur[i] = layer
			} else {
				cur = append(cur, layer)
			}
		}
		MsgRect(layer, selSetFrame, Rect(g.Bounds[0], g.Bounds[1], g.Bounds[2], g.Bounds[3]))
		path := textBackgroundPath(g.Boxes)
		Msg(layer, selSetPath, path)
		Release(path)
		color := CGColor(g.Color)
		Msg(layer, selSetFill, color)
		Release(color)
	}
	*layers = cur
}

// DropTextBackgroundLayers removes all inline span background layers from
// their superlayers and clears *layers.
func DropTextBackgroundLayers(layers *[]objc.ID) {
	for _, l := range *layers {
		if l != 0 {
			Msg(l, selRemoveFromSuper)
		}
	}
	*layers = nil
}
