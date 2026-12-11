package driver

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

// MaxURLLength is the longest URL OpenURL opens, in bytes: a mailto: link with a body fits.
const MaxURLLength = 16 << 10

// The schemes OpenURL never opens: they run code, reach the app's own files and
// data, or invoke high-risk Windows search/diagnostic/Office handlers rather
// than an ordinary app link.
var refusedSchemes = []string{
	"javascript", "vbscript", "data", "blob", "file", "about", "asset",
	"search-ms", "search", "ms-msdt", "ms-officecmd",
}

// defaultLinkSchemes are the URL schemes untrusted content links may open
// outside the app by default.
var defaultLinkSchemes = []string{"http", "https", "mailto", "tel"}

// CheckURL reports why OpenURL would refuse u: it must be absolute, at most MaxURLLength bytes, without spaces or control characters, a web address with a host, and of a scheme that opens another app, not javascript:, vbscript:, data:, blob:, file:, about:, asset:, search-ms:, search:, ms-msdt: or ms-officecmd:.
func CheckURL(u string) error {
	if len(u) > MaxURLLength {
		return fmt.Errorf("core: a URL has at most %d bytes, this one %d", MaxURLLength, len(u))
	}
	if strings.IndexFunc(u, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return errors.New("core: a URL has no spaces or control characters")
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return fmt.Errorf("core: not a URL: %w", err)
	}
	if parsed.Scheme == "" {
		return fmt.Errorf("core: %q has no scheme", u)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if slices.Contains(refusedSchemes, scheme) {
		return fmt.Errorf("core: %s: URLs are not opened", scheme)
	}
	if (scheme == "http" || scheme == "https") && parsed.Host == "" {
		return fmt.Errorf("core: a web address has a host (%s)", u)
	}
	return nil
}

// CheckLinkURL reports why u is refused as a link from untrusted content: u must
// satisfy CheckURL and its scheme (compared case-insensitively) must be http,
// https, mailto, tel, or listed in extra.
func CheckLinkURL(u string, extra ...string) error {
	if err := CheckURL(u); err != nil {
		return err
	}
	parsed, err := url.Parse(u)
	if err != nil {
		return fmt.Errorf("core: not a URL: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if slices.Contains(defaultLinkSchemes, scheme) {
		return nil
	}
	for _, s := range extra {
		s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ":")
		if s != "" && s == scheme {
			return nil
		}
	}
	return fmt.Errorf("core: %s: links are not opened by default", scheme)
}
