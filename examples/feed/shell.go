package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

const (
	navBarHeight       core.Points = 64
	navIndicatorHeight core.Points = 32
)

func (a *App) fadeMotion() core.Transition {
	if a.cx.Env().ReduceMotion() {
		return core.Transition{}
	}
	return fadeThrough
}

type destination struct {
	id      string
	title   string
	icon    *core.SVG
	content func(*core.Scope) core.Node
}

// shell renders the top-level destinations with Material 3 fade-through
// transitions (opacity + 0.96 -> 1.0 scale) and an adaptive bottom bar on
// compact windows.
func (a *App) shell(cx *core.Scope, dests []destination) core.Node {
	sections := make([]core.Node, len(dests))
	for i, d := range dests {
		seen := i == a.tab.GetUntracked()
		on := func() bool { return a.tab.Get() == i }
		// Park faded-out destinations offscreen after their transition ends so
		// horizontal drags in the active tab never hit a hidden sibling.
		away := core.NewSignal(cx, !seen)
		var stopPark func() bool
		cancelPark := func() {
			if stopPark != nil {
				stopPark()
				stopPark = nil
			}
		}
		cx.Effect(func() {
			active := on()
			reduced := cx.Env().ReduceMotion()
			cancelPark()
			if active {
				seen = true
				away.Set(false)
				return
			}
			if !seen || reduced {
				away.Set(true)
				return
			}
			// Fallback timer parks the destination even if OnTransitionEnd
			// does not fire, while keeping rapid tab switches smooth.
			stopPark = cx.AfterFunc(fadeThrough.Duration+30*time.Millisecond, func() {
				stopPark = nil
				if !on() {
					away.Set(true)
				}
			})
		})
		sections[i] = core.View{
			TestID:                      "dest-" + d.id,
			AccessibilityElementsHidden: func() bool { return !on() },
			Style: core.Style{
				Position: core.Absolute,
				Top:      core.Pt(0),
				Bottom:   core.Pt(0),
			},
			StyleFunc: func() core.Style {
				var st core.Style
				if on() {
					st = core.Style{
						Opacity:    core.Alpha(1),
						Transition: a.fadeMotion(),
					}
				} else {
					st = core.Style{
						Opacity:       core.Alpha(0),
						PointerEvents: core.PointerEventsNone,
						Transform:     core.Transform{Scale: 0.96},
					}
					if !away.Get() {
						st.Transition = a.fadeMotion()
					}
				}
				if away.Get() && !on() {
					st.Left, st.Right = core.Pct(100), core.Pct(-100)
				} else {
					st.Left, st.Right = core.Pt(0), core.Pt(0)
				}
				return st
			},
			OnTransitionEnd: func() {
				if !on() {
					cancelPark()
					away.Set(true)
				}
			},
			Children: []core.Node{core.Show{
				When: func() bool { seen = seen || on(); return seen },
				Then: d.content,
			}},
		}
	}

	barItems := make([]core.Node, len(dests))
	for i, d := range dests {
		barItems[i] = a.navItem(i, d, false)
	}

	return column(fill, "bg-background",
		core.View{Style: fill.Merge(core.Style{Overflow: core.Hidden}), Children: sections},
		core.Show{
			When: func() bool { return !a.wide() },
			Then: func(*core.Scope) core.Node {
				return row(
					core.Style{
						Padding:    core.Symmetric(0, 8),
						FlexShrink: core.NoShrink,
						PaddingEnv: core.EnvEdges{Bottom: core.EnvSafeArea},
					},
					"bg-surface-container",
					core.View{
						TestID:   "bottom-nav",
						Role:     core.RoleTabList,
						Label:    "Navigation",
						Style:    core.Style{Direction: core.Row, FlexGrow: 1, Height: core.Pt(navBarHeight)},
						Children: barItems,
					},
				)
			},
		},
	)
}

// rail renders Material 3's navigation rail on medium and expanded windows.
func (a *App) rail(dests []destination) core.Node {
	items := make([]core.Node, len(dests))
	for i, d := range dests {
		items[i] = a.navItem(i, d, true)
	}
	return core.View{
		TestID: "nav-rail",
		Role:   core.RoleTabList,
		Label:  "Navigation",
		Class:  "bg-surface-container",
		Style: core.Style{
			Width:      core.Pt(railWidth),
			MinWidth:   core.Pt(railWidth),
			FlexShrink: core.NoShrink,
			Padding:    core.Edges{Top: 16},
			Gap:        12,
			AlignItems: core.AlignCenter,
			PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Left: core.EnvSafeArea, Bottom: core.EnvSafeArea},
		},
		Children: items,
	}
}

// navItem renders one destination with a pill indicator that expands from its
// horizontal center (ScaleX 0.3 -> 1) when selected.
func (a *App) navItem(i int, d destination, isRail bool) core.Node {
	top, gap := core.Points(6), core.Points(4)
	size := core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), Height: core.Pct(100)}
	if isRail {
		top, gap = 0, 4
		size = core.Style{Width: core.Pt(railWidth)}
	}
	on := func() bool { return a.tab.Get() == i }
	pill := core.View{
		Class: "bg-primary-container",
		Style: core.Style{
			Position:     core.Absolute,
			Top:          core.Pt(0),
			Left:         core.Pt(0),
			Right:        core.Pt(0),
			Bottom:       core.Pt(0),
			CornerRadius: 16,
		},
		StyleFunc: func() core.Style {
			st := core.Style{Transition: a.fadeMotion()}
			if on() {
				st.Opacity = core.Alpha(1)
				st.Transform = core.Transform{ScaleX: 1}
			} else {
				st.Opacity = core.Alpha(0)
				st.Transform = core.Transform{ScaleX: 0.3}
			}
			return st
		},
	}
	glyph := iconToggle(d.icon, 22, on, "text-on-primary-container", "text-on-surface-variant")
	return core.View{
		TestID: "nav-" + d.id,
		Role:   core.RoleTab,
		Label:  d.title,
		OnPress: func(core.PressEvent) {
			if a.size.GetUntracked() == medium {
				a.nav.Clear()
			}
			a.tab.Set(i)
		},
		Style: size.Merge(core.Style{
			Padding:    core.Edges{Top: top},
			Gap:        gap,
			AlignItems: core.AlignCenter,
			Overflow:   core.Hidden,
		}),
		Children: []core.Node{
			core.View{
				Style: core.Style{
					Width:          core.Pt(56),
					Height:         core.Pt(navIndicatorHeight),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
				},
				Children: []core.Node{pill, glyph},
			},
			core.Text{
				Content:  d.title,
				MaxLines: 1,
				Style:    textStyle(textCaption, 500),
				ClassFunc: func() string {
					if on() {
						return "text-on-surface"
					}
					return "text-on-surface-variant"
				},
			},
		},
	}
}
