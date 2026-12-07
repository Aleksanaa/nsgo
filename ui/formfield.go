package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

// FormField is a row of a FormSection that edits text: Title, then the
// Input with no box of its own, filling the rest of the row and aligned
// to its end. The Input's Label is Title unless it has one.
type FormField struct {
	Title  string
	Input  base.Input
	TestID string
}

// Render implements core.Node.
func (f FormField) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	in := f.Input
	if in.Label == "" {
		in.Label = f.Title
	}
	row := formRowHeightFor(cx)
	height, pad := ButtonHeight, core.Points(6)
	if !in.Multiline && in.Style.Height == (core.Length{}) {
		// A single-line field is as tall as an Input, the row's padding
		// giving way so the touch form's fits its least height.
		height = fieldHeight(cx)
		pad = min(pad, (row-height)/2)
	}
	in.Style = core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Height: core.Pt(height), FontSize: 13,
		TextAlign: core.TextAlignEnd, Disabled: Dimmed()}.Merge(in.Style)
	in.StyleFunc = func() core.Style {
		return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), SelectionColor: cx.Palette().Selection, CaretColor: colors.Accent()}
	}
	title := Text(f.Title, 13, Regular, colors.Text)
	title.Style.FlexShrink = core.NoShrink
	return core.View{TestID: f.TestID, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: formRowGap,
		MinHeight: core.Pt(row), Padding: core.Symmetric(pad, formRowPad)},
		Children: []core.Node{title, in}}
}
