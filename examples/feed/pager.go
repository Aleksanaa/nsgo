package main

import (
	"math"
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

func swipesByPan(cx *core.Scope) bool {
	os := cx.Env().OS()
	return os == core.OSIOS || os == core.OSAndroid
}

var (
	swipeActivation = core.PanActivation{ActiveOffsetX: 11, FailOffsetY: 16}
	// pageSpring is critically damped (zeta ~= 1.0, ~305ms).
	pageSpring = core.SpringConfig{Stiffness: 420, Damping: 41}
)

const (
	swipeFlickVelocity = 320.0
	swipeFlickMinDrag  = 16.0
	swipeMaxVelocity   = 3200.0
)

func pageSlideTarget(from, current, velocity, width float64, count int, cancelled bool) int {
	if count <= 1 || width <= 0 {
		return 0
	}
	if cancelled {
		return max(0, min(int(math.Round(-current/width)), count-1))
	}
	start := max(0, min(int(math.Round(-from/width)), count-1))
	to := -(current + velocity*0.22) / width
	i := int(math.Round(to))
	if i == start {
		if velocity <= -swipeFlickVelocity && current <= from-swipeFlickMinDrag {
			i = start + 1
		} else if velocity >= swipeFlickVelocity && current >= from+swipeFlickMinDrag {
			i = start - 1
		}
	}
	i = max(start-1, min(i, start+1))
	return max(0, min(i, count-1))
}

// pageSlide moves count side-by-side pages on the platform frame clock.
// On touch platforms it binds PanValues with edge resistance and settles with
// a velocity-preserving spring; elsewhere it uses a paged horizontal Scroll
// whose OffsetValues drive the same animated offset.
type pageSlide struct {
	cx     *core.Scope
	byPan  bool
	width  *core.Signal[core.Points]
	count  int
	value  *core.AnimatedValue
	offset core.AnimatedNode
	shift  *core.Memo[core.AnimatedNode]
	run    *core.AnimationRun
	from   float64
	spring core.SpringConfig
}

func newPageSlide(cx *core.Scope, width *core.Signal[core.Points], count int) *pageSlide {
	s := &pageSlide{
		cx:     cx,
		byPan:  swipesByPan(cx),
		width:  width,
		count:  count,
		value:  core.NewAnimatedValue(cx, 0),
		spring: pageSpring,
	}
	s.offset = s.value
	if s.byPan {
		s.offset = core.Mul(s.value, core.Constant(-1))
	}
	s.shift = core.NewMemoFunc(cx, func() core.AnimatedNode {
		w := float64(width.Get())
		if !s.byPan || w <= 0 {
			return nil
		}
		return core.Resist(s.value, -float64(count-1)*w, 0, w)
	}, func(_, _ core.AnimatedNode) bool { return false })
	return s
}

func (s *pageSlide) row(pages []core.Node, settle func(int)) core.View {
	v := core.View{
		Style:    core.Style{Direction: core.Row, Height: core.Pct(100)},
		Children: pages,
	}
	if s.byPan {
		v.StyleFunc = func() core.Style {
			if n := s.shift.Get(); n != nil {
				return core.Style{Animated: &core.AnimatedStyle{TranslateX: n}}
			}
			return core.Style{}
		}
		v.PanValues = core.AnimatedXY{X: s.value}
		v.PanActivation = swipeActivation
		v.OnPan = func(e core.PanEvent) {
			w := float64(s.width.GetUntracked())
			if w <= 0 {
				return
			}
			switch e.Phase {
			case core.GestureBegan:
				s.from = float64(e.Values.X - e.Translation.X)
			case core.GestureEnded, core.GestureCancelled:
				cancelled := e.Phase == core.GestureCancelled
				vx := float64(e.Velocity.X)
				i := pageSlideTarget(s.from, float64(e.Values.X), vx, w, s.count, cancelled)
				sp := s.spring
				if !cancelled {
					sp.Velocity = max(-swipeMaxVelocity, min(vx, swipeMaxVelocity))
				}
				s.slide(i, &sp)
				settle(i)
			}
		}
	}
	return v
}

func (s *pageSlide) show(ref *core.Ref, i int, animated bool) {
	animate := animated && !core.Untracked(s.cx, s.cx.Env().ReduceMotion)
	w := s.width.GetUntracked()
	if !s.byPan {
		ref.ScrollTo(core.Point{X: core.Points(i) * w}, animate)
		return
	}
	if !animate {
		s.slide(i, nil)
		return
	}
	s.slide(i, &s.spring)
}

func (s *pageSlide) slide(i int, spring *core.SpringConfig) {
	if s.run != nil {
		s.run.Stop()
		s.run = nil
	}
	to := -float64(i) * float64(s.width.GetUntracked())
	if spring == nil {
		s.value.Set(to)
		return
	}
	s.run = s.cx.StartAnimation(core.Spring(s.value, to, *spring), nil)
}

func (s *pageSlide) scroll() core.AnimatedXY {
	if s.byPan {
		return core.AnimatedXY{}
	}
	return core.AnimatedXY{X: s.value}
}

// tabPager renders a Material 3 tab strip over horizontally swipable pages
// whose indicator glides directly with the page offset on the frame clock.
func (a *App) tabPager(cx *core.Scope, idPrefix string, titles []string, selected *core.Signal[int], page func(*core.Scope, int) core.Node) core.Node {
	width := core.NewSignal(cx, core.Points(0))
	pos := core.NewSignal(cx, float32(selected.GetUntracked()))
	slide := newPageSlide(cx, width, len(titles))
	tabRefs := make([]*core.Ref, len(titles))
	for i := range tabRefs {
		tabRefs[i] = new(core.Ref)
	}

	var scrollerRef core.Ref
	shown, glide := -1, -1
	jump := func(i int, animated bool) {
		animate := animated && !core.Untracked(cx, cx.Env().ReduceMotion)
		shown = i
		if animate {
			glide = i
		} else {
			glide = -1
		}
		slide.show(&scrollerRef, i, animate)
		pos.Set(float32(i))
	}

	cx.Effect(func() {
		i := selected.Get()
		if i != shown && width.GetUntracked() > 0 {
			jump(i, true)
		}
	})

	// Tab strip with live-interpolated indicator.
	centers := make([]core.Points, len(titles))
	laid := core.NewSignal(cx, 0)
	tabs := make([]core.Node, len(titles), len(titles)+1)
	for i, title := range titles {
		tabView := core.View{
			Ref:    tabRefs[i],
			TestID: idPrefix + "-tab-" + strconv.Itoa(i),
			Role:   core.RoleTab,
			Label:  title,
			Style: core.Style{
				Height:         core.Pct(100),
				Padding:        core.Symmetric(0, 16),
				JustifyContent: core.JustifyCenter,
				AlignItems:     core.AlignCenter,
				Overflow:       core.Hidden,
			},
			OnLayout: func(b core.Bounds) {
				if c := b.Origin.X + b.Size.Width/2; absPoints(c-centers[i]) >= 0.5 {
					centers[i] = c
					laid.Set(laid.GetUntracked() + 1)
				}
			},
			OnPress: func(core.PressEvent) {
				selected.Set(i)
				tabRefs[i].Reveal(core.RevealOptions{})
			},
			Children: []core.Node{
				core.Text{
					Content:  title,
					MaxLines: 1,
					Style:    textStyle(textSecondary, 500),
					ClassFunc: func() string {
						if abs32(pos.Get()-float32(i)) < 0.5 {
							return "text-primary"
						}
						return "text-on-surface-variant"
					},
				},
			},
		}
		tabs[i] = pressable(tabView, a.hoverable)
	}

	const indicatorW = 32
	indicatorX := core.NewMemoFunc(cx, func() core.AnimatedNode {
		laid.Get()
		w := float64(width.Get())
		if len(centers) < 2 || w <= 0 {
			return nil
		}
		in, out := make([]float64, len(centers)), make([]float64, len(centers))
		for i, c := range centers {
			in[i], out[i] = float64(i)*w, float64(c-indicatorW/2)
		}
		return core.Interpolate(slide.offset, core.Interpolation{
			Input:       in,
			Output:      out,
			Extrapolate: core.ExtrapolateClamp,
		})
	}, func(_, _ core.AnimatedNode) bool { return false })

	tabs = append(tabs, core.View{
		PointerEvents: core.PointerEventsNone,
		Class:         "bg-primary",
		Style: core.Style{
			Position:    core.Absolute,
			Bottom:      core.Pt(0),
			Left:        core.Pt(0),
			Width:       core.Pt(indicatorW),
			Height:      core.Pt(3),
			CornerRadii: core.Corners{TopLeft: 3, TopRight: 3},
		},
		StyleFunc: func() core.Style {
			if m := indicatorX.Get(); m != nil {
				return core.Style{Animated: &core.AnimatedStyle{TranslateX: m}}
			}
			return core.Style{Left: core.Pt(centers[0] - indicatorW/2)}
		},
	})

	strip := column(core.Style{FlexShrink: core.NoShrink}, "bg-background",
		core.Scroll{
			Horizontal:    true,
			HideIndicator: true,
			Style:         core.Style{Height: core.Pt(44)},
			Children: []core.Node{
				row(core.Style{Height: core.Pct(100), Padding: core.Symmetric(0, 8)}, "", tabs...),
			},
		},
		core.View{Style: core.Style{Height: core.Pt(1)}, Class: "bg-outline-variant"},
	)

	// Side-by-side pages, built lazily when shown or adjacent.
	hasWidth := core.NewMemo(cx, func() bool { return width.Get() > 0 })
	pages := make([]core.Node, len(titles))
	for i := range pages {
		built := false
		pages[i] = core.View{
			StyleFunc: func() core.Style {
				return core.Style{Width: core.Pt(width.Get()), Height: core.Pct(100), Overflow: core.Hidden}
			},
			Children: []core.Node{core.Show{
				When: func() bool {
					d := selected.Get() - i
					built = built || (hasWidth.Get() && d >= -1 && d <= 1)
					return built
				},
				Then: func(cx *core.Scope) core.Node { return page(cx, i) },
			}},
		}
	}

	pageRow := slide.row(pages, func(i int) {
		shown = i
		selected.Set(i)
		pos.Set(float32(i))
		tabRefs[i].Reveal(core.RevealOptions{})
	})

	pager := core.Scroll{
		TestID:        idPrefix + "-pager",
		Horizontal:    true,
		HideIndicator: true,
		Ref:           &scrollerRef,
		Behavior:      core.ScrollBehavior{Paging: true, NoScroll: slide.byPan},
		OffsetValues:  slide.scroll(),
		Style:         fill.Merge(core.Style{Direction: core.Row}),
		OnLayout: func(b core.Bounds) {
			if w := b.Size.Width; w > 0 && absPoints(w-width.GetUntracked()) >= 0.5 {
				width.Set(w)
				jump(selected.GetUntracked(), false)
			}
		},
		OnScrollDragStart: func(core.ScrollEvent) { glide = -1 },
		OnScroll: func(e core.ScrollEvent) {
			if slide.byPan || e.Stale || e.Size.Width == 0 {
				return
			}
			p := e.Offset.X / e.Size.Width
			pos.Set(float32(p))
			if glide >= 0 {
				if d := p - core.Points(glide); d > -0.01 && d < 0.01 {
					glide = -1
				}
				return
			}
			if i := int(p + 0.5); i >= 0 && i < len(titles) && i != shown {
				shown = i
				selected.Set(i)
				tabRefs[i].Reveal(core.RevealOptions{})
			}
		},
		Children: []core.Node{pageRow},
	}

	return column(fill, "", strip, pager)
}
