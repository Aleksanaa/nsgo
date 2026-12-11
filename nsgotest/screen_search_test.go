package nsgotest_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestHeaderSearchRoleSearchField(t *testing.T) {
	items := []struct {
		title string
		scope int
	}{
		{"Design doc", 0},
		{"Deployment checklist", 1},
		{"Daily notes", 0},
	}

	var (
		submits []string
		cancels int
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		query := core.NewSignal(cx, "")
		scope := core.NewSignal(cx, 0)
		nav := base.NewNav(cx, "docs")
		return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, _ string, _ func() int) base.NavPage {
			filtered := func() []string {
				q := strings.ToLower(query.Get())
				s := scope.Get()
				var out []string
				for _, it := range items {
					if s == 1 && it.scope != 1 {
						continue
					}
					if q != "" && !strings.Contains(strings.ToLower(it.title), q) {
						continue
					}
					out = append(out, it.title)
				}
				return out
			}
			return base.NavPage{
				Title:            "Docs",
				TestID:           "docs-screen",
				HeaderLargeTitle: true,
				Search: &core.HeaderSearch{
					TextFunc:          query.Get,
					Placeholder:       "Search docs",
					HideWhenScrolling: true,
					Scopes:            []string{"All", "Ops"},
					SelectedScopeFunc: scope.Get,
					TestID:            "docs-search",
					OnChange:          query.Set,
					OnSubmit:          func(s string) { submits = append(submits, s) },
					OnCancel:          func() { cancels++ },
					OnScopeChange:     scope.Set,
				},
				Children: []core.Node{
					core.Each(filtered, func(s string) string { return s }, func(_ *core.Scope, s func() string, _ func() int) core.Node {
						return core.Text{Content: s()}
					}),
				},
			}
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, HeaderHeight: 44, LargeHeaderHeight: 96}))

	scr := app.Find("id:docs-screen").Screen
	if scr.Search == nil || !scr.Search.HideWhenScrolling || scr.Search.Placeholder != "Search docs" {
		t.Fatalf("screen Search = %+v", scr.Search)
	}

	// Find by role:searchbox (core.RoleSearchField), type to filter, and verify filtered list.
	f := app.Find("role:searchbox")
	if f.Props.Role != core.RoleSearchField || f.Props.TestID != "docs-search" {
		t.Fatalf("searchbox props = %+v, want RoleSearchField & TestID docs-search", f.Props)
	}
	app.Type("role:searchbox", "deploy")
	if !app.Exists("Deployment checklist") || app.Exists("Design doc") {
		t.Fatalf("filtered list unexpected:\n%s", app.Dump())
	}

	// Submit triggers OnSubmit.
	app.Submit("role:searchbox")
	if !slices.Equal(submits, []string{"deploy"}) {
		t.Fatalf("submits = %v, want [deploy]", submits)
	}

	// Cancel button clears text and calls OnCancel.
	app.Press("role:button Cancel")
	if cancels != 1 {
		t.Fatalf("cancels = %d, want 1", cancels)
	}
	if !app.Exists("Design doc") || !app.Exists("Daily notes") {
		t.Fatalf("list not restored after cancel:\n%s", app.Dump())
	}

	// Scope switching calls OnScopeChange and filters.
	app.Press("role:tab Ops")
	if !app.Exists("Deployment checklist") || app.Exists("Design doc") {
		t.Fatalf("list not filtered by scope Ops:\n%s", app.Dump())
	}
}
