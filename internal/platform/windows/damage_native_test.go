//go:build windows

package windows

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestPartialFramesDrawWhatAWholeOneDoes changes a tree a step at a time
// (a box moving and changing color, a text, a view hidden, a canvas drawn
// again) and checks after each that the partial frames left the window
// as a whole frame draws it.
func TestPartialFramesDrawWhatAWholeOneDoes(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	title := "nsgo-native-" + t.Name()
	steps := make(chan func(int), 1)
	app := func(cx *core.Scope) core.Node {
		step, dot := core.NewSignal(cx, 0), core.NewSignal(cx, 0)
		steps <- func(n int) {
			if n < 0 {
				cx.Post(func() { dot.Set(dot.Get() + 1) })
			} else {
				cx.Post(func() { step.Set(n) })
			}
		}
		colors := []driver.Color{driver.RGB(0xcc2222), driver.RGB(0x22aa22), driver.RGB(0x2222cc), driver.RGB(0x888800)}
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(240), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				// A dot whose changes take the frame after a whole one,
				// which draws everything.
				core.View{StyleFunc: func() core.Style {
					return core.Style{Position: core.Absolute, Left: driver.Pt(300), Top: driver.Pt(4), Width: driver.Pt(6),
						Height: driver.Pt(6), Background: colors[dot.Get()%len(colors)]}
				}},
				core.View{StyleFunc: func() core.Style {
					n := step.Get()
					return core.Style{Position: core.Absolute, Left: driver.Pt(driver.Points(20 + 50*n)), Top: driver.Pt(30),
						Width: driver.Pt(40), Height: driver.Pt(40), Background: colors[n%len(colors)], CornerRadius: 8,
						ShadowColor: driver.RGBA(0, 0.4), ShadowRadius: 6, ShadowOffset: driver.Point{X: 2, Y: 3}}
				}},
				// A layer, as a partial frame's areas are, so its text antialiases
				// the same there as in a whole frame.
				core.Text{ContentFunc: func() string { return fmt.Sprintf("step %d", step.Get()) },
					Style: core.Style{Position: core.Absolute, Left: driver.Pt(20), Top: driver.Pt(90), Opacity: core.Alpha(0.999)}},
				core.View{StyleFunc: func() core.Style {
					s := core.Style{Position: core.Absolute, Left: driver.Pt(200), Top: driver.Pt(90), Width: driver.Pt(60),
						Height: driver.Pt(30), Background: driver.RGB(0x222222)}
					if step.Get() == 2 {
						s.Visibility = core.VisibilityHidden
					}
					return s
				}},
				core.Canvas{Style: core.Style{Position: core.Absolute, Left: driver.Pt(20), Top: driver.Pt(140),
					Width: driver.Pt(280), Height: driver.Pt(80)}, Draw: func(d *core.Drawing, size core.Size) {
					n := step.Get()
					d.SetFillColor(driver.RGB(0xeeeeff)).FillRect(0, 0, float32(size.Width), float32(size.Height))
					d.SetStrokeColor(driver.RGB(0x2266cc)).SetLineWidth(2).BeginPath().MoveTo(0, 40)
					for i := 0; i <= 28; i++ {
						d.LineTo(float32(i*10), 40+float32((i*7+n*13)%30)-15)
					}
					d.Stroke()
				}},
			}}
	}
	hwnd := startApp(t, title, app, 320, 240)
	var set func(int)
	select {
	case set = <-steps:
	case <-time.After(5 * time.Second):
		t.Fatal("the app did not start")
	}
	settle := func() []byte {
		time.Sleep(400 * time.Millisecond)
		pix, _, _, ok := clientPixels(hwnd)
		if !ok {
			t.Skip("cannot read the window's pixels")
		}
		return pix
	}
	settle()
	for n := 1; n <= 4; n++ {
		set(-1)
		settle()
		set(n)
		partial := settle()
		onMain(t, hwnd, func(w *window) {
			if w.damage.lastWhole || len(w.damage.last) == 0 {
				t.Errorf("step %d: the last frame was not partial", n)
			}
		})
		onMain(t, hwnd, func(w *window) { w.redrawAll() })
		whole := settle()
		differ := 0
		for i := range partial {
			if d := int(partial[i]) - int(whole[i]); d > 2 || d < -2 {
				differ++
			}
		}
		if differ > 0 {
			t.Errorf("step %d: %d bytes of the partial frames differ from a whole frame", n, differ)
		}
	}
}

// TestCanvasArgumentsDrawOnlyWhatTheyChange moves a dot a canvas draws
// from an animated value and checks that the frame drew only around it,
// and that what it left matches a whole frame.
func TestCanvasArgumentsDrawOnlyWhatTheyChange(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	title := "nsgo-native-" + t.Name()
	moves := make(chan func(float64), 1)
	app := func(cx *core.Scope) core.Node {
		x := core.NewAnimatedValue(cx, 40)
		moves <- func(to float64) { cx.Post(func() { x.Set(to) }) }
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(240), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.View{Style: core.Style{Position: core.Absolute, Left: driver.Pt(10), Top: driver.Pt(10), Width: driver.Pt(300),
					Height: driver.Pt(220), Background: driver.RGB(0xeeeeee), CornerRadius: 12,
					ShadowColor: driver.RGBA(0, 0.3), ShadowRadius: 4, ShadowOffset: driver.Point{Y: 2}},
					Children: []core.Node{core.Canvas{Style: core.Style{Position: core.Absolute, Left: driver.Pt(10), Top: driver.Pt(10),
						Width: driver.Pt(280), Height: driver.Pt(200)}, Draw: func(d *core.Drawing, size core.Size) {
						d.SetFillColor(driver.RGB(0xeeeeff)).FillRect(0, 0, float32(size.Width), float32(size.Height))
						d.SetStrokeColor(driver.RGB(0x2266cc)).SetLineWidth(2).BeginPath().MoveTo(0, 100)
						for i := 0; i <= 28; i++ {
							d.LineTo(float32(i*10), 100+float32((i*7)%30)-15)
						}
						d.Stroke()
						// Painted transparent: it cannot change a pixel.
						d.SetFillColor(driver.RGBA(0xff0000, 0)).FillRect(0, 0, float32(size.Width), float32(size.Height))
						d.SetFillColor(driver.RGB(0xcc2222)).BeginPath().Arc(40, 60, 8, 0, 2*math.Pi, false).Bind(core.ArgX, x).Fill()
					}}}},
			}}
	}
	hwnd := startApp(t, title, app, 320, 240)
	var move func(float64)
	select {
	case move = <-moves:
	case <-time.After(5 * time.Second):
		t.Fatal("the app did not start")
	}
	settle := func() []byte {
		time.Sleep(400 * time.Millisecond)
		pix, _, _, ok := clientPixels(hwnd)
		if !ok {
			t.Skip("cannot read the window's pixels")
		}
		return pix
	}
	settle()
	for i, to := range []float64{80, 120, 200, 60} {
		move(to)
		partial := settle()
		onMain(t, hwnd, func(w *window) {
			d := &w.damage
			if d.lastWhole || len(d.last) == 0 {
				t.Errorf("move %d: the last frame was not partial", i)
				return
			}
			var drawn int64
			for _, r := range d.last {
				drawn += r.area()
			}
			// The canvas is 280 by 200 points; the dot's way is about 40
			// by 20 to 160 by 20.
			if canvas := int64(280 * 200 * w.scale * w.scale); drawn*4 > canvas {
				t.Errorf("move %d: the frame drew %d pixels of the canvas's %d", i, drawn, canvas)
			}
		})
		onMain(t, hwnd, func(w *window) { w.redrawAll() })
		whole := settle()
		differ := 0
		for i := range partial {
			if d := int(partial[i]) - int(whole[i]); d > 2 || d < -2 {
				differ++
			}
		}
		if differ > 0 {
			t.Errorf("move %d: %d bytes of the partial frame differ from a whole frame", i, differ)
		}
	}
}

// TestTransparentWindowPartialFrames verifies that both a transparent window
// and a transparent panel (PanelOptions.Transparent) clear, draw and Present1
// only the areas that changed, skip distant filtered views, do not accumulate
// translucent alpha across repeated partial frames, and leave alpha 0 behind
// when a view moves or leaves.
func TestTransparentWindowPartialFrames(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !compositionAvailable() {
		t.Skip("DirectComposition is unavailable")
	}

	const barW, barH = 360, 60
	buildTree := func(step, pulse *core.Signal[int]) core.Node {
		return core.View{
			Style: core.Style{Width: driver.Pt(barW), Height: driver.Pt(barH)},
			Children: []core.Node{
				// Translucent bar pill with transparent outer margins (6pt all around).
				core.View{
					Style: core.Style{
						Position: core.Absolute, Left: driver.Pt(6), Top: driver.Pt(6),
						Width: driver.Pt(barW - 12), Height: driver.Pt(barH - 12),
						Background: driver.RGBA(0x1e293b, 0.5), CornerRadius: 10,
					},
					Children: []core.Node{
						// Distant view with FilterDropShadow on the left of the bar.
						core.View{
							Style: core.Style{
								Position: core.Absolute, Left: driver.Pt(10), Top: driver.Pt(12),
								Width: driver.Pt(48), Height: driver.Pt(24),
								Background: driver.RGB(0x228844), CornerRadius: 6,
								Filters: []core.Filter{core.DropShadow(core.Point{Y: 2}, 4, driver.RGBA(0, 0.6))},
							},
						},
					},
				},
				// Small pulse view on the far right that takes the frame after a
				// whole frame (and drives partial frames over translucent pixels).
				core.View{StyleFunc: func() core.Style {
					alphas := []float32{0.45, 0.55}
					return core.Style{
						Position: core.Absolute, Left: driver.Pt(336), Top: driver.Pt(22),
						Width: driver.Pt(12), Height: driver.Pt(12),
						Background: driver.RGBA(0x3388ff, alphas[pulse.Get()%len(alphas)]),
					}
				}},
				// Moving and leaving translucent badge whose overhang crosses
				// the transparent margin outside the pill.
				core.Show{When: func() bool { return step.Get() != 4 }, Then: func(*core.Scope) core.Node {
					return core.View{StyleFunc: func() core.Style {
						n := step.Get()
						left, top := driver.Points(270), driver.Points(2)
						bg := driver.RGBA(0xee3333, 0.5)
						switch n {
						case 1:
							// Same position, translucent redraw: must not build up alpha.
							bg = driver.RGBA(0xee3335, 0.5)
						case 2:
							// Second translucent redraw at the same spot.
							bg = driver.RGBA(0xee3333, 0.5)
						case 3:
							left, top = 304, 40
							bg = driver.RGBA(0xdd8822, 0.5)
						case 5:
							left, top = 240, 18
							bg = driver.RGBA(0x22aaee, 0.5)
						}
						return core.Style{
							Position: core.Absolute, Left: driver.Pt(left), Top: driver.Pt(top),
							Width: driver.Pt(20), Height: driver.Pt(18),
							Background: bg, CornerRadius: 4,
						}
					}}
				}},
			},
		}
	}

	verifySurface := func(t *testing.T, hwnd uintptr, getWin func(*window) *window, setStep, bumpPulse func(int)) {
		t.Helper()
		readSwap := func() ([]byte, uint32, uint32) {
			t.Helper()
			var pix []byte
			var sw, sh uint32
			onMain(t, hwnd, func(root *window) {
				w := getWin(root)
				if w.swap != nil && w.swap.target != nil {
					if g, err := devices(); err == nil {
						sw, sh = w.swap.width, w.swap.height
						pix = bitmapPixels(g.dc, w.swap.target, sw, sh, float32(w.scale))
					}
				}
			})
			if len(pix) != int(sw*sh*4) || sw == 0 || sh == 0 {
				t.Fatalf("could not read swap chain pixels (%dx%d, got %d bytes)", sw, sh, len(pix))
			}
			return pix, sw, sh
		}
		waitFrame := func(minBatch uint64) {
			t.Helper()
			deadline := time.Now().Add(5 * time.Second)
			for {
				var done bool
				onMain(t, hwnd, func(root *window) {
					w := getWin(root)
					if w.batch >= minBatch {
						w.frame()
						done = true
					}
				})
				if done {
					return
				}
				if time.Now().After(deadline) {
					t.Fatalf("timed out waiting for batch %d", minBatch)
				}
				time.Sleep(10 * time.Millisecond)
			}
		}
		curBatch := func() uint64 {
			var b uint64
			onMain(t, hwnd, func(root *window) { b = getWin(root).batch })
			return b
		}

		// Wait for the initial mount batch and populate both swap chain buffers.
		waitFrame(1)
		onMain(t, hwnd, func(root *window) {
			w := getWin(root)
			w.redrawAll()
			w.frame()
			w.redrawAll()
			w.frame()
			if w.swap == nil || !w.swap.composed || !w.swap.drawn {
				t.Fatalf("transparent surface did not initialize a drawn composed swap chain")
			}
			if w.layeredComposition() {
				t.Fatalf("pure transparent surface reported layeredComposition after initial frame")
			}
		})

		for _, n := range []int{1, 2, 3, 4, 5} {
			// Consume any post-whole frame with a tiny pulse, then run the step
			// and one more pulse so both buffers of the flip chain hold the step.
			b := curBatch()
			bumpPulse(1)
			waitFrame(b + 1)

			b = curBatch()
			setStep(n)
			waitFrame(b + 1)

			var lastWhole, usedPresent1 bool
			var drawnArea, totalArea int64
			var rectCount int
			var scale float64
			onMain(t, hwnd, func(root *window) {
				w := getWin(root)
				lastWhole = w.damage.lastWhole
				usedPresent1 = w.swap.usedPresent1
				rectCount = len(w.damage.last)
				for _, r := range w.damage.last {
					drawnArea += r.area()
				}
				totalArea = int64(w.swap.width) * int64(w.swap.height)
				scale = w.scale
			})
			if lastWhole || rectCount == 0 {
				t.Errorf("step %d: expected partial frame, got lastWhole=%v rects=%d", n, lastWhole, rectCount)
			}
			if !usedPresent1 {
				t.Errorf("step %d: composed swap chain did not present with Present1", n)
			}
			if drawnArea*3 > totalArea {
				t.Errorf("step %d: partial frame damaged %d of %d pixels (expected < 1/3)", n, drawnArea, totalArea)
			}

			// Trigger one more partial pulse on the far right so Present1 flips
			// the step's freshly drawn front buffer back to GetBuffer(0) for readback
			// without redrawing the badge area.
			b = curBatch()
			bumpPulse(1)
			waitFrame(b + 1)
			partial, sw, sh := readSwap()

			// Now force two whole frames and compare BGRA (including alpha)
			// everywhere outside the tiny pulse view.
			onMain(t, hwnd, func(root *window) {
				w := getWin(root)
				w.redrawAll()
				w.frame()
				w.redrawAll()
				w.frame()
			})
			whole, _, _ := readSwap()

			pulseLeft := int(math.Floor(332 * scale))
			differ := 0
			for y := range int(sh) {
				for x := range int(sw) {
					if x >= pulseLeft {
						continue
					}
					i := (y*int(sw) + x) * 4
					for ch := range 4 {
						if d := int(partial[i+ch]) - int(whole[i+ch]); d > 2 || d < -2 {
							differ++
							break
						}
					}
				}
			}
			if differ > 0 {
				t.Errorf("step %d: %d pixels of partial transparent frame differ from whole frame", n, differ)
			}

			// When the badge moved away (step 3) or left (step 4), verify its
			// old overhanging transparent pixels cleared back to alpha 0.
			if n == 3 || n == 4 {
				oldX, oldY := int(276*scale), int(3*scale)
				if oldX < int(sw) && oldY < int(sh) {
					idx := (oldY*int(sw) + oldX) * 4
					if partial[idx+3] != 0 {
						t.Errorf("step %d: old overhang pixel alpha = %d, want 0", n, partial[idx+3])
					}
				}
			}
			if n == 4 {
				oldX, oldY := int(312*scale), int(56*scale)
				if oldX < int(sw) && oldY < int(sh) {
					idx := (oldY*int(sw) + oldX) * 4
					if partial[idx+3] != 0 {
						t.Errorf("step %d: removed badge overhang pixel alpha = %d, want 0", n, partial[idx+3])
					}
				}
			}
		}
	}

	t.Run("window", func(t *testing.T) {
		type ctrl struct {
			setStep   func(int)
			bumpPulse func(int)
		}
		ready := make(chan ctrl, 1)
		app := func(cx *core.Scope) core.Node {
			step, pulse := core.NewSignal(cx, 0), core.NewSignal(cx, 0)
			ready <- ctrl{
				setStep:   func(n int) { cx.Post(func() { step.Set(n) }) },
				bumpPulse: func(int) { cx.Post(func() { pulse.Set(pulse.Get() + 1) }) },
			}
			return buildTree(step, pulse)
		}
		hwnd := startAppWith(t, app, Options{Title: "nsgo-native-transparent-damage", Width: barW, Height: barH, Transparent: true})
		var c ctrl
		select {
		case c = <-ready:
		case <-time.After(5 * time.Second):
			t.Fatal("the transparent window app did not start")
		}
		verifySurface(t, hwnd, func(root *window) *window { return root }, c.setStep, c.bumpPulse)
	})

	t.Run("panel", func(t *testing.T) {
		type ctrl struct {
			panel     *core.Window
			scope     *core.Scope
			setStep   func(int)
			bumpPulse func(int)
		}
		ready := make(chan ctrl, 1)
		app := core.AppRoot(func(cx *core.Scope) {
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			step, pulse := core.NewSignal(cx, 0), core.NewSignal(cx, 0)
			p := cx.OpenPanel(core.PanelOptions{
				Width:       barW,
				Height:      barH,
				Transparent: true,
				NoActivate:  true,
			}, func(*core.Scope) core.Node {
				return buildTree(step, pulse)
			})
			ready <- ctrl{
				panel:     p,
				scope:     cx,
				setStep:   func(n int) { cx.Post(func() { step.Set(n) }) },
				bumpPulse: func(int) { cx.Post(func() { pulse.Set(pulse.Get() + 1) }) },
			}
		})
		root := startAppWith(t, app, Options{Title: "nsgo-native-transparent-panel-host", Width: 100, Height: 80, Hidden: true})
		var c ctrl
		select {
		case c = <-ready:
		case <-time.After(5 * time.Second):
			t.Fatal("the transparent panel app did not start")
		}
		defer c.scope.Post(c.panel.Close)

		var panel *window
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			onMain(t, root, func(own *window) {
				for _, w := range windows {
					if w.hostWindow == own && w.kind == driver.SurfacePanel && w.root != 0 && !w.destroying {
						panel = w
					}
				}
			})
			if panel != nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("the transparent panel did not mount")
			}
		}
		verifySurface(t, root, func(*window) *window { return panel }, c.setStep, c.bumpPulse)
	})
}
