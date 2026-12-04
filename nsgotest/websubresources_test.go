package nsgotest

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebConfigReportsSubresources checks that a web view's WebConfig snapshot reports its subresource policy, as the app wrote it when the view was made, and none for a view without one.
func TestWebConfigReportsSubresources(t *testing.T) {
	if Target() != "" {
		t.Skip("inspects the headless WebConfig snapshot")
	}
	policy := core.WebSubresources{Hosts: []string{"cdn.example.com"}, Schemes: []string{"data", "blob"}}
	app := Start(t, func(*core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.WebView{TestID: "held", Source: core.WebHTML(`<img src="https://tracker.example/p">`, ""), Subresources: &policy,
				Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}},
			core.WebView{TestID: "open", Source: core.WebHTML("<p>hi</p>", ""), Style: core.Style{Width: core.Pt(100), Height: core.Pt(100)}},
		}}
	})
	policy.Hosts[0] = "changed.example"
	got := app.Find("id:held").Web.Subresources
	if got == nil || !slices.Equal(got.Hosts, []string{"cdn.example.com"}) || !slices.Equal(got.Schemes, []string{"data", "blob"}) {
		t.Fatalf("Subresources = %+v, want the policy as the view was made with it", got)
	}
	if got.Allows("https://tracker.example/p") || !got.Allows("data:image/png;base64,AAAA") {
		t.Error("the reported policy does not allow what the app's does")
	}
	if open := app.Find("id:open").Web.Subresources; open != nil {
		t.Errorf("a view without a policy reports %+v", open)
	}
}
