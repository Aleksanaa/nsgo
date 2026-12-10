package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// TextBgBox describes one inline span background rectangle in view points.
type TextBgBox struct {
	OriginX, OriginY float64
	Width, Height    float64
	Radius           float64
	Color            driver.Color
}

// TextBgGroup merges consecutive span background boxes sharing the same Color
// into one local coordinate space so a single CAShapeLayer can render them
// without altering overlap paint order.
type TextBgGroup struct {
	Color  driver.Color
	Bounds [4]float64 // originX, originY, width, height
	Boxes  []TextBgBox
}

// PlanTextBackgroundGroups filters empty/transparent boxes, groups consecutive
// boxes with identical colors, computes each group's tight bounding box, and
// shifts box coordinates relative to that origin with corner radii clamped to
// half the box's width and height.
func PlanTextBackgroundGroups(boxes []TextBgBox) []TextBgGroup {
	var groups []TextBgGroup
	for _, b := range boxes {
		if b.Width <= 0 || b.Height <= 0 || b.Color&0xff == 0 {
			continue
		}
		rad := max(0, min(b.Radius, b.Width/2, b.Height/2))
		b.Radius = rad
		if n := len(groups); n > 0 && groups[n-1].Color == b.Color {
			groups[n-1].Boxes = append(groups[n-1].Boxes, b)
		} else {
			groups = append(groups, TextBgGroup{
				Color: b.Color,
				Boxes: []TextBgBox{b},
			})
		}
	}
	for i := range groups {
		g := &groups[i]
		minX, minY := g.Boxes[0].OriginX, g.Boxes[0].OriginY
		maxX, maxY := minX+g.Boxes[0].Width, minY+g.Boxes[0].Height
		for _, b := range g.Boxes[1:] {
			minX = min(minX, b.OriginX)
			minY = min(minY, b.OriginY)
			maxX = max(maxX, b.OriginX+b.Width)
			maxY = max(maxY, b.OriginY+b.Height)
		}
		g.Bounds = [4]float64{minX, minY, maxX - minX, maxY - minY}
		for k := range g.Boxes {
			g.Boxes[k].OriginX -= minX
			g.Boxes[k].OriginY -= minY
		}
	}
	return groups
}

// TextBackgroundLayerZ returns the zPosition for background color group index
// at baseZ, preserving group paint order while staying strictly below baseZ+1.
func TextBackgroundLayerZ(baseZ float64, index int) float64 {
	offset := min(float64(max(index, 0))*1e-9, 9e-6)
	return baseZ*1e-5 + offset
}
