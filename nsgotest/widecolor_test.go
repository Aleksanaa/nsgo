package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestEnvWideColor(t *testing.T) {
	var gotDefault bool
	Start(t, func(cx *core.Scope) core.Node {
		gotDefault = cx.Env().WideColor()
		return core.View{}
	})
	if gotDefault {
		t.Fatal("Env.WideColor() defaulted to true in headless test without Environment override")
	}

	var gotWide bool
	Start(t, func(cx *core.Scope) core.Node {
		gotWide = cx.Env().WideColor()
		return core.View{}
	}, Environment(core.Environment{WideColor: true}))
	if !gotWide {
		t.Fatal("Env.WideColor() = false when Environment{WideColor: true} was set")
	}
}
