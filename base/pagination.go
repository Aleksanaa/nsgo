package base

import (
	"slices"
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

// minVisiblePages is the fewest pages a Pagination shows with one page
// at each end.
const minVisiblePages = 5

// PaginationItemKind is what a Pagination's item is.
type PaginationItemKind uint8

const (
	PaginationPage PaginationItemKind = iota
	PaginationPrevious
	PaginationEllipsis
	PaginationNext
	// PaginationFirst and PaginationLast go to the first and the last
	// page.
	PaginationFirst
	PaginationLast
)

// PaginationItem is an item as RenderItem draws it.
type PaginationItem struct {
	Kind PaginationItemKind
	// Page is a page's number; for Previous, Next, First and Last the page
	// they go to, the current one at the ends; for an ellipsis the first
	// it leaves out.
	Page int
	// Start and End are an ellipsis' pages, End past the last.
	Start, End int
	// Current is the current page.
	Current bool
	// Disabled takes no press: everything of a disabled pagination,
	// Previous and First on the first page, Next and Last on the last.
	Disabled bool
}

// PaginationItems are the pages and ellipses a Pagination shows on page
// of total pages, showing at most visible pages (at least 5, and two more
// than the boundaries), boundaries pages at each end (1 when 0) and the
// current one and its neighbours between, with an ellipsis for each run
// left out: gpui-base's calculate_items. The current page is Current; an
// app that places PaginationControls lays them out from these.
func PaginationItems(page, total, visible, boundaries int) []PaginationItem {
	items := paginationItems(page, total, visible, boundaries)
	current := min(max(page, 1), max(total, 1))
	for i := range items {
		items[i].Current = items[i].Kind == PaginationPage && items[i].Page == current
	}
	return items
}

// PaginationRange are the pages and ellipses for page of total pages
// with boundaries pages at each end and siblings on each side of the
// current one, an ellipsis for each run left out, as MUI's usePagination
// picks them: once the pages do not all fit, the list keeps one length,
// 2*boundaries + 2*siblings + 3, as page moves, so the controls do not
// shift, and a run of one page shows that page rather than an ellipsis.
// Negative counts are 0, page is clamped to the pages, and no pages give
// none. The current page is Current.
func PaginationRange(page, total, siblings, boundaries int) []PaginationItem {
	if total <= 0 {
		return nil
	}
	page = min(max(page, 1), total)
	s, b := max(siblings, 0), max(boundaries, 0)
	// The pages the end's first boundary leaves before it, past the
	// siblings' window.
	last := total - 1
	if b > 0 {
		last = max(total-b+1, b+1) - 2
	}
	start := max(min(page-s, total-b-2*s-1), b+2)
	end := min(max(page+s, b+2*s+2), last)
	var items []PaginationItem
	add := func(p int) {
		items = append(items, PaginationItem{Kind: PaginationPage, Page: p, Current: p == page})
	}
	for p := 1; p <= min(b, total); p++ {
		add(p)
	}
	switch {
	case start > b+2:
		items = append(items, PaginationItem{Kind: PaginationEllipsis, Page: b + 1, Start: b + 1, End: start})
	case b+1 < total-b:
		add(b + 1)
	}
	for p := start; p <= end; p++ {
		add(p)
	}
	switch {
	case end < total-b-1:
		items = append(items, PaginationItem{Kind: PaginationEllipsis, Page: end + 1, Start: end + 1, End: total - b})
	case total-b > b:
		add(total - b)
	}
	for p := max(total-b+1, b+1); p <= total; p++ {
		add(p)
	}
	return items
}

// paginationShown is how many pages a Pagination shows at most, for
// visible and boundaries as PaginationItems takes them, and its
// boundaries.
func paginationShown(visible, boundaries int) (int, int) {
	boundaries = max(boundaries, 1)
	return max(visible, minVisiblePages, 2*boundaries+3), boundaries
}

func paginationItems(page, total, visible, boundaries int) []PaginationItem {
	total = max(total, 1)
	current := min(max(page, 1), total)
	if total <= 1 {
		return nil
	}
	visible, b := paginationShown(visible, boundaries)
	pageItem := func(p int) PaginationItem { return PaginationItem{Kind: PaginationPage, Page: p} }
	var items []PaginationItem
	if total <= visible {
		for p := 1; p <= total; p++ {
			items = append(items, pageItem(p))
		}
		return items
	}
	side := (visible - 2*b - 1) / 2
	start, end := current-side, current+side
	switch {
	case current <= side+b:
		start = b + 1
	case current > total-side-b:
		start = total - side - b
	}
	switch {
	case current >= total-side-b+1:
		end = total - b
	case current <= side+b:
		end = side + b + 1
	}
	for p := 1; p <= b; p++ {
		items = append(items, pageItem(p))
	}
	if start > b+1 {
		items = append(items, PaginationItem{Kind: PaginationEllipsis, Page: b + 1, Start: b + 1, End: start})
	}
	for p := start; p <= end; p++ {
		items = append(items, pageItem(p))
	}
	if end < total-b {
		items = append(items, PaginationItem{Kind: PaginationEllipsis, Page: end + 1, Start: end + 1, End: total - b + 1})
	}
	for p := total - b + 1; p <= total; p++ {
		items = append(items, pageItem(p))
	}
	return items
}

// Pagination is the pages of a set to move among, a navigation landmark:
// a row of Previous, the pages around the current one, ellipses for the
// runs left out, its children and Next, with First before and Last after
// them with FirstLast; Compact keeps the steps and the children. Page is
// the app's: a press reports the page it goes to with OnChange. It looks
// like nothing: the app styles the items (ItemClass, its selected: on the
// current page) or draws them (RenderItem). The row is made once, a place
// for each item it can hold, so a page change changes what the places show
// and makes no view. With Parts the app lays the items out itself, as
// PaginationControls among its children, from PaginationItems.
type Pagination struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Page       func() int
	TotalPages func() int
	// VisiblePages is the most pages shown at once, at least 5, the
	// default, and two more than twice Boundaries.
	VisiblePages int
	// Boundaries is how many pages it keeps at each end, 1 when 0.
	Boundaries int
	// FirstLast adds First and Last, to the first and the last page.
	FirstLast bool
	Compact   func() bool
	Disabled  func() bool
	// PreviousLabel, NextLabel, FirstLabel and LastLabel are what
	// assistive technology says for those items, and their content
	// without RenderItem, else ‹, ›, « and ».
	PreviousLabel string
	NextLabel     string
	FirstLabel    string
	LastLabel     string
	OnChange      func(page int)
	// Parts leaves the row out: the app places PaginationControls among
	// Children.
	Parts bool
	// RenderItem draws each item's content from its state.
	RenderItem func(item PaginationItem) core.Node
	ItemClass  string
	ItemStyle  core.Style
	// ItemStyleFunc is the items' style following what it reads.
	ItemStyleFunc func() core.Style
	Class         string
	Style         core.Style
	StyleFunc     func() core.Style
	Children      []core.Node
	Label         string
	TestID        string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// paginationCtl is what a Pagination's controls find of it.
type paginationCtl struct {
	current, total *core.Memo[int]
	disabled       func() bool
	request        func(page int)
}

var paginationKey = core.NewKey[*paginationCtl]("base.pagination", nil)

// target is the page an item of kind goes to: a step's, the current
// page's at its end.
func (c *paginationCtl) target(kind PaginationItemKind, page int) int {
	current, total := c.current.Get(), c.total.Get()
	switch kind {
	case PaginationPrevious:
		return max(current-1, 1)
	case PaginationNext:
		return min(current+1, total)
	case PaginationFirst:
		return 1
	case PaginationLast:
		return total
	}
	return page
}

// Render implements core.Node.
func (p Pagination) Render(cx *core.Scope) core.Node {
	total := core.NewMemo(cx, func() int { return max(p.TotalPages(), 1) })
	current := core.NewMemo(cx, func() int { return min(max(p.Page(), 1), total.Get()) })
	request := func(page int) {
		if is(p.Disabled) || page == current.GetUntracked() || page < 1 || page > total.GetUntracked() {
			return
		}
		if p.OnChange != nil {
			p.OnChange(page)
		}
	}
	paginationKey.Provide(cx, &paginationCtl{current: current, total: total, disabled: p.Disabled, request: request})
	style := core.Style{Direction: core.Row}.Merge(p.Style)
	children := p.Children
	if !p.Parts {
		items := core.NewMemoFunc(cx, func() []PaginationItem {
			return paginationItems(current.Get(), total.Get(), p.VisiblePages, p.Boundaries)
		}, slices.Equal[[]PaginationItem])
		var row []core.Node
		if p.FirstLast {
			row = append(row, p.step(PaginationFirst, p.FirstLabel, "«"))
		}
		row = append(row, p.step(PaginationPrevious, p.PreviousLabel, "‹"))
		visible, _ := paginationShown(p.VisiblePages, p.Boundaries)
		for at := range visible + 2 {
			row = append(row, p.place(cx, at, items, current, request)...)
		}
		row = append(row, p.Children...)
		row = append(row, p.step(PaginationNext, p.NextLabel, "›"))
		if p.FirstLast {
			row = append(row, p.step(PaginationLast, p.LastLabel, "»"))
		}
		children = row
	}
	return p.apply(p.Ref, core.View{Class: p.Class, Style: style, StyleFunc: p.StyleFunc, Role: core.RoleNavigation, Label: p.Label, TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip,
		Children: children})
}

// content is an item's content: RenderItem's while the item shows, else
// the default.
func (p Pagination) content(shown func() bool, state func() PaginationItem, def func() string) core.Node {
	if p.RenderItem == nil {
		return core.Text{ContentFunc: def}
	}
	return core.Dynamic(func(*core.Scope) core.Node {
		if shown != nil && !shown() {
			return nil
		}
		return p.RenderItem(state())
	})
}

// step is First, Previous, Next or Last of the row.
func (p Pagination) step(kind PaginationItemKind, label, mark string) core.Node {
	if label != "" {
		mark = label
	}
	return PaginationControl{Kind: kind, Label: label, Class: p.ItemClass, Style: p.ItemStyle, StyleFunc: p.ItemStyleFunc,
		render: func(state func() PaginationItem) core.Node {
			return p.content(nil, state, func() string { return mark })
		}}
}

// PaginationControl is an item of the Pagination around it, which the app
// places with Parts: Previous, Next, First and Last go to their page and
// are disabled at the end they go to; a page goes to Page, selected while
// it is the current one; an ellipsis stands for pages left out, hidden
// from assistive technology. Its children are its content.
type PaginationControl struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Kind PaginationItemKind
	// Page is a page's number, for PaginationPage.
	Page      int
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	// Label is what assistive technology says for it.
	Label  string
	TestID string
	// render draws a step of Pagination's own row.
	render func(state func() PaginationItem) core.Node
}

// Render implements core.Node.
func (a PaginationControl) Render(cx *core.Scope) core.Node {
	c := paginationKey.Use(cx)
	if c == nil {
		return nil
	}
	if a.Kind == PaginationEllipsis {
		return a.apply(a.Ref, core.View{Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
			AccessibilityElementsHidden: func() bool { return true }, Children: a.Children})
	}
	target := func() int { return c.target(a.Kind, a.Page) }
	isCurrent := func() bool { return a.Kind == PaginationPage && a.Page == c.current.Get() }
	disabled := func() bool {
		if is(c.disabled) {
			return true
		}
		switch a.Kind {
		case PaginationPrevious, PaginationFirst:
			return c.current.Get() <= 1
		case PaginationNext, PaginationLast:
			return c.current.Get() >= c.total.Get()
		}
		return a.Page < 1 || a.Page > c.total.Get()
	}
	children := a.Children
	if a.render != nil {
		children = []core.Node{a.render(func() PaginationItem {
			return PaginationItem{Kind: a.Kind, Page: target(), Current: isCurrent(), Disabled: disabled()}
		})}
	}
	return a.apply(a.Ref, core.View{Role: core.RoleButton, Label: a.Label, Disabled: disabled, Selected: isCurrent, Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, TestID: a.TestID,
		OnPress: func(core.PressEvent) {
			if !core.Untracked(cx, disabled) {
				c.request(core.Untracked(cx, target))
			}
		},
		Children: children})
}

// place is place at of the row: a page view and, past the first, which
// always holds page 1, an ellipsis view, of which it shows the item it
// holds, if any.
func (p Pagination) place(cx *core.Scope, at int, items *core.Memo[[]PaginationItem], current *core.Memo[int], request func(int)) []core.Node {
	item := core.NewMemo(cx, func() PaginationItem {
		all := items.Get()
		if at < len(all) {
			return all[at]
		}
		return PaginationItem{Kind: PaginationEllipsis}
	})
	number := func() int {
		if i := item.Get(); i.Kind == PaginationPage {
			return i.Page
		}
		return 0
	}
	pageShown := func() bool { return number() > 0 && !is(p.Compact) }
	isCurrent := func() bool { return number() > 0 && number() == current.Get() }
	hide := func(shown func() bool) func() core.Style {
		return func() core.Style {
			var s core.Style
			if p.ItemStyleFunc != nil {
				s = p.ItemStyleFunc()
			}
			if !shown() {
				s.Display = core.DisplayNone
			}
			return s
		}
	}
	state := func() PaginationItem {
		return PaginationItem{Kind: PaginationPage, Page: number(), Current: isCurrent(), Disabled: is(p.Disabled)}
	}
	page := core.View{Role: core.RoleButton, Disabled: p.Disabled, Selected: isCurrent, Class: p.ItemClass, Style: p.ItemStyle, StyleFunc: hide(pageShown),
		OnPress: func(core.PressEvent) {
			if n := core.Untracked(cx, number); n > 0 {
				request(n)
			}
		},
		Children: []core.Node{p.content(pageShown, state, func() string {
			if pageShown() {
				return strconv.Itoa(number())
			}
			return ""
		})}}
	if at == 0 {
		return []core.Node{page}
	}
	ellipsisShown := func() bool {
		i := item.Get()
		return i.Kind == PaginationEllipsis && i.Start > 0 && !is(p.Compact)
	}
	gap := func() PaginationItem {
		i := item.Get()
		i.Disabled = is(p.Disabled)
		return i
	}
	ellipsis := core.View{Class: p.ItemClass, Style: p.ItemStyle, StyleFunc: hide(ellipsisShown),
		Children: []core.Node{p.content(ellipsisShown, gap, func() string {
			if ellipsisShown() {
				return "…"
			}
			return ""
		})}}
	return []core.Node{page, ellipsis}
}
