package base_test

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestLinkOpenSystemAllowlistsSchemes(t *testing.T) {
	var reported []string
	links := []struct {
		id      string
		href    string
		schemes []string
	}{
		{"https", "https://nsgo.dev", nil},
		{"upper", "HTTPS://example.com/docs", nil},
		{"mailto", "mailto:ada@nsgo.dev", nil},
		{"tel", "tel:+15550100", nil},
		{"searchms", `search-ms:query=invoice&crumb=location:\\attacker.example\share`, nil},
		{"msdt", "ms-msdt:/id", nil},
		{"office", "ms-officecmd:foo", nil},
		{"smb", "smb://attacker.example/share/x", nil},
		{"js", "javascript:alert(1)", nil},
		{"slack-blocked", "slack://open", nil},
		{"slack-allowed", "slack://open", []string{"slack"}},
		{"js-optin", "javascript:alert(1)", []string{"javascript"}},
		{"searchms-optin", "search-ms:query=x", []string{"search-ms"}},
	}

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		var children []core.Node
		for _, l := range links {
			children = append(children, base.Link{
				TestID:      l.id,
				Href:        l.href,
				LinkSchemes: l.schemes,
				OnOpen:      func(href string) { reported = append(reported, href) },
				Style:       core.Style{Height: core.Pt(24)},
				Children:    []core.Node{core.Text{Content: l.id}},
			})
		}
		return core.View{Children: children}
	})

	for _, l := range links {
		app.Press(l.id)
	}

	if len(reported) != len(links) {
		t.Fatalf("OnOpen called %d times, want %d", len(reported), len(links))
	}
	wantOpened := []string{
		"https://nsgo.dev",
		"HTTPS://example.com/docs",
		"mailto:ada@nsgo.dev",
		"tel:+15550100",
		"slack://open",
	}
	if !slices.Equal(app.OpenedURLs, wantOpened) {
		t.Errorf("OpenedURLs = %v, want %v", app.OpenedURLs, wantOpened)
	}
}
