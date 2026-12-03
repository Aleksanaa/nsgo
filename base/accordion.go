package base

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// accordionContext is what an AccordionItem finds of its Accordion.
type accordionContext struct {
	value                        func() []string
	multiple, locked, noCollapse func() bool
	change                       func([]string, core.PressEvent)
	// roving moves the focus between the triggers.
	roving *RovingGroup
}

// accordionItem is what a trigger and a panel find of their item.
type accordionItem struct {
	open, disabled func() bool
	toggle         func(core.PressEvent)
	roving         *RovingGroup
}

var (
	accordionKey     = core.NewKey[*accordionContext]("base.accordion", nil)
	accordionItemKey = core.NewKey[*accordionItem]("base.accordionItem", nil)
)

// Accordion is stacked sections that each expand and collapse under a
// header, one at a time or, with Multiple, several. Value holds the open
// AccordionItems' values: a trigger's press reports the next ones with
// OnChange. It has no look, and assistive technology hears a group. Each
// trigger is a Tab stop of its own, as gpui-base's are, and while one has
// the focus Up and Down move it to the previous and next enabled trigger,
// around the ends, and Home and End to the first and last, as WAI-ARIA's
// accordion pattern has it.
type Accordion struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Value func() []string
	// Multiple leaves the others open as one opens.
	Multiple func() bool
	// Disabled disables every item.
	Disabled func() bool
	// NoCollapse keeps the open item of an accordion without Multiple
	// open as its trigger is pressed: once one is open, one stays open.
	NoCollapse func() bool
	// Horizontal lays the items out side by side for the arrow keys: Left
	// and Right move between the triggers instead of Up and Down, trading
	// places right to left.
	Horizontal bool
	// OnChange receives the open values as they would be, with the
	// trigger's press, whose Keyboard says Return or Space made it.
	OnChange  func(value []string, press core.PressEvent)
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	Label     string
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (a Accordion) Render(cx *core.Scope) core.Node {
	opts := RovingOptions{Orientation: OrientationVertical, HomeEnd: true, ManualActivation: true}
	if a.Horizontal {
		opts.Orientation = OrientationHorizontal
	}
	roving := makeRoving(cx, opts)
	accordionKey.Provide(cx, &accordionContext{value: a.Value, multiple: a.Multiple, locked: a.Disabled, noCollapse: a.NoCollapse, roving: roving,
		change: func(v []string, e core.PressEvent) {
			if a.OnChange != nil {
				a.OnChange(v, e)
			}
		}})
	return a.apply(a.Ref, core.View{Class: a.Class, Style: a.Style, StyleFunc: a.StyleFunc, Role: core.RoleGroup, Label: a.Label, TestID: a.TestID, OnLayout: a.OnLayout, Tooltip: a.Tooltip,
		Children: append(slices.Clip(a.Children), roving.Keys())})
}

// AccordionItem is one section of an Accordion: an AccordionHeader with
// its AccordionTrigger and an AccordionPanel, open while the accordion's
// Value holds its Value. It has no look or role of its own.
type AccordionItem struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Value identifies it in the accordion's: the app's, never its title.
	Value string
	// Disabled stops its trigger; it stays as the accordion's Value says.
	Disabled  func() bool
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
func (i AccordionItem) Render(cx *core.Scope) core.Node {
	a := accordionKey.Use(cx)
	open := core.NewMemo(cx, func() bool { return a != nil && a.value != nil && slices.Contains(a.value(), i.Value) })
	disabled := core.NewMemo(cx, func() bool { return is(i.Disabled) || a != nil && is(a.locked) })
	var roving *RovingGroup
	if a != nil {
		roving = a.roving
	}
	accordionItemKey.Provide(cx, &accordionItem{open: open.Get, disabled: disabled.Get, roving: roving, toggle: func(e core.PressEvent) {
		if a == nil {
			return
		}
		single := !core.Untracked(cx, func() bool { return is(a.multiple) })
		next := []string{}
		if a.value != nil {
			next = slices.Clone(core.Untracked(cx, a.value))
		}
		switch at := slices.Index(next, i.Value); {
		case at >= 0 && single && core.Untracked(cx, func() bool { return is(a.noCollapse) }):
			return
		case at >= 0:
			next = slices.Delete(next, at, at+1)
		case !single:
			next = append(next, i.Value)
		default:
			next = []string{i.Value}
		}
		a.change(next, e)
	}})
	return i.apply(i.Ref, core.View{Class: i.Class, Style: i.Style, StyleFunc: i.StyleFunc, TestID: i.TestID, OnLayout: i.OnLayout, Tooltip: i.Tooltip,
		Children: i.Children})
}

// AccordionHeader is the heading of an AccordionItem around its
// AccordionTrigger, which assistive technology moves between by level.
type AccordionHeader struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Level is its level among the page's headings, 3 when 0.
	Level     int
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
func (h AccordionHeader) Render(*core.Scope) core.Node {
	level := h.Level
	if level <= 0 {
		level = 3
	}
	return h.apply(h.Ref, core.View{Class: h.Class, Style: h.Style, StyleFunc: h.StyleFunc, Role: core.RoleHeader, TestID: h.TestID, OnLayout: h.OnLayout, Tooltip: h.Tooltip,
		AccessibilityLevel: func() int { return level }, Children: h.Children})
}

// AccordionTrigger is the button in an AccordionHeader that expands and
// collapses its item, reporting the accordion's next Value. Style.Expanded
// styles it while open.
type AccordionTrigger struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	Label     string
	Hint      string
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (t AccordionTrigger) Render(cx *core.Scope) core.Node {
	item := accordionItemKey.Use(cx)
	if item == nil {
		item = &accordionItem{open: func() bool { return false }, disabled: func() bool { return false }, toggle: func(core.PressEvent) {}}
	}
	v := core.View{Ref: refOr(t.Ref), Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, Role: core.RoleButton, Label: t.Label, Hint: t.Hint, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip,
		Disabled: item.disabled, Expanded: item.open, ShowsExpanded: true, OnPress: func(e core.PressEvent) { item.toggle(e) }, Children: t.Children}
	return t.apply(t.Ref, joinRoving(cx, item.roving, nil, v, RovingItem{KeepFocusable: true}))
}

// AccordionPanel is the content of an AccordionItem, shown while it is
// open: a region for assistive technology, hidden from it while closed.
type AccordionPanel struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Reveal opens and closes it with a clipped height that springs: the
	// panel is in the layout while closed, zero high, so a gap before it
	// stays and what follows moves with it. Its content comes into the
	// tree first and goes in a view of its own, so the spring takes longer
	// the taller it is, and the panel's padding and borders belong on a
	// view of the content. With reduced motion it comes and goes at once.
	Reveal bool
	// KeepMounted keeps the content in the tree while closed, out of
	// sight, of the focus and of assistive technology: a video keeps its
	// place. Without it the content leaves as the panel closes and comes
	// back as it was.
	KeepMounted func() bool
	// StartingStyle styles the panel in its first frame open and
	// EndingStyle as it closes, where it stays until that style's
	// transition ends, as Popover's do: a transition in its style plays
	// its opening and closing, a height one with OnContentSize. Without
	// an ending part, or while the user asks for less motion, it hides at
	// once. A revealed panel takes none.
	StartingClass string
	StartingStyle core.Style
	EndingClass   string
	EndingStyle   core.Style
	// OnContentSize receives the size the content lays out at, as it
	// changes, open or closing, for a height to spring to: the content
	// goes in a view of its own, which the panel's padding and gap are
	// then around, not between its children.
	OnContentSize func(core.Size)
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

// Render implements core.Node.
func (p AccordionPanel) Render(cx *core.Scope) core.Node {
	open := func() bool { return false }
	if item := accordionItemKey.Use(cx); item != nil {
		open = item.open
	}
	v := disclosurePanel(cx, p, open)
	v.Role, v.Label = core.RoleRegion, p.Label
	return p.apply(p.Ref, v)
}
