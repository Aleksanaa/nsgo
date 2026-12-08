//go:build nsgo_noshader

package chat

import (
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEffortNoShaderDegrades checks that EffortPicker mounts, opens its panel
// and lets the user pick a level without panicking or mounting shader views
// when built with nsgo_noshader.
func TestEffortNoShaderDegrades(t *testing.T) {
	if p := chatEffortIcon(); p != nil {
		t.Fatalf("chatEffortIcon() = %v, want nil in nsgo_noshader build", p)
	}
	if p := chatEffortPanel(); p != nil {
		t.Fatalf("chatEffortPanel() = %v, want nil in nsgo_noshader build", p)
	}

	chosen := ""
	app := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		v := core.NewSignal(cx, "off")
		return EffortPicker{
			Label:    "Effort",
			Selected: v.Get,
			OnChange: func(id string) { chosen = id; v.Set(id) },
			Off:      true,
			TestID:   "effort",
			Levels:   []Option{{ID: "off", Label: "Off"}, {ID: "low", Label: "Low"}, {ID: "max", Label: "Top"}},
		}
	})
	if !app.Exists("id:effort") {
		t.Fatal("EffortPicker trigger failed to mount in nsgo_noshader build")
	}
	if hasShaderView(rootOf(app.Find("id:effort"))) {
		t.Fatal("mounted a shader view on trigger in nsgo_noshader build")
	}

	app.Press("id:effort")
	app.Settle()
	if !app.Exists("id:effort-bar") {
		t.Fatal("EffortPicker panel failed to open in nsgo_noshader build")
	}
	if hasShaderView(rootOf(app.Find("id:effort-bar"))) {
		t.Fatal("mounted a shader view on panel in nsgo_noshader build")
	}

	track := app.Find("id:effort-bar").Children[0]
	app.Touch("view:"+strconv.Itoa(int(track.ID)), core.Point{X: track.Frame.Size.Width / 2, Y: 2}).Lift()
	if chosen != "low" {
		t.Fatalf("touch chose %q, want %q", chosen, "low")
	}

	app.Key("end")
	if chosen != "max" {
		t.Fatalf("End chose %q, want %q", chosen, "max")
	}
	if got := app.Find("role:adjustable").Props.Value.Text; got != "Top" {
		t.Fatalf("thumb value text = %q, want %q", got, "Top")
	}
}

func rootOf(v *nsgotest.View) *nsgotest.View {
	for v != nil && v.Parent != nil {
		v = v.Parent
	}
	return v
}

func hasShaderView(v *nsgotest.View) bool {
	if v == nil {
		return false
	}
	if v.Kind == nsgotest.KindShader {
		return true
	}
	for _, child := range v.Children {
		if hasShaderView(child) {
			return true
		}
	}
	return false
}
