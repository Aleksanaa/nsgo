package base

import (
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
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

// disclosurePanel is the view of p, an AccordionPanel's or a
// CollapsiblePanel's fields, following open. Revealed, it springs its
// height; otherwise it is shown while open and while its ending part's
// transition runs. Its content is in the tree as long, or always with
// KeepMounted.
func disclosurePanel(cx *core.Scope, p AccordionPanel, open func() bool) core.View {
	held := core.NewHolder(cx, func(*core.Scope) core.Node { return core.Group(p.Children) })
	kept := func() bool { return is(p.KeepMounted) }
	measure := func(core.Bounds) {}
	var shown, mounted func() bool
	var class func() string
	var style func(func() core.Style) func() core.Style
	var transitionEnd func()
	if p.Reveal {
		var measured func(core.Bounds)
		shown, mounted, measured = reveal(cx, open, kept)
		measure = measured
		style = func(fn func() core.Style) func() core.Style {
			return func() core.Style {
				var s core.Style
				if fn != nil {
					s = fn()
				}
				s.Overflow = core.Hidden
				if !shown() {
					s.Height = core.Pt(0)
					if !mounted() {
						s.Visibility = core.VisibilityHidden
					}
				}
				return s
			}
		}
	} else {
		motion := newMotion(cx, open, true, parts.Part{Class: p.StartingClass, Style: p.StartingStyle}, parts.Part{Class: p.EndingClass, Style: p.EndingStyle})
		shown, mounted, class, transitionEnd = motion.shown.Get, motion.shown.Get, motion.class, motion.transitionEnd
		style = func(fn func() core.Style) func() core.Style {
			return motion.style(func() core.Style {
				var s core.Style
				if fn != nil {
					s = fn()
				}
				if !shown() {
					s.Display = core.DisplayNone
				}
				return s
			})
		}
	}
	content := func(*core.Scope) core.Node { return held.Place() }
	if p.Reveal || p.OnContentSize != nil {
		content = func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexShrink: core.NoShrink}, OnLayout: func(b core.Bounds) {
				measure(b)
				if p.OnContentSize != nil {
					p.OnContentSize(b.Size)
				}
			}, Children: []core.Node{held.Place()}}
		}
	}
	return core.View{Class: p.Class, ClassFunc: class, Style: p.Style, StyleFunc: style(p.StyleFunc), OnTransitionEnd: transitionEnd,
		TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip,
		AccessibilityElementsHidden: func() bool { return !open() },
		Children:                    []core.Node{core.Show{When: func() bool { return mounted() || kept() }, Then: content}}}
}

// reveal follows open for a revealed panel: whether it shows open, whether
// its content is in the tree, and what the content's layout reports to.
// Opening puts the content in first and opens the panel once it is
// measured, springing for as long as its height takes; closing springs as
// long and takes the content out after. Content kept in the tree is
// measured already. With reduced motion it comes and goes at once.
func reveal(cx *core.Scope, open, kept func() bool) (shown, mounted func() bool, measured func(core.Bounds)) {
	now := core.Untracked(cx, open)
	isShown, isMounted := core.NewSignal(cx, now), core.NewSignal(cx, now)
	env := cx.Env()
	var height core.Points
	// waiting is an opening the content's first layout is to finish.
	waiting := false
	var stop func() bool
	animated := func() bool { return !env.ReduceMotion() }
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
			case on && !isMounted.Get() && !kept() && animated():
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
