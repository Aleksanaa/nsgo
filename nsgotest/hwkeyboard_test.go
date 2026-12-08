package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestEnvHardwareKeyboardInHeadlessTests(t *testing.T) {
	if onTarget() {
		t.Skip("exercises headless Environment overrides for arbitrary OSes")
	}

	root := func(cx *core.Scope) core.Node {
		return core.Text{
			TestID: "status",
			ContentFunc: func() string {
				if cx.Env().HardwareKeyboard() {
					return "attached"
				}
				return "detached"
			},
		}
	}

	// Default headless phone starts detached, and setting HardwareKeyboard flips it reactively.
	app := Start(t, root)
	if got := app.Find("id:status").Text; got != "detached" {
		t.Fatalf("default headless HardwareKeyboard = %q, want detached", got)
	}
	app.SetEnvironment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: true})
	if got := app.Find("id:status").Text; got != "attached" {
		t.Fatalf("after attach on iPad = %q, want attached", got)
	}
	app.SetEnvironment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: false})
	if got := app.Find("id:status").Text; got != "detached" {
		t.Fatalf("after detach on iPad = %q, want detached", got)
	}

	// Starting with HardwareKeyboard set via nsgotest.Environment reports true on first render.
	for _, tc := range []struct {
		name string
		env  core.Environment
		want string
	}{
		{"iPad attached", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: true}, "attached"},
		{"iPad detached", core.Environment{OS: core.OSIOS, Idiom: core.IdiomTablet, HardwareKeyboard: false}, "detached"},
		{"Android tablet attached", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTablet, HardwareKeyboard: true}, "attached"},
		{"Android tablet detached", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomTablet, HardwareKeyboard: false}, "detached"},
		{"macOS desktop", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}, "attached"},
		{"Windows desktop", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop}, "attached"},
		{"Linux desktop", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop}, "attached"},
		{"web detached", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop}, "detached"},
		{"web attached", core.Environment{OS: core.OSWeb, Idiom: core.IdiomDesktop, HardwareKeyboard: true}, "attached"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := Start(t, root, Environment(tc.env))
			if got := a.Find("id:status").Text; got != tc.want {
				t.Errorf("%s: status = %q, want %q", tc.name, got, tc.want)
			}
		})
	}
}
