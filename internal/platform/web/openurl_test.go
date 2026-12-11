package web

import "testing"

func TestOpensInNewTab(t *testing.T) {
	for _, tc := range []struct {
		url  string
		want bool
	}{
		{"http://example.com", true},
		{"https://example.com", true},
		{"HTTP://example.com/path", true},
		{"HTTPS://example.com/path?a=1#b", true},
		{"Http://Example.com", true},
		{"hTtPs://example.com", true},
		{"mailto:ada@example.com", false},
		{"MAILTO:ada@example.com", false},
		{"tel:+15550100", false},
		{"myapp://settings", false},
		{"/relative/path", false},
		{"", false},
	} {
		if got := opensInNewTab(tc.url); got != tc.want {
			t.Errorf("opensInNewTab(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}
