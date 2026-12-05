package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Detail shows an item: its icon and title over its text, which scrolls against the pane's edges, its padding inside.
type Detail struct {
	Item item
}

// Render implements core.Node.
func (d Detail) Render(cx *core.Scope) core.Node {
	colors := ui.ColorsOf(cx)
	children := []core.Node{
		core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10}, Children: []core.Node{
			core.Icon{SVG: d.Item.Icon(), Style: core.Style{Width: core.Pt(22), Height: core.Pt(22)}, StyleFunc: ui.Colored(colors.Accent)},
			core.Text{TestID: "detail-title", Content: d.Item.Title, Role: core.RoleHeader, Style: ui.TypeHeading},
		}},
	}
	for _, p := range d.Item.Body {
		children = append(children, core.Text{Content: p, Style: ui.TypeBody})
	}
	return core.Scroll{Style: ui.FillRest, Children: []core.Node{
		core.View{Style: core.Style{Padding: core.All(24), Gap: 12, MaxWidth: core.Pt(640)}, Children: children},
	}}
}
