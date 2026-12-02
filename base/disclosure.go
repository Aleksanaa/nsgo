package base

import (
	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// disclosurePanel is the view of p, an AccordionPanel's or a
// CollapsiblePanel's fields, following open: shown while open and while
// its ending part's transition runs, its content in the tree as long, or
// always with KeepMounted.
func disclosurePanel(cx *core.Scope, p AccordionPanel, open func() bool) core.View {
	starting, ending := parts.Part{Class: p.StartingClass, Style: p.StartingStyle}, parts.Part{Class: p.EndingClass, Style: p.EndingStyle}
	if core.Untracked(cx, func() bool { return is(p.Reveal) }) {
		starting, ending = parts.Part{}, parts.Part{}
	}
	motion := newMotion(cx, open, true, starting, ending)
	mounted := followOpen(cx, open, p.Reveal)
	held := core.NewHolder(cx, func(*core.Scope) core.Node { return core.Group(p.Children) })
	content := func(*core.Scope) core.Node { return held.Place() }
	if p.OnContentSize != nil {
		content = func(*core.Scope) core.Node {
			return core.View{Style: core.Style{FlexShrink: core.NoShrink}, OnLayout: func(b core.Bounds) { p.OnContentSize(b.Size) },
				Children: []core.Node{held.Place()}}
		}
	}
	style := func() core.Style {
		var s core.Style
		if p.StyleFunc != nil {
			s = p.StyleFunc()
		}
		switch {
		case !is(p.Reveal):
			if !motion.shown.Get() {
				s.Display = core.DisplayNone
			}
		default:
			s.Overflow = core.Hidden
			if !open() {
				s.Height = core.Pt(0)
				if !mounted() {
					s.Visibility = core.VisibilityHidden
				}
			}
		}
		return s
	}
	return core.View{Class: p.Class, ClassFunc: motion.class, Style: p.Style, StyleFunc: motion.style(style), OnTransitionEnd: motion.transitionEnd,
		TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip,
		AccessibilityElementsHidden: func() bool { return !open() },
		Children:                    []core.Node{core.Show{When: func() bool { return mounted() || motion.shown.Get() || is(p.KeepMounted) }, Then: content}}}
}
