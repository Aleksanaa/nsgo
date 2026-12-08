package core

import (
	"errors"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWebViewDataStoreAndProxyReachDriver(t *testing.T) {
	bypass := []string{"localhost", "*.internal"}
	h := newHost(t, Size{Width: 300, Height: 200}, func(*Scope) Node {
		return WebView{
			TestID:    "work",
			Source:    WebSrc("https://example.com/login"),
			DataStore: "work",
			Proxy:     WebProxy{URL: "socks5://127.0.0.1:1080", Bypass: bypass},
		}
	})
	// Mutating the caller's slice after render must not alter what the driver receives.
	bypass[0] = "mutated"

	var cfg *driver.WebConfig
	for _, it := range h.commit().Items {
		if it.Kind == driver.ItemWeb {
			cfg = it.Web()
		}
	}
	if cfg == nil {
		t.Fatal("no ItemWeb emitted")
	}
	if cfg.DataStore != "work" {
		t.Fatalf("DataStore = %q, want %q", cfg.DataStore, "work")
	}
	if cfg.Proxy.URL != "socks5://127.0.0.1:1080" || !slices.Equal(cfg.Proxy.Bypass, []string{"localhost", "*.internal"}) {
		t.Fatalf("Proxy = %+v, want socks5://127.0.0.1:1080 with original bypass list", cfg.Proxy)
	}
}

func TestSameWebConfigIncludesDataStoreAndProxy(t *testing.T) {
	base := driver.WebConfig{
		Source:    WebSrc("https://example.com"),
		DataStore: "work",
		Proxy:     driver.WebProxy{URL: "http://127.0.0.1:8080", Bypass: []string{"localhost"}},
	}
	if !sameWebConfig(base, driver.WebConfig{
		Source:    WebSrc("https://example.com"),
		DataStore: "work",
		Proxy:     driver.WebProxy{URL: "http://127.0.0.1:8080", Bypass: []string{"localhost"}},
	}) {
		t.Fatal("identical configs compared unequal")
	}
	diffStore := base
	diffStore.DataStore = "personal"
	if sameWebConfig(base, diffStore) {
		t.Fatal("sameWebConfig ignored DataStore difference")
	}
	diffProxyURL := base
	diffProxyURL.Proxy = driver.WebProxy{URL: "socks5://127.0.0.1:1080", Bypass: []string{"localhost"}}
	if sameWebConfig(base, diffProxyURL) {
		t.Fatal("sameWebConfig ignored Proxy.URL difference")
	}
	diffBypass := base
	diffBypass.Proxy = driver.WebProxy{URL: "http://127.0.0.1:8080", Bypass: []string{"127.0.0.1"}}
	if sameWebConfig(base, diffBypass) {
		t.Fatal("sameWebConfig ignored Proxy.Bypass difference")
	}
}

func TestNamedDataStoreCookieOperations(t *testing.T) {
	var scope *Scope
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		scope = cx
		return View{}
	})
	h.commit()

	// SetWebCookiesIn sends DataStore on the request.
	var setErr error
	setCalled := false
	scope.SetWebCookiesIn("work", []WebCookie{{Name: "sid", Value: "1", Domain: "example.com", Secure: true}}, func(err error) {
		setCalled, setErr = true, err
	})
	b := h.commit()
	var req *driver.WebCookiesRequest
	var reqID uint32
	for _, it := range b.Items {
		if it.Kind == driver.ItemWebCookies {
			req, reqID = it.Cookies(), it.Count
		}
	}
	if req == nil || req.Op != driver.WebCookiesSet || req.DataStore != "work" || len(req.Cookies) != 1 {
		t.Fatalf("SetWebCookiesIn sent %+v, want Op=Set DataStore=\"work\"", req)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventWebCookies, Count: reqID})
	if !setCalled || setErr != nil {
		t.Fatalf("SetWebCookiesIn callback = (%v, %v), want (true, nil)", setCalled, setErr)
	}

	// WebCookies with DataStore forwards DataStore and maps NoWebDataStore to Unavailable.
	var listErr error
	scope.WebCookies(WebCookieFilter{DataStore: "work", Domain: "example.com"}, func(_ []WebCookie, err error) {
		listErr = err
	})
	b = h.commit()
	req = nil
	for _, it := range b.Items {
		if it.Kind == driver.ItemWebCookies {
			req, reqID = it.Cookies(), it.Count
		}
	}
	if req == nil || req.Op != driver.WebCookiesList || req.DataStore != "work" || req.Filter.DataStore != "work" || req.Filter.Domain != "example.com" {
		t.Fatalf("WebCookies sent %+v, want Op=List DataStore=\"work\" Domain=\"example.com\"", req)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventWebCookies, Count: reqID, Text: driver.NoWebDataStore})
	if ErrorCode(listErr) != CodeUnavailable || !errors.Is(listErr, errors.ErrUnsupported) {
		t.Fatalf("NoWebDataStore error = %v (code %q), want CodeUnavailable/ErrUnsupported", listErr, ErrorCode(listErr))
	}

	// ClearWebsiteDataIn sends Op=Clear with DataStore.
	var clearErr error
	clearCalled := false
	scope.ClearWebsiteDataIn("work", func(err error) { clearCalled, clearErr = true, err })
	b = h.commit()
	req = nil
	for _, it := range b.Items {
		if it.Kind == driver.ItemWebCookies {
			req, reqID = it.Cookies(), it.Count
		}
	}
	if req == nil || req.Op != driver.WebCookiesClear || req.DataStore != "work" {
		t.Fatalf("ClearWebsiteDataIn sent %+v, want Op=Clear DataStore=\"work\"", req)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventWebCookies, Count: reqID})
	if !clearCalled || clearErr != nil {
		t.Fatalf("ClearWebsiteDataIn callback = (%v, %v), want (true, nil)", clearCalled, clearErr)
	}

	// DeleteWebsiteDataStore rejects empty store name without emitting a mount item.
	var emptyErr error
	scope.DeleteWebsiteDataStore("", func(err error) { emptyErr = err })
	if emptyErr == nil {
		t.Fatal("DeleteWebsiteDataStore(\"\") succeeded, want error")
	}
	if b := h.commit(); b != nil && len(b.Items) > 0 {
		t.Fatalf("DeleteWebsiteDataStore(\"\") emitted items: %v", b.Items)
	}

	// DeleteWebsiteDataStore sends Op=Delete with DataStore.
	var delErr error
	delCalled := false
	scope.DeleteWebsiteDataStore("work", func(err error) { delCalled, delErr = true, err })
	b = h.commit()
	req = nil
	for _, it := range b.Items {
		if it.Kind == driver.ItemWebCookies {
			req, reqID = it.Cookies(), it.Count
		}
	}
	if req == nil || req.Op != driver.WebCookiesDelete || req.DataStore != "work" {
		t.Fatalf("DeleteWebsiteDataStore sent %+v, want Op=Delete DataStore=\"work\"", req)
	}
	h.tree.Dispatch(driver.Event{Kind: driver.EventWebCookies, Count: reqID})
	if !delCalled || delErr != nil {
		t.Fatalf("DeleteWebsiteDataStore callback = (%v, %v), want (true, nil)", delCalled, delErr)
	}

	// Shared-store APIs keep DataStore empty.
	scope.ClearWebsiteData(nil)
	b = h.commit()
	req = nil
	for _, it := range b.Items {
		if it.Kind == driver.ItemWebCookies {
			req = it.Cookies()
		}
	}
	if req == nil || req.Op != driver.WebCookiesClear || req.DataStore != "" {
		t.Fatalf("ClearWebsiteData sent %+v, want Op=Clear DataStore=\"\"", req)
	}
}
