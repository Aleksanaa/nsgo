//go:build !nsgo_nobuttonbusy

package ui

import "github.com/nsgo-dev/nsgo/core"

func (b Button) busyContent(children []core.Node, textStyle core.Style, labelStyle func() core.Style, withLabel bool) []core.Node {
	row := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 6, FlexShrink: core.Shrink(1)}
	content := core.View{Style: row, Children: children, AccessibilityElementsHidden: b.Busy,
		StyleFunc: func() core.Style {
			if b.Busy() {
				return core.Style{Opacity: core.Alpha(0)}
			}
			return core.Style{}
		}}
	spinner := Spinner{Size: b.Size.glyph(), Tint: func() core.Color { return labelStyle().Color }}
	if !withLabel {
		return []core.Node{content, core.Show{When: b.Busy, Then: func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
				AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}, Children: []core.Node{spinner}}
		}}}
	}
	// The two rows share a grid cell so the resting content still sets the
	// minimum width while the busy label can make the button wider.
	slot := core.GridLines{Start: core.GridLine(1)}
	row.GridColumn, row.GridRow = slot, slot
	content.Style = row
	busy := core.Show{When: b.Busy, Then: func(*core.Scope) core.Node {
		return core.View{Style: row, Children: []core.Node{spinner,
			core.Show{When: func() bool { return b.busyLabel() != "" }, Then: func(*core.Scope) core.Node {
				return core.Text{ContentFunc: b.busyLabel, Style: textStyle, StyleFunc: labelStyle}
			}},
		}}
	}}
	return []core.Node{core.View{Style: core.Style{Display: core.DisplayGrid, GridTemplateColumns: "auto", AlignItems: core.AlignCenter,
		JustifyItems: core.AlignCenter, FlexShrink: core.Shrink(1)}, Children: []core.Node{content, busy}}}
}
