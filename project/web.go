package project

import (
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// WebHeadTag is one custom tag in nsgo.yaml's web.head, rendered at the start
// of the generated page's <head> in release and dev builds. Exactly one of
// Script, Meta or Link must be set.
type WebHeadTag struct {
	Script *WebHeadScript `yaml:"script,omitempty"`
	Meta   *WebHeadMeta   `yaml:"meta,omitempty"`
	Link   *WebHeadLink   `yaml:"link,omitempty"`
}

// WebHeadScript is a <script> tag in nsgo.yaml's web.head.
type WebHeadScript struct {
	Src            string            `yaml:"src"`
	Type           string            `yaml:"type,omitempty"`
	Async          bool              `yaml:"async,omitempty"`
	Defer          bool              `yaml:"defer,omitempty"`
	NoModule       bool              `yaml:"nomodule,omitempty"`
	Integrity      string            `yaml:"integrity,omitempty"`
	CrossOrigin    string            `yaml:"crossorigin,omitempty"`
	ReferrerPolicy string            `yaml:"referrerpolicy,omitempty"`
	FetchPriority  string            `yaml:"fetchpriority,omitempty"`
	Data           map[string]string `yaml:",inline"`
}

// WebHeadMeta is a <meta> tag in nsgo.yaml's web.head.
type WebHeadMeta struct {
	Name      string `yaml:"name,omitempty"`
	Property  string `yaml:"property,omitempty"`
	HTTPEquiv string `yaml:"http-equiv,omitempty"`
	Content   string `yaml:"content,omitempty"`
	Media     string `yaml:"media,omitempty"`
}

// WebHeadLink is a <link> tag in nsgo.yaml's web.head.
type WebHeadLink struct {
	Rel            string `yaml:"rel"`
	Href           string `yaml:"href"`
	As             string `yaml:"as,omitempty"`
	Type           string `yaml:"type,omitempty"`
	Media          string `yaml:"media,omitempty"`
	Sizes          string `yaml:"sizes,omitempty"`
	Integrity      string `yaml:"integrity,omitempty"`
	CrossOrigin    string `yaml:"crossorigin,omitempty"`
	ReferrerPolicy string `yaml:"referrerpolicy,omitempty"`
	FetchPriority  string `yaml:"fetchpriority,omitempty"`
}

// HTML renders a validated WebHeadTag as an HTML element with escaped
// attribute values.
func (t WebHeadTag) HTML() string {
	var b strings.Builder
	switch {
	case t.Script != nil:
		s := t.Script
		b.WriteString(`<script src="`)
		b.WriteString(html.EscapeString(s.Src))
		b.WriteByte('"')
		writeHTMLAttr(&b, "type", s.Type)
		if s.Async {
			b.WriteString(" async")
		}
		if s.Defer {
			b.WriteString(" defer")
		}
		if s.NoModule {
			b.WriteString(" nomodule")
		}
		writeHTMLAttr(&b, "integrity", s.Integrity)
		writeHTMLAttr(&b, "crossorigin", s.CrossOrigin)
		writeHTMLAttr(&b, "referrerpolicy", s.ReferrerPolicy)
		writeHTMLAttr(&b, "fetchpriority", s.FetchPriority)
		if len(s.Data) > 0 {
			keys := make([]string, 0, len(s.Data))
			for k := range s.Data {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			for _, k := range keys {
				b.WriteByte(' ')
				b.WriteString(k)
				b.WriteString(`="`)
				b.WriteString(html.EscapeString(s.Data[k]))
				b.WriteByte('"')
			}
		}
		b.WriteString("></script>")
	case t.Meta != nil:
		m := t.Meta
		b.WriteString("<meta")
		writeHTMLAttr(&b, "name", m.Name)
		writeHTMLAttr(&b, "property", m.Property)
		writeHTMLAttr(&b, "http-equiv", m.HTTPEquiv)
		writeHTMLAttr(&b, "content", m.Content)
		writeHTMLAttr(&b, "media", m.Media)
		b.WriteByte('>')
	case t.Link != nil:
		l := t.Link
		b.WriteString(`<link rel="`)
		b.WriteString(html.EscapeString(l.Rel))
		b.WriteString(`" href="`)
		b.WriteString(html.EscapeString(l.Href))
		b.WriteByte('"')
		writeHTMLAttr(&b, "as", l.As)
		writeHTMLAttr(&b, "type", l.Type)
		writeHTMLAttr(&b, "media", l.Media)
		writeHTMLAttr(&b, "sizes", l.Sizes)
		writeHTMLAttr(&b, "integrity", l.Integrity)
		writeHTMLAttr(&b, "crossorigin", l.CrossOrigin)
		writeHTMLAttr(&b, "referrerpolicy", l.ReferrerPolicy)
		writeHTMLAttr(&b, "fetchpriority", l.FetchPriority)
		b.WriteByte('>')
	}
	return b.String()
}

func writeHTMLAttr(b *strings.Builder, name, value string) {
	if value == "" {
		return
	}
	b.WriteByte(' ')
	b.WriteString(name)
	b.WriteString(`="`)
	b.WriteString(html.EscapeString(value))
	b.WriteByte('"')
}

// WebOfflineConfig is nsgo.yaml's web.offline setting: either a boolean
// (true caches every published file during service worker install, false
// disables the service worker) or a mapping with precache globs and runtime
// caching policy.
type WebOfflineConfig struct {
	// Enabled reports whether the offline service worker is generated.
	Enabled bool `yaml:"-"`
	// PrecacheAll is true when web.offline: true was configured, caching every
	// published file during install.
	PrecacheAll bool `yaml:"-"`
	// Precache lists project-relative globs (such as "resources/level1/**" or
	// "chunks/editor") naming packaged resources and lazy WebAssembly chunks
	// cached during service worker install. Core site files (index.html,
	// primary module, boot/data chunks, loader, icons and launch assets) are
	// always precached when offline is enabled.
	Precache []string `yaml:"precache,omitempty"`
	// Runtime sets how non-precached published assets are cached on fetch:
	// "cache-first" (the default in the mapping form).
	Runtime string `yaml:"runtime,omitempty"`
}

// UnmarshalYAML decodes web.offline from either a boolean or a mapping with
// precache and runtime fields.
func (w *WebOfflineConfig) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		if node.Tag == "!!null" {
			*w = WebOfflineConfig{}
			return nil
		}
		if node.Tag != "!!bool" {
			return fmt.Errorf("line %d: web.offline must be true, false or a mapping with precache and runtime", node.Line)
		}
		var enabled bool
		if err := node.Decode(&enabled); err != nil {
			return err
		}
		*w = WebOfflineConfig{Enabled: enabled, PrecacheAll: enabled}
		return nil
	case yaml.MappingNode:
		seen := make(map[string]int, len(node.Content)/2)
		for i := 0; i+1 < len(node.Content); i += 2 {
			k := node.Content[i]
			if k.Kind != yaml.ScalarNode || k.Tag != "!!str" {
				return fmt.Errorf("line %d: web.offline keys must be strings", k.Line)
			}
			if prev, dup := seen[k.Value]; dup {
				return fmt.Errorf("line %d: web.offline repeats %q (first defined on line %d)", k.Line, k.Value, prev)
			}
			seen[k.Value] = k.Line
			switch k.Value {
			case "precache", "runtime":
			default:
				return fmt.Errorf("line %d: field %s not found in web.offline", k.Line, k.Value)
			}
		}
		var raw struct {
			Precache []string `yaml:"precache"`
			Runtime  string   `yaml:"runtime"`
		}
		if err := node.Decode(&raw); err != nil {
			return err
		}
		*w = WebOfflineConfig{
			Enabled:  true,
			Precache: raw.Precache,
			Runtime:  raw.Runtime,
		}
		return nil
	default:
		return fmt.Errorf("line %d: web.offline must be true, false or a mapping with precache and runtime", node.Line)
	}
}

// Precaches reports whether name (a slash-separated project-relative path such
// as "resources/level1/map.json") should be precached during service worker
// install.
func (w WebOfflineConfig) Precaches(name string) bool {
	if !w.Enabled {
		return false
	}
	if w.PrecacheAll {
		return true
	}
	for _, pattern := range w.Precache {
		if MatchWebOfflineGlob(pattern, name) {
			return true
		}
	}
	return false
}

// MatchWebOfflineGlob reports whether name matches pattern, both
// slash-separated relative paths. Pattern supports path.Match wildcards within
// each segment and "**" as a segment matching recursively across "/":
// a trailing "dir/**" matches one or more segments under dir/, while a
// non-trailing "**" (such as "resources/**/*.json" or "**/*.png") matches zero
// or more segments.
func MatchWebOfflineGlob(pattern, name string) bool {
	if pattern == "" || name == "" {
		return false
	}
	patSegs := strings.Split(pattern, "/")
	nameSegs := strings.Split(name, "/")
	pLen, nLen := len(patSegs), len(nameSegs)

	// dp[i][j] reports whether patSegs[i:] matches nameSegs[j:].
	dp := make([][]bool, pLen+1)
	for i := range dp {
		dp[i] = make([]bool, nLen+1)
	}
	dp[pLen][nLen] = true

	for i := pLen - 1; i >= 0; i-- {
		pat := patSegs[i]
		if pat == "**" {
			if i == pLen-1 {
				// Trailing "**" matches one or more remaining segments.
				for j := range nLen {
					dp[i][j] = true
				}
			} else {
				// Non-trailing "**" matches zero or more segments.
				for j := nLen; j >= 0; j-- {
					dp[i][j] = dp[i+1][j] || (j < nLen && dp[i][j+1])
				}
			}
			continue
		}
		for j := nLen - 1; j >= 0; j-- {
			if !dp[i+1][j+1] {
				continue
			}
			if ok, err := path.Match(pat, nameSegs[j]); err == nil && ok {
				dp[i][j] = true
			}
		}
	}
	return dp[0][0]
}

var webHeadDataAttrPattern = regexp.MustCompile(`^data-[a-z0-9][a-z0-9-]*$`)

func (c *Config) validateWebHead() error {
	for i, tag := range c.Web.Head {
		set := 0
		if tag.Script != nil {
			set++
		}
		if tag.Meta != nil {
			set++
		}
		if tag.Link != nil {
			set++
		}
		if set != 1 {
			return fmt.Errorf("web.head[%d] must set exactly one of script, meta or link", i)
		}
		switch {
		case tag.Script != nil:
			if err := validateWebHeadScript(i, tag.Script); err != nil {
				return err
			}
		case tag.Meta != nil:
			if err := validateWebHeadMeta(i, tag.Meta); err != nil {
				return err
			}
		case tag.Link != nil:
			if err := validateWebHeadLink(i, tag.Link); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateWebHeadScript(i int, s *WebHeadScript) error {
	if err := validateWebHeadURL(s.Src); err != nil {
		return fmt.Errorf("web.head[%d].script.src: %w", i, err)
	}
	for _, field := range []struct{ name, value string }{
		{"type", s.Type},
		{"integrity", s.Integrity},
		{"referrerpolicy", s.ReferrerPolicy},
	} {
		if containsWebHeadControl(field.value) {
			return fmt.Errorf("web.head[%d].script.%s contains a control character or line break", i, field.name)
		}
	}
	if err := validateWebHeadCrossOrigin(s.CrossOrigin); err != nil {
		return fmt.Errorf("web.head[%d].script.crossorigin: %w", i, err)
	}
	if err := validateWebHeadFetchPriority(s.FetchPriority); err != nil {
		return fmt.Errorf("web.head[%d].script.fetchpriority: %w", i, err)
	}
	for k, v := range s.Data {
		if !webHeadDataAttrPattern.MatchString(k) {
			if strings.HasPrefix(k, "data-") {
				return fmt.Errorf("web.head[%d].script: invalid data attribute %q; use lowercase letters, digits and '-'", i, k)
			}
			return fmt.Errorf("web.head[%d].script: unknown attribute %q", i, k)
		}
		if containsWebHeadControl(v) {
			return fmt.Errorf("web.head[%d].script.%s contains a control character or line break", i, k)
		}
	}
	return nil
}

func validateWebHeadMeta(i int, m *WebHeadMeta) error {
	set := 0
	for _, field := range []struct{ name, value string }{
		{"name", m.Name},
		{"property", m.Property},
		{"http-equiv", m.HTTPEquiv},
	} {
		if field.value != "" {
			set++
			if strings.TrimSpace(field.value) != field.value || containsWebHeadControl(field.value) {
				return fmt.Errorf("web.head[%d].meta.%s %q must not contain control characters or leading/trailing whitespace", i, field.name, field.value)
			}
		}
	}
	if set != 1 {
		return fmt.Errorf("web.head[%d].meta must set exactly one of name, property or http-equiv", i)
	}
	if m.Content == "" {
		return fmt.Errorf("web.head[%d].meta.content is required", i)
	}
	if containsWebHeadControl(m.Content) {
		return fmt.Errorf("web.head[%d].meta.content contains a control character or line break", i)
	}
	if containsWebHeadControl(m.Media) {
		return fmt.Errorf("web.head[%d].meta.media contains a control character or line break", i)
	}
	return nil
}

func validateWebHeadLink(i int, l *WebHeadLink) error {
	if l.Rel == "" || strings.TrimSpace(l.Rel) != l.Rel || containsWebHeadControl(l.Rel) {
		return fmt.Errorf("web.head[%d].link.rel %q must be a non-empty relation without control characters", i, l.Rel)
	}
	if err := validateWebHeadURL(l.Href); err != nil {
		return fmt.Errorf("web.head[%d].link.href: %w", i, err)
	}
	for _, field := range []struct{ name, value string }{
		{"as", l.As},
		{"type", l.Type},
		{"media", l.Media},
		{"sizes", l.Sizes},
		{"integrity", l.Integrity},
		{"referrerpolicy", l.ReferrerPolicy},
	} {
		if containsWebHeadControl(field.value) {
			return fmt.Errorf("web.head[%d].link.%s contains a control character or line break", i, field.name)
		}
	}
	if err := validateWebHeadCrossOrigin(l.CrossOrigin); err != nil {
		return fmt.Errorf("web.head[%d].link.crossorigin: %w", i, err)
	}
	if err := validateWebHeadFetchPriority(l.FetchPriority); err != nil {
		return fmt.Errorf("web.head[%d].link.fetchpriority: %w", i, err)
	}
	return nil
}

func validateWebHeadURL(raw string) error {
	if raw == "" || strings.TrimSpace(raw) != raw {
		return errors.New("must be a non-empty URL without leading or trailing whitespace")
	}
	if containsWebHeadControl(raw) {
		return errors.New("contains a control character or line break")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	switch strings.ToLower(u.Scheme) {
	case "", "http", "https":
		if u.Scheme != "" && u.Host == "" {
			return errors.New("URL must include a host")
		}
		if u.Scheme == "" && strings.HasPrefix(raw, "//") {
			return errors.New("use an explicit https:// URL instead of a scheme-relative URL")
		}
		return nil
	default:
		return fmt.Errorf("unsupported URL scheme %q; use https, http or a relative path", u.Scheme)
	}
}

func validateWebHeadCrossOrigin(v string) error {
	switch v {
	case "", "anonymous", "use-credentials":
		return nil
	default:
		return fmt.Errorf("%q is not anonymous or use-credentials", v)
	}
}

func validateWebHeadFetchPriority(v string) error {
	switch v {
	case "", "high", "low", "auto":
		return nil
	default:
		return fmt.Errorf("%q is not high, low or auto", v)
	}
}

func containsWebHeadControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func (c *Config) validateWebOffline() error {
	o := &c.Web.Offline
	if !o.Enabled && (o.PrecacheAll || len(o.Precache) > 0 || o.Runtime != "") {
		o.Enabled = true
	}
	if !o.Enabled || o.PrecacheAll {
		return nil
	}
	switch o.Runtime {
	case "":
		o.Runtime = "cache-first"
	case "cache-first":
	default:
		return fmt.Errorf("web.offline.runtime is %q; use cache-first", o.Runtime)
	}
	for i, pattern := range o.Precache {
		if err := validateWebOfflinePattern(pattern); err != nil {
			return fmt.Errorf("web.offline.precache[%d] %q: %w", i, pattern, err)
		}
	}
	return nil
}

func validateWebOfflinePattern(pattern string) error {
	return validateGlobPattern(pattern, "resources/level1/**")
}

func validateGlobPattern(pattern, example string) error {
	if pattern == "" || pattern == "." || strings.ContainsAny(pattern, "\\:\x00\r\n") {
		return fmt.Errorf("must be a relative glob with forward slashes, such as %s", example)
	}
	if strings.HasSuffix(pattern, "/") {
		return fmt.Errorf("must not end with /; write %s** to match files in a folder", pattern)
	}
	if !fs.ValidPath(pattern) {
		return errors.New("must be a relative glob with forward slashes, without .. or a leading /")
	}
	for seg := range strings.SplitSeq(pattern, "/") {
		if seg == "**" {
			continue
		}
		if strings.Contains(seg, "**") {
			return fmt.Errorf("** must be its own path segment, such as %s", example)
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("invalid glob pattern: %w", err)
		}
	}
	return nil
}
