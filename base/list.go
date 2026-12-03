package base

import (
	"cmp"
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// List is a long run of the app's rows over core.List, built only near
// what shows, side by side in Columns for a grid. It looks like nothing:
// the app sizes it and styles its rows (ItemClass, ItemStyle), whose
// Selected, Focused and Disabled states say what is chosen, where the
// keyboard's cursor is and what cannot be chosen.
//
// With a Selection its rows are chosen by a press and by the keyboard:
// arrows, Home, End and the page keys move the cursor (ListNav), Shift
// extends a multiple selection and Mod+A chooses every row, Space toggles
// the cursor's row in one, letters move it by typeahead over RowLabel
// (Typeahead), and Enter or a double click activate a row. The list takes
// these keys while it has the keyboard focus, or after a press on a row
// until another list takes them.
type List struct {
	// ViewRef is its root view's, as a core.View's Ref; Ref is its rows'.
	ViewRef *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid func() bool
	Count   func() int
	// Key returns row i's identity, a comparable value such as an ID,
	// which the selection holds; without it, the selection holds indexes.
	Key func(i int) any
	// Row builds a row's content: a cell is built once and shows other
	// rows as it scrolls, so read row's index as a signal.
	Row       func(cx *core.Scope, row core.ListRow) core.Node
	Selection *Selection
	// OnSelectionChange receives the Selection once a press, a key or typeahead has changed which rows it holds, and what changed it. It does not run when the app changes Selection itself, nor when only the cursor moves or the rows stay the same, such as a press on the row already chosen alone.
	OnSelectionChange func(s *Selection, c ListChange)
	// OnCursorChange receives the cursor's row's key once a press, a key
	// or typeahead has moved the cursor and left the selection as it was,
	// as the arrows do with CursorApart, and what moved it.
	OnCursorChange func(key any, c ListChange)
	// CursorApart keeps a Multiple selection apart from the cursor, as a
	// list of checkboxes: the arrows, Home, End, the page keys and
	// typeahead move only the cursor, a press, Space and Enter toggle a
	// row, and Mod+A chooses every row or, with all chosen, none. Shift
	// still extends the selection from its anchor. A selection of one
	// follows the cursor whatever it says.
	CursorApart bool
	// Deselectable has a press, Space or Enter on the row a selection of
	// one holds clear it.
	Deselectable bool
	// OnActivate receives the row Enter or a double click activates, or
	// on touch screens a tap in a list that is not Multiple. In a
	// selection of one Enter chooses the row first.
	OnActivate func(i int)
	// TapSelects has a tap only select on touch screens, and a second
	// activate, for rows a tap should not leave.
	TapSelects bool
	// RowLabel is what assistive technology reads for row i, its text
	// when nil, and what typeahead matches.
	RowLabel func(i int) string
	// Disabled reports whether row i is disabled: nothing chooses it and
	// the keys pass over it, unless FocusableWhenDisabled keeps it a
	// place for the cursor.
	Disabled              func(i int) bool
	FocusableWhenDisabled bool
	// RowKind is what row i is, every row an option when nil: a group's
	// heading, which assistive technology hears as a heading, or a
	// separator, which it does not hear, as core has no separator role.
	// Neither is chosen nor a place for the cursor, and an option's
	// position counts only the options, so a screen reader hears "3 of
	// 600" in a list that builds a few rows.
	RowKind func(i int) ListRowKind
	// FocusRows gives the keyboard focus to the rows rather than the
	// list, on desktops and the web: the cursor's row, else the first
	// chosen, is the list's one Tab stop, the focus follows the cursor,
	// and the list keeps the row with the focus whatever it scrolls.
	FocusRows bool
	// Columns lays rows side by side, 1 when 0; the arrows then move
	// along a line and between lines.
	Columns int
	// Horizontal lays the rows out left to right, as core.List's, its
	// arrows Left and Right, which trade places in a right-to-left
	// layout.
	Horizontal bool
	// Loop has the arrows go from one end to the other.
	Loop bool
	// PageSize is the rows Page Up and Page Down move, a viewport's worth
	// when 0.
	PageSize int
	// EstimatedSize is a row's expected height, 20 when 0.
	EstimatedSize core.Points
	Gap           core.Points
	Header        core.Node
	Footer        core.Node
	// Empty shows while Count is 0.
	Empty core.Node
	// OnLoadMore runs as the end of the rows comes near, for the next
	// page, within LoadMoreThreshold viewports of it as core.List's, and
	// as the keys reach the last row.
	OnLoadMore        func()
	LoadMoreThreshold float32
	// OnViewableItemsChange and ViewabilityConfig are core.List's.
	OnViewableItemsChange func(core.ViewableItems)
	ViewabilityConfig     core.ViewabilityConfig
	// Label names the list for assistive technology.
	Label string
	// Ref is the list of rows', for the app's scrolls.
	Ref       *core.Ref
	TestID    string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// ListClass and ListStyle are the list of rows', whose padding is the content's. ListStyleFunc merges over ListStyle whenever what it reads changes, restyling the list in place: its scroll offset, cells, keyboard focus and keys stay.
	ListClass     string
	ListStyle     core.Style
	ListStyleFunc func() core.Style
	ItemClass     string
	ItemStyle     core.Style
	// ItemStyleFunc is each row's style following what it reads.
	ItemStyleFunc func() core.Style
}

// ListChange is what changed a List's selection or moved its cursor.
type ListChange struct {
	Reason ListChangeReason
	// Press is the press that made it, its device's: Keyboard is set for a
	// key, and it is zero for typeahead.
	Press core.PressEvent
}

// ListChangeReason is the kind of input behind a ListChange.
type ListChangeReason uint8

const (
	// ListChangePress is a press on a row.
	ListChangePress ListChangeReason = iota + 1
	// ListChangeKey is Space or Enter on the cursor's row.
	ListChangeKey
	// ListChangeNavigate is the arrows, Home, End or the page keys.
	ListChangeNavigate
	// ListChangeTypeahead is typing a row's label.
	ListChangeTypeahead
	// ListChangeSelectAll is Mod+A.
	ListChangeSelectAll
)

// byKey is a change a key made.
var byKey = core.PressEvent{Keyboard: true}

// listKeys is a List's cursor as its keys move it.
type listKeys struct {
	list *List
	nav  ListNav
	// at is where the cursor's key was found last, to look there first.
	at      int
	ref     *core.Ref
	animate bool
	// announce has the screen reader's focus, and with FocusRows the
	// keyboard's, follow the cursor to row i.
	announce func(i int)
	// loadAt is the count the keys last ran OnLoadMore for, -1 for none.
	loadAt int
}

// key returns row i's key.
func (k *listKeys) key(i int) any {
	if k.list.Key == nil {
		return i
	}
	return k.list.Key(i)
}

// cursor returns the cursor's row, -1 for none.
func (k *listKeys) cursor() int {
	return k.find(k.list.Selection.Cursor())
}

// find returns the row of key, -1 for none.
func (k *listKeys) find(key any) int {
	if key == nil {
		return -1
	}
	n := k.list.Count()
	if k.at >= 0 && k.at < n && k.key(k.at) == key {
		return k.at
	}
	for i := range n {
		if k.key(i) == key {
			k.at = i
			return i
		}
	}
	return -1
}

// stop is the row that is the list's Tab stop with FocusRows: the
// cursor's, else the first chosen, else the first the cursor may rest
// on.
func (k *listKeys) stop() int {
	s := k.list.Selection
	if c := k.cursor(); c >= 0 {
		return c
	}
	for _, key := range s.Keys() {
		if i := k.find(key); k.nav.Reachable(i) {
			return i
		}
	}
	return k.nav.First()
}

// reveal scrolls row i into view, when it is not.
func (k *listKeys) reveal(i int) {
	first, last, ok := k.ref.ListShownRows()
	switch {
	case !ok:
		k.ref.ScrollToIndex(i, k.animate)
	case i < first:
		k.ref.ScrollToIndexAt(i, 0, 0, k.animate)
	case i > last:
		k.ref.ScrollToIndexAt(i, 1, 0, k.animate)
	}
}

// moveTo puts the cursor on row i, choosing it alone, or with extend the
// rows from the anchor to it; a row nothing chooses, or with CursorApart
// any row, only takes the cursor.
func (k *listKeys) moveTo(i int, extend bool, c ListChange) {
	n := k.list.Count()
	if n == 0 || i < 0 {
		return
	}
	i = min(i, n-1)
	s := k.list.Selection
	k.at = i
	k.change(c, func() {
		switch {
		case extend && s.Multiple():
			k.extendTo(i)
		case s.Multiple() && k.list.CursorApart || !k.nav.Selectable(i):
			s.SetCursor(k.key(i))
		default:
			s.Set(k.key(i))
		}
	})
	k.reveal(i)
	k.announce(i)
	if i == n-1 && k.list.OnLoadMore != nil && k.loadAt != n {
		k.loadAt = n
		k.list.OnLoadMore()
	}
}

// extendTo chooses the rows from the anchor, or row i without one, to
// row i that may be chosen, keeping the anchor.
func (k *listKeys) extendTo(i int) {
	s := k.list.Selection
	anchor := s.Anchor()
	from := k.find(anchor)
	if from < 0 {
		from, anchor = i, k.key(i)
	}
	lo, hi := min(from, i), max(from, i)
	keys := make([]any, 0, hi-lo+1)
	for j := lo; j <= hi; j++ {
		if k.nav.Selectable(j) {
			keys = append(keys, k.key(j))
		}
	}
	s.SetRange(anchor, k.key(i), keys...)
}

// change runs fn, a user's change to the selection or the cursor, and reports it, as c, to OnSelectionChange when the chosen rows differ after it, else to OnCursorChange when the cursor moved. The Selection methods themselves stay silent, so the app's own writes do not look like the user's choices.
func (k *listKeys) change(c ListChange, fn func()) {
	s := k.list.Selection
	before, cursor := s.Keys(), s.Cursor()
	fn()
	switch {
	case !sameRows(before, s.Keys()):
		if k.list.OnSelectionChange != nil {
			k.list.OnSelectionChange(s, c)
		}
	case s.Cursor() != cursor && k.list.OnCursorChange != nil:
		k.list.OnCursorChange(s.Cursor(), c)
	}
}

// sameRows reports whether a and b, keys a Selection holds and so without repeats, are the same rows in any order.
func sameRows(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	if slices.Equal(a, b) {
		return true
	}
	in := make(map[any]struct{}, len(a))
	for _, key := range a {
		in[key] = struct{}{}
	}
	for _, key := range b {
		if _, ok := in[key]; !ok {
			return false
		}
	}
	return true
}

// choose chooses row i as Space does: toggled in a multiple selection,
// else alone, or cleared when Deselectable and chosen.
func (k *listKeys) choose(i int, c ListChange) {
	s := k.list.Selection
	key := k.key(i)
	k.at = i
	k.change(c, func() {
		switch {
		case s.Multiple():
			s.Toggle(key)
		case k.list.Deselectable && s.Has(key):
			s.Clear()
			s.SetCursor(key)
		default:
			s.Set(key)
		}
	})
}

// enter chooses the cursor's row in a selection of one or with
// CursorApart, and activates it unless that left it unchosen.
func (k *listKeys) enter() {
	i := k.cursor()
	if !k.nav.Selectable(i) {
		return
	}
	s := k.list.Selection
	if !s.Multiple() || k.list.CursorApart {
		k.choose(i, ListChange{Reason: ListChangeKey, Press: byKey})
		if !s.Has(k.key(i)) {
			return
		}
	}
	k.activate(i)
}

// selectAll chooses every row that may be chosen, keeping the cursor,
// or with CursorApart and all of them chosen none.
func (k *listKeys) selectAll() {
	s := k.list.Selection
	var keys []any
	all := true
	for i := range k.list.Count() {
		if k.nav.Selectable(i) {
			keys = append(keys, k.key(i))
			all = all && s.Has(k.key(i))
		}
	}
	cursor := s.Cursor()
	k.change(ListChange{Reason: ListChangeSelectAll, Press: byKey}, func() {
		if k.list.CursorApart && all {
			s.Clear()
			return
		}
		s.Set(keys...)
		if cursor != nil {
			s.SetCursor(cursor)
		}
	})
}

// activate activates row i.
func (k *listKeys) activate(i int) {
	if i >= 0 && k.list.OnActivate != nil {
		k.list.OnActivate(i)
	}
}

// bind binds the keys while the list holds them, as when says: KeyNotEditing while the list has the keyboard focus, as it uses its keys itself, else KeyAuto, so a control focused since a press on the list keeps its own.
func (k *listKeys) bind(cx *core.Scope, when core.KeyWhen) {
	s := k.list.Selection
	k.nav.Bind(cx, when, s.Multiple())
	once := core.KeyOptions{When: when}
	cx.OnKeyWith("enter", once, k.enter)
	cx.OnKeyWith("space", once, func() {
		if c := k.cursor(); k.nav.Selectable(c) {
			k.choose(c, ListChange{Reason: ListChangeKey, Press: byKey})
		}
	})
	if s.Multiple() {
		cx.OnKeyWith("mod+a", once, k.selectAll)
	}
}

// press chooses row i as a press with mods does: alone, toggled with
// Mod (or a tap in a multiple selection on a touch screen, or any press
// with CursorApart), the range from the anchor with Shift, or cleared
// when Deselectable and chosen alone.
func (k *listKeys) press(i int, e core.PressEvent, touch bool) {
	s := k.list.Selection
	m := e.Modifiers
	key := k.key(i)
	k.at = i
	c := ListChange{Reason: ListChangePress, Press: e}
	k.change(c, func() {
		switch {
		case !k.nav.Selectable(i):
			s.SetCursor(key)
		case s.Multiple() && m.Shift && s.Anchor() != nil:
			k.extendTo(i)
		case s.Multiple() && k.list.CursorApart && e.Clicks >= 2:
			// The first click of a double click toggled it.
		case s.Multiple() && (m.Platform || m.Control || touch || k.list.CursorApart):
			s.Toggle(key)
		case !s.Multiple() && k.list.Deselectable && s.Has(key) && e.Clicks < 2:
			s.Clear()
			s.SetCursor(key)
		default:
			s.Set(key)
		}
	})
	if !k.nav.Selectable(i) {
		return
	}
	if e.Clicks >= 2 || touch && !s.Multiple() && !k.list.TapSelects {
		k.activate(i)
	}
}

// position is option i's place among the options, for assistive
// technology.
func (k *listKeys) position(i int) core.AccessibilityPosition {
	var p core.AccessibilityPosition
	for j := range k.list.Count() {
		if k.nav.option(j) {
			p.SetSize++
			if j <= i {
				p.PosInSet++
			}
		}
	}
	return p
}

// Render implements core.Node.
func (l List) Render(cx *core.Scope) core.Node {
	env := cx.Env()
	onDesktop := core.Untracked(cx, env.Desktop)
	focusRows := l.FocusRows && onDesktop
	columns := max(l.Columns, 1)
	ref := l.Ref
	if ref == nil {
		ref = &core.Ref{}
	}
	count := l.Count
	if count == nil {
		count = func() int { return 0 }
	}
	l.Count = count
	// spoken is the row the screen reader's focus goes to, focusing the
	// one the keyboard's focus goes to with FocusRows, -1 for none.
	spoken, focusing := core.NewSignal(cx, -1), core.NewSignal(cx, -1)
	k := &listKeys{list: &l, ref: ref, animate: !core.Untracked(cx, env.ReduceMotion), loadAt: -1}
	k.nav = ListNav{Count: count, Disabled: l.Disabled, FocusableWhenDisabled: l.FocusableWhenDisabled, Kind: l.RowKind,
		Columns: columns, Horizontal: l.Horizontal, Loop: l.Loop, PageSize: l.PageSize, Shown: ref.ListShownRows, Cursor: k.cursor,
		Move: func(to int, extend bool) {
			k.moveTo(to, extend, ListChange{Reason: ListChangeNavigate, Press: byKey})
		}}
	k.announce = func(i int) {
		if core.Untracked(cx, env.ScreenReader) {
			spoken.Set(i)
		}
		if focusRows {
			focusing.Set(i)
		}
	}
	selectable := l.Selection != nil
	// focused is the keyboard focus on the list, or in a row with
	// FocusRows; held counts the times the list took the keys, 0 while it
	// holds none, so taking them again binds them anew, above another
	// list's.
	focused, held := core.NewSignal(cx, false), core.NewSignal(cx, 0)
	take := func() { held.Update(func(n int) int { return n + 1 }) }
	var stop *core.Memo[int]
	if selectable && focusRows {
		stop = core.NewMemo(cx, k.stop)
	}
	build := func(cx *core.Scope, r core.ListRow, kind ListRowKind) core.Node {
		content := []core.Node{}
		if l.Row != nil {
			content = append(content, l.Row(cx, r))
		}
		v := core.View{Class: l.ItemClass, Style: l.ItemStyle, StyleFunc: l.ItemStyleFunc, Children: content}
		if l.RowLabel != nil {
			v.LabelFunc = func() string { return l.RowLabel(r.Index()) }
		}
		switch kind {
		case ListRowGroup:
			v.Role = core.RoleHeader
			return v
		case ListRowSeparator:
			v.ImportantForAccessibility = core.ImportantNoHideDescendants
			return v
		}
		if l.Disabled != nil {
			v.Disabled = func() bool { return l.Disabled(r.Index()) }
		}
		if l.RowKind != nil {
			v.AccessibilityPosition = func() core.AccessibilityPosition { return k.position(r.Index()) }
		}
		if !selectable && l.OnActivate == nil {
			return v
		}
		v.Role, v.NoFocus = core.RoleButton, true
		v.OnPress = func(e core.PressEvent) {
			take()
			i := r.Index()
			if selectable {
				k.press(i, e, !onDesktop)
				if focusRows {
					focusing.Set(i)
				}
			} else if e.Clicks == 2 || !onDesktop {
				k.activate(i)
			}
		}
		if !selectable {
			return v
		}
		s := l.Selection
		me := new(core.Ref)
		v.Ref, v.Role = me, core.RoleOption
		v.Selected = func() bool { return s.Has(k.key(r.Index())) }
		v.PartStates = func() core.PartStates {
			return core.PartStates{Focused: focused.Get() && s.Cursor() == k.key(r.Index())}
		}
		if focusRows {
			v.Focusable = func() bool { return stop.Get() == r.Index() }
			v.OnFocus = func() {
				// The focus reaching a row takes the cursor there.
				if i := r.Index(); s.Cursor() != k.key(i) {
					k.at = i
					s.SetCursor(k.key(i))
				}
			}
		}
		cx.Effect(func() {
			i := r.Index()
			if spoken.Get() == i {
				cx.Untrack(func() {
					me.SetAccessibilityFocus()
					spoken.Set(-1)
				})
			}
			if focusing.Get() == i {
				cx.Untrack(func() {
					me.Focus()
					focusing.Set(-1)
				})
			}
		})
		return v
	}
	cell := func(cx *core.Scope, r core.ListRow) core.Node {
		if l.RowKind == nil {
			return build(cx, r, ListRowOption)
		}
		// A cell builds anew only as its row's kind changes.
		kind := core.NewMemo(cx, func() ListRowKind { return l.RowKind(r.Index()) })
		return core.Dynamic(func(cx *core.Scope) core.Node {
			kind := kind.Get()
			var row core.Node
			cx.Untrack(func() { row = build(cx, r, kind) })
			return row
		})
	}
	listStyle := core.Style{FlexGrow: 1, MinHeight: core.Pt(0)}
	if l.Horizontal {
		listStyle.MinWidth = core.Pt(0)
	}
	list := core.List{Count: count, Key: l.Key, Row: cell, EstimatedSize: cmp.Or(l.EstimatedSize, 20), NumColumns: columns, Horizontal: l.Horizontal,
		Gap: l.Gap, ColumnGap: l.Gap, Header: l.Header, Footer: l.Footer, Empty: l.Empty, OnLoadMore: l.OnLoadMore, LoadMoreThreshold: l.LoadMoreThreshold,
		OnViewableItemsChange: l.OnViewableItemsChange, ViewabilityConfig: l.ViewabilityConfig, Ref: ref,
		Class: l.ListClass, Style: listStyle.Merge(l.ListStyle), StyleFunc: l.ListStyleFunc}
	outer := core.View{Class: l.Class, TestID: l.TestID, Label: l.Label, Style: core.Style{MinHeight: core.Pt(0)}.Merge(l.Style),
		StyleFunc: l.StyleFunc, Invalid: l.Invalid, Children: []core.Node{list}}
	if !selectable {
		return l.apply(l.ViewRef, outer)
	}
	outer.Role = core.RoleListbox
	outer.Children = append(outer.Children, core.Dynamic(func(cx *core.Scope) core.Node {
		if held.Get() == 0 {
			return nil
		}
		when := core.KeyAuto
		if focused.Get() {
			when = core.KeyNotEditing
		}
		k.bind(cx, when)
		if l.RowLabel == nil {
			return nil
		}
		typeahead := Typeahead{Count: count, Label: l.RowLabel, Skip: func(i int) bool { return !k.nav.Reachable(i) }}
		return typeahead.Keys(cx, func() bool { return true }, k.cursor, func(i int) {
			k.moveTo(i, false, ListChange{Reason: ListChangeTypeahead})
		})
	}))
	switch {
	case focusRows:
		// With FocusRows a row is the list's one Tab stop, and the list
		// takes the keys while the focus is in it.
		outer.OnFocusIn = func() { focused.Set(true); take() }
		outer.OnFocusOut = func() { focused.Set(false); held.Set(0) }
	case onDesktop:
		// On desktops the list is one Tab stop, which takes the keys while
		// it has the keyboard focus.
		outer.OnPress = func(core.PressEvent) { take() }
		outer.OnFocus = func() { focused.Set(true); take() }
		outer.OnBlur = func() { focused.Set(false); held.Set(0) }
	}
	return l.apply(l.ViewRef, outer)
}
