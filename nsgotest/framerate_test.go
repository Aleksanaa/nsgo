package nsgotest

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPreferredFrameRateReadsRequests(t *testing.T) {
	var scope *core.Scope
	app := Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	})

	if got := app.PreferredFrameRate(); got != (core.FrameRateRange{}) {
		t.Fatalf("initial PreferredFrameRate = %+v, want zero", got)
	}

	// A 60 Hz request on a 60 Hz display is distinguishable from no request.
	app.Post(func() { scope.SetPreferredFrameRate(core.FrameRateRange{Preferred: 60}) })
	app.Settle()
	want60 := core.FrameRateRange{Minimum: 60, Maximum: 60, Preferred: 60}
	if got := app.PreferredFrameRate(); got != want60 {
		t.Fatalf("after 60 Hz request = %+v, want %+v", got, want60)
	}

	// Full range is preserved.
	wantRange := core.FrameRateRange{Minimum: 30, Maximum: 120, Preferred: 60}
	app.Post(func() { scope.SetPreferredFrameRate(wantRange) })
	app.Settle()
	if got := app.PreferredFrameRate(); got != wantRange {
		t.Fatalf("after range request = %+v, want %+v", got, wantRange)
	}

	// Partial ranges are normalized the same way core delivers them to hosts.
	app.Post(func() { scope.SetPreferredFrameRate(core.FrameRateRange{Minimum: 24, Maximum: 90}) })
	app.Settle()
	if got, want := app.PreferredFrameRate(), (core.FrameRateRange{Minimum: 24, Maximum: 90, Preferred: 90}); got != want {
		t.Fatalf("after partial range = %+v, want %+v", got, want)
	}

	// Invalid ranges are ignored and leave the previous request intact.
	app.Post(func() { scope.SetPreferredFrameRate(core.FrameRateRange{Minimum: 90, Maximum: 30}) })
	app.Settle()
	if got, want := app.PreferredFrameRate(), (core.FrameRateRange{Minimum: 24, Maximum: 90, Preferred: 90}); got != want {
		t.Fatalf("after invalid range = %+v, want %+v", got, want)
	}

	// Zero range resets to follow the display.
	app.Post(func() { scope.SetPreferredFrameRate(core.FrameRateRange{}) })
	app.Settle()
	if got := app.PreferredFrameRate(); got != (core.FrameRateRange{}) {
		t.Fatalf("after reset = %+v, want zero", got)
	}
}

func TestDisplayRate120Hz(t *testing.T) {
	frame120, ok := displayFrameInterval(120)
	if !ok {
		t.Fatal("displayFrameInterval(120) failed")
	}

	t.Run("default follows 120 Hz display", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(120))
		if got := app.PreferredFrameRate(); got != (core.FrameRateRange{}) {
			t.Fatalf("PreferredFrameRate = %+v, want zero", got)
		}
		app.Advance(time.Second)
		if len(frames) != 120 {
			t.Fatalf("120 Hz display delivered %d frames in 1s, want 120", len(frames))
		}
		for i := 1; i < len(frames)-1; i++ {
			if gap := frames[i].Sub(frames[i-1]); gap != frame120 {
				t.Fatalf("frame %d gap = %v, want %v", i, gap, frame120)
			}
		}
	})

	t.Run("60 Hz request delivers every second display frame", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 60})
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(120))
		if got, want := app.PreferredFrameRate(), (core.FrameRateRange{Minimum: 60, Maximum: 60, Preferred: 60}); got != want {
			t.Fatalf("PreferredFrameRate = %+v, want %+v", got, want)
		}
		app.Advance(6 * frame120)
		if len(frames) != 3 {
			t.Fatalf("60 Hz on 120 Hz delivered %d frames over 6 display frames, want 3", len(frames))
		}
		for i := 1; i < len(frames); i++ {
			if gap := frames[i].Sub(frames[i-1]); gap != 2*frame120 {
				t.Fatalf("frame %d gap = %v, want %v (2 display frames)", i, gap, 2*frame120)
			}
		}
	})

	t.Run("30 Hz request delivers every fourth display frame", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 30})
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(120))
		app.Advance(time.Second)
		if len(frames) != 30 {
			t.Fatalf("30 Hz on 120 Hz delivered %d frames in 1s, want 30", len(frames))
		}
		for i := 1; i < len(frames); i++ {
			if gap := frames[i].Sub(frames[i-1]); gap != 4*frame120 {
				t.Fatalf("frame %d gap = %v, want %v (4 display frames)", i, gap, 4*frame120)
			}
		}
	})

	t.Run("request above display rate is capped by display while preserving range", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 240})
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(120))
		if got, want := app.PreferredFrameRate(), (core.FrameRateRange{Minimum: 240, Maximum: 240, Preferred: 240}); got != want {
			t.Fatalf("PreferredFrameRate = %+v, want %+v", got, want)
		}
		app.Advance(time.Second)
		if len(frames) != 120 {
			t.Fatalf("240 Hz on 120 Hz delivered %d frames in 1s, want 120", len(frames))
		}
	})
}

func TestDisplayRateOtherRates(t *testing.T) {
	t.Run("60 Hz matches default FrameInterval", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(60))
		app.Advance(3 * driver.FrameInterval)
		if len(frames) != 3 {
			t.Fatalf("delivered %d frames, want 3", len(frames))
		}
		for i := 1; i < len(frames); i++ {
			if gap := frames[i].Sub(frames[i-1]); gap != driver.FrameInterval {
				t.Fatalf("frame %d gap = %v, want %v", i, gap, driver.FrameInterval)
			}
		}
	})

	t.Run("30 Hz display with 15 Hz request", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 15})
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(30))
		app.Advance(time.Second)
		if len(frames) != 15 {
			t.Fatalf("15 Hz on 30 Hz delivered %d frames in 1s, want 15", len(frames))
		}
	})

	t.Run("144 Hz display", func(t *testing.T) {
		var frames []time.Time
		app := Start(t, func(cx *core.Scope) core.Node {
			var next func(time.Time)
			next = func(at time.Time) {
				frames = append(frames, at)
				cx.RequestAnimationFrame(next)
			}
			cx.RequestAnimationFrame(next)
			return core.View{}
		}, DisplayRate(144))
		app.Advance(time.Second)
		if len(frames) != 144 {
			t.Fatalf("144 Hz display delivered %d frames in 1s, want 144", len(frames))
		}
	})
}

func TestDisplayRateRejectsInvalidRates(t *testing.T) {
	if Target() != "" {
		t.Skip("checks headless failure diagnostic")
	}
	for _, hz := range []float64{0, -60, math.NaN(), math.Inf(1), math.Inf(-1), 1e-20, 2e9} {
		msg := fails(t, func(tb testing.TB) {
			Start(tb, func(*core.Scope) core.Node { return core.View{} }, DisplayRate(hz))
		})
		if !strings.Contains(msg, "DisplayRate needs a positive finite rate") {
			t.Errorf("DisplayRate(%v) reported %q", hz, msg)
		}
	}
}

func TestPreferredFrameRatePerSurface(t *testing.T) {
	if Target() != "" {
		t.Skip("uses DisplayRate and desktop multi-window headless model")
	}
	var mainFrames, inspectorFrames, previewFrames []time.Time
	register := func(cx *core.Scope, dst *[]time.Time) {
		var next func(time.Time)
		next = func(at time.Time) {
			*dst = append(*dst, at)
			cx.RequestAnimationFrame(next)
		}
		cx.RequestAnimationFrame(next)
	}
	app := StartApp(t, func(cx *core.Scope) {
		cx.SetMainView(func(cx *core.Scope) core.Node {
			cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 60})
			register(cx, &mainFrames)
			return core.Text{Content: "Main"}
		})
		desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Inspector", Width: 200, Height: 160},
			func(cx *core.Scope) core.Node {
				cx.SetPreferredFrameRate(core.FrameRateRange{Minimum: 15, Maximum: 60, Preferred: 30})
				register(cx, &inspectorFrames)
				return core.Text{Content: "Inspector"}
			})
		desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Preview", Width: 200, Height: 160},
			func(cx *core.Scope) core.Node {
				register(cx, &previewFrames)
				return core.Text{Content: "Preview"}
			})
	}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}), DisplayRate(120))

	wantMain := core.FrameRateRange{Minimum: 60, Maximum: 60, Preferred: 60}
	wantInspector := core.FrameRateRange{Minimum: 15, Maximum: 60, Preferred: 30}
	if got := app.PreferredFrameRate(); got != wantMain {
		t.Fatalf("app.PreferredFrameRate() = %+v, want %+v", got, wantMain)
	}
	if got := app.Surface("index:0").PreferredFrameRate(); got != wantMain {
		t.Fatalf("main surface PreferredFrameRate() = %+v, want %+v", got, wantMain)
	}
	inspector := app.Surface("title:Inspector")
	if got := inspector.PreferredFrameRate(); got != wantInspector {
		t.Fatalf("inspector.PreferredFrameRate() = %+v, want %+v", got, wantInspector)
	}
	if got := app.Surface("title:Preview").PreferredFrameRate(); got != (core.FrameRateRange{}) {
		t.Fatalf("preview.PreferredFrameRate() = %+v, want zero", got)
	}

	app.Advance(time.Second)
	if len(mainFrames) != 60 {
		t.Errorf("main window received %d frames in 1s at 120 Hz, want 60", len(mainFrames))
	}
	if len(inspectorFrames) != 30 {
		t.Errorf("inspector window received %d frames in 1s at 120 Hz, want 30", len(inspectorFrames))
	}
	if len(previewFrames) != 120 {
		t.Errorf("preview window received %d frames in 1s at 120 Hz, want 120", len(previewFrames))
	}

	if !inspector.Close() {
		t.Fatal("inspector did not close")
	}

	msg := fails(t, func(tb testing.TB) {
		a := StartApp(tb, func(cx *core.Scope) {
			cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
			desktop.OpenWindow(cx, desktop.WindowOptions{Title: "Inspector", Width: 180, Height: 120},
				func(*core.Scope) core.Node { return core.View{} })
		}, Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
		w := a.Surface("title:Inspector")
		if !w.Close() {
			t.Fatal("Inspector did not close")
		}
		w.PreferredFrameRate()
	})
	if !strings.Contains(msg, `surface "Inspector" is closed`) {
		t.Fatalf("closed surface PreferredFrameRate reported %q", msg)
	}
}

func TestOverlayPreferredFrameRate(t *testing.T) {
	if Target() != "" {
		t.Skip("checks the headless overlay model")
	}
	var overlay *core.Window
	app := Start(t, func(cx *core.Scope) core.Node { return core.View{} }, android)
	app.OverlayPermission = core.OverlayGranted
	app.Post(func() {
		app.root.Batch(func() {
			overlay = app.root.OpenOverlay(core.OverlayOptions{Frame: core.WindowFrame{Width: 120, Height: 80}}, func(cx *core.Scope) core.Node {
				cx.SetPreferredFrameRate(core.FrameRateRange{Preferred: 30})
				return core.Text{Content: "overlay"}
			})
		})
	})
	app.Settle()

	if got := app.PreferredFrameRate(); got != (core.FrameRateRange{}) {
		t.Fatalf("app.PreferredFrameRate() = %+v, want zero", got)
	}
	want := core.FrameRateRange{Minimum: 30, Maximum: 30, Preferred: 30}
	if got := app.Overlay.PreferredFrameRate(); got != want {
		t.Fatalf("overlay.PreferredFrameRate() = %+v, want %+v", got, want)
	}

	app.Post(overlay.Close)
	app.Settle()
	if got := app.Overlay.PreferredFrameRate(); got != (core.FrameRateRange{}) {
		t.Fatalf("closed overlay PreferredFrameRate() = %+v, want zero", got)
	}
}
