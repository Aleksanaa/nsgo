package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

const (
	sheetEnterDuration = 280 * time.Millisecond
	sheetExitDuration  = 200 * time.Millisecond
)

// adaptiveSheet presents a Material 3 modal sheet using core.Presence{Wait: true}:
//   - Compact windows: slides up from the bottom with interactive drag-to-dismiss
//     and live scrim fade via core.Interpolate.
//   - Wide windows: fades and scales in as a centered rounded dialog.
func (a *App) adaptiveSheet(open func() bool, onClose func(), content func(*core.Scope) core.Node) core.Node {
	return core.Presence{
		When: open,
		Wait: true,
		Then: func(cx *core.Scope) core.Node {
			wide := a.wide()
			reduced := core.Untracked(cx, cx.Env().ReduceMotion)
			entered := core.NewSignal(cx, reduced)
			if !reduced {
				cx.RequestAnimationFrame(func(time.Time) { entered.Set(true) })
			}
			var finishExit func()
			cx.OnExit(func(done func()) {
				if reduced {
					done()
					return
				}
				finishExit = done
				// Fallback timer ensures exit finishes even in headless tests
				// where native transition-end callbacks are not emitted.
				cx.AfterFunc(sheetExitDuration+30*time.Millisecond, func() {
					if finishExit != nil {
						fn := finishExit
						finishExit = nil
						fn()
					}
				})
			})
			doneExit := func() {
				if finishExit != nil {
					fn := finishExit
					finishExit = nil
					fn()
				}
			}
			motion := func(props core.TransitionProperty) core.Transition {
				tr := core.Transition{Properties: props, Duration: sheetEnterDuration, Easing: core.EaseOut}
				if !cx.Present() {
					tr.Duration, tr.Easing = sheetExitDuration, core.EaseInOut
				}
				return tr
			}
			close := func() {
				if core.Untracked(cx, cx.Present) {
					onClose()
				}
			}

			if wide {
				backdrop := core.View{
					TestID:  "sheet-backdrop",
					Style:   fillAbs.Merge(core.Style{Background: core.RGBA(0, 0.36)}),
					NoFocus: true,
					OnPress: func(core.PressEvent) { close() },
					StyleFunc: func() core.Style {
						var opacity float32
						if entered.Get() && cx.Present() {
							opacity = 1
						}
						return core.Style{Opacity: core.Alpha(opacity), Transition: motion(core.TransitionOpacity)}
					},
				}
				dialog := core.View{
					TestID:  "sheet-surface",
					Role:    core.RoleDialog,
					NoFocus: true,
					Class:   "bg-surface-container-low",
					OnPress: func(core.PressEvent) {},
					Style: core.Style{
						Width:        core.Pt(dialogWidth),
						MaxWidth:     core.Pct(90),
						MaxHeight:    core.Pct(85),
						CornerRadius: 28,
						Overflow:     core.Hidden,
						Padding:      core.All(24),
						Gap:          14,
						Shadows: []core.BoxShadow{
							{Offset: core.Point{Y: 12}, Blur: 32, Color: core.RGBA(0, 0.2)},
						},
					},
					StyleFunc: func() core.Style {
						st := core.Style{Transition: motion(core.TransitionOpacity | core.TransitionTransform)}
						if entered.Get() && cx.Present() {
							st.Opacity = core.Alpha(1)
							st.Transform.Scale = 1
						} else {
							st.Opacity = core.Alpha(0)
							st.Transform.Scale = 0.94
							if !cx.Present() {
								st.PointerEvents = core.PointerEventsNone
							}
						}
						return st
					},
					OnTransitionEnd: doneExit,
					Children:        []core.Node{content(cx)},
				}
				return core.Overlay{
					Style: core.Style{
						Position:       core.Absolute,
						Top:            core.Pt(0),
						Left:           core.Pt(0),
						Width:          core.Pct(100),
						Height:         core.Pct(100),
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
					},
					PointerEvents: core.PointerEventsBoxNone,
					OnCancel:      close,
					Children:      []core.Node{backdrop, dialog},
				}
			}

			// Compact bottom sheet with interactive drag-to-dismiss.
			var height core.Points
			drag := core.NewAnimatedValue(cx, 0)
			down := core.Interpolate(drag, core.Interpolation{
				Input:            []float64{0, 1},
				Output:           []float64{0, 1},
				ExtrapolateRight: core.ExtrapolateExtend,
			})
			extent := core.NewAnimatedValue(cx, 1)
			scrim := core.Interpolate(core.Div(down, extent), core.Interpolation{
				Input:  []float64{0, 1},
				Output: []float64{1, 0},
			})

			backdrop := core.View{
				TestID:  "sheet-backdrop",
				Style:   fillAbs,
				NoFocus: true,
				OnPress: func(core.PressEvent) { close() },
				StyleFunc: func() core.Style {
					var opacity float32
					if entered.Get() && cx.Present() {
						opacity = 1
					}
					return core.Style{Opacity: core.Alpha(opacity), Transition: motion(core.TransitionOpacity)}
				},
				Children: []core.Node{
					core.View{
						PointerEvents: core.PointerEventsNone,
						Style: fillAbs.Merge(core.Style{
							Background: core.RGBA(0, 0.36),
							Animated:   &core.AnimatedStyle{Opacity: scrim},
						}),
					},
				},
			}

			handle := core.View{
				Style: core.Style{AlignItems: core.AlignCenter, Padding: core.Edges{Top: 10, Bottom: 6}},
				Children: []core.Node{
					core.View{
						Class: "bg-outline-variant",
						Style: core.Style{Width: core.Pt(36), Height: core.Pt(4), CornerRadius: 2},
					},
				},
			}

			panel := core.View{
				TestID:           "sheet-surface",
				Role:             core.RoleDialog,
				NoFocus:          true,
				Class:            "bg-surface-container-low",
				OnPress:          func(core.PressEvent) {},
				PanActivation:    core.PanActivation{ActiveOffsetY: 8, FailOffsetX: 12},
				PanScrollHandoff: true,
				PanValues:        core.AnimatedXY{Y: drag},
				OnPan: func(e core.PanEvent) {
					switch e.Phase {
					case core.GestureEnded, core.GestureCancelled:
						if e.Phase == core.GestureEnded && e.Values.Y > 0 && (e.Values.Y >= 0.3*height || e.Velocity.Y >= 800) {
							close()
							return
						}
						if reduced {
							drag.Set(0)
						} else {
							cx.StartAnimation(core.Timing(drag, 0, core.TimingConfig{
								Duration: sheetExitDuration,
								Easing:   core.BezierEasing(core.EaseOut),
							}), nil)
						}
					}
				},
				Style: core.Style{
					CornerRadii: core.Corners{TopLeft: 28, TopRight: 28},
					Padding:     core.Edges{Left: 24, Right: 24, Bottom: 20},
					PaddingEnv:  core.EnvEdges{Bottom: core.EnvSafeArea},
					Gap:         12,
					Animated:    &core.AnimatedStyle{TranslateY: down},
				},
				Children: []core.Node{handle, content(cx)},
			}

			surface := core.View{
				Style: core.Style{Position: core.Absolute, Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)},
				StyleFunc: func() core.Style {
					st := core.Style{Transition: motion(core.TransitionTransform)}
					if !entered.Get() || !cx.Present() {
						st.Transform.TranslateYPercent = 100
					}
					if !cx.Present() {
						st.PointerEvents = core.PointerEventsNone
					}
					return st
				},
				OnTransitionEnd: doneExit,
				OnLayout: func(b core.Bounds) {
					if h := max(b.Size.Height, 1); height != h {
						height = h
						extent.Set(float64(h))
					}
				},
				Children: []core.Node{panel},
			}

			return core.Overlay{
				Style: core.Style{
					Position: core.Absolute,
					Top:      core.Pt(0),
					Left:     core.Pt(0),
					Width:    core.Pct(100),
					Height:   core.Pct(100),
				},
				PointerEvents: core.PointerEventsBoxNone,
				OnCancel:      close,
				Children:      []core.Node{backdrop, surface},
			}
		},
	}
}
