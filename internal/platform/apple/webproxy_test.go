//go:build darwin

package apple

import "testing"

func TestAppleProxyExcludedDomain(t *testing.T) {
	cases := map[string]string{
		"localhost":  "localhost",
		"127.0.0.1":  "127.0.0.1",
		"*.internal": ".internal",
		".local":     ".local",
		"  *.a.b  ":  ".a.b",
		"*":          "",
		"":           "",
		"   ":        "",
	}
	for in, want := range cases {
		if got := appleProxyExcludedDomain(in); got != want {
			t.Errorf("appleProxyExcludedDomain(%q) = %q, want %q", in, got, want)
		}
	}
}
