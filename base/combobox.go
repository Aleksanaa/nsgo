package base

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Combobox is a text input over the same list as Select's: typing opens
// the list and filters it, as Filter says, and a press chooses. It holds
// one value that a choice replaces, closing the list, or with Multiple
// several that a choice toggles, leaving it open. OnConfirm reports the
// value on every close; Mod+Return closes it as it is. With Autocomplete
// the value is the typed text instead, which a choice replaces with the
// item's title. It has no look. With Parts the app lays it out itself,
// placing a ComboboxInput, a ComboboxTrigger, a ComboboxClear and a
// SelectContent among Children.
type Combobox struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid      func() bool
	Items        func() []SelectItem
	Multiple     bool
	Value        func() []string
	DefaultValue []string
	// ValueTitle is the title of a value no item has, such as one whose
	// item has not loaded yet.
	ValueTitle  func(value string) string
	Open        func() bool
	DefaultOpen bool
	Disabled    func() bool
	// Query makes the typed text the app's, nil for the field's own, which
	// each opening starts at DefaultQuery, or with Autocomplete keeps.
	Query        func() *string
	DefaultQuery string
	Placeholder  string
	// Cleanable shows a button while a value is chosen, which clears it.
	Cleanable bool

	// Autocomplete makes the typed text the value: no item has to be
	// chosen, and nothing is highlighted until the arrows move. Query,
	// DefaultQuery and OnQueryChange hold it, and a choice puts the item's
	// title there.
	Autocomplete bool
	// InlineComplete, with Autocomplete, highlights the first match as the
	// user types, one whose title starts with the text when there is one,
	// and puts the rest of its title after what was typed, selected: End or
	// Right takes it, Backspace drops it.
	InlineComplete bool
	// SubmitOnSelect reports a choice to OnSubmit, with its title.
	SubmitOnSelect bool
	// OpenOnFocus opens the list as the input takes the keyboard's focus.
	OpenOnFocus bool
	// Filter is how the typed text matches the items' titles, and Match,
	// when set, the app's own way, which hears the text as typed.
	Filter SelectFilter
	Match  func(item SelectItem, query string) bool
	// Loading and Error say the items load, or why they failed, for a
	// SelectStatus; OnLoadMore hears the rows' end come near, for more.
	Loading    func() bool
	Error      func() string
	OnLoadMore func()

	// Presentation is a popup under the box, or a sheet.
	Presentation Presentation
	Placement    core.Placement
	// Align lines the list up with its box, at its start when 0.
	Align          core.Align
	Offset, Margin core.Points
	// KeepMounted keeps the popup's content, with its state, from its
	// first opening on, rather than making it anew each time.
	KeepMounted bool
	// PopupRef is the popup's view's, and OnPosition hears where it went.
	PopupRef   *core.Ref
	OnPosition func(SelectPosition)

	// Parts leaves the input, its buttons and the popup out: the app
	// places the combobox's parts among Children.
	Parts    bool
	Children []core.Node

	// Class and Style are the box's, around the input and its buttons.
	Class      string
	Style      core.Style
	StyleFunc  func() core.Style
	InputClass string
	InputStyle core.Style
	// Field draws the input, as a styled form does.
	Field          func(core.Input) core.Node
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	BackdropClass  string
	BackdropStyle  core.Style
	ListClass      string
	ListStyle      core.Style
	ItemClass      string
	ItemStyle      core.Style
	// ItemStyleFunc is each row's style following what it reads.
	ItemStyleFunc  func() core.Style
	GroupClass     string
	GroupStyle     core.Style
	GroupStyleFunc func() core.Style
	FooterClass    string
	FooterStyle    core.Style

	ClearButtonClass string
	ClearButtonStyle core.Style
	ClearButton      core.Node
	ClearButtonLabel string

	// Prefix and Suffix go before the input and after its buttons.
	Prefix, Suffix core.Node
	// TriggerButton opens and closes the list, hidden from screen readers.
	TriggerButton      core.Node
	TriggerButtonClass string
	TriggerButtonStyle core.Style
	Empty, Footer      core.Node
	RenderItem         func(SelectEntry) core.Node
	RenderGroup        func(SelectGroup) core.Node

	OnChange      func(SelectChange)
	OnConfirm     func(value []string)
	OnQueryChange func(query string)
	// OnSubmit hears Return with no row highlighted, and a choice with
	// SubmitOnSelect: the text it leaves in the input.
	OnSubmit     func(text string)
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	// OnCancel hears each attempt to close the list without a choice, and
	// why.
	OnCancel func(Reason)
	Label    string
	TestID   string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// comboboxState is a Combobox's state, which its parts find through a
// context key.
type comboboxState struct {
	c       Combobox
	cx      *core.Scope
	st      *popup
	own     *core.Signal[[]string]
	current *core.Memo[[]string]
	// latest is the value as the user last left it: what toggles start
	// from and what closing confirms, ahead of an app's that follows a
	// turn later.
	latest []string
	lb     *listbox
	sp     *selectPopup
	anchor *core.Ref
	field  *core.Ref
	// typed: something was typed since the list opened, so the input shows
	// the query, else one value's title. pending is what was typed while
	// closed, and replaced the chosen title the first characters followed.
	typed             *core.Signal[bool]
	pending, replaced *string
	// completion is the rest of the highlighted title after what was
	// typed, and kept off while an edit deleted text.
	completion *core.Memo[string]
	kept       *core.Signal[bool]
	width      *core.Signal[core.Points]
	focused    *core.Signal[bool]
	how        opening
	closedBy   Reason
	// refocus is set while the keyboard goes back to the input as the
	// list closes, which opens nothing.
	refocus bool
}

var comboboxKey = core.NewKey[*comboboxState]("base.combobox", nil)

func newCombobox(cx *core.Scope, c Combobox) *comboboxState {
	p := &comboboxState{c: c, cx: cx, st: newPopup(cx, c.Open, c.DefaultOpen, nil, nil, nil),
		own: core.NewSignalFunc(cx, slices.Clone(c.DefaultValue), slices.Equal[[]string]), anchor: refOr(c.Ref), field: new(core.Ref),
		typed: core.NewSignal(cx, false), kept: core.NewSignal(cx, false), width: core.NewSignal[core.Points](cx, -1), focused: core.NewSignal(cx, false)}
	p.current = core.NewMemoFunc(cx, func() []string {
		if c.Value != nil {
			return c.Value()
		}
		return p.own.Get()
	}, slices.Equal[[]string])
	cx.Effect(func() { p.latest = p.current.Get() })
	p.lb = newListbox(cx, c.Items, func() bool { return true }, listOptions{query: listQuery{controlled: c.Query, def: func() string { return c.DefaultQuery }},
		filter: listFilter{mode: c.Filter, fn: c.Match}, keepQuery: c.Autocomplete, noFirst: c.Autocomplete && !c.InlineComplete, announce: true})
	if c.Autocomplete && c.InlineComplete {
		// An edit, the app storing it in a controlled query included,
		// highlights the item it completes to.
		p.lb.opts.prefer = p.completable
	}
	p.completion = core.NewMemo(cx, p.rest)
	p.sp = &selectPopup{lb: p.lb, loading: c.Loading, failure: c.Error, searches: core.NewSignal(cx, 0),
		d: dropdown{anchor: p.anchor, width: p.width, ref: c.PopupRef, keepMounted: c.KeepMounted, onPosition: c.OnPosition},
		h: listHooks{open: p.st.open, choose: p.pick, dismiss: p.dismiss, shown: p.shown,
			selected: func(v string) bool { return !c.Autocomplete && slices.Contains(p.current.Get(), v) }},
		p: listParts{frame: dropdownFrame{presentation: c.Presentation, placement: c.Placement, align: cmpAlign(c.Align), offset: c.Offset, margin: c.Margin,
			backdrop: parts.Part{Class: c.BackdropClass, Style: c.BackdropStyle}}, onLoadMore: c.OnLoadMore}}
	if c.Multiple && !c.Autocomplete {
		p.sp.selectAll, p.sp.allChosen = p.selectAll, func() (bool, bool) {
			return chosenOf(p.current.Get(), enabledValues(p.lb.index.Get().items))
		}
	}
	// Each opening starts on the first selected item shown, else as it was
	// asked for; each close confirms the value.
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
				p.typed.Set(false)
				p.replaced = nil
				if c.OnConfirm != nil {
					c.OnConfirm(p.latest)
				}
				return
			}
			p.opened()
		})
	})
	if c.InlineComplete {
		// The completion shows selected after what was typed.
		cx.Effect(func() {
			rest := p.completion.Get()
			if rest == "" {
				return
			}
			// Once the field shows it, after the edit that made it.
			cx.Post(func() {
				if p.completion.GetUntracked() == rest {
					p.selectCompletion()
				}
			})
		})
	}
	return p
}

// opened starts the list on the first selected item shown, else as it was
// asked for; typing opened it, the query is what was typed, and an inline
// completion starts on the item it completes to.
func (p *comboboxState) opened() {
	asked := p.how
	p.how = openedByPress
	selected := p.current.GetUntracked()
	completes := -1
	if p.c.Autocomplete {
		selected = nil
		if q := core.Untracked(p.cx, p.lb.queryNow); p.c.InlineComplete && q != "" {
			asked, completes = openedByDown, p.completable(q)
		}
	}
	p.lb.opened(func(shown *listShown, items []SelectItem) int {
		if completes >= 0 {
			return completes
		}
		for i, it := range items {
			if !it.Disabled && slices.Contains(selected, it.Value) && shown.rowOf(i) >= 0 {
				return i
			}
		}
		return asked.initial(shown)
	})
	p.typed.Set(false)
	if p.pending != nil {
		text := *p.pending
		p.pending = nil
		p.typed.Set(true)
		p.lb.edited(text)
	}
}

// completable is the first match whose title starts with text, -1 none.
func (p *comboboxState) completable(text string) int {
	if text == "" {
		return -1
	}
	folded, x := strings.ToLower(text), p.lb.index.GetUntracked()
	for _, e := range p.lb.shown.GetUntracked().enabled {
		if strings.HasPrefix(x.folded[e.item], folded) {
			return e.item
		}
	}
	return -1
}

// selectCompletion selects the completion after what was typed.
func (p *comboboxState) selectCompletion() {
	at := utf8.RuneCountInString(core.Untracked(p.cx, p.lb.queryNow))
	p.field.SetSelection(at, at+utf8.RuneCountInString(p.completion.GetUntracked()))
}

// rest is the completion, tracked: the rest of the highlighted item's
// title after the typed text, which a key or an edit highlighted.
func (p *comboboxState) rest() string {
	if !p.c.Autocomplete || !p.c.InlineComplete || p.kept.Get() || !p.lb.byKeys.Get() {
		return ""
	}
	i, q := p.lb.highlight.Get(), p.lb.queryNow()
	items := p.lb.index.Get().items
	if i < 0 || i >= len(items) || q == "" {
		return ""
	}
	title := items[i].Title
	if n, ok := foldedPrefix(title, strings.ToLower(q)); ok && n < len(title) {
		return title[n:]
	}
	return ""
}

func (p *comboboxState) disabled() bool { return is(p.c.Disabled) }

func (p *comboboxState) change(next bool, r Reason) {
	if next && core.Untracked(p.cx, p.disabled) || core.Untracked(p.cx, p.st.open) == next {
		return
	}
	if !next {
		p.closedBy = r
	}
	if p.c.OnOpenChange != nil {
		p.c.OnOpenChange(next, r)
	}
	if p.st.own != nil {
		p.st.own.Set(next)
	}
}

// report makes next the value, as c says the user did.
func (p *comboboxState) report(next []string, c SelectChange) {
	if slices.Equal(p.latest, next) {
		return
	}
	p.latest = next
	if p.c.Value == nil {
		p.own.Set(next)
	}
	if p.c.OnChange != nil {
		p.c.OnChange(changeOf(next, c))
	}
}

// setText makes text the query, as the user left it.
func (p *comboboxState) setText(text string) {
	p.lb.setQuery(text)
	if p.c.OnQueryChange != nil {
		p.c.OnQueryChange(text)
	}
}

func (p *comboboxState) submit(text string) {
	if p.c.OnSubmit != nil {
		p.c.OnSubmit(text)
	}
}

// pick chooses item's row: its title is an autocomplete's text, one value
// closes the list, several toggle it.
func (p *comboboxState) pick(item int, c SelectChange) {
	items := p.lb.index.GetUntracked().items
	if item < 0 || item >= len(items) || items[item].Disabled {
		return
	}
	chosen := items[item]
	switch {
	case p.c.Autocomplete:
		p.kept.Set(false)
		p.setText(chosen.Title)
		p.change(false, ReasonSelect)
	case !p.c.Multiple:
		p.report([]string{chosen.Value}, c)
		p.change(false, ReasonSelect)
	default:
		next := slices.Clone(p.latest)
		if at := slices.Index(next, chosen.Value); at >= 0 {
			next = slices.Delete(next, at, at+1)
		} else {
			next = append(next, chosen.Value)
		}
		p.report(next, c)
	}
	if p.c.SubmitOnSelect {
		p.submit(chosen.Title)
	}
}

// enabledValues are the enabled items' values, in their order.
func enabledValues(items []SelectItem) []string {
	var out []string
	for _, it := range items {
		if !it.Disabled {
			out = append(out, it.Value)
		}
	}
	return out
}

// selectAll chooses every enabled item, or clears them once all are.
func (p *comboboxState) selectAll(press core.PressEvent) {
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
	p.report(next, SelectChange{Reason: SelectChangeSelectAll, Press: press})
}

func (p *comboboxState) clear(press core.PressEvent) {
	if p.c.Autocomplete {
		p.setText("")
	} else {
		p.report(nil, SelectChange{Reason: SelectChangeClear, Press: press})
	}
	p.field.Focus()
}

func (p *comboboxState) dismiss(r Reason) {
	if p.c.OnCancel != nil {
		p.c.OnCancel(r)
	}
	p.change(false, r)
}

func (p *comboboxState) shown(shown bool) {
	if shown {
		if p.c.OnOpen != nil {
			p.c.OnOpen()
		}
		return
	}
	if p.c.OnClose != nil {
		p.c.OnClose()
	}
	if core.Untracked(p.cx, p.cx.Env().Desktop) && p.closedBy != ReasonPressOutside {
		p.refocus = true
		p.field.Focus()
		p.refocus = false
	}
	p.closedBy = 0
}

// chosenTitle is the first value's title, tracked: its item's, else
// ValueTitle's.
func (p *comboboxState) chosenTitle() string {
	v := p.current.Get()
	if len(v) == 0 {
		return ""
	}
	for _, it := range p.c.Items() {
		if it.Value == v[0] {
			return it.Title
		}
	}
	if p.c.ValueTitle != nil {
		return p.c.ValueTitle(v[0])
	}
	return ""
}

// a11yValue is the chosen titles, or an autocomplete's text.
func (p *comboboxState) a11yValue() core.AccessibilityValue {
	if p.c.Autocomplete {
		return core.AccessibilityValue{}
	}
	items := p.c.Items()
	var titles []string
	for _, v := range p.current.Get() {
		if i := slices.IndexFunc(items, func(it SelectItem) bool { return it.Value == v }); i >= 0 {
			titles = append(titles, items[i].Title)
		} else if p.c.ValueTitle != nil {
			titles = append(titles, p.c.ValueTitle(v))
		}
	}
	return core.AccessibilityValue{Text: strings.Join(titles, ", ")}
}

// toggle is a press on the trigger button.
func (p *comboboxState) toggle(core.PressEvent) {
	p.how = openedByPress
	p.change(!core.Untracked(p.cx, p.st.open), ReasonTriggerPress)
	if core.Untracked(p.cx, p.cx.Env().Desktop) {
		p.field.Focus()
	}
}

// edited is the user's text in the input.
func (p *comboboxState) edited(text string) {
	c, cx := p.c, p.cx
	if c.Autocomplete {
		q := p.lb.queryNow()
		if rest := p.completion.GetUntracked(); rest != "" && len(text) >= len(q) && len(text) < len(q+rest) && strings.HasPrefix(q+rest, text) {
			// Backspace took the completion: what was typed stays.
			p.kept.Set(true)
			return
		}
		p.kept.Set(len(text) < len(q))
		p.lb.edited(text)
		if c.OnQueryChange != nil {
			c.OnQueryChange(text)
		}
		if !core.Untracked(cx, p.st.open) {
			p.how = openedByPress
			p.change(true, ReasonInputChange)
		}
		return
	}
	// Typed after the chosen title, the caret at its end: what was typed
	// replaces it, as it would the selection.
	title := ""
	switch {
	case c.Multiple:
	case p.typed.GetUntracked():
		if p.replaced != nil {
			title = *p.replaced
		}
	default:
		title = core.Untracked(cx, p.chosenTitle)
	}
	if rest, ok := strings.CutPrefix(text, title); ok && title != "" && rest != "" {
		p.replaced = &title
		text = rest
	} else {
		p.replaced = nil
	}
	p.typed.Set(true)
	if core.Untracked(cx, p.st.open) {
		p.lb.edited(text)
	} else {
		p.pending = &text
		p.how = openedByPress
		p.change(true, ReasonInputChange)
	}
	if c.OnQueryChange != nil {
		c.OnQueryChange(text)
	}
}

// input is the input, of look and ref.
func (p *comboboxState) input(ref *core.Ref, look parts.Part, placeholder, testID string) core.Input {
	c, cx := p.c, p.cx
	if ref != nil {
		p.field = ref
	}
	return core.Input{Ref: p.field, Placeholder: placeholder, NoAutoCorrect: true, ReadonlyFunc: p.disabled, Disabled: c.Disabled,
		Role: core.RoleCombobox, Invalid: c.Invalid, Label: c.Label, Expanded: p.st.open, Class: look.Class, Style: look.Style, StyleFunc: look.Fn, TestID: testID,
		Value: func() string {
			if c.Autocomplete {
				return p.lb.queryNow() + p.completion.Get()
			}
			if p.typed.Get() || c.Multiple {
				return p.lb.queryNow()
			}
			return p.chosenTitle()
		},
		AccessibilityValue: p.a11yValue,
		OnFocus: func() {
			p.focused.Set(true)
			// A tap on the input opens the list on a touch screen, as the
			// focus does with OpenOnFocus; with a keyboard typing or the
			// arrow keys do.
			open := c.OpenOnFocus && !p.refocus || !core.Untracked(cx, cx.Env().Desktop)
			if open && !core.Untracked(cx, p.st.open) && !core.Untracked(cx, p.disabled) {
				p.how = openedByPress
				r := ReasonTriggerPress
				if c.OpenOnFocus {
					r = ReasonFocus
				}
				p.change(true, r)
			}
			// The chosen title, selected: typing replaces it.
			if !c.Multiple && !c.Autocomplete && !p.typed.GetUntracked() {
				if title := core.Untracked(cx, p.chosenTitle); title != "" {
					p.field.SetSelection(0, utf8.RuneCountInString(title))
				}
			}
		},
		OnBlur:   func() { p.focused.Set(false) },
		OnChange: p.edited,
		// A platform that puts the caret after the typed text once the
		// field shows the completion: it is selected again.
		OnSelectionChange: func(r core.TextRange) {
			if rest := p.completion.GetUntracked(); rest != "" && r.Start == r.End && r.Start == utf8.RuneCountInString(core.Untracked(cx, p.lb.queryNow)) {
				p.selectCompletion()
			}
		},
		// End or Right takes the completion.
		OnKeyDown: func(ev core.KeyEvent) bool {
			rest := p.completion.GetUntracked()
			m := ev.Modifiers
			if rest == "" || ev.Key != "end" && ev.Key != "right" || m.Alt || m.Control || m.Platform || m.Shift {
				return false
			}
			full := p.lb.queryNow() + rest
			p.setText(full)
			at := utf8.RuneCountInString(full)
			p.field.SetSelection(at, at)
			return true
		},
		OnSubmit: func(text string) {
			if !core.Untracked(cx, p.st.open) {
				p.submit(text)
			}
		}}
}

// keys are the input's keys and the open list's.
func (p *comboboxState) keys() []core.Node {
	opener := func(o opening) func() {
		return func() {
			p.how = o
			p.change(true, ReasonTriggerPress)
		}
	}
	// The input's arrows open the list; Return and Space are the input's.
	closedKeys := bindWhile(func() bool { return p.focused.Get() && !p.st.open() && !p.disabled() }, core.KeyAlways, false,
		controlKey{key: "down", run: opener(openedByDown)}, controlKey{key: "up", run: opener(openedByUp)})
	confirmKey := bindWhile(p.st.open, core.KeyAlways, false, controlKey{key: "mod+enter", run: func() { p.change(false, ReasonSelect) }})
	// Return with nothing highlighted submits the text.
	none := func() {
		text := core.Untracked(p.cx, p.lb.queryNow)
		p.change(false, ReasonSelect)
		p.submit(text)
	}
	return []core.Node{p.lb.keys(p.st.open, p.pick, none), closedKeys, confirmKey}
}

// Render implements core.Node.
func (c Combobox) Render(cx *core.Scope) core.Node {
	p := newCombobox(cx, c)
	layout := func(b core.Bounds) {
		p.width.Set(b.Size.Width)
		if c.OnLayout != nil {
			c.OnLayout(b)
		}
	}
	if c.Parts {
		comboboxKey.Provide(cx, p)
		selectPopupKey.Provide(cx, p.sp)
		return c.apply(p.anchor, core.View{Ref: p.anchor, Class: c.Class, Style: c.Style, StyleFunc: c.StyleFunc, TestID: c.TestID, Tooltip: c.Tooltip, Invalid: c.Invalid,
			OnLayout: layout, Children: append(slices.Clip(c.Children), p.keys()...)})
	}
	list := p.sp.p
	list.frame.popup = parts.Of(c.PopupClass, c.PopupStyle, c.PopupStyleFunc)
	list.list, list.item, list.group = part{Class: c.ListClass, Style: c.ListStyle}, parts.Of(c.ItemClass, c.ItemStyle, c.ItemStyleFunc), parts.Of(c.GroupClass, c.GroupStyle, c.GroupStyleFunc)
	list.renderItem, list.renderGroup, list.empty = c.RenderItem, c.RenderGroup, c.Empty
	list.footer = &listFooter{content: c.Footer, class: c.FooterClass, style: c.FooterStyle}
	children := []core.Node{}
	if c.Prefix != nil {
		children = append(children, c.Prefix)
	}
	children = append(children, drawnField(c.Field, p.input(nil, part{Class: c.InputClass, Style: c.InputStyle}, c.Placeholder, "")),
		core.Show{When: func() bool { return c.Cleanable && p.cleanable() }, Then: func(*core.Scope) core.Node {
			return core.View{Role: core.RoleButton, Label: c.ClearButtonLabel, NoFocus: true, Disabled: c.Disabled,
				Class: c.ClearButtonClass, Style: c.ClearButtonStyle, OnPress: p.clear, Children: []core.Node{c.ClearButton}}
		}})
	if c.TriggerButton != nil {
		children = append(children, p.triggerButton(nil, Hooks{}, part{Class: c.TriggerButtonClass, Style: c.TriggerButtonStyle}, "", []core.Node{c.TriggerButton}))
	}
	if c.Suffix != nil {
		children = append(children, c.Suffix)
	}
	children = append(children, p.keys()...)
	children = append(children, p.lb.present(cx, p.sp.d, list, p.sp.h))
	return c.apply(p.anchor, core.View{Ref: p.anchor, Class: c.Class, Style: core.Style{Direction: core.Row}.Merge(c.Style), StyleFunc: c.StyleFunc,
		TestID: c.TestID, Tooltip: c.Tooltip, Invalid: c.Invalid, OnLayout: layout, Children: children})
}

// cleanable reports whether there is something to clear, tracked.
func (p *comboboxState) cleanable() bool {
	if p.c.Autocomplete {
		return p.lb.queryNow() != ""
	}
	return len(p.current.Get()) > 0
}

// triggerButton opens and closes the list. The input says whether the
// list is open: the button is hidden from screen readers and leaves the
// keyboard on the input.
func (p *comboboxState) triggerButton(ref *core.Ref, h Hooks, look parts.Part, testID string, children []core.Node) core.Node {
	return h.apply(ref, core.View{Ref: ref, Role: core.RoleButton, NoFocus: true, Disabled: p.c.Disabled, TestID: testID,
		Class: look.Class, Style: look.Style, StyleFunc: look.Fn,
		AccessibilityElementsHidden: func() bool { return true },
		OnPress:                     p.toggle, Children: children})
}

// ComboboxInput is the input of the Combobox around it, which the app
// places with Parts.
type ComboboxInput struct {
	// Ref is its field's, as a core.Input's.
	Ref *core.Ref
	Hooks
	Placeholder     string
	PlaceholderFunc func() string
	Class           string
	Style           core.Style
	StyleFunc       func() core.Style
	TestID          string
	// Field draws the input, as a styled form does.
	Field func(core.Input) core.Node
}

// Render implements core.Node.
func (a ComboboxInput) Render(cx *core.Scope) core.Node {
	p := comboboxKey.Use(cx)
	if p == nil {
		return nil
	}
	in := p.input(a.Ref, parts.Of(a.Class, a.Style, a.StyleFunc), a.Placeholder, a.TestID)
	in.PlaceholderFunc = a.PlaceholderFunc
	return drawnField(a.Field, inputHooks(a.Hooks, in))
}

// ComboboxTrigger is the button of the Combobox around it that opens and
// closes the list, which the app places with Parts: its children are its
// content. The input says whether the list is open, so it is hidden from
// screen readers and leaves the keyboard on the input.
type ComboboxTrigger struct {
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
}

// Render implements core.Node.
func (a ComboboxTrigger) Render(cx *core.Scope) core.Node {
	p := comboboxKey.Use(cx)
	if p == nil {
		return nil
	}
	return p.triggerButton(a.Ref, a.Hooks, parts.Of(a.Class, a.Style, a.StyleFunc), a.TestID, a.Children)
}

// ComboboxClear is the button of the Combobox around it that clears its
// value, or an autocomplete's text, which the app places with Parts:
// shown while there is something to clear, its children its content and
// Label what assistive technology says.
type ComboboxClear struct {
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
func (a ComboboxClear) Render(cx *core.Scope) core.Node {
	p := comboboxKey.Use(cx)
	if p == nil {
		return nil
	}
	return clearButton(cx, a.Ref, a.Hooks, parts.Of(a.Class, a.Style, a.StyleFunc), a.Label, a.LabelFunc, a.TestID, p.c.Disabled, p.cleanable, p.clear, a.Children)
}
