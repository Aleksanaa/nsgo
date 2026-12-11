package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// Command is a command palette as Raycast's: a bare search
// field over the app's commands, ranked as they match and under their
// sections, the first one lit and Return running it. A row shows an icon,
// a label with a description, and the item's Trailing and shortcut at its
// end. Put it in a CommandDialog, or anywhere with a height of its own.
type Command struct {
	Items func() []base.CommandItem
	// Placeholder and SearchLabel are the field's, EmptyText what shows while none matches, LoadingText while Loading: all have words of their own.
	Placeholder, SearchLabel, EmptyText, LoadingText string
	// PlaceholderFunc, SearchLabelFunc, EmptyTextFunc and LoadingTextFunc replace those strings and may change while the palette shows.
	PlaceholderFunc, SearchLabelFunc, EmptyTextFunc, LoadingTextFunc func() string
	// Empty shows in EmptyText's place while none matches.
	Empty core.Node
	// Header and Footer go above the search bar and below the rows, and SearchSuffix after the field, as they are.
	Header, Footer, SearchSuffix core.Node
	// RenderItem draws a row's content in CommandRow's place, inside the row that keeps its highlight, padding and choosing; RenderGroup draws a group's heading inside ui's heading row.
	RenderItem  func(base.CommandEntry) core.Node
	RenderGroup func(base.CommandGroup) core.Node
	// Query makes the query the app's, nil for the field's own, from
	// DefaultQuery.
	Query         func() *string
	DefaultQuery  string
	OnQueryChange func(query string)
	// Filter replaces base.FilterCommands, and NoFilter leaves the items to
	// the app, as a search it answers itself.
	Filter   func(items []base.CommandItem, query string) []base.CommandItem
	NoFilter bool
	// ExpandOnSearch shows the field alone until the query holds more than
	// spaces, then the Height of Style.
	ExpandOnSearch bool
	// Loading takes the rows' place with LoadingText, Error with what it
	// says, while it says something.
	Loading func() bool
	Error   func() string
	// InputSource and KeepInputSource are base.Command's.
	InputSource     string
	KeepInputSource bool
	// Ref's Focus, Highlight and MatchedCount are the palette's.
	Ref               *base.CommandRef
	AutoFocus         bool
	OnSelect          func(id string)
	OnHighlightChange func(highlighted *string)
	// OnCancel hears Escape with no query.
	OnCancel func()
	// Label names the list for assistive technology.
	Label  string
	TestID string
	// Style merges over the palette's.
	Style core.Style
}

// Render implements core.Node.
func (c Command) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	placeholder, placeholderFunc := textBinding(c.Placeholder, c.PlaceholderFunc, "", func() string { return locales.CommandSearchPlaceholder(cx) })
	searchLabel, searchLabelFunc := textBinding(c.SearchLabel, c.SearchLabelFunc, "", func() string { return locales.CommandSearch(cx) })
	loading, loadingFunc := textBinding(c.LoadingText, c.LoadingTextFunc, "", func() string { return locales.CommandLoading(cx) })
	label := c.Label
	if label == "" {
		label = locales.CommandList(cx)
	}
	style, expanded := core.Style{MinHeight: core.Pt(0)}.Merge(c.Style), core.Style{}
	if c.ExpandOnSearch {
		style.Height, expanded.Height = core.Length{}, style.Height
	}
	empty := c.Empty
	if empty == nil {
		emptyText, emptyTextFunc := textBinding(c.EmptyText, c.EmptyTextFunc, "", func() string { return locales.CommandNoMatches(cx) })
		empty = commandMessage(cx, emptyText, emptyTextFunc)
	}
	renderItem := c.RenderItem
	if renderItem == nil {
		renderItem = func(e base.CommandEntry) core.Node { return CommandRow(cx, e) }
	}
	group, groupLook := listGroupStyle(cx)
	group.Padding = core.Symmetric(8, 10)
	return base.Command{Items: c.Items, Query: c.Query, DefaultQuery: c.DefaultQuery, OnQueryChange: c.OnQueryChange, Filter: c.Filter, NoFilter: c.NoFilter,
		Placeholder: placeholder, PlaceholderFunc: placeholderFunc, SearchLabel: searchLabel, SearchLabelFunc: searchLabelFunc, AutoFocus: c.AutoFocus, Ref: c.Ref, OnSelect: c.OnSelect, OnHighlightChange: c.OnHighlightChange,
		OnCancel: c.OnCancel, ExpandOnSearch: c.ExpandOnSearch, ExpandedStyle: expanded, Loading: c.Loading, Error: c.Error,
		InputSource: c.InputSource, KeepInputSource: c.KeepInputSource, Label: label, TestID: c.TestID, Style: style,
		SearchBarStyle: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(18), FlexShrink: core.NoShrink},
		Header:         c.Header, Footer: c.Footer, SearchPrefix: Icon(lucide.Search, 20, colors.Muted), SearchSuffix: c.SearchSuffix,
		SearchField: func(in core.Input) core.Node {
			in.Style = in.Style.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), FontSize: 15, Padding: core.All(0), BorderWidth: 0, Background: core.Transparent})
			in.StyleFunc = func() core.Style {
				return core.Style{Color: colors.Text(), PlaceholderColor: colors.Faint(), CaretColor: colors.Accent(), SelectionColor: cx.Palette().Selection}
			}
			return in
		},
		ListStyle: core.Style{FlexGrow: 1, Padding: core.Edges{Right: 8, Bottom: 12, Left: 8}},
		ItemStyle: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, Padding: core.All(10), CornerRadius: RadiusCard, Disabled: Dimmed()},
		ItemStyleFunc: func() core.Style {
			return core.Style{Focus: &core.Style{Background: Alpha(colors.Text(), 0.1)}, Checked: &core.Style{Background: Alpha(colors.Text(), 0.04)}}
		},
		GroupStyle: group, GroupStyleFunc: groupLook, NoSeparator: true,
		Empty: empty, Pending: commandMessage(cx, loading, loadingFunc),
		RenderError: func(message string) core.Node { return commandMessage(cx, message, nil) },
		RenderItem:  renderItem, RenderGroup: c.RenderGroup}
}

// commandMessage is what shows in a palette's rows' place.
func commandMessage(cx *core.Scope, text string, textFunc func() string) core.Node {
	return core.View{Style: core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Padding: core.All(16), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children: []core.Node{core.Text{Content: text, ContentFunc: textFunc, LiveRegion: core.LiveRegionPolite, Style: TypeBody.Merge(core.Style{TextAlign: core.TextAlignCenter}),
			StyleFunc: Colored(ColorsOf(cx).Muted)}}}
}

// CommandRow draws what a Command's row shows: the entry's icon or Leading, its label over its description, then its Trailing and shortcut. A RenderItem can wrap it or put it beside what it adds.
func CommandRow(cx *core.Scope, e base.CommandEntry) core.Node {
	colors := ColorsOf(cx)
	var children []core.Node
	switch {
	case e.Leading != nil:
		children = append(children, core.View{Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
			Children: []core.Node{e.Leading}})
	case e.Icon != nil:
		children = append(children, core.Icon{SVG: e.Icon, Style: core.Style{Width: core.Pt(20), Height: core.Pt(20), FlexShrink: core.NoShrink}, StyleFunc: Colored(colors.Text)})
	}
	text := []core.Node{core.Text{Content: e.Label, MaxLines: 1, Style: TypeBody, StyleFunc: Colored(colors.Text)}}
	if e.Description != "" {
		text = append(text, core.Text{Content: e.Description, MaxLines: 1, Style: TypeCaption, StyleFunc: Colored(colors.Muted)})
	}
	children = append(children, core.View{Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: text})
	if e.Trailing != nil {
		children = append(children, e.Trailing)
	}
	if e.ShortcutLabel != "" {
		children = append(children, core.Show{
			When: func() bool { return showShortcuts(cx) },
			Then: func(*core.Scope) core.Node {
				return core.Text{Content: e.ShortcutLabel, MaxLines: 1, Style: TypeCaption.Merge(core.Style{FlexShrink: core.NoShrink}), StyleFunc: Colored(colors.Muted)}
			},
		})
	}
	return core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 10, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)}, Children: children}
}
