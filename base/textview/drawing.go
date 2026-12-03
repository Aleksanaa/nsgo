package textview

import "github.com/nsgo-dev/nsgo/core"

var blockWidthKey = core.NewKey[func() core.Points]("textview drawing width", nil)

// BlockWidth returns what reads, tracked, the width of the PartDrawingScroll's content box around what a plugin draws where cx is, nil outside one. A drawing is an attachment, which lays out in unbounded space, so a diagram or a display formula fits itself to this width instead.
func BlockWidth(cx *core.Scope) func() core.Points { return blockWidthKey.Use(cx) }

// drawing places what a plugin draws as an attachment whose copy is source, centered in PartDrawing around a sideways PartDrawingScroll, the selection block keeping it selectable.
func (r *renderer) drawing(selection core.SelectionBlock, source string, draw func(*core.Scope) core.Node) core.Node {
	return core.Func(func(cx *core.Scope) core.Node {
		var viewport core.Ref
		blockWidthKey.Provide(cx, func() core.Points {
			if box, ok := viewport.ContentBox(); ok {
				return box.Size.Width
			}
			return 0
		})
		drawn := r.selectable(core.Text{Style: core.Style{MinWidth: core.Pct(100), TextAlign: core.TextAlignCenter},
			SelectionBlock: &selection, Spans: []core.Span{{Content: source, Attachment: draw(cx)}}})
		return core.View{Class: r.class(PartDrawing), StyleFunc: func() core.Style { return r.style(PartDrawing) }, Children: []core.Node{
			core.Scroll{Ref: &viewport, Horizontal: true, HideIndicator: r.tv.NoDrawingScrollbar,
				Class: r.class(PartDrawingScroll), StyleFunc: func() core.Style { return r.style(PartDrawingScroll) }, Children: []core.Node{drawn}},
		}}
	})
}
