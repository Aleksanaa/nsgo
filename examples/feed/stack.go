package main

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// sizeClass follows Material 3 window size classes:
//   - compact (< 600pt): bottom navigation bar; pushed pages slide over the shell.
//   - medium (600–839pt): navigation rail; pushed pages slide over the shell.
//   - expanded (>= 840pt): navigation rail + master-detail split pane.
type sizeClass int

const (
	compact sizeClass = iota
	medium
	expanded
)

func classOf(width core.Points) sizeClass {
	switch {
	case width >= 840:
		return expanded
	case width >= 600:
		return medium
	}
	return compact
}

const (
	railWidth        core.Points = 80
	desktopListWidth core.Points = 400
	pageMaxWidth     core.Points = 760
	dialogWidth      core.Points = 480

	pageMotion       = 300 * time.Millisecond
	pageEntryDelay   = 16 * time.Millisecond
	pageExitDelay    = pageMotion + 30*time.Millisecond
	nativePageMotion = 350 * time.Millisecond

	// shellShift is how far a covered layer shifts left (in percent of its
	// width) while a new page slides in over it.
	shellShift = -22
)

type routeKind int

const (
	routeNone routeKind = iota
	routePost
	routeTopic
	routeAuthor
)

type route struct {
	kind routeKind
	id   string
}

type pageLayer struct {
	id             int
	route          route
	shown, leaving *core.Signal[bool]
	view, scrim    core.Ref
}

// pageStack manages pushed pages with layered slide + parallax + scrim
// transitions (or native UINavigationController on iPhone), keeping a single
// tree across window resizes so open pages survive compact <-> expanded shifts.
type pageStack struct {
	a   *App
	cx  *core.Scope
	nav *base.Nav[route]

	layers           *core.Signal[[]*pageLayer]
	nextID           int
	shell            core.Ref
	shellScrim       core.Ref
	settling         *core.Signal[bool]
	stopSettling     func() bool
	transitioning    *core.Signal[bool]
	resumeInput      func() bool
	inputBlockedTill time.Time
}

func (a *App) newPageStack(cx *core.Scope) *pageStack {
	return &pageStack{
		a:             a,
		cx:            cx,
		nav:           base.NewNav(cx, route{}),
		layers:        core.NewSignalFunc(cx, []*pageLayer(nil), nil),
		settling:      core.NewSignal(cx, false),
		transitioning: core.NewSignal(cx, false),
	}
}

func (s *pageStack) native() bool {
	env := s.cx.Env()
	return env.OS() == core.OSIOS && env.Idiom() == core.IdiomPhone
}

func (s *pageStack) top(layers []*pageLayer, leaving func(*pageLayer) bool) (int, *pageLayer) {
	for i, layer := range slices.Backward(layers) {
		if !leaving(layer) {
			return i, layer
		}
	}
	return -1, nil
}

func (s *pageStack) Depth() int {
	if s.native() {
		return s.nav.Depth()
	}
	n := 0
	for _, l := range s.layers.Get() {
		if !l.leaving.Get() {
			n++
		}
	}
	return n
}

// Open opens a route from the list pane. In expanded split mode it replaces
// any existing detail stack instead of stacking on top of it.
func (s *pageStack) Open(r route) {
	if !s.native() && s.a.size.GetUntracked() == expanded {
		s.Clear()
	}
	s.Push(r)
}

func (s *pageStack) Push(r route) {
	if s.native() {
		s.blockInput(nativePageMotion)
		s.nav.Push(r)
		return
	}
	s.cx.Run(func() {
		s.nextID++
		reduceMotion := s.cx.Env().ReduceMotion()
		l := &pageLayer{
			id:      s.nextID,
			route:   r,
			shown:   core.NewSignal(s.cx, reduceMotion),
			leaving: core.NewSignal(s.cx, false),
		}
		s.layers.Set(append(slices.Clone(s.layers.GetUntracked()), l))
		if !reduceMotion {
			s.blockInput(pageEntryDelay + pageMotion)
			// Let the new page lay out offscreen before starting the slide.
			s.cx.AfterFunc(pageEntryDelay, func() { l.shown.Set(true) })
		}
	})
}

func (s *pageStack) Pop() bool {
	if s.native() {
		if s.nav.Depth() == 0 {
			return false
		}
		s.blockInput(nativePageMotion)
		s.nav.Pop(1)
		return true
	}
	_, l := s.top(s.layers.GetUntracked(), func(l *pageLayer) bool { return l.leaving.GetUntracked() })
	if l == nil {
		return false
	}
	s.leave(l)
	return true
}

func (s *pageStack) Clear() {
	if s.native() {
		if depth := s.nav.Depth(); depth > 0 {
			s.blockInput(nativePageMotion)
			s.nav.Pop(depth)
		}
		return
	}
	for _, l := range s.layers.GetUntracked() {
		if !l.leaving.GetUntracked() {
			s.leave(l)
		}
	}
}

func (s *pageStack) leave(l *pageLayer) {
	remove := func() {
		s.layers.Set(slices.DeleteFunc(slices.Clone(s.layers.GetUntracked()), func(x *pageLayer) bool { return x == l }))
	}
	if s.cx.Env().ReduceMotion() {
		remove()
		return
	}
	l.leaving.Set(true)
	s.blockInput(pageExitDelay)
	s.cx.Run(func() {
		s.cx.AfterFunc(pageExitDelay, remove)
	})
}

func (s *pageStack) blockInput(duration time.Duration) {
	until := s.cx.Now().Add(duration)
	if s.resumeInput != nil && !until.After(s.inputBlockedTill) {
		return
	}
	if s.resumeInput != nil {
		s.resumeInput()
	}
	s.inputBlockedTill = until
	s.transitioning.Set(true)
	s.cx.Run(func() {
		s.resumeInput = s.cx.AfterFunc(duration, func() {
			s.resumeInput = nil
			s.inputBlockedTill = time.Time{}
			s.transitioning.Set(false)
		})
	})
}

// preview returns the refs a predictive back gesture moves on Android 14+.
func (s *pageStack) preview() (moving, uncovered, scrim *core.Ref) {
	if s.native() {
		return nil, nil, nil
	}
	leaving := func(l *pageLayer) bool { return l.leaving.GetUntracked() }
	layers := s.layers.GetUntracked()
	i, top := s.top(layers, leaving)
	if top == nil {
		return nil, nil, nil
	}
	if _, below := s.top(layers[:i], leaving); below != nil {
		return &top.view, &below.view, &below.scrim
	}
	if s.a.size.GetUntracked() == expanded {
		return nil, nil, nil
	}
	return &top.view, &s.shell, &s.shellScrim
}

// dropTop removes the top layer immediately after a predictive back gesture
// has already slid it offscreen.
func (s *pageStack) dropTop() {
	_, l := s.top(s.layers.GetUntracked(), func(l *pageLayer) bool { return l.leaving.GetUntracked() })
	if l == nil {
		return
	}
	if s.stopSettling != nil {
		s.stopSettling()
		s.stopSettling = nil
	}
	s.settling.Set(true)
	s.layers.Set(slices.DeleteFunc(slices.Clone(s.layers.GetUntracked()), func(x *pageLayer) bool { return x == l }))
	s.cx.Run(func() {
		s.stopSettling = s.cx.AfterFunc(pageMotion, func() {
			s.stopSettling = nil
			s.settling.Set(false)
		})
	})
}

func (s *pageStack) motion() core.Transition {
	if s.settling.Get() || s.cx.Env().ReduceMotion() {
		return core.Transition{}
	}
	return pageTransition
}

func (s *pageStack) covers(i int) bool {
	if i < 0 && s.a.size.Get() == expanded {
		return false
	}
	top, _ := s.top(s.layers.Get(), func(l *pageLayer) bool { return l.leaving.Get() })
	return top > i
}

func pageInputSurface() core.View {
	return core.View{
		Style:                       fillAbs,
		PointerEvents:               core.PointerEventsBoxOnly,
		NoFocus:                     true,
		AccessibilityElementsHidden: func() bool { return true },
		OnPress:                     func(core.PressEvent) {},
	}
}

func (s *pageStack) inputShield() core.Node {
	return core.Show{
		When: s.transitioning.Get,
		Then: func(*core.Scope) core.Node { return pageInputSurface() },
	}
}

func (s *pageStack) view(cx *core.Scope, shell func(*core.Scope) core.Node, page func(*core.Scope, route) core.Node) core.Node {
	if s.native() {
		stack := s.nav.Stack(fill.Merge(core.Style{PointerEvents: core.PointerEventsBoxNone}), func(cx *core.Scope, r route, _ func() int) base.NavPage {
			if r.kind == routeNone {
				return base.NavPage{HeaderHidden: true, Style: core.Style{PointerEvents: core.PointerEventsBoxNone}}
			}
			return base.NavPage{
				HeaderHidden: true,
				Class:        "bg-background",
				Children:     []core.Node{pageInputSurface(), page(cx, r)},
			}
		})
		return core.Group{
			core.View{
				Class:                       "bg-background",
				Style:                       fillAbs,
				AccessibilityElementsHidden: func() bool { return s.nav.Depth() != 0 },
				StyleFunc: func() core.Style {
					if s.nav.Depth() != 0 || s.transitioning.Get() {
						return core.Style{PointerEvents: core.PointerEventsNone}
					}
					return core.Style{}
				},
				Children: []core.Node{shell(cx)},
			},
			stack,
			s.inputShield(),
		}
	}

	env := cx.Env()
	size := s.a.size
	desktop := env.Desktop()
	listWidth := core.NewSignal(cx, desktopListWidth)
	clampWidth := func(w core.Points) core.Points {
		avail := env.Window().Width - railWidth - env.SafeArea().Horizontal()
		return min(max(w, 280), max(280, avail-360))
	}
	paneW := core.NewMemo(cx, func() core.Points {
		if size.Get() != expanded {
			return 0
		}
		if desktop {
			return clampWidth(listWidth.Get())
		}
		return min(max((env.Window().Width-railWidth)*0.4, 340), 460)
	})

	listPane := core.View{
		TestID: "list-pane",
		StyleFunc: func() core.Style {
			if w := paneW.Get(); w > 0 {
				return core.Style{Width: core.Pt(w), MinWidth: core.Pt(w), FlexShrink: core.NoShrink}
			}
			return fill
		},
		Children: []core.Node{
			s.under(&s.shell, &s.shellScrim, func() bool { return s.covers(-1) }, shell(cx), nil),
		},
	}

	layers := core.Each(s.layers.Get, func(l *pageLayer) int { return l.id }, func(cx *core.Scope, item func() *pageLayer, _ func() int) core.Node {
		l := core.Untracked(cx, item)
		index := func() int { return slices.Index(s.layers.Get(), l) }
		return s.under(&l.view, &l.scrim, func() bool { return s.covers(index()) }, page(cx, l.route), func() core.Style {
			if !l.shown.Get() || l.leaving.Get() {
				return core.Style{Transform: core.Transform{TranslateXPercent: 100}}
			}
			return core.Style{}
		})
	})

	pagePane := core.View{
		TestID: "detail-pane",
		StyleFunc: func() core.Style {
			if size.Get() == expanded {
				return fill.Merge(core.Style{Overflow: core.Hidden, Borders: core.Edges{Left: 1}})
			}
			return fillAbs.Merge(core.Style{PointerEvents: core.PointerEventsBoxNone})
		},
		Class: "border-outline-variant",
		Children: []core.Node{
			core.Show{
				When: func() bool { return size.Get() == expanded && s.Depth() == 0 },
				Then: func(*core.Scope) core.Node { return emptyDetailPane() },
			},
			layers,
			s.inputShield(),
		},
	}

	if !desktop {
		return row(fill, "", listPane, pagePane)
	}
	return row(fill, "", listPane, pagePane, core.Show{
		When: func() bool { return size.Get() == expanded },
		Then: func(*core.Scope) core.Node {
			const hitWidth core.Points = 8
			var start, before core.Points
			return core.View{
				TestID:        "desktop-splitter",
				Label:         "Resize list pane",
				PointerEvents: core.PointerEventsBoxOnly,
				Class:         "hover:bg-on-surface/8",
				Style: core.Style{
					Position: core.Absolute,
					Top:      core.Pt(0),
					Bottom:   core.Pt(0),
					Width:    core.Pt(hitWidth),
					Cursor:   core.CursorColResize,
				},
				StyleFunc: func() core.Style {
					return core.Style{Left: core.Pt(paneW.Get() - hitWidth/2)}
				},
				OnPan: func(e core.PanEvent) {
					switch e.Phase {
					case core.GestureBegan:
						start, before = paneW.GetUntracked(), listWidth.GetUntracked()
					case core.GestureChanged:
						listWidth.Set(clampWidth(start + e.Translation.X))
					case core.GestureEnded:
						listWidth.Set(clampWidth(start + e.Translation.X))
					case core.GestureCancelled:
						listWidth.Set(before)
					}
				},
			}
		},
	})
}

func (s *pageStack) under(ref, scrim *core.Ref, covered func() bool, content core.Node, place func() core.Style) core.Node {
	var surface core.Node
	if place != nil {
		surface = core.Show{
			When: func() bool { return !covered() },
			Then: func(*core.Scope) core.Node { return pageInputSurface() },
		}
	}
	return core.View{
		Ref:                         ref,
		Class:                       "bg-background",
		AccessibilityElementsHidden: covered,
		Style:                       fillAbs.Merge(core.Style{Overflow: core.Hidden, AlignItems: core.AlignCenter}),
		StyleFunc: func() core.Style {
			var st core.Style
			if covered() {
				st = core.Style{
					Transform:     core.Transform{TranslateXPercent: shellShift},
					PointerEvents: core.PointerEventsNone,
				}
			} else if place != nil {
				st = place()
			}
			st.Transition = s.motion()
			return st
		},
		Children: []core.Node{
			surface,
			core.View{
				Style:    fill.Merge(core.Style{Width: core.Pct(100), MaxWidth: core.Pt(pageMaxWidth)}),
				Children: []core.Node{content},
			},
			core.View{
				Ref:   scrim,
				Class: "bg-black/10",
				Style: fillAbs.Merge(core.Style{PointerEvents: core.PointerEventsNone}),
				StyleFunc: func() core.Style {
					return core.Style{
						Opacity:    core.Alpha(shown(covered())),
						Transition: s.motion(),
					}
				},
			},
		},
	}
}

func emptyDetailPane() core.Node {
	return column(
		fillAbs.Merge(core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 12}),
		"bg-background",
		icon(lucide.Compass(), 40, "text-outline"),
		label("Select a post to read", textSecondary, 400, "text-on-surface-variant"),
	)
}
