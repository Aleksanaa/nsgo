package driver

import (
	"regexp"
	"slices"
	"testing"
)

func TestParseWebProxy(t *testing.T) {
	if got, err := ParseWebProxy(WebProxy{}); err != nil || got.Scheme != "" {
		t.Fatalf("empty proxy = (%+v, %v), want zero and nil", got, err)
	}

	cases := []struct {
		name      string
		in        WebProxy
		scheme    string
		host      string
		port      string
		serverURL string
		uri       string
		hasAuth   bool
		user      string
		pass      string
		bypass    []string
	}{
		{
			name:      "socks5 with port",
			in:        WebProxy{URL: "socks5://127.0.0.1:1080"},
			scheme:    "socks5",
			host:      "127.0.0.1",
			port:      "1080",
			serverURL: "socks5://127.0.0.1:1080",
			uri:       "socks5://127.0.0.1:1080",
		},
		{
			name:      "socks5h normalizes to socks5 with default port",
			in:        WebProxy{URL: "SOCKS5H://proxy.example"},
			scheme:    "socks5",
			host:      "proxy.example",
			port:      "1080",
			serverURL: "socks5://proxy.example:1080",
			uri:       "socks5://proxy.example:1080",
		},
		{
			name:      "http with credentials and bypass",
			in:        WebProxy{URL: "http://alice:secret@127.0.0.1:8080/", Bypass: []string{" localhost ", "", "*.internal"}},
			scheme:    "http",
			host:      "127.0.0.1",
			port:      "8080",
			serverURL: "http://127.0.0.1:8080",
			uri:       "http://alice:secret@127.0.0.1:8080",
			hasAuth:   true,
			user:      "alice",
			pass:      "secret",
			bypass:    []string{"localhost", "*.internal"},
		},
		{
			name:      "https default port and IPv6 host",
			in:        WebProxy{URL: "https://[::1]"},
			scheme:    "https",
			host:      "::1",
			port:      "443",
			serverURL: "https://[::1]:443",
			uri:       "https://[::1]:443",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseWebProxy(tc.in)
			if err != nil {
				t.Fatalf("ParseWebProxy(%+v) error = %v", tc.in, err)
			}
			if got.Scheme != tc.scheme || got.Host != tc.host || got.Port != tc.port ||
				got.ServerURL() != tc.serverURL || got.URI() != tc.uri ||
				got.HasAuth != tc.hasAuth || got.Username != tc.user || got.Password != tc.pass ||
				!slices.Equal(got.Bypass, tc.bypass) {
				t.Fatalf("got %+v (server=%q uri=%q), want scheme=%q host=%q port=%q server=%q uri=%q auth=%v(%q,%q) bypass=%v",
					got, got.ServerURL(), got.URI(), tc.scheme, tc.host, tc.port, tc.serverURL, tc.uri, tc.hasAuth, tc.user, tc.pass, tc.bypass)
			}
		})
	}

	bad := []WebProxy{
		{URL: "ftp://127.0.0.1:21"},
		{URL: "127.0.0.1:8080"},
		{URL: "http://"},
		{URL: "http://127.0.0.1:0"},
		{URL: "http://127.0.0.1:70000"},
		{URL: "http://127.0.0.1:8080/path"},
		{URL: "http://127.0.0.1:8080?x=1"},
		{URL: "http://127.0.0.1:8080 --evil"},
		{URL: `http://127.0.0.1:8080"`},
		{URL: "http://127.0.0.1:8080", Bypass: []string{"good", "bad;rule"}},
		{URL: "http://127.0.0.1:8080", Bypass: []string{"bad rule"}},
		{URL: "http://127.0.0.1:8080", Bypass: []string{`bad"rule`}},
	}
	for _, p := range bad {
		if _, err := ParseWebProxy(p); err == nil {
			t.Errorf("ParseWebProxy(%+v) = nil error, want error", p)
		}
	}
}

func TestWebProxyEqualAndClone(t *testing.T) {
	a := WebProxy{URL: "socks5://127.0.0.1:1080", Bypass: []string{"localhost"}}
	b := a.Clone()
	if !a.Equal(b) {
		t.Fatal("Clone did not equal original")
	}
	b.Bypass[0] = "changed"
	if a.Bypass[0] != "localhost" {
		t.Fatal("mutating clone mutated original")
	}
	if a.Equal(b) {
		t.Fatal("Equal returned true after Bypass diverged")
	}
}

func TestWebDataStoreIdentifiers(t *testing.T) {
	uuidRe := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-8[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	keyRe := regexp.MustCompile(`^nsgo-[0-9a-f]{32}$`)

	workUUID := WebDataStoreUUID("work")
	if !uuidRe.MatchString(workUUID) {
		t.Fatalf("WebDataStoreUUID(\"work\") = %q, want RFC 9562 UUIDv8", workUUID)
	}
	if workUUID != WebDataStoreUUID("work") {
		t.Fatal("WebDataStoreUUID is not deterministic")
	}
	if workUUID == WebDataStoreUUID("Work") || workUUID == WebDataStoreUUID("personal") {
		t.Fatal("WebDataStoreUUID collided across distinct names")
	}

	workKey := WebDataStoreKey("work")
	if !keyRe.MatchString(workKey) {
		t.Fatalf("WebDataStoreKey(\"work\") = %q, want safe ASCII key", workKey)
	}
	if workKey != WebDataStoreKey("work") {
		t.Fatal("WebDataStoreKey is not deterministic")
	}
	if workKey == WebDataStoreKey("Work") || workKey == WebDataStoreKey("../work") {
		t.Fatal("WebDataStoreKey collided across distinct names")
	}

	p1, _ := ParseWebProxy(WebProxy{URL: "socks5://127.0.0.1:1080"})
	p2, _ := ParseWebProxy(WebProxy{URL: "socks5://127.0.0.1:1080", Bypass: []string{"localhost"}})
	if WebProxyKey(p1) == WebProxyKey(p2) {
		t.Fatal("WebProxyKey did not distinguish bypass lists")
	}
}
