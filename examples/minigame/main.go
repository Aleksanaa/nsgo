// Command minigame is the smallest mini game worth trying on a phone: a star jumps around the screen, every tap on it scores, a round lasts 20 seconds, and the best score is kept in storage. It needs no network, so it runs on a device before the MP console lists any server domain. Build it with go tool nsgo build -target minigame_wechat examples/minigame (minigame_douyin for Douyin's), and add -run to open it in the developer tool, whose Preview gives a QR code for a phone.
package main

import (
	"math/rand/v2"
	"strconv"
	"time"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

func main() { nsgo.Run(Root, nsgo.WindowSize(390, 760)) }

const (
	// round is how long a round lasts.
	round = 20 * time.Second
	// tick is how often the clock counts down.
	tick = 100 * time.Millisecond
	// bestKey is where the best score is kept.
	bestKey = "best"
	// starSize is the star's side in points.
	starSize = 72
)

var (
	night = core.RGB(0x0f172a)
	gold  = core.RGB(0xfbbf24)
	ink   = core.RGB(0xf8fafc)
	muted = core.RGB(0x94a3b8)
)

// spot is where the star is, as percentages of the field's width and height for its top left corner.
type spot struct{ x, y float32 }

// randomSpot picks a spot that keeps the star inside the field.
func randomSpot() spot { return spot{x: rand.Float32() * 75, y: rand.Float32() * 80} }

// Root is the game: the field with the star, the score bar under it, and the start panel over both between rounds. The bar is at the bottom, inside the safe area, because WeChat keeps its capsule button over the screen's top right corner, which the safe area does not include (https://github.com/nsgo-dev/nsgo/issues/3116).
func Root(cx *core.Scope) core.Node {
	store := cx.Storage()
	best := core.NewSignal(cx, 0)
	if s, ok := store.GetItem(bestKey); ok {
		if n, err := strconv.Atoi(s); err == nil {
			best.Set(n)
		}
	}
	score := core.NewSignal(cx, 0)
	left := core.NewSignal(cx, round)
	playing := core.NewSignal(cx, false)
	played := core.NewSignal(cx, false)
	star := core.NewSignal(cx, randomSpot())

	// end is when the round ends; the clock reads the time left from it, so late ticks do not stretch the round.
	var end time.Time
	var count func()
	count = func() {
		if !playing.GetUntracked() {
			return
		}
		rest := end.Sub(cx.Now())
		if rest > 0 {
			left.Set(rest)
			cx.AfterFunc(tick, count)
			return
		}
		left.Set(0)
		playing.Set(false)
		played.Set(true)
		if s := score.GetUntracked(); s > best.GetUntracked() {
			best.Set(s)
			store.SetItem(bestKey, strconv.Itoa(s))
		}
	}
	start := func() {
		score.Set(0)
		left.Set(round)
		end = cx.Now().Add(round)
		star.Set(randomSpot())
		playing.Set(true)
		cx.AfterFunc(tick, count)
	}
	hit := func(core.PressEvent) {
		if !playing.GetUntracked() {
			return
		}
		score.Update(func(n int) int { return n + 1 })
		star.Set(randomSpot())
	}

	label := func(s core.Style) core.Style {
		return core.Style{Color: ink, FontSize: 18, FontWeight: core.FontWeightBold}.Merge(s)
	}
	bar := core.View{
		StyleFunc: func() core.Style {
			return core.Style{Direction: core.Row, JustifyContent: core.JustifySpaceBetween, Padding: core.Edges{Top: 16, Right: 16, Bottom: 16 + cx.Env().SafeArea().Bottom, Left: 16}}
		},
		Children: []core.Node{
			core.Text{ContentFunc: func() string { return "Score " + strconv.Itoa(score.Get()) }, Style: label(core.Style{}), TestID: "score"},
			core.Text{ContentFunc: func() string { return strconv.FormatFloat(left.Get().Seconds(), 'f', 1, 64) + "s" }, Style: label(core.Style{Color: gold}), TestID: "time"},
			core.Text{ContentFunc: func() string { return "Best " + strconv.Itoa(best.Get()) }, Style: label(core.Style{Color: muted}), TestID: "best"},
		},
	}
	starView := core.View{
		OnPress: hit,
		TestID:  "star",
		StyleFunc: func() core.Style {
			at := star.Get()
			return core.Style{Position: core.Absolute, Left: core.Pct(at.x), Top: core.Pct(at.y), Width: core.Pt(starSize), Height: core.Pt(starSize),
				CornerRadius: starSize / 2, Background: gold, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
		},
		Children: []core.Node{core.Text{Content: "★", Style: core.Style{FontSize: 40, Color: night}}},
	}
	// The panel stays mounted and only hides during a round: the timer start arms belongs to the Start button's scope, which a Show would dispose as the round begins.
	panel := func() core.Node {
		return core.View{
			StyleFunc: func() core.Style {
				s := core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0),
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, Gap: 16, Background: core.RGBA(0x0f172a, 0.85)}
				if playing.Get() {
					s.Display = core.DisplayNone
				}
				return s
			},
			Children: []core.Node{
				core.Text{Content: "Catch the star", Style: label(core.Style{FontSize: 32})},
				core.Text{ContentFunc: func() string {
					if !played.Get() {
						return "Tap the star as often as you can in 20 seconds"
					}
					return "You scored " + strconv.Itoa(score.Get())
				}, Style: core.Style{Color: muted, FontSize: 16, TextAlign: core.TextAlignCenter, Padding: core.Edges{Right: 24, Left: 24}}, TestID: "result"},
				ui.Button{TextFunc: func() string {
					if played.Get() {
						return "Play again"
					}
					return "Start"
				}, OnPress: start, TestID: "start"},
			},
		}
	}()
	return core.View{
		Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Background: night},
		Children: []core.Node{
			core.View{StyleFunc: func() core.Style {
				return core.Style{FlexGrow: 1, Margin: core.Edges{Top: 16 + cx.Env().SafeArea().Top, Right: 16, Left: 16}}
			}, TestID: "field", Children: []core.Node{
				core.Show{When: playing.Get, Then: func(*core.Scope) core.Node { return starView }},
			}},
			bar,
			panel,
		},
	}
}
