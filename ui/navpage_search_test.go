package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
)

func TestNavPageHeaderSearchAcrossPlatforms(t *testing.T) {
	type item struct {
		name   string
		unread bool
	}
	allItems := []item{
		{name: "Apple invoice", unread: true},
		{name: "Banana memo", unread: false},
		{name: "Apricot receipt", unread: true},
	}

	iosEnv := phoneEnv
	iosEnv.OS, iosEnv.Idiom, iosEnv.HeaderHeight, iosEnv.LargeHeaderHeight = core.OSIOS, core.IdiomPhone, 44, 96
	androidEnv := phoneEnv
	androidEnv.OS, androidEnv.Idiom, androidEnv.HeaderHeight, androidEnv.LargeHeaderHeight = core.OSAndroid, core.IdiomPhone, 64, 152
	macEnv := desktopEnv
	macEnv.OS = core.OSMacOS
	linuxEnv := desktopEnv
	linuxEnv.OS = core.OSLinux
	webEnv := desktopEnv
	webEnv.OS = core.OSWeb

	cases := []struct {
		name       string
		env        core.Environment
		wantNative bool
	}{
		{"ios", iosEnv, true},
		{"android", androidEnv, true},
		{"macos", macEnv, true},
		{"linux", linuxEnv, false},
		{"web", webEnv, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var (
				submits []string
				cancels int
			)
			app, _ := start(t, tc.env, func(cx *core.Scope) core.Node {
				query := core.NewSignal(cx, "")
				scope := core.NewSignal(cx, 0)
				nav := base.NewNav(cx, "list")
				return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, _ string, _ func() int) base.NavPage {
					filtered := func() []item {
						q := strings.ToLower(query.Get())
						s := scope.Get()
						var out []item
						for _, it := range allItems {
							if s == 1 && !it.unread {
								continue
							}
							if q != "" && !strings.Contains(strings.ToLower(it.name), q) {
								continue
							}
							out = append(out, it)
						}
						return out
					}
					return NavPage(cx, base.NavPage{
						Title:            "Mail",
						TestID:           "mail-page",
						HeaderLargeTitle: true,
						Search: &core.HeaderSearch{
							TextFunc:          query.Get,
							Placeholder:       "Search mail",
							HideWhenScrolling: true,
							Scopes:            []string{"All", "Unread"},
							SelectedScopeFunc: scope.Get,
							TestID:            "mail-search",
							OnChange:          query.Set,
							OnSubmit:          func(s string) { submits = append(submits, s) },
							OnCancel:          func() { cancels++ },
							OnScopeChange:     scope.Set,
						},
						Children: []core.Node{
							core.Each(filtered, func(it item) string { return it.name }, func(_ *core.Scope, it func() item, _ func() int) core.Node {
								return core.Text{Content: it().name}
							}),
						},
					}, NavHeader{TestID: "mail-header"})
				})
			})

			page := app.Find("id:mail-page")
			if tc.wantNative {
				if page.Screen.Search == nil || !page.Screen.Search.HideWhenScrolling {
					t.Fatalf("%s: expected native Screen.Search with HideWhenScrolling=true, got %+v", tc.name, page.Screen.Search)
				}
			} else {
				if page.Screen.Search != nil {
					t.Fatalf("%s: expected drawn NavHeader search without duplicate Screen.Search, got %+v", tc.name, page.Screen.Search)
				}
			}

			// Exactly one RoleSearchField ("searchbox") must be discoverable.
			fields := app.Query("role:searchbox")
			if len(fields) != 1 {
				t.Fatalf("%s: found %d role:searchbox views, want 1", tc.name, len(fields))
			}

			// Typing into role:searchbox filters the list via OnChange.
			app.Type("role:searchbox", "ap")
			if !app.Exists("Apple invoice") || !app.Exists("Apricot receipt") || app.Exists("Banana memo") {
				t.Fatalf("%s: list did not filter for 'ap'\n%s", tc.name, app.Dump())
			}

			// Submitting calls OnSubmit with the current query.
			app.Submit("role:searchbox")
			if !slices.Equal(submits, []string{"ap"}) {
				t.Fatalf("%s: submits = %v, want [ap]", tc.name, submits)
			}

			// Cancelling via Escape clears text and invokes OnCancel, restoring the full list.
			app.Key("escape")
			if cancels != 1 {
				t.Fatalf("%s: cancels = %d, want 1", tc.name, cancels)
			}
			if !app.Exists("Banana memo") {
				t.Fatalf("%s: list did not restore after Escape cancel", tc.name)
			}

			// Switching scopes via role:tab filters to Unread.
			app.Press("role:tab Unread")
			if !app.Exists("Apple invoice") || app.Exists("Banana memo") {
				t.Fatalf("%s: scope switch to Unread did not filter list", tc.name)
			}
		})
	}
}
