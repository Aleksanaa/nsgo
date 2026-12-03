package base

import (
	"cmp"
	"slices"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// What Select and Combobox share: their changes, where their popup went,
// and the parts of the popup an app places itself with Parts.

// SelectChangeReason is what changed a Select's or a Combobox's value.
type SelectChangeReason uint8

const (
	// SelectChangeItemPress is a press on a row, or a press on the trigger
	// dragged onto it and released there.
	SelectChangeItemPress SelectChangeReason = iota + 1
	// SelectChangeKey is Return or Space on the highlighted row.
	SelectChangeKey
	// SelectChangeTypeahead is a letter typed on a closed Select's trigger.
	SelectChangeTypeahead
	// SelectChangeClear is the clear button.
	SelectChangeClear
	// SelectChangeSelectAll is SelectAll choosing or clearing every item.
	SelectChangeSelectAll
)

func (r SelectChangeReason) String() string {
	return [...]string{"", "itemPress", "key", "typeahead", "clear", "selectAll"}[r]
}

// SelectChange is a change of a Select's or a Combobox's value as the user
// made it.
type SelectChange struct {
	// Value is a Select's value, nil for none, the first of Values with
	// Multiple; Values is every chosen value, in the order chosen.
	Value  *string
	Values []string
	Reason SelectChangeReason
	// Press is the press that made it, its device's: Keyboard is set for a
	// key, and it is zero for typeahead.
	Press core.PressEvent
}

// changeOf is the change to values for c's reason and press.
func changeOf(values []string, c SelectChange) SelectChange {
	c.Values, c.Value = values, nil
	if len(values) > 0 {
		c.Value = &values[0]
	}
	return c
}

// SelectPosition is where a Select's or a Combobox's popup went: Placement
// and Align, the side of the trigger it took and where it lines up there,
// physically; Anchor is the trigger's size, Popup its own, and Available
// the room on that side, as CSS's anchor-*, available-* and
// transform-origin variables need.
type SelectPosition struct {
	Placement core.Placement
	Align     core.Align
	Anchor    core.Size
	Popup     core.Size
	Available core.Size
}

// SelectItemState is an item's row as the app's SelectList draws it.
type SelectItemState struct {
	Value, Title, Group string
	Index               int
	// Highlighted follows the keyboard and the pointer, Selected the
	// value.
	Highlighted, Selected, Disabled bool
	// Matches are the parts of Title the query matched, for the app to
	// mark.
	Matches []SelectMatch
}

// SelectItemStateOf is the state of the row cx is in, nil outside one: for
// a row's content to follow it.
func SelectItemStateOf(cx *core.Scope) func() SelectItemState {
	if r := selectRowKey.Use(cx); r != nil {
		return r.state.Get
	}
	return nil
}

// selectPopup is what the popup's parts find of their Select or Combobox
// through a context key.
type selectPopup struct {
	lb *listbox
	// d is where the popup goes and p its parts, both as the component
	// has them.
	d dropdown
	p listParts
	h listHooks
	// loading and failure are the items', and searches counts the
	// SelectSearch parts in place.
	loading  func() bool
	failure  func() string
	searches *core.Signal[int]
	// selectAll chooses or clears every enabled item, nil for one value,
	// and allChosen says which: all enabled items chosen, or some.
	selectAll func(core.PressEvent)
	allChosen func() (all, some bool)
}

var selectPopupKey = core.NewKey[*selectPopup]("base.selectPopup", nil)

// busy reports whether the items load or failed, tracked.
func (sp *selectPopup) busy() bool { return is(sp.loading) || sp.failed() != "" }

func (sp *selectPopup) failed() string {
	if sp.failure == nil {
		return ""
	}
	return sp.failure()
}

// present is the popup, or the sheet, of look holding content.
func (sp *selectPopup) present(cx *core.Scope, look part, content func(onSheet bool) []core.Node) core.Node {
	d := sp.d
	d.cover, d.frame, d.open, d.dismiss, d.shown, d.content = sp.p.cover, sp.p.frame, sp.h.open, sp.h.dismiss, sp.h.shown, content
	d.frame.popup = look
	return d.node(cx)
}

// SelectContent is the popup, or the sheet, of the Select or the Combobox
// around it, which the app places with Parts: it holds its children while
// the list is open, as KeepMounted says. Class and Style are the popup's,
// whose view is the component's PopupRef; Ref and Hooks are the view
// around the children.
type SelectContent struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a SelectContent) Render(cx *core.Scope) core.Node {
	sp := selectPopupKey.Use(cx)
	if sp == nil {
		return nil
	}
	children := slices.Clip(a.Children)
	return sp.present(cx, parts.Of(a.Class, a.Style, a.StyleFunc), func(bool) []core.Node {
		return []core.Node{a.apply(a.Ref, core.View{Ref: a.Ref, TestID: a.TestID, Style: core.Style{FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
			Children: children})}
	})
}

// SelectSearch is the field that filters the rows of the Select or the
// Combobox around it by title, which the app places in its SelectContent.
// Label is what assistive technology says, base's own words when "".
type SelectSearch struct {
	// Ref is its field's, as a core.Input's.
	Ref *core.Ref
	Hooks
	Placeholder     string
	PlaceholderFunc func() string
	Label           string
	LabelFunc       func() string
	Class           string
	Style           core.Style
	StyleFunc       func() core.Style
	TestID          string
	// Field draws the input, as a styled form does.
	Field func(core.Input) core.Node
}

// Render implements core.Node.
func (a SelectSearch) Render(cx *core.Scope) core.Node {
	sp := selectPopupKey.Use(cx)
	if sp == nil {
		return nil
	}
	sp.searches.Update(func(n int) int { return n + 1 })
	cx.Cleanup(func() { sp.searches.Update(func(n int) int { return n - 1 }) })
	label := a.Label
	if label == "" && a.LabelFunc == nil {
		label = locales.ListSearch(cx)
	}
	in := sp.lb.searchInput(onSheetKey.Use(cx), &listSearch{placeholder: a.Placeholder, placeholderFunc: a.PlaceholderFunc, label: label, labelFunc: a.LabelFunc,
		class: a.Class, style: a.Style, styleFunc: a.StyleFunc}, sp.h)
	in.Ref, in.TestID = a.Ref, a.TestID
	return drawnField(a.Field, inputHooks(a.Hooks, in))
}

// inputHooks is in with h, as Hooks.apply gives a view them.
func inputHooks(h Hooks, in core.Input) core.Input {
	v := parts.Apply(parts.Hooks(h), nil, core.View{ClassFunc: in.ClassFunc, PartStates: in.PartStates, OnFocus: in.OnFocus, OnBlur: in.OnBlur, OnKeyDown: in.OnKeyDown})
	in.ClassFunc, in.PartStates, in.OnFocus, in.OnBlur, in.OnKeyDown = v.ClassFunc, v.PartStates, v.OnFocus, v.OnBlur, v.OnKeyDown
	return in
}

// SelectList is the rows of the Select or the Combobox around it, which
// the app places in its SelectContent: a virtualized list in a scroll
// view, Class and Style its, so it is as tall as its rows up to the
// popup's room. Item makes each item's row, a SelectOption, and Group a
// section's header, a SelectGroupLabel, both by default; the rows they
// make follow the items. Ref and Hooks are the view around the scroll
// view, Label what assistive technology calls the list.
type SelectList struct {
	Ref *core.Ref
	Hooks
	Item      func(item func() SelectItemState) core.Node
	Group     func(group func() SelectGroup) core.Node
	Label     string
	LabelFunc func() string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (a SelectList) Render(cx *core.Scope) core.Node {
	sp := selectPopupKey.Use(cx)
	if sp == nil {
		return nil
	}
	p := sp.p
	p.itemNode, p.groupNode, p.listLabel, p.listLabelFunc = a.Item, a.Group, cmp.Or(a.Label, p.listLabel), a.LabelFunc
	return sp.lb.rows(p, sp.h, parts.Of(a.Class, a.Style, a.StyleFunc), func(scroll core.Node) core.Node {
		return a.apply(a.Ref, core.View{Ref: a.Ref, TestID: a.TestID, Style: core.Style{FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
			Children: []core.Node{scroll}})
	})
}

// SelectOption is the row of an item of the SelectList around it, which
// its Item makes: an option the pointer highlights and a press chooses,
// its children its content, the item's title by default. Its highlighted,
// selected and disabled states are its part states.
type SelectOption struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a SelectOption) Render(cx *core.Scope) core.Node {
	r := selectRowKey.Use(cx)
	if r == nil {
		return nil
	}
	v := r.view(cx, a)
	return a.apply(v.Ref, v)
}

// SelectGroupLabel is the header of a section of the SelectList around
// it, which its Group makes: its children, the group's title by default.
type SelectGroupLabel struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a SelectGroupLabel) Render(cx *core.Scope) core.Node {
	g := selectGroupKey.Use(cx)
	if g == nil {
		return nil
	}
	p := g.p
	children := a.Children
	if len(children) == 0 {
		content := core.Node(core.Text{ContentFunc: func() string { return g.group.Get().Title }})
		if p.renderGroup != nil {
			content = core.Dynamic(func(*core.Scope) core.Node { return p.renderGroup(g.group.Get()) })
		}
		children = []core.Node{content}
	}
	fn := p.group.Fn
	if a.StyleFunc != nil {
		fn = func() core.Style {
			var s core.Style
			if p.group.Fn != nil {
				s = p.group.Fn()
			}
			return s.Merge(a.StyleFunc())
		}
	}
	return a.apply(a.Ref, core.View{Ref: a.Ref, Role: core.RoleHeader, NoFocus: true, TestID: a.TestID,
		Class: parts.JoinClasses(p.group.Class, a.Class), Style: p.group.Style.Merge(a.Style), StyleFunc: fn, Children: children})
}

// SelectSeparator is a line between parts of the popup of the Select or
// the Combobox around it, or in a section's header, hidden from screen
// readers.
type SelectSeparator struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (a SelectSeparator) Render(*core.Scope) core.Node {
	return a.apply(a.Ref, core.View{Ref: a.Ref, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
		AccessibilityElementsHidden: func() bool { return true }})
}

// SelectEmpty shows its children while no item of the Select or the
// Combobox around it matches, and the items neither load nor failed.
type SelectEmpty struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a SelectEmpty) Render(cx *core.Scope) core.Node {
	sp := selectPopupKey.Use(cx)
	if sp == nil {
		return nil
	}
	return core.Show{When: func() bool { return sp.lb.empty() && !sp.busy() }, Then: func(*core.Scope) core.Node {
		return a.apply(a.Ref, core.View{Ref: a.Ref, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID, Children: a.Children})
	}}
}

// SelectStatus says that the items of the Select or the Combobox around
// it load, with Loading, or why they failed, with Error, a status screen
// readers hear; it shows nothing otherwise. Its part states hold
// "loading" or "error".
type SelectStatus struct {
	Ref *core.Ref
	Hooks
	Loading   core.Node
	Error     func(message string) core.Node
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	TestID    string
}

// Render implements core.Node.
func (a SelectStatus) Render(cx *core.Scope) core.Node {
	sp := selectPopupKey.Use(cx)
	if sp == nil {
		return nil
	}
	return core.Show{When: sp.busy, Then: func(*core.Scope) core.Node {
		content := core.Dynamic(func(*core.Scope) core.Node {
			if message := sp.failed(); message != "" {
				if a.Error != nil {
					return a.Error(message)
				}
				return core.Text{Content: message}
			}
			return a.Loading
		})
		return a.apply(a.Ref, core.View{Ref: a.Ref, Role: core.RoleStatus, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
			PartStates: func() core.PartStates {
				if sp.failed() != "" {
					return core.PartStates{Data: []string{"error"}}
				}
				return core.PartStates{Data: []string{"loading"}}
			},
			Children: []core.Node{content}})
	}}
}

// SelectAll is a checkbox in the popup of a Select with Multiple that
// chooses every enabled item, or clears them once all are: checked while
// all are chosen and indeterminate while some are. Label is what
// assistive technology says, base's own words when "".
type SelectAll struct {
	Ref *core.Ref
	Hooks
	Label     string
	LabelFunc func() string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a SelectAll) Render(cx *core.Scope) core.Node {
	sp := selectPopupKey.Use(cx)
	if sp == nil || sp.selectAll == nil {
		return nil
	}
	label := a.Label
	if label == "" && a.LabelFunc == nil {
		label = locales.ListSelectAll(cx)
	}
	all := core.NewMemo(cx, func() [2]bool { all, some := sp.allChosen(); return [2]bool{all, some} })
	return a.apply(a.Ref, core.View{Ref: a.Ref, Role: core.RoleCheckbox, Label: label, LabelFunc: a.LabelFunc, NoFocus: true, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
		Checked:       func() bool { return all.Get()[0] },
		Indeterminate: func() bool { s := all.Get(); return s[1] && !s[0] },
		OnPress:       sp.selectAll, Children: a.Children})
}
