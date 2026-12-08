package core_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestEnvAccessibilityPreferences(t *testing.T) {
	base := core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone}
	for _, tc := range []struct {
		name   string
		mutate func(*core.Environment)
	}{
		{"Captions", func(e *core.Environment) { e.Captions = true }},
		{"MonoAudio", func(e *core.Environment) { e.MonoAudio = true }},
		{"DifferentiateWithoutColor", func(e *core.Environment) { e.DifferentiateWithoutColor = true }},
		{"DimFlashingLights", func(e *core.Environment) { e.DimFlashingLights = true }},
		{"SwitchControl", func(e *core.Environment) { e.SwitchControl = true }},
	} {
		other := base
		tc.mutate(&other)
		if base.Equal(other) {
			t.Errorf("Environment.Equal ignored %s", tc.name)
		}
	}

	var captionsRuns, monoRuns, diffRuns, dimRuns, switchRuns int
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		e := cx.Env()
		return core.View{Children: []core.Node{
			core.Text{TestID: "captions", ContentFunc: func() string {
				captionsRuns++
				return fmt.Sprintf("%v", e.Captions())
			}},
			core.Text{TestID: "mono", ContentFunc: func() string {
				monoRuns++
				return fmt.Sprintf("%v", e.MonoAudio())
			}},
			core.Text{TestID: "diff", ContentFunc: func() string {
				diffRuns++
				return fmt.Sprintf("%v", e.DifferentiateWithoutColor())
			}},
			core.Text{TestID: "dim", ContentFunc: func() string {
				dimRuns++
				return fmt.Sprintf("%v", e.DimFlashingLights())
			}},
			core.Text{TestID: "switch", ContentFunc: func() string {
				switchRuns++
				return fmt.Sprintf("%v", e.SwitchControl())
			}},
		}}
	}, nsgotest.Environment(core.Environment{
		OS:                        core.OSIOS,
		Captions:                  true,
		MonoAudio:                 false,
		DifferentiateWithoutColor: true,
		DimFlashingLights:         false,
		SwitchControl:             true,
	}))

	check := func(captions, mono, diff, dim, sw string) {
		t.Helper()
		for id, want := range map[string]string{
			"captions": captions,
			"mono":     mono,
			"diff":     diff,
			"dim":      dim,
			"switch":   sw,
		} {
			if got := app.Find("id:" + id).Text; got != want {
				t.Errorf("%s = %q, want %q", id, got, want)
			}
		}
	}
	check("true", "false", "true", "false", "true")

	// Flip only DimFlashingLights and MonoAudio; unrelated signals must not re-run.
	prevCaptions, prevDiff, prevSwitch := captionsRuns, diffRuns, switchRuns
	app.SetEnvironment(core.Environment{
		OS:                        core.OSIOS,
		Captions:                  true,
		MonoAudio:                 true,
		DifferentiateWithoutColor: true,
		DimFlashingLights:         true,
		SwitchControl:             true,
	})
	check("true", "true", "true", "true", "true")
	if captionsRuns != prevCaptions || diffRuns != prevDiff || switchRuns != prevSwitch {
		t.Errorf("unchanged signals re-ran: captions %d->%d, diff %d->%d, switch %d->%d",
			prevCaptions, captionsRuns, prevDiff, diffRuns, prevSwitch, switchRuns)
	}
	if monoRuns <= 1 || dimRuns <= 1 {
		t.Errorf("changed signals did not re-run: mono=%d dim=%d", monoRuns, dimRuns)
	}

	// Toggle all back to false.
	app.SetEnvironment(core.Environment{OS: core.OSIOS})
	check("false", "false", "false", "false", "false")
}
