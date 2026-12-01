//go:build windows

package windows

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestSelectionDragAutoScroll holds one native mouse move at an edge. The
// frame clock must keep moving both the viewport and DirectWrite selection,
// with the selectable area either inside or around the scroll view.
func TestSelectionDragAutoScroll(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	content := strings.Repeat("Synthetic paragraph for cross-screen text selection.\n", 100)
	var scrollEvents, selectionEvents atomic.Int64
	hwnd := startApp(t, "nsgo-selection-autoscroll", func(*core.Scope) core.Node {
		text := func() core.Node {
			return core.Text{Content: content, Style: core.Style{Width: core.Pct(100), FontSize: 16, LineHeight: 24}}
		}
		padded := func(selectable bool) core.Node {
			return core.View{Selectable: selectable, OnTextSelection: func(core.TextSelection) { selectionEvents.Add(1) },
				Style: core.Style{Width: core.Pct(100), FlexShrink: core.NoShrink, Padding: core.All(12)}, Children: []core.Node{text()}}
		}
		scroll := func(child core.Node) core.Node {
			return core.Scroll{Style: core.Style{Width: core.Pt(480), Height: core.Pt(240), FlexShrink: core.NoShrink},
				OnScroll: func(core.ScrollEvent) { scrollEvents.Add(1) }, Children: []core.Node{child}}
		}
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100), Direction: core.Row,
			Padding: core.All(24), Gap: 24, Background: core.RGB(0xffffff)}, Children: []core.Node{
			scroll(padded(true)),
			core.View{Selectable: true, OnTextSelection: func(core.TextSelection) { selectionEvents.Add(1) },
				Style: core.Style{Width: core.Pt(480), Height: core.Pt(240), FlexShrink: core.NoShrink}, Children: []core.Node{scroll(padded(false))}},
		}}
	}, 1032, 288)
	windows[hwnd].engine.Sync()
	for _, tc := range []struct {
		name    string
		down    bool
		outside bool
		stop    string
	}{
		{"up inside area release", false, false, "release"},
		{"down inside area capture lost", true, false, "capture"},
		{"up surrounding area clear", false, true, "clear"},
		{"down surrounding area release", true, true, "release"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			done := make(chan struct{})
			onMain(t, hwnd, func(w *window) {
				w.applyBatches()
				w.clearSelection()
				var sc *view
				var bounds driver.Bounds
				for _, v := range w.views {
					if v == nil || v.kind != driver.KindScroll {
						continue
					}
					b, _ := w.surfaceBounds(v)
					if sc == nil || (tc.outside && b.Origin.X > bounds.Origin.X) || (!tc.outside && b.Origin.X < bounds.Origin.X) {
						sc, bounds = v, b
					}
				}
				if sc == nil {
					t.Error("scroll views were not mounted")
					close(done)
					return
				}
				w.interruptScroll(sc)
				w.scrollTo(sc, driver.Point{Y: 1000})
				if sc.offset.Y != 1000 {
					t.Errorf("positive control: long document scrolled to %v, want y=1000", sc.offset)
					close(done)
					return
				}
				pointer := func(message uint32, buttons uintptr, p driver.Point) {
					packed := uintptr(uint16(w.px(p.X))) | uintptr(uint16(w.px(p.Y)))<<16
					sendMessage.Call(hwnd, uintptr(message), buttons, packed)
				}
				anchor := driver.Point{X: bounds.Origin.X + 180, Y: bounds.Origin.Y + bounds.Size.Height - 36}
				edge := driver.Point{X: anchor.X, Y: bounds.Origin.Y + 1}
				if tc.down {
					anchor.Y = bounds.Origin.Y + 36
					edge.Y = bounds.Origin.Y + bounds.Size.Height - 1
				}
				pointer(wmMouseMove, 0, anchor)
				pointer(wmLButtonDown, mkLButton, anchor)
				capture, _, _ := getCapture.Call()
				if w.textSelection == nil || !w.textSelection.Dragging || capture != hwnd {
					t.Error("native press did not capture a text selection")
					close(done)
					return
				}
				sc.barAlpha, sc.barShown = 0, time.Time{}
				pointer(wmMouseMove, mkLButton, edge)
				beforeEvents, beforeSelections, applied := scrollEvents.Load(), selectionEvents.Load(), sc.applied
				selected := func() int { return len(w.textSelection.Model.Text(w.textSelection)) }
				moved := func(from, to driver.Points) bool {
					return (tc.down && to > from) || (!tc.down && to < from)
				}
				initialChars := selected()
				stage, frames := 0, 0
				started := time.Now()
				var sampleOffset, resting driver.Points
				var sampleChars int
				sampled := false
				w.onFrame(func(now time.Time) bool {
					frames++
					switch stage {
					case 0:
						if !sampled && now.Sub(started) >= 70*time.Millisecond {
							sampled, sampleOffset, sampleChars = true, sc.offset.Y, selected()
						}
						if now.Sub(started) < 220*time.Millisecond {
							return true
						}
						if !sampled || !moved(1000, sampleOffset) || !moved(sampleOffset, sc.offset.Y) || selected() <= sampleChars || sampleChars <= initialChars {
							t.Errorf("stationary edge did not keep extending: offsets 1000 -> %g -> %g; chars %d -> %d -> %d", sampleOffset, sc.offset.Y, initialChars, sampleChars, selected())
						}
						if !w.showsBar(sc) {
							t.Error("autoscroll did not show the scroll indicator")
						}
						middle := driver.Point{X: anchor.X, Y: bounds.Origin.Y + bounds.Size.Height/2}
						pointer(wmMouseMove, mkLButton, middle)
						resting, stage, started = sc.offset.Y, 1, now
					case 1:
						if now.Sub(started) < 100*time.Millisecond {
							return true
						}
						if sc.offset.Y != resting {
							t.Errorf("interior pointer kept scrolling: %g -> %g", resting, sc.offset.Y)
						}
						// Resume beyond the viewport, without a second press.
						if tc.down {
							edge.Y = bounds.Origin.Y + bounds.Size.Height + 16
						} else {
							edge.Y = bounds.Origin.Y - 16
						}
						sc.barAlpha, sc.barShown = 0, time.Time{}
						pointer(wmMouseMove, mkLButton, edge)
						stage, started = 2, now
					case 2:
						if now.Sub(started) < 120*time.Millisecond {
							return true
						}
						if !moved(resting, sc.offset.Y) {
							t.Errorf("outside pointer did not resume: %g -> %g", resting, sc.offset.Y)
						}
						if !w.showsBar(sc) {
							t.Error("resumed autoscroll did not show the scroll indicator")
						}
						if sc.applied != applied {
							t.Errorf("user autoscroll advanced app command count: %d -> %d", applied, sc.applied)
						}
						if scrollEvents.Load() <= beforeEvents || selectionEvents.Load() <= beforeSelections {
							t.Error("autoscroll did not report scroll and selection events to the app")
						}
						switch tc.stop {
						case "capture":
							releaseCapture.Call()
						case "clear":
							w.selectKey(vkEscape)
							pointer(wmLButtonUp, 0, edge)
						default:
							pointer(wmLButtonUp, 0, edge)
						}
						if w.textSelection != nil && w.textSelection.Dragging {
							t.Errorf("%s did not end the drag", tc.stop)
						}
						resting, stage, started = sc.offset.Y, 3, now
					case 3:
						if now.Sub(started) < 100*time.Millisecond {
							return true
						}
						if sc.offset.Y != resting || frames < 6 {
							t.Errorf("%s left scrolling: %g -> %g, frames=%d", tc.stop, resting, sc.offset.Y, frames)
						}
						close(done)
						return false
					}
					return true
				})
			})
			select {
			case <-done:
			case <-time.After(4 * time.Second):
				t.Fatal("native frame clock did not complete the selection gesture")
			}
		})
	}
}
