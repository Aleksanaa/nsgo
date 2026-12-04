package ui

import "github.com/nsgo-dev/nsgo/core"

// FormSection is related rows on a rounded card, divided by hairlines from the start of the titles above them, as an inset grouped list of iOS Settings: Title above the card and Footer below it, in the muted color. Its rows are FormRow and FormField, or the app's own nodes, which pad themselves; the rows a core.Each, core.Show, core.Dynamic or core.Group among them renders each get a hairline of their own, and one that renders nothing gets none.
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
	// DividerInset overrides a row's hairline inset when it returns true. Zero is full width; false keeps the title alignment or 12-point default. It receives the actual row for each row a core.Each, core.Show, core.Dynamic or core.Group renders.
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

// divided is node with a hairline below each row it renders, so a row takes and keeps its own as it comes, goes and moves: a row from core.Each, each node of a core.Group, and the rows a core.Show or core.Dynamic builds, under the branch's scope, so a branch that renders nothing leaves no hairline. The card's last view hides its hairline.
func (s FormSection) divided(colors Colors, node core.Node) core.Node {
	switch n := node.(type) {
	case nil:
		return nil
	case core.Group:
		out := make(core.Group, len(n))
		for i, child := range n {
			out[i] = s.divided(colors, child)
		}
		return out
	case core.Show:
		n.Then, n.Else = s.dividedBranch(colors, n.Then), s.dividedBranch(colors, n.Else)
		return n
	case core.Dynamic:
		return core.Dynamic(s.dividedBranch(colors, n))
	}
	if each, ok := core.AfterEachRow(node, func(_ *core.Scope, row core.Node) core.Node { return s.formDivider(colors, row) }); ok {
		return each
	}
	return core.Group{node, s.formDivider(colors, node)}
}

// dividedBranch is build with a hairline below each row it renders.
func (s FormSection) dividedBranch(colors Colors, build func(cx *core.Scope) core.Node) func(cx *core.Scope) core.Node {
	if build == nil {
		return nil
	}
	return func(cx *core.Scope) core.Node { return s.divided(colors, build(cx)) }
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

// formRowHeightFor is a row's least height: formRowHeight, or 48 points where it is reached by touch.
func formRowHeightFor(cx *core.Scope) core.Points {
	if Touch(cx) {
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
