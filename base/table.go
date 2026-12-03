package base

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// Table is a table of the app's own rows and cells, with a table's roles
// for screen readers and no look of its own, as gpui-base's Table and its
// parts: TableHeader, TableBody and TableFooter around TableRows of
// TableHeads, TableRowHeaders and TableCells, and a TableCaption. Label is
// what screen readers call it; a caption is content the app shows. For
// many rows, sorting, selection and resizing, DataTable is the table.
//
// Mode makes it interactive: a grid, or a tree grid whose rows nest. Its
// body's rows and their cells are then one Tab stop, the selected row's
// or the first row's until the focus has been in, and the arrow keys move
// the focus among them, as WAI-ARIA's grid and treegrid patterns have it:
// Up and Down to the row above and below, in the same column; Right from
// a row to its first cell, then from cell to cell, and Left back; Home
// and End to the first and last row, or cell of the row; Mod+Home and
// Mod+End to the first and last row. In a tree grid, Right on a collapsed
// row expands it and Left on an expanded one collapses it, and Left on
// another row goes to its parent. Right to left, Left and Right trade
// places. A press on a row or a cell focuses it. Rows of a TableHeader or
// a TableFooter take no focus.
//
// The rows may be those a core.List renders, as a virtualized table's:
// each gives its Index, RowCount says how many there are, and RevealRow
// scrolls the list to one the keys move to, which takes the focus as it
// renders. A row the list keeps in a spare cell leaves the grid until it
// shows a row again (core.Scope.Spare).
type Table struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Label string
	// Mode is TableStatic, TableGrid or TableTreeGrid.
	Mode TableMode
	// MultiSelectable tells screen readers that a grid lets more than one
	// row be selected.
	MultiSelectable bool
	// RowCount is the body's rows, rendered or not, for screen readers
	// and the keys of a virtualized table, whose rows give their Index.
	RowCount func() int
	// RowLevel is a tree grid's row's level at index, from 1, for Left on
	// a row whose parent is not rendered.
	RowLevel func(index int) int
	// RevealRow scrolls a virtualized table to the body's row at index,
	// which the keys move to while it is not rendered.
	RevealRow func(index int)
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// TableMode is whether a Table is interactive.
type TableMode uint8

const (
	// TableStatic is a table of content, which screen readers read
	// through: core.RoleTable.
	TableStatic TableMode = iota
	// TableGrid is a grid the keys move through: core.RoleGrid.
	TableGrid
	// TableTreeGrid is a grid whose rows nest, expanding and collapsing at
	// their Level: core.RoleTreeGrid.
	TableTreeGrid
)

// Render implements core.Node.
func (t Table) Render(cx *core.Scope) core.Node {
	g := &tableGrid{cx: cx, table: t, changed: core.NewSignal(cx, 0), focus: core.NewSignal[*tableItem](cx, nil),
		active: core.NewSignal[*tablePos](cx, nil), pending: core.NewSignal[*tablePos](cx, nil)}
	tableKey.Provide(cx, &tableSection{grid: g, body: true})
	role := core.RoleTable
	children := t.Children
	if t.Mode != TableStatic {
		role = core.RoleGrid
		if t.Mode == TableTreeGrid {
			role = core.RoleTreeGrid
		}
		g.track()
		children = append(slices.Clip(children), g.keys())
	}
	v := core.View{Role: role, Label: t.Label, MultiSelectable: t.MultiSelectable && t.Mode != TableStatic, Class: t.Class, Style: t.Style,
		StyleFunc: t.StyleFunc, Children: children, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip}
	if t.RowCount != nil {
		v.AccessibilityPosition = func() core.AccessibilityPosition {
			return core.AccessibilityPosition{RowCount: g.headRows() + t.RowCount() + g.footRows()}
		}
	}
	return t.apply(t.Ref, v)
}

// TablePart holds a part of a Table: Children, styled by Class, Style and
// StyleFunc.
type TablePart struct {
	// Ref is its view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

func (p TablePart) view(role core.Role, row bool) core.View {
	s := p.Style
	if row && s.Direction == 0 {
		s.Direction = core.Row
	}
	return core.View{Role: role, Class: p.Class, Style: s, StyleFunc: p.StyleFunc, Children: p.Children, TestID: p.TestID,
		OnLayout: p.OnLayout, Tooltip: p.Tooltip}
}

func (p TablePart) render(role core.Role, row bool) core.Node {
	return p.apply(p.Ref, p.view(role, row))
}

// TableHeader is a Table's header group: the rows of column headers.
type TableHeader TablePart

// Render implements core.Node.
func (p TableHeader) Render(cx *core.Scope) core.Node {
	tableSectionOf(cx, sectionHead)
	return TablePart(p).render(core.RoleRowGroup, false)
}

// TableBody is a Table's body group: its rows of data.
type TableBody TablePart

// Render implements core.Node.
func (p TableBody) Render(*core.Scope) core.Node {
	return TablePart(p).render(core.RoleRowGroup, false)
}

// TableFooter is a Table's footer group: totals, a summary row.
type TableFooter TablePart

// Render implements core.Node.
func (p TableFooter) Render(cx *core.Scope) core.Node {
	tableSectionOf(cx, sectionFoot)
	return TablePart(p).render(core.RoleRowGroup, false)
}

// TableRow is a row of a Table: its cells side by side. In a grid's body
// it is one of the rows the focus moves through, which its own fields
// describe.
type TableRow struct {
	// Ref is its view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Index is the row's place among the body's rows, from 0, which a
	// virtualized table's rows give; nil takes its place among the rows
	// rendered.
	Index func() int
	// Level is a tree grid's row's depth, from 1; nil for 1.
	Level func() int
	// SetPosition is the row's place among the rows of its parent at its
	// level, from 1, and their number, for screen readers in a tree grid.
	SetPosition func() (pos, size int)
	// Expanded makes a tree grid's row a branch, expanded while it
	// returns true; nil for a leaf. OnExpandedChange asks the app to
	// expand or collapse it, as Right and Left do.
	Expanded         func() bool
	OnExpandedChange func(expanded bool)
	// Selected says the row is selected, for screen readers and styles;
	// it makes the row an item a grid selects, where Tab enters.
	Selected func() bool
	// Disabled leaves the row out of the focus.
	Disabled func() bool
	// OnPress runs as the row or one of its cells is pressed, or Return
	// or Space pressed while either has the focus.
	OnPress   func()
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (r TableRow) Render(cx *core.Scope) core.Node {
	v := TablePart{Class: r.Class, Style: r.Style, StyleFunc: r.StyleFunc, Children: r.Children, TestID: r.TestID,
		OnLayout: r.OnLayout, Tooltip: r.Tooltip}.view(core.RoleRow, true)
	v.Ref = r.Ref
	v.Disabled = r.Disabled
	if r.Selected != nil {
		v.Selected = r.Selected
		v.SelectionItem = func() bool { return true }
	}
	sec := tableKey.Use(cx)
	if sec == nil {
		return r.apply(r.Ref, v)
	}
	g := sec.grid
	if !sec.body {
		// A virtualized table's header and footer rows count around its
		// body's, as screen readers hear the rows.
		at := g.addSectionRow(cx, sec)
		if count := g.table.RowCount; count != nil {
			head := sec.kind == sectionHead
			v.AccessibilityPosition = func() core.AccessibilityPosition {
				if head {
					return core.AccessibilityPosition{RowIndex: at}
				}
				return core.AccessibilityPosition{RowIndex: g.headRows() + count() + at}
			}
		}
		return r.apply(r.Ref, v)
	}
	row := g.addRow(cx, r)
	tableRowKey.Provide(cx, row)
	if r.Index != nil {
		v.AccessibilityPosition = func() core.AccessibilityPosition {
			at := core.AccessibilityPosition{RowIndex: g.headRows() + r.Index() + 1}
			if r.SetPosition != nil {
				at.PosInSet, at.SetSize = r.SetPosition()
			}
			return at
		}
	} else if r.SetPosition != nil {
		v.AccessibilityPosition = func() core.AccessibilityPosition {
			var at core.AccessibilityPosition
			at.PosInSet, at.SetSize = r.SetPosition()
			return at
		}
	}
	if g.table.Mode == TableStatic {
		return r.apply(r.Ref, v)
	}
	if g.table.Mode == TableTreeGrid {
		level := r.Level
		if level == nil {
			level = func() int { return 1 }
		}
		v.AccessibilityLevel = level
		v.Expanded = r.Expanded
	}
	return r.apply(r.Ref, g.bind(row.item, v))
}

// TableHead is a column's header cell, in a TableHeader's row.
type TableHead TablePart

// Render implements core.Node.
func (p TableHead) Render(*core.Scope) core.Node {
	return TablePart(p).render(core.RoleColumnHeader, false)
}

// TableRowHeader is the cell of a TableRow that names it, as its first
// column's.
type TableRowHeader TablePart

// Render implements core.Node.
func (p TableRowHeader) Render(cx *core.Scope) core.Node {
	return tableCell(cx, TablePart(p), core.RoleRowHeader)
}

// TableCell is a cell of a TableRow.
type TableCell TablePart

// Render implements core.Node.
func (p TableCell) Render(cx *core.Scope) core.Node {
	return tableCell(cx, TablePart(p), core.RoleCell)
}

// tableCell renders a row's cell, one the focus moves to in a grid.
func tableCell(cx *core.Scope, p TablePart, role core.Role) core.Node {
	v := p.view(role, false)
	row := tableRowKey.Use(cx)
	if row == nil || row.grid.table.Mode == TableStatic {
		return p.apply(p.Ref, v)
	}
	item := row.grid.addCell(cx, row, p.Ref)
	return p.apply(p.Ref, row.grid.bind(item, v))
}

// TableCaption is content the app shows about a Table: a title, a note
// under it.
type TableCaption TablePart

// Render implements core.Node.
func (p TableCaption) Render(*core.Scope) core.Node { return TablePart(p).render(core.RoleNone, false) }

// tableSection is what a Table's parts read of the section they are in:
// its body's grid, or the rows of a header or a footer, which count
// before and after the body's for screen readers.
type tableSection struct {
	grid *tableGrid
	body bool
	kind sectionKind
	rows int
}

type sectionKind uint8

const (
	sectionHead sectionKind = iota + 1
	sectionFoot
)

var (
	tableKey    = core.NewKey[*tableSection]("base.table", nil)
	tableRowKey = core.NewKey[*tableRow]("base.tableRow", nil)
)

// tableSectionOf makes cx a header's or a footer's section of the table
// around it, if any.
func tableSectionOf(cx *core.Scope, kind sectionKind) {
	around := tableKey.Use(cx)
	if around == nil {
		return
	}
	s := &tableSection{grid: around.grid, kind: kind}
	around.grid.sections = append(around.grid.sections, s)
	cx.Cleanup(func() {
		around.grid.sections = slices.DeleteFunc(around.grid.sections, func(o *tableSection) bool { return o == s })
	})
	tableKey.Provide(cx, s)
	tableRowKey.Provide(cx, nil)
}

// tableRow is a body's row in a grid, holding its cells.
type tableRow struct {
	grid  *tableGrid
	spec  TableRow
	cx    *core.Scope
	item  *tableItem
	cells []*tableItem
}

// tableItem is a row, or a cell of one, that the focus moves to.
type tableItem struct {
	row *tableRow
	// cell is false for the row itself.
	cell bool
	ref  *core.Ref
	cx   *core.Scope
	// stop is what the item's view reads: only the items the stop leaves
	// and reaches run again, however many a grid has.
	stop *core.Signal[bool]
}

// tablePos is a place in a grid: a row's index, and the cell in it, -1
// for the row itself.
type tablePos struct {
	row, col int
}

// tableGrid is a Table's body: its rows and the one Tab stop among them
// and their cells.
type tableGrid struct {
	cx       *core.Scope
	table    Table
	rows     []*tableRow
	sections []*tableSection
	changed  *core.Signal[int]
	// focus is the item the focus is on; active where it was or is moving
	// to, which keeps the stop on a virtualized grid's row as it scrolls
	// away and back.
	focus  *core.Signal[*tableItem]
	active *core.Signal[*tablePos]
	// pending is a revealed place to focus as it renders, from where the
	// focus was then.
	pending     *core.Signal[*tablePos]
	pendingFrom *core.Ref
}

// pendingFocusWait is how long a revealed row has to render before its
// pending focus is dropped.
const pendingFocusWait = time.Second

// headRows and footRows are the rows of the table's header and footer.
// Tracked.
func (g *tableGrid) headRows() int { return g.sectionRows(sectionHead) }
func (g *tableGrid) footRows() int { return g.sectionRows(sectionFoot) }

func (g *tableGrid) sectionRows(kind sectionKind) int {
	g.changed.Get()
	n := 0
	for _, s := range g.sections {
		if s.kind == kind {
			n += s.rows
		}
	}
	return n
}

// addSectionRow counts a header's or a footer's row in, out as its scope
// ends, and returns its place in the section, from 1.
func (g *tableGrid) addSectionRow(cx *core.Scope, s *tableSection) int {
	s.rows++
	cx.Untrack(func() { g.changed.Update(func(n int) int { return n + 1 }) })
	cx.Cleanup(func() {
		s.rows--
		cx.Untrack(func() { g.changed.Update(func(n int) int { return n + 1 }) })
	})
	return s.rows
}

func (g *tableGrid) addRow(cx *core.Scope, spec TableRow) *tableRow {
	r := &tableRow{grid: g, spec: spec, cx: cx}
	ref := spec.Ref
	if ref == nil {
		ref = new(core.Ref)
	}
	r.item = &tableItem{row: r, ref: ref, cx: cx, stop: core.NewSignal(cx, false)}
	g.rows = append(g.rows, r)
	g.added(cx, r.item, func() { g.rows = slices.DeleteFunc(g.rows, func(o *tableRow) bool { return o == r }) })
	return r
}

func (g *tableGrid) addCell(cx *core.Scope, r *tableRow, ref *core.Ref) *tableItem {
	if ref == nil {
		ref = new(core.Ref)
	}
	item := &tableItem{row: r, cell: true, ref: ref, cx: cx, stop: core.NewSignal(cx, false)}
	r.cells = append(r.cells, item)
	g.added(cx, item, func() { r.cells = slices.DeleteFunc(r.cells, func(o *tableItem) bool { return o == item }) })
	return item
}

// added counts in item, which remove takes out as its scope ends.
func (g *tableGrid) added(cx *core.Scope, item *tableItem, remove func()) {
	cx.Untrack(func() { g.changed.Update(func(n int) int { return n + 1 }) })
	cx.Cleanup(func() {
		remove()
		cx.Untrack(func() {
			if g.focus.GetUntracked() == item {
				g.focus.Set(nil)
			}
			g.changed.Update(func(n int) int { return n + 1 })
		})
	})
}

// bind makes v item's view: a stop of the focus while it is the grid's,
// reporting the focus to the grid, which a press moves to it.
func (g *tableGrid) bind(item *tableItem, v core.View) core.View {
	v.Ref = item.ref
	v.Focusable = item.stop.Get
	onFocus, onBlur := v.OnFocus, v.OnBlur
	v.OnFocus = func() {
		g.cx.Untrack(func() {
			g.focus.Set(item)
			if p, ok := g.posOf(item); ok {
				g.active.Set(&p)
			}
		})
		if onFocus != nil {
			onFocus()
		}
	}
	v.OnBlur = func() {
		if g.focus.GetUntracked() == item {
			g.focus.Set(nil)
		}
		if onBlur != nil {
			onBlur()
		}
	}
	press := item.row.spec.OnPress
	v.OnPress = func(core.PressEvent) {
		g.cx.Untrack(func() {
			if item.usable() && g.focus.GetUntracked() != item {
				g.focusItem(item)
			}
		})
		if press != nil {
			press()
		}
	}
	return v
}

// live reports whether the item is in the grid: not in a list's spare
// cell. Tracked.
func (i *tableItem) live() bool { return !i.cx.Spare() }

// usable reports whether the focus may land on the item: in the grid,
// in a row not disabled. Tracked.
func (i *tableItem) usable() bool {
	return i.live() && (i.row.spec.Disabled == nil || !i.row.spec.Disabled())
}

// live returns the rows in the grid, by their index. Tracked.
func (g *tableGrid) live() []*tableRow {
	g.changed.Get()
	rows := make([]*tableRow, 0, len(g.rows))
	for _, r := range g.rows {
		if r.item.live() {
			rows = append(rows, r)
		}
	}
	slices.SortStableFunc(rows, func(a, b *tableRow) int {
		if a.spec.Index != nil && b.spec.Index != nil {
			return a.spec.Index() - b.spec.Index()
		}
		return treeOrder(a.item.ref, b.item.ref)
	})
	return rows
}

// treeOrder compares views by their order in the tree.
func treeOrder(a, b *core.Ref) int {
	switch {
	case a.Before(b):
		return -1
	case b.Before(a):
		return 1
	}
	return 0
}

// index is the row's index among rows, the grid's live ones. Tracked.
func (r *tableRow) index(rows []*tableRow) int {
	if r.spec.Index != nil {
		return r.spec.Index()
	}
	return slices.Index(rows, r)
}

// sortedCells returns the row's cells, in tree order.
func (r *tableRow) sortedCells() []*tableItem {
	cells := slices.Clone(r.cells)
	slices.SortStableFunc(cells, func(a, b *tableItem) int { return treeOrder(a.ref, b.ref) })
	return cells
}

// level is the row's level, from 1. Tracked.
func (r *tableRow) level() int {
	if r.spec.Level == nil {
		return 1
	}
	return max(r.spec.Level(), 1)
}

// expanded reports whether the row is a branch, and whether it is
// expanded. Tracked.
func (r *tableRow) expanded() (branch, expanded bool) {
	if r.grid.table.Mode != TableTreeGrid || r.spec.Expanded == nil {
		return false, false
	}
	return true, r.spec.Expanded()
}

// expand asks the app to expand or collapse the row.
func (r *tableRow) expand(on bool) {
	if r.spec.OnExpandedChange != nil {
		r.spec.OnExpandedChange(on)
	}
}

// posOf is where item is. Tracked.
func (g *tableGrid) posOf(item *tableItem) (tablePos, bool) {
	rows := g.live()
	if !slices.Contains(rows, item.row) {
		return tablePos{}, false
	}
	p := tablePos{row: item.row.index(rows), col: -1}
	if item.cell {
		p.col = slices.Index(item.row.sortedCells(), item)
	}
	return p, true
}

// rowAt returns the rendered row at index, nil for none. Tracked.
func (g *tableGrid) rowAt(index int) *tableRow {
	rows := g.live()
	for _, r := range rows {
		if r.index(rows) == index {
			return r
		}
	}
	return nil
}

// at returns the rendered item at p, nil for none. Tracked.
func (g *tableGrid) at(p tablePos) *tableItem {
	r := g.rowAt(p.row)
	if r == nil {
		return nil
	}
	if p.col < 0 {
		return r.item
	}
	cells := r.sortedCells()
	if p.col >= len(cells) {
		return nil
	}
	return cells[p.col]
}

// track keeps the grid's one stop on the item that is it, and focuses a
// revealed place as it renders, in a new row or a list's reused cell.
func (g *tableGrid) track() {
	var shown *tableItem
	g.cx.Effect(func() {
		next := g.stop()
		if next == shown {
			return
		}
		if shown != nil {
			shown.stop.Set(false)
		}
		if next != nil {
			next.stop.Set(true)
		}
		shown = next
	})
	g.cx.Effect(func() {
		p := g.pending.Get()
		if p == nil {
			return
		}
		item := g.at(*p)
		if item == nil || !item.usable() {
			return
		}
		from := g.pendingFrom
		g.cx.Post(func() {
			if g.pending.GetUntracked() != p {
				return
			}
			g.pending.Set(nil)
			// Unless the focus went elsewhere meanwhile.
			if from == nil || from.HoldsFocus() || core.FocusedRef(g.cx) == nil {
				g.focusItem(item)
			}
		})
	})
}

// stop is the item that is the grid's Tab stop: the one the focus is on,
// else where it was while that is rendered, else the first selected row,
// else the first row. Tracked.
func (g *tableGrid) stop() *tableItem {
	if i := g.focus.Get(); i != nil && i.usable() {
		return i
	}
	if p := g.active.Get(); p != nil {
		if i := g.at(*p); i != nil && i.usable() {
			return i
		}
	}
	var first *tableItem
	for _, r := range g.live() {
		if !r.item.usable() {
			continue
		}
		if r.spec.Selected != nil && r.spec.Selected() {
			return r.item
		}
		if first == nil {
			first = r.item
		}
	}
	return first
}

// count is the body's rows, rendered or not. Tracked.
func (g *tableGrid) count() int {
	if g.table.RowCount != nil {
		return g.table.RowCount()
	}
	rows := g.live()
	n := 0
	for _, r := range rows {
		n = max(n, r.index(rows)+1)
	}
	return n
}

// usableRow reports whether the keys may move to the row at index: a
// rendered row not disabled, or in a virtualized table any other.
func (g *tableGrid) usableRow(index int) bool {
	if r := g.rowAt(index); r != nil {
		return r.item.usable()
	}
	return g.table.RevealRow != nil && index >= 0 && index < g.count()
}

// from is where the keys move from.
func (g *tableGrid) from() (tablePos, bool) {
	if i := g.focus.Get(); i != nil {
		if p, ok := g.posOf(i); ok {
			return p, true
		}
	}
	if p := g.active.Get(); p != nil {
		return *p, true
	}
	return tablePos{}, false
}

// vertical moves to the next usable row from the focus's, by step,
// keeping the column; with edge, to the first usable row from the start
// (step 1) or the end (-1).
func (g *tableGrid) vertical(step int, edge bool) {
	cur, ok := g.from()
	if !ok {
		return
	}
	n := g.count()
	start := cur.row + step
	if edge {
		start = 0
		if step < 0 {
			start = n - 1
		}
	}
	for i := start; i >= 0 && i < n; i += step {
		if i == cur.row {
			return
		}
		if g.usableRow(i) {
			g.moveTo(tablePos{row: i, col: g.colIn(i, cur.col)})
			return
		}
	}
}

// colIn is col in the row at index: the row for -1, else col, or the last
// cell of a rendered row with fewer.
func (g *tableGrid) colIn(index, col int) int {
	if col < 0 {
		return col
	}
	if r := g.rowAt(index); r != nil {
		return min(col, len(r.cells)-1)
	}
	return col
}

// horizontal moves within the row, forward or back: from the row to its
// first cell, from cell to cell, and from its first cell to the row.
func (g *tableGrid) horizontal(forward bool) {
	cur, ok := g.from()
	if !ok {
		return
	}
	r := g.rowAt(cur.row)
	if r == nil {
		return
	}
	col := cur.col - 1
	if forward {
		col = cur.col + 1
	}
	if col >= -1 && col < len(r.cells) {
		g.moveTo(tablePos{row: cur.row, col: col})
	}
}

// edge is Home and End: to the first or last row from a row, else to
// the row's first or last cell.
func (g *tableGrid) edge(last bool) {
	cur, ok := g.from()
	if !ok {
		return
	}
	if cur.col < 0 {
		if last {
			g.vertical(-1, true)
		} else {
			g.vertical(1, true)
		}
		return
	}
	r := g.rowAt(cur.row)
	if r == nil {
		return
	}
	col := 0
	if last {
		col = len(r.cells) - 1
	}
	if col != cur.col {
		g.moveTo(tablePos{row: cur.row, col: col})
	}
}

// right is Right: on a collapsed tree grid row it expands it, else the
// focus moves forward.
func (g *tableGrid) right() {
	if i := g.focus.Get(); i != nil && !i.cell {
		if branch, open := i.row.expanded(); branch && !open {
			i.row.expand(true)
			return
		}
	}
	g.horizontal(true)
}

// left is Left: on an expanded tree grid row it collapses it, on another
// it moves to the row's parent, and from a cell back.
func (g *tableGrid) left() {
	i := g.focus.Get()
	if i == nil || i.cell || g.table.Mode != TableTreeGrid {
		g.horizontal(false)
		return
	}
	if branch, open := i.row.expanded(); branch && open {
		i.row.expand(false)
		return
	}
	cur, ok := g.from()
	level := i.row.level()
	if !ok || level <= 1 {
		return
	}
	for at := cur.row - 1; at >= 0; at-- {
		l := 0
		switch r := g.rowAt(at); {
		case r != nil:
			l = r.level()
		case g.table.RowLevel != nil:
			l = g.table.RowLevel(at)
		default:
			continue
		}
		if l < level {
			g.moveTo(tablePos{row: at, col: -1})
			return
		}
	}
}

// moveTo makes p where the focus is and focuses it, through RevealRow
// when its row is not rendered.
func (g *tableGrid) moveTo(p tablePos) {
	at := p
	g.active.Set(&at)
	if i := g.at(p); i != nil {
		g.pending.Set(nil)
		g.focusItem(i)
		return
	}
	if g.table.RevealRow == nil {
		return
	}
	g.pendingFrom = core.FocusedRef(g.cx)
	if i := g.focus.Get(); i != nil {
		g.pendingFrom = i.ref
	}
	pending := &at
	g.pending.Set(pending)
	g.cx.AfterFunc(pendingFocusWait, func() {
		if g.pending.GetUntracked() == pending {
			g.pending.Set(nil)
		}
	})
	g.table.RevealRow(p.row)
}

// focusItem makes item the stop, then focuses it.
func (g *tableGrid) focusItem(item *tableItem) {
	g.focus.Set(item)
	if p, ok := g.posOf(item); ok {
		g.active.Set(&p)
	}
	item.ref.Focus()
}

// keys binds the grid's keys while the focus is in it; they read the grid
// untracked.
func (g *tableGrid) keys() core.Node {
	key := func(name string, repeat bool, run func()) controlKey {
		return controlKey{name, repeat, func() { g.cx.Untrack(run) }}
	}
	return bindWhile(func() bool { return g.focus.Get() != nil }, core.KeyNotEditing, true,
		key("up", true, func() { g.vertical(-1, false) }),
		key("down", true, func() { g.vertical(1, false) }),
		key("left", true, g.left),
		key("right", true, g.right),
		key("home", false, func() { g.edge(false) }),
		key("end", false, func() { g.edge(true) }),
		key("mod+home", false, func() { g.vertical(1, true) }),
		key("mod+end", false, func() { g.vertical(-1, true) }),
	)
}
