package core_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEnvSystemAccent(t *testing.T) {
	base := core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}
	other := base
	other.Accent = core.RGB(0x007aff)
	if base.Equal(other) {
		t.Fatal("Environment.Equal ignored Accent")
	}

	var accentRuns, darkRuns int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e := cx.Env()
		return core.View{Children: []core.Node{
			core.Text{TestID: "accent", ContentFunc: func() string {
				accentRuns++
				c, ok := e.SystemAccent()
				return fmt.Sprintf("%08x:%v", uint32(c), ok)
			}},
			core.Text{TestID: "dark", ContentFunc: func() string {
				darkRuns++
				return fmt.Sprintf("%v", e.Dark())
			}},
		}}
	}, nsgotest.Environment(base))

	check := func(wantAccent, wantDark string) {
		t.Helper()
		if got := app.Find("id:accent").Text; got != wantAccent {
			t.Errorf("accent = %q, want %q", got, wantAccent)
		}
		if got := app.Find("id:dark").Text; got != wantDark {
			t.Errorf("dark = %q, want %q", got, wantDark)
		}
	}
	check("00000000:false", "false")

	prevDark := darkRuns
	app.SetEnvironment(other)
	check("007affff:true", "false")
	if darkRuns != prevDark {
		t.Errorf("Dark re-ran on Accent change: %d -> %d", prevDark, darkRuns)
	}

	prevAccent := accentRuns
	darkOnly := other
	darkOnly.Dark = true
	app.SetEnvironment(darkOnly)
	check("007affff:true", "true")
	if accentRuns != prevAccent {
		t.Errorf("SystemAccent re-ran on Dark-only change: %d -> %d", prevAccent, accentRuns)
	}

	// Clearing Accent returns to (0, false).
	app.SetEnvironment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Dark: true})
	check("00000000:false", "true")
}
