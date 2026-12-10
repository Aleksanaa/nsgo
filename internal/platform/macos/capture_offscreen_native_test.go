//go:build darwin && !ios

package macos

import (
	"bytes"
	"image"
	"image/png"
	"math"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func nearByte(got, want uint8) bool {
	d := int(got) - int(want)
	if d < 0 {
		d = -d
	}
	return d <= 16
}

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	return img
}

// TestCaptureOffscreenNoActivatePanel verifies that Scope.Capture renders a transparent NoActivate panel placed off screen (both the full surface and a subview ref, including Canvas and Text) and closes it without activating the app, while still refusing ExcludeFromCapture panels (#3664).
func TestCaptureOffscreenNoActivatePanel(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		if len(screenFrames("visibleFrame")) == 0 {
			t.Skip("no native display")
		}
		wasActive := objc.Send[bool](nsApp(), sel("isActive"))

		var (
			panelWin    *core.Window
			panelScope  *core.Scope
			targetRef   core.Ref
			excludedWin *core.Window
			exclScope   *core.Scope
			hiddenWin   *core.Window
			hiddenScope *core.Scope
		)

		owner := newSurface(Options{Width: 320, Height: 200}, false)
		owner.engine = engine.Start(owner, core.AppRoot(func(cx *core.Scope) {
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			panelWin = cx.OpenPanel(core.PanelOptions{
				Frame:       core.WindowFrame{Move: true, X: -20000, Y: -20000, Width: 160, Height: 120},
				Transparent: true,
				NoActivate:  true,
				NoAnimation: true,
			}, func(pcx *core.Scope) core.Node {
				panelScope = pcx
				return core.View{
					Style: core.Style{Width: core.Pt(160), Height: core.Pt(120), Direction: core.Column},
					Children: []core.Node{
						core.View{
							Style: core.Style{Width: core.Pt(160), Height: core.Pt(60), Direction: core.Row},
							Children: []core.Node{
								core.View{Style: core.Style{Width: core.Pt(80), Height: core.Pt(60), Background: core.RGB(0xd02030)}},
								core.View{Style: core.Style{Width: core.Pt(80), Height: core.Pt(60)}},
							},
						},
						core.View{
							Style: core.Style{Width: core.Pt(160), Height: core.Pt(60), Direction: core.Row},
							Children: []core.Node{
								core.Canvas{
									Style: core.Style{Width: core.Pt(80), Height: core.Pt(60)},
									Draw: func(d *core.Drawing, size core.Size) {
										d.SetFillColor(core.RGB(0x1858d8)).FillRect(0, 0, float32(size.Width), float32(size.Height))
									},
								},
								core.View{
									Ref:   &targetRef,
									Style: core.Style{Width: core.Pt(80), Height: core.Pt(60), Background: core.RGB(0x20a840), Padding: core.All(8)},
									Children: []core.Node{
										core.Text{Content: "Hi", Style: core.Style{FontSize: 24, Color: core.RGB(0xffffff)}},
									},
								},
							},
						},
					},
				}
			})
			panelWin.Show()

			excludedWin = cx.OpenPanel(core.PanelOptions{
				Frame:              core.WindowFrame{Move: true, X: -20000, Y: -20000, Width: 80, Height: 60},
				Transparent:        true,
				NoActivate:         true,
				NoAnimation:        true,
				ExcludeFromCapture: true,
			}, func(pcx *core.Scope) core.Node {
				exclScope = pcx
				return core.View{Style: core.Style{FlexGrow: 1, Background: core.RGB(0x334455)}}
			})
			excludedWin.Show()

			hiddenWin = cx.OpenWindow(core.WindowOptions{
				Width:  120,
				Height: 80,
				Hidden: true,
			}, func(wcx *core.Scope) core.Node {
				hiddenScope = wcx
				return core.View{Style: core.Style{FlexGrow: 1, Background: core.RGB(0x9040c0)}}
			})
		}), engine.Options{Size: driver.Size{Width: 320, Height: 200}, Environment: owner.environment(), Windows: &engine.WindowOptions{Width: 320, Height: 200}})
		defer owner.destroy()

		var panelSurf, exclSurf, hiddenSurf *surface
		defer func() {
			for _, s := range []*surface{panelSurf, exclSurf, hiddenSurf} {
				if s != nil {
					s.destroy()
				}
			}
		}()

		if !panelTestPump(func() bool {
			for s := range surfaces {
				if s.windowOwner != owner {
					continue
				}
				if int(s.root) >= len(s.views) || s.views[s.root] == nil || !s.views[s.root].framed {
					continue
				}
				switch {
				case s.kind == driver.SurfacePanel && !s.excludedFromCapture && objc.Send[bool](s.window, sel("isVisible")):
					panelSurf = s
				case s.kind == driver.SurfacePanel && s.excludedFromCapture && objc.Send[bool](s.window, sel("isVisible")):
					exclSurf = s
				case s.kind == driver.SurfaceWindow:
					hiddenSurf = s
				}
			}
			return panelSurf != nil && exclSurf != nil && hiddenSurf != nil && panelScope != nil && exclScope != nil && hiddenScope != nil
		}, 5*time.Second) {
			t.Fatal("off-screen panels and hidden window did not lay out")
		}

		if windowIntersectsScreens(objc.Send[apple.CGRect](panelSurf.window, sel("frame"))) {
			t.Fatalf("panel frame %+v unexpectedly intersects a screen", objc.Send[apple.CGRect](panelSurf.window, sel("frame")))
		}
		if objc.Send[bool](hiddenSurf.window, sel("isVisible")) {
			t.Fatal("hidden window unexpectedly became visible")
		}

		captureFrom := func(scope *core.Scope, ref *core.Ref) ([]byte, error) {
			var (
				done atomic.Bool
				data []byte
				err  error
			)
			scope.Post(func() {
				scope.Capture(ref, func(p []byte, e error) {
					data, err = p, e
					done.Store(true)
				})
			})
			if !panelTestPump(done.Load, 5*time.Second) {
				t.Fatal("Scope.Capture timed out")
			}
			return data, err
		}

		scale := objc.Send[float64](panelSurf.window, sel("backingScaleFactor"))
		if scale <= 0 {
			scale = 1
		}

		// 1. Full capture of the off-screen transparent NoActivate panel.
		fullPNG, err := captureFrom(panelScope, nil)
		if err != nil {
			t.Fatalf("full capture of off-screen NoActivate panel failed: %v", err)
		}
		fullImg := decodePNG(t, fullPNG)
		fb := fullImg.Bounds()
		wantW, wantH := int(math.Ceil(160*scale)), int(math.Ceil(120*scale))
		if fb.Dx() != wantW || fb.Dy() != wantH {
			t.Fatalf("full capture size = %dx%d, want %dx%d (scale=%v)", fb.Dx(), fb.Dy(), wantW, wantH, scale)
		}
		// Top-left quadrant: solid red (#d02030).
		r, g, b, a := fullImg.At(fb.Min.X+fb.Dx()/4, fb.Min.Y+fb.Dy()/4).RGBA()
		if !nearByte(uint8(r>>8), 0xd0) || !nearByte(uint8(g>>8), 0x20) || !nearByte(uint8(b>>8), 0x30) || a>>8 < 240 {
			t.Errorf("top-left pixel = rgba(%02x,%02x,%02x,%02x), want red d02030ff", r>>8, g>>8, b>>8, a>>8)
		}
		// Top-right quadrant: transparent (nothing drawn).
		_, _, _, ta := fullImg.At(fb.Min.X+fb.Dx()*3/4, fb.Min.Y+fb.Dy()/4).RGBA()
		if ta>>8 > 5 {
			t.Errorf("top-right transparent pixel alpha = %d, want 0", ta>>8)
		}
		// Bottom-left quadrant: Canvas blue (#1858d8).
		r, g, b, a = fullImg.At(fb.Min.X+fb.Dx()/4, fb.Min.Y+fb.Dy()*3/4).RGBA()
		if !nearByte(uint8(r>>8), 0x18) || !nearByte(uint8(g>>8), 0x58) || !nearByte(uint8(b>>8), 0xd8) || a>>8 < 240 {
			t.Errorf("bottom-left Canvas pixel = rgba(%02x,%02x,%02x,%02x), want blue 1858d8ff", r>>8, g>>8, b>>8, a>>8)
		}
		// Bottom-right corner: green (#20a840).
		r, g, b, a = fullImg.At(fb.Max.X-2, fb.Max.Y-2).RGBA()
		if !nearByte(uint8(r>>8), 0x20) || !nearByte(uint8(g>>8), 0xa8) || !nearByte(uint8(b>>8), 0x40) || a>>8 < 240 {
			t.Errorf("bottom-right corner pixel = rgba(%02x,%02x,%02x,%02x), want green 20a840ff", r>>8, g>>8, b>>8, a>>8)
		}

		// 2. Subview ref capture on the off-screen panel (green background + white "Hi" text).
		subPNG, err := captureFrom(panelScope, &targetRef)
		if err != nil {
			t.Fatalf("subview capture of off-screen NoActivate panel failed: %v", err)
		}
		subImg := decodePNG(t, subPNG)
		sb := subImg.Bounds()
		wantSubW, wantSubH := int(math.Ceil(80*scale)), int(math.Ceil(60*scale))
		if sb.Dx() != wantSubW || sb.Dy() != wantSubH {
			t.Fatalf("subview capture size = %dx%d, want %dx%d", sb.Dx(), sb.Dy(), wantSubW, wantSubH)
		}
		r, g, b, a = subImg.At(sb.Max.X-2, sb.Max.Y-2).RGBA()
		if !nearByte(uint8(r>>8), 0x20) || !nearByte(uint8(g>>8), 0xa8) || !nearByte(uint8(b>>8), 0x40) || a>>8 < 240 {
			t.Errorf("subview corner pixel = rgba(%02x,%02x,%02x,%02x), want green 20a840ff", r>>8, g>>8, b>>8, a>>8)
		}
		var sawTextPixel bool
		for y := sb.Min.Y; y < sb.Max.Y && !sawTextPixel; y++ {
			for x := sb.Min.X; x < sb.Max.X; x++ {
				pr, pg, pb, pa := subImg.At(x, y).RGBA()
				if pa>>8 > 200 && pr>>8 > 180 && pg>>8 > 180 && pb>>8 > 180 {
					sawTextPixel = true
					break
				}
			}
		}
		if !sawTextPixel {
			t.Error("subview capture did not contain rendered white Text pixels")
		}

		// 3. Excluded off-screen panel must still be refused by Scope.Capture.
		if _, err := captureFrom(exclScope, nil); err == nil || !strings.Contains(err.Error(), "excluded from capture") {
			t.Fatalf("Scope.Capture on ExcludeFromCapture off-screen panel = %v, want excluded error", err)
		}

		// 4. Hidden window capture works without showing or activating.
		hiddenPNG, err := captureFrom(hiddenScope, nil)
		if err != nil {
			t.Fatalf("capture of hidden window failed: %v", err)
		}
		hiddenImg := decodePNG(t, hiddenPNG)
		hb := hiddenImg.Bounds()
		r, g, b, a = hiddenImg.At(hb.Min.X+hb.Dx()/2, hb.Min.Y+hb.Dy()/2).RGBA()
		if !nearByte(uint8(r>>8), 0x90) || !nearByte(uint8(g>>8), 0x40) || !nearByte(uint8(b>>8), 0xc0) || a>>8 < 240 {
			t.Errorf("hidden window center pixel = rgba(%02x,%02x,%02x,%02x), want purple 9040c0ff", r>>8, g>>8, b>>8, a>>8)
		}

		// 5. Close temporary windows/panels and confirm the app never became active.
		panelScope.Post(func() {
			panelWin.Close()
			excludedWin.Close()
			hiddenWin.Close()
		})
		panelTestPump(func() bool { return panelSurf.closed && exclSurf.closed && hiddenSurf.closed }, 3*time.Second)

		if !wasActive && objc.Send[bool](nsApp(), sel("isActive")) {
			t.Fatal("app became active while capturing off-screen NoActivate panel or hidden window")
		}
	})
}
