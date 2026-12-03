package base

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// Select picks a value from a list it opens under its trigger, the
// selected item over the trigger, or as a sheet as Presentation says.
// Value makes the value controlled, nil for none, with its own from
// DefaultValue otherwise; with Multiple, Values and DefaultValues hold
// any number, which a choice toggles, leaving the list open. The list has
// no look: the app styles each part, a row's Focused style following the
// highlight, its Selected style the value. Up, Down, Return and Space open
// it from the focused trigger, and letters choose by typeahead. On
// desktops a press on the trigger opens it as the button goes down: a
// drag onto a row chooses that row as it is released there. With Parts
// the app lays it out itself, placing a SelectTrigger, a SelectValue, a
// SelectClear and a SelectContent among Children.
type Select struct {
	Hooks
	// Ref and LabelledBy are the trigger view's, as a core.View's; with
	// Parts, Ref is its root view's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid      func() bool
	Items        func() []SelectItem
	Value        func() *string
	DefaultValue string
	// Multiple holds any number of values, in Values and DefaultValues
	// rather than Value and DefaultValue.
	Multiple      bool
	Values        func() []string
	DefaultValues []string
	// ValueTitle is the title of a value no item has, such as one whose
	// item has not loaded yet.
	ValueTitle  func(value string) string
	Open        func() bool
	DefaultOpen bool
	Disabled    func() bool
	// Searchable shows a field above the rows that filters them by title.
	Searchable        func() bool
	SearchPlaceholder string
	// SearchPlaceholderFunc and SearchLabelFunc bind the search field’s words.
	SearchPlaceholderFunc func() string
	SearchLabel           string
	SearchLabelFunc       func() string
	// Cleanable shows a button while an item is chosen, which clears the
	// value.
	Cleanable bool
	// Loading and Error say the items load, or why they failed, for a
	// SelectStatus; OnLoadMore hears the rows' end come near, for more.
	Loading    func() bool
	Error      func() string
	OnLoadMore func()

	// Presentation is a popup at the trigger, or a sheet.
	Presentation Presentation
	// NoItemAlign places the popup by Placement and Align, rather than
	// its selected row over the trigger; with Multiple it always is.
	NoItemAlign bool
	Placement   core.Placement
	// Align lines the list up with its trigger, at its start when 0.
	Align          core.Align
	Offset, Margin core.Points
	// KeepMounted keeps the popup's content, with its state, from its
	// first opening on, rather than making it anew each time.
	KeepMounted bool
	// PopupRef is the popup's view's, and OnPosition hears where it went.
	PopupRef   *core.Ref
	OnPosition func(SelectPosition)

	// Parts leaves the trigger and the popup out: the app places the
	// select's parts among Children.
	Parts    bool
	Children []core.Node

	Class     string // the trigger's
	Style     core.Style
	StyleFunc func() core.Style
	// RootClass and RootStyle are the view around the trigger and its
	// clear button.
	RootClass      string
	RootStyle      core.Style
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	// BackdropClass and BackdropStyle are the sheet's.
	BackdropClass string
	BackdropStyle core.Style
	ListClass     string
	ListStyle     core.Style
	ItemClass     string
	ItemStyle     core.Style
	// ItemStyleFunc is each row's style following what it reads.
	ItemStyleFunc  func() core.Style
	GroupClass     string
	GroupStyle     core.Style
	GroupStyleFunc func() core.Style
	SearchClass    string
	SearchStyle    core.Style
	// SearchField draws the search field, as a styled form does.
	SearchField func(core.Input) core.Node

	ClearButtonClass string
	ClearButtonStyle core.Style
	ClearButton      core.Node
	ClearButtonLabel string

	Trigger core.Node
	// Empty shows in the list's place while no item matches.
	Empty core.Node
	// RenderItem draws what a row is, and RenderGroup a header: a move of
	// the highlight or a choice draws nothing again.
	RenderItem  func(SelectEntry) core.Node
	RenderGroup func(SelectGroup) core.Node

	OnChange     func(SelectChange)
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	// OnCancel hears each attempt to close the list without a choice, and
	// why.
	OnCancel  func(Reason)
	Label     string
	LabelFunc func() string
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// opening is how a list was asked to open: which item it starts on when
// none is chosen.
type opening uint8

const (
	openedByPress opening = iota
	openedByDown
	openedByUp
)

// initial is the item a list starts on with none chosen.
func (o opening) initial(s *listShown) int {
	switch o {
	case openedByDown:
		return s.step(-1, listMove{kind: moveFirst})
	case openedByUp:
		return s.step(-1, listMove{kind: moveLast})
	}
	return -1
}

// selectState is a Select's state, which its parts find through a
// context key.
type selectState struct {
	s       Select
	cx      *core.Scope
	st      *popup
	own     *core.Signal[[]string]
	current *core.Memo[[]string]
	// latest is the value as the user last left it: what toggles start
	// from, ahead of an app's that follows a turn later.
	latest []string
	lb     *listbox
	sp     *selectPopup
	// anchor is the trigger's view, which the popup lines up with and the
	// keyboard goes back to.
	anchor  *core.Ref
	width   *core.Signal[core.Points]
	focused *core.Signal[bool]
	how     opening
	// closedBy is why the list last closed, and downOpened that the
	// trigger's last button down opened it, so its press keeps it open.
	closedBy   Reason
	downOpened bool
}

var selectKey = core.NewKey[*selectState]("base.select", nil)

func newSelect(cx *core.Scope, s Select) *selectState {
	def := slices.Clone(s.DefaultValues)
	if !s.Multiple {
		def = nil
		if s.DefaultValue != "" {
			def = []string{s.DefaultValue}
		}
	}
	p := &selectState{s: s, cx: cx, st: newPopup(cx, s.Open, s.DefaultOpen, nil, nil, nil), own: core.NewSignalFunc(cx, def, slices.Equal[[]string]),
		width: core.NewSignal[core.Points](cx, -1), focused: core.NewSignal(cx, false)}
	p.current = core.NewMemoFunc(cx, p.value, slices.Equal[[]string])
	cx.Effect(func() { p.latest = p.current.Get() })
	searches := core.NewSignal(cx, 0)
	searchable := func() bool { return is(s.Searchable) || searches.Get() > 0 }
	p.lb = newListbox(cx, s.Items, searchable, listOptions{announce: true})
	p.anchor = refOr(s.Ref)
	p.sp = &selectPopup{lb: p.lb, loading: s.Loading, failure: s.Error, searches: searches,
		d: dropdown{onContent: !s.Parts, width: p.width, ref: s.PopupRef, keepMounted: s.KeepMounted, onPosition: s.OnPosition},
		h: listHooks{open: p.st.open, choose: p.pick, dismiss: p.dismiss,
			selected: func(v string) bool { return slices.Contains(p.current.Get(), v) }, shown: p.shown},
		p: listParts{frame: dropdownFrame{presentation: s.Presentation, placement: s.Placement, align: cmpAlign(s.Align), offset: s.Offset, margin: s.Margin,
			backdrop: parts.Part{Class: s.BackdropClass, Style: s.BackdropStyle}},
			onLoadMore: s.OnLoadMore}}
	p.sp.d.anchor = p.anchor
	if !s.Multiple && !s.NoItemAlign {
		p.sp.p.cover = newDropdownCover(cx)
	}
	if s.Multiple {
		p.sp.selectAll, p.sp.allChosen = p.selectAll, p.allChosen
	}
	// Each opening starts on the chosen item, else as it was asked for.
	was := false
	cx.Effect(func() {
		now := p.st.open()
		if now == was {
			return
		}
		was = now
		cx.Untrack(func() {
			if !now {
				p.lb.closed()
				return
			}
			asked := p.how
			p.how = openedByPress
			chosen := p.current.GetUntracked()
			p.lb.opened(func(shown *listShown, items []SelectItem) int {
				for i, it := range items {
					if !it.Disabled && slices.Contains(chosen, it.Value) && shown.rowOf(i) >= 0 {
						return i
					}
				}
				return asked.initial(shown)
			})
		})
	})
	return p
}

// value is the value, tracked, as the app or the select holds it.
func (p *selectState) value() []string {
	s := p.s
	switch {
	case s.Multiple && s.Values != nil:
		return s.Values()
	case !s.Multiple && s.Value != nil:
		if v := s.Value(); v != nil {
			return []string{*v}
		}
		return nil
	}
	return p.own.Get()
}

func (p *selectState) disabled() bool { return is(p.s.Disabled) }

// change opens or closes the list: the report comes before the state, so
// OnOpen and OnClose follow it.
func (p *selectState) change(next bool, r Reason) {
	if next && core.Untracked(p.cx, p.disabled) || core.Untracked(p.cx, p.st.open) == next {
		return
	}
	if !next {
		p.closedBy = r
	}
	if p.s.OnOpenChange != nil {
		p.s.OnOpenChange(next, r)
	}
	if p.st.own != nil {
		p.st.own.Set(next)
	}
}

// choose makes next the value, as c says the user did.
func (p *selectState) choose(next []string, c SelectChange) {
	if slices.Equal(p.latest, next) {
		return
	}
	p.latest = next
	if p.s.Multiple && p.s.Values == nil || !p.s.Multiple && p.s.Value == nil {
		p.own.Set(next)
	}
	if p.s.OnChange != nil {
		p.s.OnChange(changeOf(next, c))
	}
}

// choosable is item's value while it is an enabled item.
func (p *selectState) choosable(item int) (string, bool) {
	if items := p.lb.index.GetUntracked().items; item >= 0 && item < len(items) && !items[item].Disabled {
		return items[item].Value, true
	}
	return "", false
}

// pick chooses item's row: one value closes the list, several toggle it.
func (p *selectState) pick(item int, c SelectChange) {
	v, ok := p.choosable(item)
	if !ok {
		return
	}
	if !p.s.Multiple {
		p.choose([]string{v}, c)
		p.change(false, ReasonSelect)
		return
	}
	next := slices.Clone(p.latest)
	if at := slices.Index(next, v); at >= 0 {
		next = slices.Delete(next, at, at+1)
	} else {
		next = append(next, v)
	}
	p.choose(next, c)
}

// allChosen reports whether every enabled item is chosen, and whether
// some are, tracked.
func (p *selectState) allChosen() (all, some bool) {
	return chosenOf(p.current.Get(), enabledValues(p.lb.index.Get().items))
}

// chosenOf reports whether chosen holds every value of enabled, and
// whether it holds some.
func chosenOf(chosen, enabled []string) (all, some bool) {
	n := 0
	for _, v := range enabled {
		if slices.Contains(chosen, v) {
			n++
		}
	}
	return len(enabled) > 0 && n == len(enabled), n > 0
}

// selectAll chooses every enabled item, or clears them once all are.
func (p *selectState) selectAll(press core.PressEvent) {
	enabled := enabledValues(p.lb.index.GetUntracked().items)
	var next []string
	if all, _ := chosenOf(p.latest, enabled); all {
		next = slices.DeleteFunc(slices.Clone(p.latest), func(v string) bool { return slices.Contains(enabled, v) })
	} else {
		next = slices.Clone(p.latest)
		for _, v := range enabled {
			if !slices.Contains(next, v) {
				next = append(next, v)
			}
		}
	}
	p.choose(next, SelectChange{Reason: SelectChangeSelectAll, Press: press})
}

func (p *selectState) clear(press core.PressEvent) {
	p.choose(nil, SelectChange{Reason: SelectChangeClear, Press: press})
}

func (p *selectState) dismiss(r Reason) {
	if p.s.OnCancel != nil {
		p.s.OnCancel(r)
	}
	p.change(false, r)
}

func (p *selectState) shown(shown bool) {
	if shown {
		if p.s.OnOpen != nil {
			p.s.OnOpen()
		}
		return
	}
	if p.s.OnClose != nil {
		p.s.OnClose()
	}
	// The keyboard goes back to the trigger, unless a press outside took
	// it somewhere else.
	if core.Untracked(p.cx, p.cx.Env().Desktop) && p.closedBy != ReasonPressOutside {
		p.anchor.Focus()
	}
	p.closedBy = 0
}

// titles are the chosen values' titles, in their order, tracked: an
// item's, else ValueTitle's.
func (p *selectState) titles() []string {
	chosen := p.current.Get()
	if len(chosen) == 0 {
		return nil
	}
	items := p.s.Items()
	out := make([]string, 0, len(chosen))
	for _, v := range chosen {
		if i := slices.IndexFunc(items, func(it SelectItem) bool { return it.Value == v }); i >= 0 {
			out = append(out, items[i].Title)
		} else if p.s.ValueTitle != nil {
			out = append(out, p.s.ValueTitle(v))
		}
	}
	return out
}

func (p *selectState) a11yValue() core.AccessibilityValue {
	return core.AccessibilityValue{Text: strings.Join(p.titles(), ", ")}
}

func (p *selectState) measure() {
	b, ok := p.anchor.Bounds()
	if !p.s.Parts {
		b, ok = p.anchor.ContentBounds()
	}
	if ok {
		p.width.Set(b.Size.Width)
	}
}

// trigger is the trigger's view of ref, look and children: a combobox
// that opens and closes the list.
func (p *selectState) trigger(ref *core.Ref, look parts.Part, testID string, children []core.Node) core.View {
	s, cx := p.s, p.cx
	desktop := core.Untracked(cx, cx.Env().Desktop)
	return core.View{Ref: ref, Class: look.Class, Style: look.Style, StyleFunc: look.Fn, Label: s.Label, LabelFunc: s.LabelFunc, LabelledBy: s.LabelledBy,
		TestID: testID, Role: core.RoleCombobox, Invalid: s.Invalid,
		Disabled: s.Disabled, Focusable: func() bool { return !p.disabled() }, Expanded: p.st.open, ShowsExpanded: true,
		AccessibilityValue: p.a11yValue,
		PartStates: func() core.PartStates {
			if len(p.current.Get()) == 0 {
				return core.PartStates{Data: []string{"placeholder"}}
			}
			return core.PartStates{}
		},
		OnLayout: func(core.Bounds) { p.measure() },
		OnFocus:  func() { p.focused.Set(true) }, OnBlur: func() { p.focused.Set(false) },
		// A desktop opens it as the button goes down, so a drag onto a row
		// and a release there chooses it.
		OnMouseDown: func(e core.MouseButtonEvent) {
			p.downOpened = false
			if !desktop || e.Button != core.MouseButtonLeft || core.Untracked(cx, p.st.open) || core.Untracked(cx, p.disabled) {
				return
			}
			p.how, p.downOpened = openedByPress, true
			p.change(true, ReasonTriggerPress)
			p.lb.startDrag()
		},
		OnMouseUp: func(e core.MouseButtonEvent) { p.lb.released(e.PagePosition, p.pick) },
		OnPress: func(e core.PressEvent) {
			if p.downOpened && !e.Keyboard {
				p.downOpened = false
				return
			}
			p.downOpened = false
			p.how = openedByPress
			p.change(!core.Untracked(cx, p.st.open), ReasonTriggerPress)
		},
		Children: children}
}

// keys are the trigger's keys and typeahead, and the open list's.
func (p *selectState) keys() []core.Node {
	cx := p.cx
	opener := func(o opening) func() {
		return func() {
			p.how = o
			p.change(true, ReasonTriggerPress)
		}
	}
	closedKeys := bindWhile(func() bool { return p.focused.Get() && !p.st.open() && !p.disabled() }, core.KeyNotEditing, false,
		controlKey{key: "down", run: opener(openedByDown)}, controlKey{key: "up", run: opener(openedByUp)},
		controlKey{key: "enter", run: opener(openedByDown)}, controlKey{key: "space", run: opener(openedByDown)})
	// Typeahead: on the focused trigger it chooses one value, in the open
	// list without a search field it highlights.
	ahead := core.NewMemo(cx, func() bool {
		if p.st.open() {
			return !p.lb.searchable()
		}
		return p.focused.Get() && !p.disabled() && !p.s.Multiple
	})
	typed := typeaheadKeys(ahead.Get, func(r rune) {
		if core.Untracked(cx, p.st.open) {
			p.lb.typeAhead(r)
			return
		}
		from := -1
		if v := p.current.GetUntracked(); len(v) > 0 {
			from = slices.IndexFunc(p.lb.index.GetUntracked().items, func(it SelectItem) bool { return it.Value == v[0] })
		}
		if next, ok := p.choosable(p.lb.typed(r, from)); ok {
			p.choose([]string{next}, SelectChange{Reason: SelectChangeTypeahead})
		}
	})
	return []core.Node{p.lb.keys(p.st.open, p.pick, nil), closedKeys, typed}
}

// Render implements core.Node.
func (s Select) Render(cx *core.Scope) core.Node {
	p := newSelect(cx, s)
	if s.Parts {
		selectKey.Provide(cx, p)
		selectPopupKey.Provide(cx, p.sp)
		root := p.anchor
		return s.apply(root, core.View{Ref: root, Class: s.RootClass, Style: s.RootStyle, Invalid: s.Invalid, TestID: s.TestID,
			OnLayout: func(b core.Bounds) {
				if p.anchor == root {
					p.measure()
				}
				if s.OnLayout != nil {
					s.OnLayout(b)
				}
			},
			Tooltip: s.Tooltip, Children: append(slices.Clip(s.Children), p.keys()...)})
	}
	trigger := s.apply(p.anchor, p.trigger(p.anchor, parts.Of(s.Class, s.Style, s.StyleFunc), s.TestID, []core.Node{s.Trigger}))
	// A sibling of the trigger, so a press on it never opens the list.
	clear := core.Show{When: func() bool { return s.Cleanable && len(p.current.Get()) > 0 }, Then: func(*core.Scope) core.Node {
		return core.View{Role: core.RoleButton, Label: s.ClearButtonLabel, NoFocus: true, Disabled: s.Disabled,
			Class: s.ClearButtonClass, Style: s.ClearButtonStyle,
			OnPress:  p.clear,
			Children: []core.Node{s.ClearButton}}
	}}
	list := p.sp.p
	list.frame.popup = parts.Of(s.PopupClass, s.PopupStyle, s.PopupStyleFunc)
	list.list, list.item, list.group = part{Class: s.ListClass, Style: s.ListStyle}, parts.Of(s.ItemClass, s.ItemStyle, s.ItemStyleFunc), parts.Of(s.GroupClass, s.GroupStyle, s.GroupStyleFunc)
	list.search = &listSearch{class: s.SearchClass, style: s.SearchStyle, placeholder: s.SearchPlaceholder, placeholderFunc: s.SearchPlaceholderFunc, label: s.SearchLabel, labelFunc: s.SearchLabelFunc, field: s.SearchField}
	list.renderItem, list.renderGroup, list.empty = s.RenderItem, s.RenderGroup, s.Empty
	children := append([]core.Node{trigger, clear}, p.keys()...)
	children = append(children, p.lb.present(cx, p.sp.d, list, p.sp.h))
	return core.View{Class: s.RootClass, Style: s.RootStyle, Invalid: s.Invalid, OnLayout: s.OnLayout, Tooltip: s.Tooltip, Children: children}
}

// SelectTrigger is the trigger of the Select around it, which the app
// places with Parts: a combobox that opens and closes the list, its
// children its content. The popup of a SelectContent placed after it
// lines up with it, else with the select's root view. Its part states
// hold "placeholder" while no item is chosen.
type SelectTrigger struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a SelectTrigger) Render(cx *core.Scope) core.Node {
	p := selectKey.Use(cx)
	if p == nil {
		return nil
	}
	ref := refOr(a.Ref)
	p.anchor, p.sp.d.anchor = ref, ref
	return a.apply(ref, p.trigger(ref, parts.Of(a.Class, a.Style, a.StyleFunc), a.TestID, a.Children))
}

// SelectValue is the text of the Select around it, which the app places
// in its SelectTrigger: the chosen item's title, every chosen title joined
// with Multiple, or Placeholder while none is. Its part states hold
// "placeholder" then; of Hooks it takes ClassFunc and PartStates.
type SelectValue struct {
	Ref *core.Ref
	Hooks
	Placeholder     string
	PlaceholderFunc func() string
	Class           string
	Style           core.Style
	StyleFunc       func() core.Style
	TestID          string
}

// Render implements core.Node.
func (a SelectValue) Render(cx *core.Scope) core.Node {
	p := selectKey.Use(cx)
	if p == nil {
		return nil
	}
	none := func() bool { return len(p.current.Get()) == 0 }
	states := func() core.PartStates {
		if none() {
			return core.PartStates{Data: []string{"placeholder"}}
		}
		return core.PartStates{}
	}
	if a.PartStates != nil {
		own := states
		states = func() core.PartStates { return parts.MergeStates(own(), a.PartStates()) }
	}
	return core.Text{Ref: a.Ref, Class: a.Class, ClassFunc: a.ClassFunc, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID, PartStates: states,
		ContentFunc: func() string {
			if none() {
				return textValue(a.Placeholder, a.PlaceholderFunc)
			}
			return strings.Join(p.titles(), ", ")
		}}
}

// SelectClear is the button of the Select around it that clears its
// value, which the app places with Parts: shown while there is one, its
// children its content and Label what assistive technology says.
type SelectClear struct {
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
func (a SelectClear) Render(cx *core.Scope) core.Node {
	p := selectKey.Use(cx)
	if p == nil {
		return nil
	}
	return clearButton(cx, a.Ref, a.Hooks, parts.Of(a.Class, a.Style, a.StyleFunc), a.Label, a.LabelFunc, a.TestID, p.s.Disabled,
		func() bool { return len(p.current.Get()) > 0 }, p.clear, a.Children)
}

// clearButton is a part that clears a value while shown holds.
func clearButton(cx *core.Scope, ref *core.Ref, h Hooks, look parts.Part, label string, labelFunc func() string, testID string, disabled, shown func() bool, clear func(core.PressEvent), children []core.Node) core.Node {
	if label == "" && labelFunc == nil {
		label = locales.ListClear(cx)
	}
	return core.Show{When: shown, Then: func(*core.Scope) core.Node {
		return h.apply(ref, core.View{Ref: ref, Role: core.RoleButton, Label: label, LabelFunc: labelFunc, NoFocus: true, Disabled: disabled,
			Class: look.Class, Style: look.Style, StyleFunc: look.Fn, TestID: testID,
			OnPress: clear, Children: children})
	}}
}

// cmpAlign is a dropdown's alignment: its trigger's start when 0.
func cmpAlign(a core.Align) core.Align {
	if a == 0 {
		return core.AlignStart
	}
	return a
}

// sameValue reports whether two values are the same, nil being none.
func sameValue(a, b *string) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// textValue is f's text when set, else s.
func textValue(s string, f func() string) string {
	if f != nil {
		return f()
	}
	return s
}
