package environment_test

import (
	"fmt"
	"testing"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestMacOSStartupEnvironmentOptions(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("compares several windows with the live AppKit environment")
	}
	type settings struct {
		os                              core.OS
		idiom                           core.Idiom
		edge                            core.VerticalBarEdge
		locale                          string
		dark, reduce, camera, frontmost bool
	}
	type snapshot struct {
		settings
		display core.DisplayInfo
	}
	start := func(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, snapshot) {
		t.Helper()
		first := make(chan snapshot, 1)
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			e := cx.Env()
			current := func() settings {
				return settings{
					os: e.OS(), idiom: e.Idiom(), edge: e.VerticalBarEdge(), locale: e.Locale(),
					dark: e.Dark(), reduce: e.ReduceMotion(), camera: e.CanTakePhoto(), frontmost: cx.CanReadFrontmostApp(),
				}
			}
			s := snapshot{
				settings: current(),
				display:  e.Display(),
			}
			select {
			case first <- s:
			default:
			}
			return core.Text{TestID: "environment", ContentFunc: func() string { return fmt.Sprintf("%+v", current()) }}
		}, opts...)
		select {
		case s := <-first:
			return app, s
		default:
			t.Fatal("the app did not report its environment on first render")
			return nil, snapshot{}
		}
	}

	_, baseline := start(t)
	platform := baseline.settings
	if platform.os != core.OSMacOS || platform.idiom != core.IdiomDesktop || !platform.frontmost {
		t.Fatalf("no options: expected the AppKit environment, got %+v", platform)
	}
	check := func(t *testing.T, app *nsgotest.App, stage string, want settings) {
		t.Helper()
		if got := app.Find("id:environment").Text; got != fmt.Sprintf("%+v", want) {
			t.Errorf("%s: app environment = %s, want %+v", stage, got, want)
		}
	}
	leading := nsgotest.VerticalBarEdge(core.VerticalBarLeading)
	trailing := nsgotest.VerticalBarEdge(core.VerticalBarTrailing)
	unspecified := nsgotest.VerticalBarEdge(core.VerticalBarUnspecified)
	display := core.DisplayInfo{ID: "fixture", RefreshRate: 120}
	full := nsgotest.Environment(core.Environment{
		OS: core.OSWindows, Idiom: core.IdiomPhone,
		Dark: !platform.dark, ReduceMotion: !platform.reduce, Camera: !platform.camera, CanReadFrontmostApp: false,
		VerticalBarEdge: core.VerticalBarTrailing, Displays: []core.DisplayInfo{display}, DisplayID: display.ID,
	})
	for _, tc := range []struct {
		name string
		opts []nsgotest.Option
		edge core.VerticalBarEdge
		full bool
	}{
		{"edge only", []nsgotest.Option{leading}, core.VerticalBarLeading, false},
		{"unspecified edge only", []nsgotest.Option{unspecified}, platform.edge, false},
		{"idiom only", []nsgotest.Option{nsgotest.Idiom(core.IdiomPhone)}, platform.edge, false},
		{"full only", []nsgotest.Option{full}, core.VerticalBarTrailing, true},
		{"edge before full", []nsgotest.Option{leading, full}, core.VerticalBarLeading, true},
		{"edge after full", []nsgotest.Option{full, leading}, core.VerticalBarLeading, true},
		{"last edge is unspecified", []nsgotest.Option{trailing, full, unspecified}, platform.edge, true},
		{"no options", nil, platform.edge, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := platform
			want.edge = tc.edge
			if tc.full {
				want.dark, want.reduce, want.camera, want.frontmost = !want.dark, !want.reduce, !want.camera, false
			}
			// AppKit may choose different displays when opening different windows.
			app, got := start(t, tc.opts...)
			if tc.full && got.display != display {
				t.Errorf("current display = %+v, want %+v", got.display, display)
			}
			if got.settings != want {
				t.Errorf("app environment = %+v, want %+v", got.settings, want)
			}

			if tc.name == "edge only" || tc.name == "no options" {
				app.SetVerticalBarEdge(core.VerticalBarTrailing)
				want.edge = core.VerticalBarTrailing
				check(t, app, "after setting the edge", want)
				app.SetVerticalBarEdge(core.VerticalBarUnspecified)
				want.edge = platform.edge
				check(t, app, "after restoring the platform edge", want)
			}
		})
	}

	t.Run("full setter", func(t *testing.T) {
		app, _ := start(t, leading, full, nsgotest.Locale("ja-JP"))
		want := platform
		want.dark, want.reduce, want.camera, want.frontmost = !platform.dark, !platform.reduce, !platform.camera, false
		want.edge, want.locale = core.VerticalBarTrailing, "ja-JP"
		app.SetVerticalBarEdge(core.VerticalBarTrailing)
		check(t, app, "after setting the edge over startup options", want)

		env := core.Environment{
			Dark: platform.dark, ReduceMotion: platform.reduce, Camera: !platform.camera,
			VerticalBarEdge: core.VerticalBarLeading, Locale: "fr-FR",
		}
		app.SetEnvironment(env)
		want.dark, want.reduce = env.Dark, env.ReduceMotion
		want.edge, want.locale = env.VerticalBarEdge, env.Locale
		check(t, app, "after replacing the environment", want)
		app.SetVerticalBarEdge(core.VerticalBarTrailing)
		want.edge = core.VerticalBarTrailing
		check(t, app, "after setting the edge over the full setter", want)
		app.SetVerticalBarEdge(core.VerticalBarUnspecified)
		want.edge = platform.edge
		check(t, app, "after restoring the platform edge over the full setter", want)
	})
}
