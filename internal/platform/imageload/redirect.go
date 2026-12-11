package imageload

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"unicode"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// MaxRedirects is the maximum number of HTTP redirects followed by checked
// image loads and updater fetches.
const MaxRedirects = 10

// allowLoopbackHTTP is an explicit test hook allowing http:// URLs only for
// loopback hosts (localhost, 127.0.0.0/8, ::1) when testing against local HTTP
// servers. Production code never sets it.
var allowLoopbackHTTP atomic.Bool

// AllowLoopbackHTTPForTest enables or disables http:// URLs for loopback hosts
// in ParseHTTPSURL, ResolveRedirect and FollowHTTPSRedirects until the
// returned restore function is called. Even when enabled, redirects from an
// HTTPS URL to a loopback HTTP URL are rejected.
func AllowLoopbackHTTPForTest(allow bool) func() {
	prev := allowLoopbackHTTP.Swap(allow)
	return func() { allowLoopbackHTTP.Store(prev) }
}

// ParseHTTPSURL validates and canonicalizes raw as an HTTPS URL. Plain http://
// URLs are rejected unless requireHTTPS is false, AllowLoopbackHTTPForTest(true)
// is active, and the host is a loopback address.
func ParseHTTPSURL(raw string, requireHTTPS bool) (*url.URL, error) {
	if strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return nil, errors.New("URL contains control characters")
	}
	raw = strings.TrimSpace(raw)
	canon, err := driver.CanonicalHTTPURL(raw)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(canon)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return nil, fmt.Errorf("invalid URL %q", raw)
	}
	switch u.Scheme {
	case "https":
		return u, nil
	case "http":
		if !requireHTTPS && allowLoopbackHTTP.Load() && isLoopbackHost(u.Hostname()) {
			return u, nil
		}
		return nil, fmt.Errorf("non-HTTPS URL %q is not allowed", raw)
	default:
		return nil, fmt.Errorf("unsupported URL scheme in %q", raw)
	}
}

// resolveRedirectLocation validates a redirect Location header against control
// characters and backslashes, resolves it against base, and canonicalizes the
// result through driver.CanonicalHTTPURL.
func resolveRedirectLocation(base *url.URL, location string) (string, error) {
	if strings.IndexFunc(location, unicode.IsControl) >= 0 {
		return "", errors.New("redirect Location contains control characters")
	}
	location = strings.TrimSpace(location)
	if location == "" {
		return "", errors.New("redirect without Location")
	}
	beforeQuery := location
	if i := strings.IndexAny(beforeQuery, "?#"); i >= 0 {
		beforeQuery = beforeQuery[:i]
	}
	if strings.ContainsRune(beforeQuery, '\\') {
		return "", errors.New("redirect Location contains backslash")
	}
	ref, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("invalid redirect Location %q: %w", location, err)
	}
	resolved := base.ResolveReference(ref)
	return driver.CanonicalHTTPURL(resolved.String())
}

// ResolveRedirect resolves a redirect Location header relative to base,
// applying backslash rejection, canonicalization and HTTPS enforcement.
func ResolveRedirect(base *url.URL, location string, requireHTTPS bool) (*url.URL, error) {
	if base == nil {
		return nil, errors.New("missing redirect base URL")
	}
	resolved, err := resolveRedirectLocation(base, location)
	if err != nil {
		return nil, err
	}
	return ParseHTTPSURL(resolved, requireHTTPS)
}

// FollowHTTPSRedirects runs fetch starting at start, following up to
// MaxRedirects HTTP redirects validated by ResolveRedirect. Once start or any
// redirect hop uses HTTPS, subsequent hops must also use HTTPS even when
// loopback HTTP is enabled for tests.
func FollowHTTPSRedirects(ctx context.Context, start *url.URL, fetch func(ctx context.Context, target *url.URL) (*Response, error)) (*Response, *url.URL, error) {
	if start == nil {
		return nil, nil, errors.New("missing start URL")
	}
	cur, err := ParseHTTPSURL(start.String(), false)
	if err != nil {
		return nil, nil, err
	}
	requireHTTPS := cur.Scheme == "https"
	for redirects := 0; ; redirects++ {
		resp, err := fetch(ctx, cur)
		if err != nil {
			return nil, cur, err
		}
		if !IsRedirectStatus(resp.Status) {
			return resp, cur, nil
		}
		if redirects >= MaxRedirects {
			return nil, cur, fmt.Errorf("%s: too many redirects", start.String())
		}
		next, err := ResolveRedirect(cur, resp.Header.Get("Location"), requireHTTPS)
		if err != nil {
			return nil, cur, err
		}
		if next.Scheme == "https" {
			requireHTTPS = true
		}
		cur = next
	}
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
}
