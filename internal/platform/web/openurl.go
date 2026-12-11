package web

import (
	"net/url"
	"strings"
)

// opensInNewTab reports whether u uses an HTTP or HTTPS scheme (matched
// case-insensitively per RFC 3986 section 3.1) so the web backend opens it in
// a new tab rather than navigating the app's own tab via an anchor click.
func opensInNewTab(u string) bool {
	parsed, err := url.Parse(u)
	if err != nil {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https")
}
