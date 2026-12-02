package base

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// revealResponse is gpui-component's critically damped reveal spring's response.
const revealResponse = 180 * time.Millisecond

// revealTransition springs the frames a reveal moves, critically damped,
// as a height should not overshoot.
var revealTransition = core.LayoutTransition{Curve: core.LayoutSpring, Response: revealResponse, DampingRatio: 1}

// revealSpringFor returns the reveal spring for height: revealResponse, slower for a taller height as it travels further, up to twice as long.
func revealSpringFor(height core.Points) core.LayoutTransition {
	tr := revealTransition
	tr.Response = min(revealResponse+time.Duration(height)*time.Millisecond/6, 2*revealResponse)
	return tr
}

// Collapsible is a region whose Content expands and collapses: a "show
// more", a section of settings. Its children show either way, among them
// its trigger: a CollapsibleTrigger, or the app's that flips Open (a
// Button with Expanded). Content is made the first time it opens and
// kept while closed, out of layout and hidden from assistive technology,
// so what is inside keeps its state, after the children; a
// CollapsiblePanel among them is content where it stands instead.
type Collapsible struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Open makes it controlled, and DefaultOpen starts it open otherwise.
	// OnOpenChange receives each request of its CollapsibleTrigger to
	// open or close it, as a popup's does: ReasonTriggerPress.
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, reason Reason)
	// Disabled stops its CollapsibleTrigger.
	Disabled func() bool
	// Reveal opens and closes it with a clipped height that springs, in a
	// region that is there while closed too, zero high, so a gap of the
	// collapsible's comes before it, and what follows moves with it. The
	// content comes into the tree first, so the spring takes longer the
	// taller it is, and stays until the region has closed. With reduced
	// motion it comes and goes at once. Read as it is made.
	Reveal    func() bool
	Content   core.Node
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
	openFn := c.Open
	var own *core.Signal[bool]
	if openFn == nil {
		own = core.NewSignal(cx, c.DefaultOpen)
		openFn = own.Get
	}
	opened := core.NewMemo(cx, func() bool { return openFn() })
	collapsibleKey.Provide(cx, &collapsibleContext{open: opened.Get, disabled: func() bool { return is(c.Disabled) },
		toggle: func() {
			next := !core.Untracked(cx, opened.Get)
			if own != nil {
				own.Set(next)
			}
			if c.OnOpenChange != nil {
				c.OnOpenChange(next, ReasonTriggerPress)
			}
		}})
	var content core.Node
	switch {
	case c.Content == nil:
	case core.Untracked(cx, func() bool { return is(c.Reveal) }):
		held := core.NewHolder(cx, func(*core.Scope) core.Node { return c.Content })
		shown, mounted, measured := c.reveal(cx, opened.Get)
		content = core.View{Style: core.Style{Overflow: core.Hidden},
			StyleFunc: func() core.Style {
				if shown() {
					return core.Style{}
				}
				return core.Style{Height: core.Pt(0)}
			},
			Children: []core.Node{core.Show{When: mounted, Then: func(*core.Scope) core.Node {
				return core.View{OnLayout: measured, Children: []core.Node{held.Place()}}
			}}}}
	default:
		made := false
		content = core.Show{When: func() bool { made = made || opened.Get(); return made }, Then: func(*core.Scope) core.Node {
			return core.View{
				StyleFunc: func() core.Style {
					if opened.Get() {
						return core.Style{}
					}
					return core.Style{Display: core.DisplayNone}
				},
				Children: []core.Node{c.Content}}
		}}
	}
	children := c.Children
	if content != nil {
		children = append(slices.Clip(children), content)
	}
	return c.apply(c.Ref, core.View{Class: c.Class, Style: c.Style, StyleFunc: c.StyleFunc, TestID: c.TestID, OnLayout: c.OnLayout, Tooltip: c.Tooltip,
		Children: children})
}

// collapsibleContext is what a CollapsibleTrigger and a CollapsiblePanel
// find of their Collapsible.
type collapsibleContext struct {
	open, disabled func() bool
	toggle         func()
}

var collapsibleKey = core.NewKey[*collapsibleContext]("base.collapsible", nil)

// usedCollapsible is the Collapsible around cx, or one that stays closed.
func usedCollapsible(cx *core.Scope) *collapsibleContext {
	if c := collapsibleKey.Use(cx); c != nil {
		return c
	}
	return &collapsibleContext{open: func() bool { return false }, disabled: func() bool { return false }, toggle: func() {}}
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
		Disabled: c.disabled, Expanded: c.open, ShowsExpanded: true, OnPress: func(core.PressEvent) { c.toggle() }, Children: t.Children})
}

// CollapsiblePanel is the content of a Collapsible where it stands among
// its children, shown while it is open and hidden from assistive
// technology while closed, as an AccordionPanel is.
type CollapsiblePanel struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Reveal, KeepMounted, the starting and ending parts and
	// OnContentSize are an AccordionPanel's.
	Reveal        func() bool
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

// reveal follows open for Reveal's region: whether the region shows open,
// whether the content is in the tree, and what the content's layout
// reports to. Opening puts the content in first and opens the region once
// it is measured, springing for as long as its height takes; closing
// springs as long and takes the content out after.
func (c Collapsible) reveal(cx *core.Scope, open func() bool) (shown, mounted func() bool, measured func(core.Bounds)) {
	now := core.Untracked(cx, open)
	isShown, isMounted := core.NewSignal(cx, now), core.NewSignal(cx, now)
	env := cx.Env()
	var height core.Points
	// waiting is an opening the content's first layout is to finish.
	waiting := false
	var stop func() bool
	animated := func() bool { return is(c.Reveal) && !env.ReduceMotion() }
	show := func(on bool) {
		if animated() {
			spring := revealSpringFor(height)
			cx.AnimateLayout(core.LayoutAnimation{Update: &spring})
		}
		isShown.Set(on)
	}
	cx.Effect(func() {
		on := open()
		cx.Untrack(func() {
			if on == (isShown.Get() || waiting) {
				return
			}
			if stop != nil {
				stop()
				stop = nil
			}
			waiting = false
			switch {
			case on && !isMounted.Get() && animated():
				waiting = true
				isMounted.Set(true)
			case on:
				isMounted.Set(true)
				show(true)
			case animated():
				show(false)
				spring := revealSpringFor(height)
				stop = cx.AfterFunc(spring.End(), func() { isMounted.Set(false) })
			default:
				show(false)
				isMounted.Set(false)
			}
		})
	})
	measured = func(b core.Bounds) {
		height = b.Size.Height
		if waiting {
			waiting = false
			show(true)
		}
	}
	return isShown.Get, isMounted.Get, measured
}

// followOpen follows open for a region whose content comes and goes,
// revealed while reveal holds and motion is not reduced: each change
// animates the commit that makes it, and what it returns says whether the
// content is in the tree, turning off with open, or once a closing reveal
// has had its time, as the platform runs it and reports no end.
func followOpen(cx *core.Scope, open, reveal func() bool) func() bool {
	shown := core.Untracked(cx, open)
	mounted := core.NewSignal(cx, shown)
	env := cx.Env()
	var stop func() bool
	cx.Effect(func() {
		now := open()
		cx.Untrack(func() {
			if now == shown {
				return
			}
			shown = now
			if stop != nil {
				stop()
				stop = nil
			}
			animated := is(reveal) && !env.ReduceMotion()
			if animated {
				cx.AnimateLayout(core.LayoutAnimation{Update: &revealTransition})
			}
			if now || !animated {
				mounted.Set(now)
				return
			}
			stop = cx.AfterFunc(revealTransition.End(), func() { mounted.Set(false) })
		})
	})
	return mounted.Get
}
