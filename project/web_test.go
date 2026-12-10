package project_test

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/project"
)

func TestLoadWebPublicRejectsOutsideProject(t *testing.T) {
	dir := t.TempDir()
	for _, path := range []string{".", "../outside", filepath.Join(dir, "absolute")} {
		writeYAML(t, dir, "name: Public\nweb:\n  public: "+strconv.Quote(path)+"\n")
		if _, err := project.Load(dir); err == nil || !strings.Contains(err.Error(), "web.public") {
			t.Errorf("web.public %q: expected project-relative directory error, got %v", path, err)
		}
	}
}

func TestLoadWebHeadValid(t *testing.T) {
	dir := t.TempDir()
	writeYAML(t, dir, `name: Orbit
web:
  head:
    - script:
        src: https://game-cdn.poki.com/scripts/v2/poki-sdk.js
    - script:
        src: https://cdn.example.com/analytics.js?a=1&b=2
        type: module
        async: true
        defer: true
        nomodule: true
        integrity: sha384-abc123
        crossorigin: anonymous
        referrerpolicy: no-referrer
        fetchpriority: high
        data-domain: example.com
        data-ad-client: ca-pub-"123"
    - meta:
        http-equiv: Content-Security-Policy
        content: "default-src 'self' https://game-cdn.poki.com"
    - meta:
        name: description
        content: "Tom & Jerry <Arcade>"
    - meta:
        property: og:title
        content: Orbit
        media: "(prefers-color-scheme: dark)"
    - link:
        rel: preconnect
        href: https://game-cdn.poki.com
        crossorigin: use-credentials
    - link:
        rel: preload
        href: ./assets/font.woff2
        as: font
        type: font/woff2
        crossorigin: anonymous
        fetchpriority: low
`)
	cfg, err := project.Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []string{
		`<script src="https://game-cdn.poki.com/scripts/v2/poki-sdk.js"></script>`,
		`<script src="https://cdn.example.com/analytics.js?a=1&amp;b=2" type="module" async defer nomodule integrity="sha384-abc123" crossorigin="anonymous" referrerpolicy="no-referrer" fetchpriority="high" data-ad-client="ca-pub-&#34;123&#34;" data-domain="example.com"></script>`,
		`<meta http-equiv="Content-Security-Policy" content="default-src &#39;self&#39; https://game-cdn.poki.com">`,
		`<meta name="description" content="Tom &amp; Jerry &lt;Arcade&gt;">`,
		`<meta property="og:title" content="Orbit" media="(prefers-color-scheme: dark)">`,
		`<link rel="preconnect" href="https://game-cdn.poki.com" crossorigin="use-credentials">`,
		`<link rel="preload" href="./assets/font.woff2" as="font" type="font/woff2" crossorigin="anonymous" fetchpriority="low">`,
	}
	if len(cfg.Web.Head) != len(want) {
		t.Fatalf("len(Web.Head) = %d, want %d", len(cfg.Web.Head), len(want))
	}
	for i, tag := range cfg.Web.Head {
		if got := tag.HTML(); got != want[i] {
			t.Errorf("Web.Head[%d].HTML() =\n  %s\nwant:\n  %s", i, got, want[i])
		}
	}
}

func TestLoadWebHeadValidationErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		head string
		want string
	}{
		{"empty entry", "  head:\n    - {}\n", "exactly one of script, meta or link"},
		{"multiple kinds", "  head:\n    - script: {src: https://example.com/a.js}\n      meta: {name: x, content: y}\n", "exactly one of script, meta or link"},
		{"unknown tag kind", "  head:\n    - style: {href: a.css}\n", "style"},
		{"script missing src", "  head:\n    - script: {defer: true}\n", "script.src"},
		{"script javascript url", "  head:\n    - script: {src: 'javascript:alert(1)'}\n", "unsupported URL scheme"},
		{"script data url", "  head:\n    - script: {src: 'data:text/javascript,alert(1)'}\n", "unsupported URL scheme"},
		{"script scheme-relative url", "  head:\n    - script: {src: '//cdn.example.com/a.js'}\n", "scheme-relative"},
		{"script missing host", "  head:\n    - script: {src: 'https://'}\n", "must include a host"},
		{"script newline in src", "  head:\n    - script:\n        src: \"https://example.com/a.js\\n\"\n", "leading or trailing whitespace"},
		{"script bad crossorigin", "  head:\n    - script: {src: https://example.com/a.js, crossorigin: bogus}\n", "crossorigin"},
		{"script bad fetchpriority", "  head:\n    - script: {src: https://example.com/a.js, fetchpriority: urgent}\n", "fetchpriority"},
		{"script unknown attr", "  head:\n    - script: {src: https://example.com/a.js, onclick: alert}\n", `unknown attribute "onclick"`},
		{"script typo attr", "  head:\n    - script: {src: https://example.com/a.js, asycn: true}\n", `unknown attribute "asycn"`},
		{"script invalid data attr", "  head:\n    - script: {src: https://example.com/a.js, data-BAD: x}\n", "invalid data attribute"},
		{"script data attr control char", "  head:\n    - script:\n        src: https://example.com/a.js\n        data-domain: \"a\\nb\"\n", "control character"},
		{"meta no key", "  head:\n    - meta: {content: hello}\n", "exactly one of name, property or http-equiv"},
		{"meta two keys", "  head:\n    - meta: {name: a, property: b, content: hello}\n", "exactly one of name, property or http-equiv"},
		{"meta missing content", "  head:\n    - meta: {name: description}\n", "meta.content is required"},
		{"meta control char", "  head:\n    - meta:\n        name: description\n        content: \"line1\\nline2\"\n", "control character"},
		{"meta charset rejected", "  head:\n    - meta: {charset: utf-8}\n", "charset"},
		{"link missing rel", "  head:\n    - link: {href: https://example.com}\n", "link.rel"},
		{"link missing href", "  head:\n    - link: {rel: preconnect}\n", "link.href"},
		{"link javascript href", "  head:\n    - link: {rel: stylesheet, href: 'javascript:alert(1)'}\n", "unsupported URL scheme"},
		{"link bad crossorigin", "  head:\n    - link: {rel: preconnect, href: https://example.com, crossorigin: bad}\n", "crossorigin"},
		{"link bad fetchpriority", "  head:\n    - link: {rel: preload, href: ./a.png, as: image, fetchpriority: fast}\n", "fetchpriority"},
		{"link unknown key", "  head:\n    - link: {rel: preconnect, href: https://example.com, foo: bar}\n", "foo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, "name: App\nweb:\n"+tc.head)
			_, err := project.Load(dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestLoadWebOffline(t *testing.T) {
	t.Run("default disabled", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, "name: App\n")
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Web.Offline.Enabled || cfg.Web.Offline.PrecacheAll || cfg.Web.Offline.Precaches("resources/a.png") {
			t.Fatalf("Web.Offline = %+v, want disabled", cfg.Web.Offline)
		}
	})

	t.Run("false", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, "name: App\nweb:\n  offline: false\n")
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Web.Offline.Enabled || cfg.Web.Offline.PrecacheAll {
			t.Fatalf("Web.Offline = %+v, want disabled", cfg.Web.Offline)
		}
	})

	t.Run("null", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, "name: App\nweb:\n  offline: null\n")
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Web.Offline.Enabled {
			t.Fatalf("Web.Offline = %+v, want disabled", cfg.Web.Offline)
		}
	})

	t.Run("true precaches everything", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, "name: App\nweb:\n  offline: true\n")
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Web.Offline.Enabled || !cfg.Web.Offline.PrecacheAll {
			t.Fatalf("Web.Offline = %+v, want Enabled+PrecacheAll", cfg.Web.Offline)
		}
		if !cfg.Web.Offline.Precaches("resources/level2/huge.ogg") {
			t.Error("offline: true did not precache all resources")
		}
	})

	t.Run("struct with precache and runtime", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, `name: App
web:
  offline:
    precache:
      - resources/level1/**
      - resources/ui/*.png
    runtime: cache-first
`)
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		o := cfg.Web.Offline
		if !o.Enabled || o.PrecacheAll || o.Runtime != "cache-first" {
			t.Fatalf("Web.Offline = %+v", o)
		}
		if want := []string{"resources/level1/**", "resources/ui/*.png"}; !slices.Equal(o.Precache, want) {
			t.Fatalf("Precache = %v, want %v", o.Precache, want)
		}
		if !o.Precaches("resources/level1/map.json") || !o.Precaches("resources/level1/sub/tile.png") || !o.Precaches("resources/ui/btn.png") {
			t.Error("expected precache patterns to match")
		}
		if o.Precaches("resources/level2/map.json") || o.Precaches("resources/ui/sub/btn.png") {
			t.Error("unexpected precache match")
		}
	})

	t.Run("struct defaults runtime to cache-first", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, "name: App\nweb:\n  offline:\n    precache: [resources/level1/**]\n")
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Web.Offline.Enabled || cfg.Web.Offline.PrecacheAll || cfg.Web.Offline.Runtime != "cache-first" {
			t.Fatalf("Web.Offline = %+v", cfg.Web.Offline)
		}
	})

	t.Run("empty struct enables shell-only precache with cache-first runtime", func(t *testing.T) {
		dir := t.TempDir()
		writeYAML(t, dir, "name: App\nweb:\n  offline: {}\n")
		cfg, err := project.Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Web.Offline.Enabled || cfg.Web.Offline.PrecacheAll || cfg.Web.Offline.Runtime != "cache-first" {
			t.Fatalf("Web.Offline = %+v", cfg.Web.Offline)
		}
		if cfg.Web.Offline.Precaches("resources/level1/map.json") {
			t.Error("empty precache matched a resource")
		}
	})
}

func TestLoadWebOfflineValidationErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		offline string
		want    string
	}{
		{"string scalar", "  offline: \"yes\"\n", "true, false or a mapping"},
		{"int scalar", "  offline: 1\n", "true, false or a mapping"},
		{"sequence", "  offline: [resources/level1/**]\n", "true, false or a mapping"},
		{"unknown field", "  offline:\n    precahce: [resources/level1/**]\n", "field precahce not found"},
		{"duplicate field", "  offline:\n    runtime: cache-first\n    runtime: cache-first\n", `repeats "runtime"`},
		{"unknown runtime", "  offline:\n    runtime: network-first\n", `web.offline.runtime is "network-first"`},
		{"empty precache pattern", "  offline:\n    precache: ['']\n", "web.offline.precache[0]"},
		{"trailing slash", "  offline:\n    precache: [resources/level1/]\n", "write resources/level1/**"},
		{"leading slash", "  offline:\n    precache: [/resources/level1/**]\n", "without .. or a leading /"},
		{"parent traversal", "  offline:\n    precache: ['../secret/**']\n", "without .. or a leading /"},
		{"backslash", "  offline:\n    precache: ['resources\\\\level1\\\\*']\n", "forward slashes"},
		{"inline doublestar", "  offline:\n    precache: [resources/level**1/a.png]\n", "own path segment"},
		{"invalid glob syntax", "  offline:\n    precache: ['resources/[unclosed']\n", "invalid glob pattern"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeYAML(t, dir, "name: App\nweb:\n"+tc.offline)
			_, err := project.Load(dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestMatchWebOfflineGlob(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		name    string
		want    bool
	}{
		{"resources/level1/**", "resources/level1/map.json", true},
		{"resources/level1/**", "resources/level1/tiles/grass.png", true},
		{"resources/level1/**", "resources/level1/a/b/c.ogg", true},
		{"resources/level1/**", "resources/level1", false},
		{"resources/level1/**", "resources/level10/map.json", false},
		{"resources/level1/**", "resources/level2/map.json", false},
		{"resources/**/*.json", "resources/config.json", true},
		{"resources/**/*.json", "resources/level1/map.json", true},
		{"resources/**/*.json", "resources/level1/sub/meta.json", true},
		{"resources/**/*.json", "resources/level1/map.png", false},
		{"**/*.ogg", "intro.ogg", true},
		{"**/*.ogg", "resources/intro.ogg", true},
		{"**/*.ogg", "resources/level1/bgm/intro.ogg", true},
		{"resources/ui/*", "resources/ui/btn.png", true},
		{"resources/ui/*", "resources/ui/sub/btn.png", false},
		{"resources/level1/map.json", "resources/level1/map.json", true},
		{"resources/level1/map.json", "resources/level1/map2.json", false},
		{"**", "resources/anything/file.bin", true},
		{"**/**/**/**/a.png", "resources/x/y/z/a.png", true},
		{"**/**/**/**/a.png", "resources/x/y/z/b.png", false},
		{"", "resources/a.png", false},
		{"resources/**", "", false},
	} {
		if got := project.MatchWebOfflineGlob(tc.pattern, tc.name); got != tc.want {
			t.Errorf("MatchWebOfflineGlob(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
}
