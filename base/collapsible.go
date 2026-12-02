package base

import (
	"github.com/nsgo-dev/nsgo/core"
)

// Collapsible is a region that expands and collapses: a "show more", a
// section of settings. Its CollapsibleTrigger opens and closes it, and its
// CollapsiblePanel is the content shown while it is open; the rest of its
// children show either way.
type Collapsible struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Open makes it controlled, and DefaultOpen starts it open otherwise.
	// OnOpenChange receives each request of its CollapsibleTrigger to open
	// or close it with the trigger's press, whose Keyboard says Return or
	// Space made it.
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, press core.PressEvent)
	// Disabled stops its CollapsibleTrigger.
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
func (c Collapsible) Render(cx *core.Scope) core.Node {
	open := c.Open
	var own *core.Signal[bool]
	if open == nil {
		own = core.NewSignal(cx, c.DefaultOpen)
		open = own.Get
	}
	opened := core.NewMemo(cx, func() bool { return open() })
	collapsibleKey.Provide(cx, &collapsibleContext{open: opened.Get, disabled: func() bool { return is(c.Disabled) },
		toggle: func(e core.PressEvent) {
			next := !core.Untracked(cx, opened.Get)
			if own != nil {
				own.Set(next)
			}
			if c.OnOpenChange != nil {
				c.OnOpenChange(next, e)
			}
		}})
	return c.apply(c.Ref, core.View{Class: c.Class, Style: c.Style, StyleFunc: c.StyleFunc, TestID: c.TestID, OnLayout: c.OnLayout, Tooltip: c.Tooltip,
		Children: c.Children})
}

// collapsibleContext is what a CollapsibleTrigger and a CollapsiblePanel
// find of their Collapsible.
type collapsibleContext struct {
	open, disabled func() bool
	toggle         func(core.PressEvent)
}

var collapsibleKey = core.NewKey[*collapsibleContext]("base.collapsible", nil)

// usedCollapsible is the Collapsible around cx, or one that stays closed.
func usedCollapsible(cx *core.Scope) *collapsibleContext {
	if c := collapsibleKey.Use(cx); c != nil {
		return c
	}
	return &collapsibleContext{open: func() bool { return false }, disabled: func() bool { return false }, toggle: func(core.PressEvent) {}}
}

// CollapsibleTrigger is the button of a Collapsible that opens and closes
// it, asking with its OnOpenChange. Style.Expanded styles it while open.
type CollapsibleTrigger struct {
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
func (t CollapsibleTrigger) Render(cx *core.Scope) core.Node {
	c := usedCollapsible(cx)
	return t.apply(t.Ref, core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, Role: core.RoleButton, Label: t.Label, Hint: t.Hint, TestID: t.TestID, OnLayout: t.OnLayout, Tooltip: t.Tooltip,
		Disabled: c.disabled, Expanded: c.open, ShowsExpanded: true, OnPress: c.toggle, Children: t.Children})
}

// CollapsiblePanel is the content of a Collapsible, where it stands among
// its children: shown while it is open and hidden from assistive
// technology while closed, as an AccordionPanel is.
type CollapsiblePanel struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Reveal, KeepMounted, the starting and ending parts and
	// OnContentSize are an AccordionPanel's.
	Reveal        bool
	KeepMounted   func() bool
	StartingClass string
	StartingStyle core.Style
	EndingClass   string
	EndingStyle   core.Style
	OnContentSize func(core.Size)
	Class         string
	Style         core.Style
	StyleFunc     func() core.Style
	Children      []core.Node
	TestID        string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (p CollapsiblePanel) Render(cx *core.Scope) core.Node {
	return p.apply(p.Ref, disclosurePanel(cx, AccordionPanel{Reveal: p.Reveal, KeepMounted: p.KeepMounted,
		StartingClass: p.StartingClass, StartingStyle: p.StartingStyle, EndingClass: p.EndingClass, EndingStyle: p.EndingStyle,
		OnContentSize: p.OnContentSize, Class: p.Class, Style: p.Style, StyleFunc: p.StyleFunc, Children: p.Children,
		TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip}, usedCollapsible(cx).open))
}
