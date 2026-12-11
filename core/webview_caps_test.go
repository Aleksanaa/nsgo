package core_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type webCapsAccess struct {
	hosts   []string
	schemes []string
}

func (a webCapsAccess) Allows(req core.AccessRequest) bool {
	if req.Permission != core.AccessWebView {
		return false
	}
	if req.Method == core.AccessCookies {
		return true
	}
	for _, h := range a.hosts {
		if h == "*" || strings.Contains(req.Resource, "://"+h) {
			return true
		}
	}
	return false
}

func (a webCapsAccess) WebHosts() []string   { return a.hosts }
func (a webCapsAccess) WebSchemes() []string { return a.schemes }

func TestEnvWebViewCapabilitiesAndIsolatedDataStore(t *testing.T) {
	// Environment.Equal detects changes to HasIsolatedWebDataStore and every WebViewCapabilities field.
	base := core.Environment{HasWebView: true}
	if base.Equal(core.Environment{HasWebView: true, HasIsolatedWebDataStore: true}) {
		t.Fatal("Environment.Equal ignored HasIsolatedWebDataStore")
	}
	for _, diff := range []core.WebViewCapabilities{
		{IsolatedDataStore: true},
		{FilterNavigation: true},
		{RestrictSubresources: true},
		{HandleSchemes: true},
		{Proxy: true},
	} {
		if base.Equal(core.Environment{HasWebView: true, WebViewCapabilities: diff}) {
			t.Fatalf("Environment.Equal ignored WebViewCapabilities %+v", diff)
		}
	}

	var env *core.Env
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		env = cx.Env()
		return core.Text{
			TestID: "cap",
			ContentFunc: func() string {
				if env.HasIsolatedWebDataStore() {
					return "isolated"
				}
				return "shared"
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSWeb, HasWebView: true}))

	if !env.HasWebView() {
		t.Fatal("HasWebView() = false, want true")
	}
	if env.HasIsolatedWebDataStore() {
		t.Fatal("Web: HasIsolatedWebDataStore() = true, want false")
	}
	if got := env.WebViewCapabilities(); got != (core.WebViewCapabilities{}) {
		t.Fatalf("Web: WebViewCapabilities() = %+v, want zero", got)
	}
	if got := app.Find("id:cap").Text; got != "shared" {
		t.Fatalf("initial reactive label = %q, want shared", got)
	}

	// Setting HasIsolatedWebDataStore alone syncs into WebViewCapabilities.IsolatedDataStore.
	app.SetEnvironment(core.Environment{
		OS:                      core.OSMacOS,
		Idiom:                   core.IdiomDesktop,
		HasWebView:              true,
		HasIsolatedWebDataStore: true,
	})
	if !env.HasIsolatedWebDataStore() || !env.WebViewCapabilities().IsolatedDataStore {
		t.Fatalf("sync from HasIsolatedWebDataStore failed: flag=%v caps=%+v",
			env.HasIsolatedWebDataStore(), env.WebViewCapabilities())
	}
	if got := app.Find("id:cap").Text; got != "isolated" {
		t.Fatalf("reactive label after update = %q, want isolated", got)
	}

	// Setting WebViewCapabilities.IsolatedDataStore syncs into HasIsolatedWebDataStore.
	full := core.WebViewCapabilities{
		IsolatedDataStore:    true,
		FilterNavigation:     true,
		RestrictSubresources: true,
		HandleSchemes:        true,
		Proxy:                true,
	}
	app.SetEnvironment(core.Environment{
		OS:                  core.OSWindows,
		Idiom:               core.IdiomDesktop,
		HasWebView:          true,
		WebViewCapabilities: full,
	})
	if !env.HasIsolatedWebDataStore() || env.WebViewCapabilities() != full {
		t.Fatalf("full desktop caps = (flag=%v, caps=%+v), want (true, %+v)",
			env.HasIsolatedWebDataStore(), env.WebViewCapabilities(), full)
	}

	// HasWebView: false always zeroes WebViewCapabilities and HasIsolatedWebDataStore.
	app.SetEnvironment(core.Environment{
		OS:                      core.OSIOS,
		Idiom:                   core.IdiomTV,
		HasWebView:              false,
		HasIsolatedWebDataStore: true,
		WebViewCapabilities:     full,
	})
	if env.HasWebView() || env.HasIsolatedWebDataStore() || env.WebViewCapabilities() != (core.WebViewCapabilities{}) {
		t.Fatalf("tvOS without WebView reported has=%v isolated=%v caps=%+v, want all false",
			env.HasWebView(), env.HasIsolatedWebDataStore(), env.WebViewCapabilities())
	}
}

func TestWebViewNamedDataStoreStrictIsolationAndFailClosed(t *testing.T) {
	// 1. Supported target (default nsgotest environment): two distinct named profiles
	//    isolate cookies strictly and mount their WebViews cleanly.
	var supportedScope *core.Scope
	var supportedErrs []error
	size := core.Style{Width: core.Pt(100), Height: core.Pt(40)}
	supported := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		supportedScope = cx
		return core.View{Children: []core.Node{
			core.WebView{
				TestID:    "acct-a",
				Source:    core.WebSrc("https://app.example/a"),
				DataStore: "acct-a",
				Style:     size,
				OnError:   func(err error) { supportedErrs = append(supportedErrs, err) },
			},
			core.WebView{
				TestID:    "acct-b",
				Source:    core.WebSrc("https://app.example/b"),
				DataStore: "acct-b",
				Style:     size,
				OnError:   func(err error) { supportedErrs = append(supportedErrs, err) },
			},
		}}
	})
	if !supportedScope.Env().HasIsolatedWebDataStore() {
		t.Fatal("default nsgotest environment should report HasIsolatedWebDataStore() == true")
	}
	if len(supportedErrs) != 0 {
		t.Fatalf("supported target reported unexpected errors: %v", supportedErrs)
	}
	if got := supported.Find("id:acct-a").Web; got.DataStore != "acct-a" || got.Source.Src != "https://app.example/a" {
		t.Fatalf("acct-a WebConfig = %+v, want DataStore=acct-a Source=https://app.example/a", got)
	}
	if got := supported.Find("id:acct-b").Web; got.DataStore != "acct-b" || got.Source.Src != "https://app.example/b" {
		t.Fatalf("acct-b WebConfig = %+v, want DataStore=acct-b Source=https://app.example/b", got)
	}
	supported.Post(func() {
		supportedScope.SetWebCookiesIn("acct-a", []core.WebCookie{{Name: "token", Value: "aaa", Domain: "app.example", Secure: true}}, nil)
		supportedScope.SetWebCookiesIn("acct-b", []core.WebCookie{{Name: "token", Value: "bbb", Domain: "app.example", Secure: true}}, nil)
	})
	supported.Settle()
	var cookiesA, cookiesB, cookiesDef []core.WebCookie
	supported.Post(func() {
		supportedScope.WebCookies(core.WebCookieFilter{DataStore: "acct-a"}, func(c []core.WebCookie, err error) {
			if err != nil {
				t.Errorf("WebCookies(acct-a): %v", err)
			}
			cookiesA = c
		})
		supportedScope.WebCookies(core.WebCookieFilter{DataStore: "acct-b"}, func(c []core.WebCookie, err error) {
			if err != nil {
				t.Errorf("WebCookies(acct-b): %v", err)
			}
			cookiesB = c
		})
		supportedScope.WebCookies(core.WebCookieFilter{}, func(c []core.WebCookie, err error) {
			if err != nil {
				t.Errorf("WebCookies(default): %v", err)
			}
			cookiesDef = c
		})
	})
	supported.Settle()
	if len(cookiesA) != 1 || cookiesA[0].Value != "aaa" {
		t.Fatalf("acct-a cookies = %+v, want token=aaa", cookiesA)
	}
	if len(cookiesB) != 1 || cookiesB[0].Value != "bbb" {
		t.Fatalf("acct-b cookies = %+v, want token=bbb", cookiesB)
	}
	if len(cookiesDef) != 0 {
		t.Fatalf("default store leaked named profile cookies: %+v", cookiesDef)
	}

	// 2. Unsupported target (e.g. Android without ProfileStore): named DataStore
	//    must fail closed rather than silently loading in the shared default store.
	var namedRef core.Ref
	var namedErrs, incogErrs, sharedErrs []error
	unsupported := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.View{Children: []core.Node{
			core.WebView{
				TestID:    "named",
				Ref:       &namedRef,
				Source:    core.WebSrc("https://acct-a.example/dashboard"),
				DataStore: "acct-a",
				Style:     size,
				OnError:   func(err error) { namedErrs = append(namedErrs, err) },
			},
			core.WebView{
				TestID:    "incognito-with-name",
				Source:    core.WebSrc("https://incog.example/"),
				DataStore: "acct-a",
				Incognito: true,
				Style:     size,
				OnError:   func(err error) { incogErrs = append(incogErrs, err) },
			},
			core.WebView{
				TestID:  "shared",
				Source:  core.WebSrc("https://shared.example/"),
				Style:   size,
				OnError: func(err error) { sharedErrs = append(sharedErrs, err) },
			},
		}}
	}, nsgotest.Environment(core.Environment{
		OS:                      core.OSAndroid,
		Idiom:                   core.IdiomPhone,
		HasWebView:              true,
		HasIsolatedWebDataStore: false,
		WebViewCapabilities:     core.WebViewCapabilities{FilterNavigation: true},
	}))

	// Named view must NOT have emitted an ItemWeb to the backend.
	if got := unsupported.Find("id:named").Web; got.Source != (core.WebSource{}) || got.DataStore != "" {
		t.Fatalf("unsupported named DataStore emitted ItemWeb %+v, want zero (fail closed)", got)
	}
	if len(namedErrs) != 1 {
		t.Fatalf("named OnError count = %d (%v), want 1", len(namedErrs), namedErrs)
	}
	var we *core.WebError
	if !errors.As(namedErrs[0], &we) || we.URL != "https://acct-a.example/dashboard" {
		t.Fatalf("named OnError = %#v, want *WebError for https://acct-a.example/dashboard", namedErrs[0])
	}
	if !errors.Is(namedErrs[0], core.ErrWebDataStoreUnsupported) || !errors.Is(namedErrs[0], errors.ErrUnsupported) || core.ErrorCode(namedErrs[0]) != core.CodeUnavailable {
		t.Fatalf("named OnError = %v (code %q), want ErrWebDataStoreUnsupported / ErrUnsupported / CodeUnavailable",
			namedErrs[0], core.ErrorCode(namedErrs[0]))
	}

	// Ref.Load on the blocked view must also fail closed rather than loading into the shared store.
	unsupported.Post(func() {
		namedRef.Load(core.WebSrc("https://acct-a.example/settings"))
	})
	unsupported.Settle()
	if len(namedErrs) != 2 || !errors.Is(namedErrs[1], core.ErrWebDataStoreUnsupported) {
		t.Fatalf("Ref.Load on unsupported DataStore: errs = %v, want second ErrWebDataStoreUnsupported", namedErrs)
	}
	if got := unsupported.Find("id:named").Web; got.Source != (core.WebSource{}) || got.DataStore != "" {
		t.Fatalf("Ref.Load unexpectedly loaded blocked view: %+v", got)
	}

	// Ref.Evaluate on the blocked view settles immediately with ErrWebDataStoreUnsupported.
	var evalErr error
	evalCalls := 0
	unsupported.Post(func() {
		namedRef.Evaluate("1+1", func(_ string, err error) {
			evalCalls++
			evalErr = err
		})
	})
	unsupported.Settle()
	if evalCalls != 1 || !errors.Is(evalErr, core.ErrWebDataStoreUnsupported) {
		t.Fatalf("Evaluate on blocked DataStore view: calls=%d err=%v, want 1 call with ErrWebDataStoreUnsupported", evalCalls, evalErr)
	}

	// Incognito takes precedence over DataStore, and default shared views still load normally.
	if len(incogErrs) != 0 {
		t.Fatalf("Incognito+DataStore reported errors: %v", incogErrs)
	}
	if got := unsupported.Find("id:incognito-with-name").Web; !got.Incognito || got.Source.Src != "https://incog.example/" {
		t.Fatalf("Incognito+DataStore WebConfig = %+v, want Incognito view loaded", got)
	}
	if len(sharedErrs) != 0 {
		t.Fatalf("shared view reported errors: %v", sharedErrs)
	}
	if got := unsupported.Find("id:shared").Web; got.Source.Src != "https://shared.example/" {
		t.Fatalf("shared view WebConfig = %+v, want https://shared.example/", got)
	}
}

func TestNamedDataStoreCookieOperationsFailClosedWhenUnsupported(t *testing.T) {
	var scope *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, nsgotest.Environment(core.Environment{
		OS:                      core.OSAndroid,
		Idiom:                   core.IdiomPhone,
		HasWebView:              true,
		HasIsolatedWebDataStore: false,
	}))

	// Default shared store works.
	var defSetErr error
	app.Post(func() {
		scope.SetWebCookies([]core.WebCookie{{Name: "shared", Value: "keep", Domain: "example.com", Secure: true}}, func(err error) {
			defSetErr = err
		})
	})
	app.Settle()
	if defSetErr != nil || len(app.WebCookies) != 1 {
		t.Fatalf("default SetWebCookies: err=%v store=%+v", defSetErr, app.WebCookies)
	}

	// All named-store operations fail closed with ErrWebDataStoreUnsupported without touching default store.
	var setErr, setEmptyErr, listErr, clearErr, delErr error
	var listed []core.WebCookie
	app.Post(func() {
		scope.SetWebCookiesIn("acct-a", []core.WebCookie{{Name: "secret", Value: "1", Domain: "example.com", Secure: true}}, func(err error) {
			setErr = err
		})
		scope.SetWebCookiesIn("acct-a", nil, func(err error) {
			setEmptyErr = err
		})
		scope.WebCookies(core.WebCookieFilter{DataStore: "acct-a"}, func(c []core.WebCookie, err error) {
			listed, listErr = c, err
		})
		scope.ClearWebsiteDataIn("acct-a", func(err error) {
			clearErr = err
		})
		scope.DeleteWebsiteDataStore("acct-a", func(err error) {
			delErr = err
		})
	})
	app.Settle()

	for name, err := range map[string]error{
		"SetWebCookiesIn":        setErr,
		"SetWebCookiesIn(empty)": setEmptyErr,
		"WebCookies":             listErr,
		"ClearWebsiteDataIn":     clearErr,
		"DeleteWebsiteDataStore": delErr,
	} {
		if !errors.Is(err, core.ErrWebDataStoreUnsupported) || !errors.Is(err, errors.ErrUnsupported) || core.ErrorCode(err) != core.CodeUnavailable {
			t.Errorf("%s error = %v (code %q), want ErrWebDataStoreUnsupported / ErrUnsupported / CodeUnavailable",
				name, err, core.ErrorCode(err))
		}
	}
	if listed != nil {
		t.Errorf("WebCookies(acct-a) returned %+v, want nil", listed)
	}
	// Shared default store must remain completely untouched.
	if len(app.WebCookies) != 1 || app.WebCookies[0].Name != "shared" || app.WebCookies[0].Value != "keep" {
		t.Fatalf("default store mutated by rejected named operations: %+v", app.WebCookies)
	}
	if len(app.WebDataStores) != 0 || len(app.DeletedWebDataStores) != 0 {
		t.Fatalf("named stores state mutated: stores=%+v deleted=%v", app.WebDataStores, app.DeletedWebDataStores)
	}
}

func TestWebViewUnsupportedRestrictionsFailClosedOnWeb(t *testing.T) {
	webEnv := core.Environment{
		OS:                      core.OSWeb,
		Idiom:                   core.IdiomDesktop,
		HasWebView:              true,
		HasIsolatedWebDataStore: false,
		WebViewCapabilities:     core.WebViewCapabilities{},
	}

	size := core.Style{Width: core.Pt(100), Height: core.Pt(40)}

	t.Run("subresources_schemes_proxy_and_unrestricted", func(t *testing.T) {
		var subHTMLRef core.Ref
		var subURLErrs, subHTMLErrs, schemeErrs, proxyErrs, openURLErrs []error
		policy := &core.WebSubresources{Hosts: []string{"cdn.example"}, Schemes: []string{"data"}}

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.View{Children: []core.Node{
				// Unrestricted external URL works on Web.
				core.WebView{
					TestID:  "open-url",
					Source:  core.WebSrc("https://example.com/"),
					Style:   size,
					OnError: func(err error) { openURLErrs = append(openURLErrs, err) },
				},
				// Subresources on HTML works on Web (via CSP meta in srcdoc).
				core.WebView{
					TestID:       "sub-html",
					Ref:          &subHTMLRef,
					Source:       core.WebHTML("<p>guarded</p>", ""),
					Subresources: policy,
					Style:        size,
					OnError:      func(err error) { subHTMLErrs = append(subHTMLErrs, err) },
				},
				// Subresources on external URL fails closed on Web.
				core.WebView{
					TestID:       "sub-url",
					Source:       core.WebSrc("https://example.com/page"),
					Subresources: policy,
					Style:        size,
					OnError:      func(err error) { subURLErrs = append(subURLErrs, err) },
				},
				// Proxy fails closed on Web.
				core.WebView{
					TestID:  "proxy",
					Source:  core.WebSrc("https://example.com/proxied"),
					Proxy:   core.WebProxy{URL: "socks5://127.0.0.1:1080"},
					Style:   size,
					OnError: func(err error) { proxyErrs = append(proxyErrs, err) },
				},
				// ServeScheme in a child scope fails closed on Web.
				core.Dynamic(func(cx *core.Scope) core.Node {
					if err := cx.ServeScheme("app", func(string) []byte { return []byte("hi") }); err != nil {
						t.Fatal(err)
					}
					return core.WebView{
						TestID:  "custom-scheme",
						Source:  core.WebSrc("app://bundle/index.html"),
						Style:   size,
						OnError: func(err error) { schemeErrs = append(schemeErrs, err) },
					}
				}),
			}}
		}, nsgotest.Environment(webEnv))

		if len(openURLErrs) != 0 || app.Find("id:open-url").Web.Source.Src != "https://example.com/" {
			t.Fatalf("unrestricted URL failed: errs=%v web=%+v", openURLErrs, app.Find("id:open-url").Web)
		}
		if len(subHTMLErrs) != 0 || app.Find("id:sub-html").Web.Source.HTML != "<p>guarded</p>" {
			t.Fatalf("subresources on HTML failed on Web: errs=%v web=%+v", subHTMLErrs, app.Find("id:sub-html").Web)
		}

		// Ref.Load to an external URL on a Subresources view must also fail closed on Web.
		app.Post(func() {
			subHTMLRef.Load(core.WebSrc("https://external.example/next"))
		})
		app.Settle()
		if len(subHTMLErrs) != 1 || !errors.Is(subHTMLErrs[0], core.ErrWebRestrictionUnsupported) || !errors.Is(subHTMLErrs[0], errors.ErrUnsupported) {
			t.Fatalf("Ref.Load(external URL) on Subresources view: errs=%v, want ErrWebRestrictionUnsupported", subHTMLErrs)
		}

		for name, tc := range map[string]struct {
			id   string
			errs []error
		}{
			"sub-url":       {"id:sub-url", subURLErrs},
			"proxy":         {"id:proxy", proxyErrs},
			"custom-scheme": {"id:custom-scheme", schemeErrs},
		} {
			if got := app.Find(tc.id).Web; got.Source != (core.WebSource{}) {
				t.Errorf("%s emitted ItemWeb %+v, want zero (fail closed)", name, got)
			}
			if len(tc.errs) != 1 || !errors.Is(tc.errs[0], core.ErrWebRestrictionUnsupported) || !errors.Is(tc.errs[0], errors.ErrUnsupported) || core.ErrorCode(tc.errs[0]) != core.CodeUnavailable {
				t.Errorf("%s errs = %v, want 1 ErrWebRestrictionUnsupported / ErrUnsupported / CodeUnavailable", name, tc.errs)
			}
		}
	})

	t.Run("restricted_navigation_on_external_url_fails_closed_while_srcdoc_works", func(t *testing.T) {
		var htmlRef core.Ref
		var htmlErrs, extURLErrs, deniedURLErrs, allowAllErrs []error

		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.View{Children: []core.Node{
				core.Dynamic(func(cx *core.Scope) core.Node {
					cx.ProvideAccess(webCapsAccess{
						hosts:   []string{"allowed.example"},
						schemes: []string{"about"},
					})
					return core.View{Children: []core.Node{
						// Guarded srcdoc HTML loads normally.
						core.WebView{
							TestID:  "restricted-html",
							Ref:     &htmlRef,
							Source:  core.WebHTML("<p>guarded</p>", ""),
							Style:   size,
							OnError: func(err error) { htmlErrs = append(htmlErrs, err) },
						},
						// Allowed external URL under host/scheme restrictions fails closed on Web.
						core.WebView{
							TestID:  "restricted-ext-url",
							Source:  core.WebSrc("https://allowed.example/app"),
							Style:   size,
							OnError: func(err error) { extURLErrs = append(extURLErrs, err) },
						},
						// Disallowed URL still reports Access refusal first.
						core.WebView{
							TestID:  "restricted-denied-url",
							Source:  core.WebSrc("https://evil.example/app"),
							Style:   size,
							OnError: func(err error) { deniedURLErrs = append(deniedURLErrs, err) },
						},
					}}
				}),
				// Access allowing all hosts ("*") and all PageSchemes permits external URLs on Web.
				core.Dynamic(func(cx *core.Scope) core.Node {
					cx.ProvideAccess(webCapsAccess{
						hosts:   []string{"*"},
						schemes: slices.Clone(driver.PageSchemes),
					})
					return core.WebView{
						TestID:  "allow-all-ext-url",
						Source:  core.WebSrc("https://any.example/page"),
						Style:   size,
						OnError: func(err error) { allowAllErrs = append(allowAllErrs, err) },
					}
				}),
			}}
		}, nsgotest.Environment(webEnv))

		if len(htmlErrs) != 0 || app.Find("id:restricted-html").Web.Source.HTML != "<p>guarded</p>" {
			t.Fatalf("restricted srcdoc HTML failed: errs=%v web=%+v", htmlErrs, app.Find("id:restricted-html").Web)
		}
		if got := app.Find("id:restricted-ext-url").Web; got.Source != (core.WebSource{}) {
			t.Fatalf("restricted external URL emitted ItemWeb %+v, want zero (fail closed)", got)
		}
		if len(extURLErrs) != 1 || !errors.Is(extURLErrs[0], core.ErrWebRestrictionUnsupported) || !errors.Is(extURLErrs[0], errors.ErrUnsupported) {
			t.Fatalf("restricted external URL errs = %v, want 1 ErrWebRestrictionUnsupported", extURLErrs)
		}
		if len(deniedURLErrs) != 1 || errors.Is(deniedURLErrs[0], errors.ErrUnsupported) {
			t.Fatalf("disallowed URL errs = %v, want 1 Access refusal (not ErrUnsupported)", deniedURLErrs)
		}
		if len(allowAllErrs) != 0 || app.Find("id:allow-all-ext-url").Web.Source.Src != "https://any.example/page" {
			t.Fatalf("allow-all external URL failed: errs=%v web=%+v", allowAllErrs, app.Find("id:allow-all-ext-url").Web)
		}

		// Ref.Load to an allowed external URL from the restricted HTML view fails closed on Web.
		app.Post(func() {
			htmlRef.Load(core.WebSrc("https://allowed.example/next"))
		})
		app.Settle()
		if len(htmlErrs) != 1 || !errors.Is(htmlErrs[0], core.ErrWebRestrictionUnsupported) {
			t.Fatalf("Ref.Load(allowed external URL) errs = %v, want 1 ErrWebRestrictionUnsupported", htmlErrs)
		}

		// Ref.Load to data:text/html is decoded through the guarded srcdoc pipeline and allowed.
		app.Post(func() {
			htmlRef.Load(core.WebSrc("data:text/html,<p>inline</p>"))
		})
		app.Settle()
		if len(htmlErrs) != 1 {
			t.Fatalf("Ref.Load(data:text/html) reported unexpected error: %v", htmlErrs)
		}
	})

	t.Run("non_web_without_subresources_fails_closed_for_html_too", func(t *testing.T) {
		var htmlErrs []error
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.WebView{
				TestID:       "harmony-sub",
				Source:       core.WebHTML("<p>untrusted</p>", ""),
				Subresources: &core.WebSubresources{Schemes: []string{"data"}},
				Style:        size,
				OnError:      func(err error) { htmlErrs = append(htmlErrs, err) },
			}
		}, nsgotest.Environment(core.Environment{
			OS:                  core.OSAndroid,
			Idiom:               core.IdiomPhone,
			HasWebView:          true,
			WebViewCapabilities: core.WebViewCapabilities{FilterNavigation: true},
		}))
		if got := app.Find("id:harmony-sub").Web; got.Source != (core.WebSource{}) {
			t.Fatalf("HarmonyOS-like Subresources HTML emitted ItemWeb %+v, want zero", got)
		}
		if len(htmlErrs) != 1 || !errors.Is(htmlErrs[0], core.ErrWebRestrictionUnsupported) {
			t.Fatalf("HarmonyOS-like Subresources HTML errs = %v, want 1 ErrWebRestrictionUnsupported", htmlErrs)
		}
	})
}
