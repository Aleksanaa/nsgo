package driver

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestWebSubresourcesAllows(t *testing.T) {
	var none *WebSubresources
	if !none.Allows("https://tracker.example/p") {
		t.Error("no policy refused a request")
	}
	p := &WebSubresources{Hosts: []string{"cdn.example.com", "*.img.example"}, Schemes: []string{"DATA", "blob"}}
	for url, want := range map[string]bool{
		"https://cdn.example.com/x.js":     true,
		"http://CDN.example.com:8080/x.js": true,
		"wss://cdn.example.com/socket":     true,
		"https://a.img.example/p.png":      true,
		"https://img.example/p.png":        false,
		"https://tracker.example/p?d=1":    false,
		"data:image/png;base64,AAAA":       true,
		"blob:https://cdn.example.com/1":   true,
		"file:///etc/passwd":               false,
		"ftp://cdn.example.com/x":          false,
		"no scheme":                        false,
	} {
		if got := p.Allows(url); got != want {
			t.Errorf("Allows(%q) = %v, want %v", url, got, want)
		}
	}
	if (&WebSubresources{}).Allows("https://cdn.example.com/x.js") {
		t.Error("an empty policy allowed a remote script")
	}
	if !p.Equal(&WebSubresources{Hosts: []string{"cdn.example.com", "*.img.example"}, Schemes: []string{"DATA", "blob"}}) || p.Equal(nil) || !none.Equal(nil) {
		t.Error("Equal does not compare policies by value")
	}
}

// TestWebSubresourcesContentRules matches each url-filter of the rule list with Go's regexp, as WebKit's matches the subset of it that content rules use, and checks that the rules let through what Allows does.
func TestWebSubresourcesContentRules(t *testing.T) {
	p := &WebSubresources{Hosts: []string{"cdn.example.com", "*.img.example"}, Schemes: []string{"data"}}
	var rules []struct {
		Trigger struct {
			URLFilter   string   `json:"url-filter"`
			LoadContext []string `json:"load-context"`
		} `json:"trigger"`
		Action struct {
			Type string `json:"type"`
		} `json:"action"`
	}
	if err := json.Unmarshal([]byte(p.ContentRules()), &rules); err != nil {
		t.Fatal(err)
	}
	if len(rules) < 2 || rules[0].Action.Type != "block" || rules[1].Trigger.LoadContext[0] != "top-frame" {
		t.Fatalf("the rules do not block everything but the top frame first: %+v", rules)
	}
	for _, r := range rules {
		if strings.Contains(r.Trigger.URLFilter, "|") {
			t.Errorf("url-filter %q has an alternation, which WebKit refuses", r.Trigger.URLFilter)
		}
	}
	allowed := func(url string) bool {
		ok := true
		for _, r := range rules[2:] {
			if regexp.MustCompile("(?i)" + r.Trigger.URLFilter).MatchString(url) {
				ok = false
			}
		}
		return !ok
	}
	for _, url := range []string{"https://cdn.example.com/x.js", "wss://cdn.example.com:443/s", "https://a.img.example/p.png",
		"https://img.example/p.png", "https://cdn.example.com.evil/x.js", "https://evil/?cdn.example.com/", "https://user@cdn.example.com/x",
		"data:image/png;base64,AAAA", "blob:https://cdn.example.com/1", "https://tracker.example/p"} {
		if got, want := allowed(url), p.Allows(url); got != want {
			t.Errorf("the rules allow %q: %v, Allows: %v", url, got, want)
		}
	}
}

func TestWebSubresourcesContentSecurityPolicy(t *testing.T) {
	if got, want := (&WebSubresources{}).ContentSecurityPolicy(), "default-src 'none'; script-src 'unsafe-inline' 'unsafe-eval'; style-src 'unsafe-inline'"; got != want {
		t.Errorf("empty policy = %q, want %q", got, want)
	}
	got := (&WebSubresources{Hosts: []string{"cdn.example.com"}, Schemes: []string{"Data"}}).ContentSecurityPolicy()
	want := "default-src http://cdn.example.com https://cdn.example.com ws://cdn.example.com wss://cdn.example.com data:; script-src http://cdn.example.com https://cdn.example.com ws://cdn.example.com wss://cdn.example.com data: 'unsafe-inline' 'unsafe-eval'; style-src http://cdn.example.com https://cdn.example.com ws://cdn.example.com wss://cdn.example.com data: 'unsafe-inline'"
	if got != want {
		t.Errorf("policy = %q, want %q", got, want)
	}
}
