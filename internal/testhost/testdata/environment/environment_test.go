package environment_test

import (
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
		dark, reduce, camera, frontmost bool
	}
	type snapshot struct {
		settings
		display core.DisplayInfo
	}
	read := func(t *testing.T, opts ...nsgotest.Option) snapshot {
		t.Helper()
		first := make(chan snapshot, 1)
		nsgotest.Start(t, func(cx *core.Scope) core.Node {
			e := cx.Env()
			s := snapshot{
				settings: settings{
					os: e.OS(), idiom: e.Idiom(), edge: e.VerticalBarEdge(),
					dark: e.Dark(), reduce: e.ReduceMotion(), camera: e.CanTakePhoto(), frontmost: cx.CanReadFrontmostApp(),
				},
				display: e.Display(),
			}
			select {
			case first <- s:
			default:
			}
			return core.Text{Content: "Environment"}
		}, opts...)
		select {
		case s := <-first:
			return s
		default:
			t.Fatal("the app did not report its environment on first render")
			return snapshot{}
		}
	}

	platform := read(t).settings
	if platform.os != core.OSMacOS || platform.idiom != core.IdiomDesktop || !platform.frontmost {
		t.Fatalf("no options: expected the AppKit environment, got %+v", platform)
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
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := platform
			want.edge = tc.edge
			if tc.full {
				want.dark, want.reduce, want.camera, want.frontmost = !want.dark, !want.reduce, !want.camera, false
			}
			// AppKit may choose different displays when opening different windows.
			got := read(t, tc.opts...)
			if tc.full && got.display != display {
				t.Errorf("current display = %+v, want %+v", got.display, display)
			}
			if got.settings != want {
				t.Errorf("app environment = %+v, want %+v", got.settings, want)
			}
		})
	}
}
