package ui

import "github.com/nsgo-dev/nsgo/core"

// FormSection is related rows on a rounded card, divided by hairlines from the start of the titles above them, as an inset grouped list of iOS Settings: Title above the card and Footer below it, in the muted color. Its rows are FormRow and FormField, or the app's own nodes, which pad themselves; the rows a core.Group, core.Each, core.Show, core.Dynamic, core.Catch, core.Presence, core.PresenceOf or core.Suspense among them renders each get a hairline of their own, and one that renders nothing gets none.
type FormSection struct {
	Title, Footer string
	// TitleFunc and FooterFunc update the optional text around the card.
	TitleFunc, FooterFunc func() string
	Children              []core.Node
	TestID                string
	Style                 core.Style
	// CardStyle styles the rows' surface. CardStyleFunc merges over it and follows the signals it reads.
	CardStyle     core.Style
	CardStyleFunc func() core.Style
	// DividerInset overrides a row's hairline inset when it returns true. Zero is full width; false keeps the title alignment or 12-point default. It receives the actual row for each row a core.Group or one of those regions renders.
	DividerInset func(row core.Node) (inset core.Points, override bool)
}

// Render implements core.Node.
func (s FormSection) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	rows := make([]core.Node, len(s.Children))
	for i, child := range s.Children {
		rows[i] = s.divided(colors, child)
	}
	var nodes []core.Node
	if s.Title != "" || s.TitleFunc != nil {
		nodes = append(nodes, core.Show{When: func() bool { return textValue(s.Title, s.TitleFunc) != "" }, Then: func(*core.Scope) core.Node {
			title := Text(s.Title, 12, Medium, colors.Muted)
			title.ContentFunc = s.TitleFunc
			title.Role = core.RoleHeader
			title.Style.Padding = core.Symmetric(0, formRowPad)
			return title
		}})
	}

	nodes = append(nodes, core.View{Style: core.Style{CornerRadius: RadiusCard, BorderCurve: core.BorderCurveContinuous, Overflow: core.Hidden},
		StyleFunc: func() core.Style {
			style := core.Style{Background: Alpha(colors.Text(), 0.045)}.Merge(s.CardStyle)
			if s.CardStyleFunc != nil {
				style = style.Merge(s.CardStyleFunc())
			}
			return style
		}, Children: rows})
	if s.Footer != "" || s.FooterFunc != nil {
		nodes = append(nodes, core.Show{When: func() bool { return textValue(s.Footer, s.FooterFunc) != "" }, Then: func(*core.Scope) core.Node {
			footer := Text(s.Footer, 11.5, Regular, colors.Muted)
			footer.ContentFunc = s.FooterFunc
			footer.Style.LineHeight, footer.Style.Padding = 16, core.Symmetric(0, formRowPad)
			return footer
		}})
	}

	return core.View{TestID: s.TestID, Style: core.Style{Gap: 6}.Merge(s.Style), Children: nodes}
}

// divided is node with a hairline below each row it renders, so a row takes and keeps its own as it comes, goes and moves: each node of a core.Group, and each node a region (core.Each, core.Show, core.Dynamic, core.Catch, core.Presence, core.PresenceOf or core.Suspense) builds, divided again under the scope it was built in, so a branch or row that renders nothing leaves no hairline. The card's last view hides its hairline.
func (s FormSection) divided(colors Colors, node core.Node) core.Node {
	if node == nil {
		return nil
	}
	if group, ok := node.(core.Group); ok {
		out := make(core.Group, len(group))
		for i, child := range group {
			out[i] = s.divided(colors, child)
		}
		return out
	}
	if region, ok := core.WrapRegion(node, func(_ *core.Scope, built core.Node) core.Node { return s.divided(colors, built) }); ok {
		return region
	}
	return core.Group{node, s.formDivider(colors, node)}
}

// formDivider is the hairline below row, which hides as the card's last view.
func (s FormSection) formDivider(colors Colors, row core.Node) core.Node {
	inset := formRowLead(row)
	if s.DividerInset != nil {
		if value, override := s.DividerInset(row); override {
			inset = value
		}
	}
	return core.View{Class: "last:hidden", Style: core.Style{Height: core.Pt(1), Margin: core.Edges{Left: inset}}, StyleFunc: Filled(colors.Line)}
}

// The rows' metrics: their least height, their padding at the sides and
// the tile an icon sits on.
const (
	formRowHeight core.Points = 40
	formRowPad    core.Points = 12
	formRowGap    core.Points = 10
	formIconTile  core.Points = 24
)

// formRowHeightFor is a row's least height: formRowHeight, or 48 points in the touch form (SetAdapt).
func formRowHeightFor(cx *core.Scope) core.Points {
	if touchForm(cx) {
		return 48
	}
	return formRowHeight
}

// formRowLead is where the hairline below row starts, aligned with the
// title after the row's leading slot.
func formRowLead(row core.Node) core.Points {
	var width core.Points
	switch r := row.(type) {
	case FormRow:
		width = r.leadingWidth()
	case *FormRow:
		if r != nil {
			width = r.leadingWidth()
		}
	}
	if width != 0 {
		return formRowPad + width + formRowGap
	}
	return formRowPad
}
