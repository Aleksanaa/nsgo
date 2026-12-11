package imageload

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// MaxDownloadBytes is the default maximum response body size buffered in
	// memory by HTTP fetches and ReadAll (64 MiB). Streaming downloads via
	// HTTPToFile are not subject to this cap.
	MaxDownloadBytes int64 = 64 << 20

	// HTTPConnectTimeout bounds DNS resolution and TCP/TLS connection setup.
	HTTPConnectTimeout = 30 * time.Second
	// HTTPReadTimeout bounds idle stalls while reading HTTP responses.
	HTTPReadTimeout = 30 * time.Second
	// HTTPResourceTimeout bounds the total duration of a buffered HTTP fetch.
	HTTPResourceTimeout = 2 * time.Minute
)

// ErrResponseTooLarge is returned when a buffered HTTP response body exceeds
// DownloadLimit.
var ErrResponseTooLarge = errors.New("imageload: response body too large")

var downloadLimit atomic.Int64 // 0 means MaxDownloadBytes

// DownloadLimit returns the active maximum response body size in bytes for
// buffered HTTP fetches and ReadAll.
func DownloadLimit() int64 {
	if n := downloadLimit.Load(); n > 0 {
		return n
	}
	return MaxDownloadBytes
}

// SetDownloadLimit overrides the maximum response body size in bytes for
// buffered HTTP fetches and ReadAll. Passing <= 0 restores MaxDownloadBytes.
func SetDownloadLimit(maxBytes int64) {
	if maxBytes <= 0 {
		downloadLimit.Store(0)
		return
	}
	downloadLimit.Store(maxBytes)
}

// IsRedirectStatus reports whether status is one of the HTTP redirect status
// codes (301, 302, 303, 307, 308).
func IsRedirectStatus(status int) bool {
	switch status {
	case 301, 302, 303, 307, 308:
		return true
	default:
		return false
	}
}

// HTTP downloads http(s) sources: it gets url with header, calling
// progress as the body comes in, and returns the response whatever its
// status. Each native backend sets it to the system's client (URLSession,
// WinHTTP, libsoup, the Android runtime's HttpURLConnection) as it
// starts, so apps link no Go HTTP and TLS stack for their images, and
// downloads follow the system's proxies, certificates and policies such
// as App Transport Security.
var HTTP func(ctx context.Context, url string, header Header, progress Progress) (*Response, error)

// HTTPNoRedirect downloads one http(s) hop without following 3xx redirects,
// returning the 3xx response and its Location header so imageload validates
// every redirect target against a restricted source's grants before following
// it. Backends set it alongside HTTP.
var HTTPNoRedirect func(ctx context.Context, url string, header Header, progress Progress) (*Response, error)

// HTTPToFile streams an http(s) response body directly to dst on disk, calling
// progress as bytes are written, and returns the response status and headers
// with Body empty. Backends that install update packages set it alongside HTTP
// so large downloads do not buffer whole files in memory.
var HTTPToFile func(ctx context.Context, url string, header Header, dst string, progress Progress) (*Response, error)

// HTTPToFileNoRedirect streams one http(s) hop directly to dst on disk without
// following 3xx redirects, returning the 3xx response and its Location header
// so update downloaders can validate every redirect target (for example,
// rejecting HTTPS-to-HTTP downgrades) before following it.
var HTTPToFileNoRedirect func(ctx context.Context, url string, header Header, dst string, progress Progress) (*Response, error)

// Response is what HTTP returns: the status, the headers and the whole
// body.
type Response struct {
	Status int
	Header Header
	Body   []byte
}

var (
	errNoHTTP            = errors.New("imageload: no HTTP client")
	errNoRedirectControl = errors.New("imageload: HTTP client cannot check redirects")
)

// get is HTTP, or an error when the backend set none.
func get(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
	if HTTP == nil {
		return nil, errNoHTTP
	}
	return HTTP(ctx, url, header, progress)
}

// getNoRedirect is HTTPNoRedirect, failing closed when the backend set none.
func getNoRedirect(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
	if HTTPNoRedirect == nil {
		return nil, errNoRedirectControl
	}
	return HTTPNoRedirect(ctx, url, header, progress)
}

// Header holds HTTP headers by their canonical keys (CanonicalKey), as
// net/http's Header does.
type Header map[string][]string

// Add appends value to key's values.
func (h Header) Add(key, value string) {
	key = CanonicalKey(key)
	h[key] = append(h[key], value)
}

// Set replaces key's values with value.
func (h Header) Set(key, value string) { h[CanonicalKey(key)] = []string{value} }

// Get returns key's first value, "" when it has none.
func (h Header) Get(key string) string {
	if v := h[CanonicalKey(key)]; len(v) > 0 {
		return v[0]
	}
	return ""
}

// Values returns key's values.
func (h Header) Values(key string) []string { return h[CanonicalKey(key)] }

// CanonicalKey is key with its first letter and those after a hyphen
// upper-cased and the rest lower-cased, as net/textproto's
// CanonicalMIMEHeaderKey makes it: "etag" and "ETag" are "Etag".
func CanonicalKey(key string) string {
	b := []byte(strings.TrimSpace(key))
	upper := true
	for i, c := range b {
		switch {
		case upper && 'a' <= c && c <= 'z':
			b[i] = c - 'a' + 'A'
		case !upper && 'A' <= c && c <= 'Z':
			b[i] = c - 'A' + 'a'
		}
		upper = c == '-'
	}
	return string(b)
}

// parseTime parses an HTTP date in any of the three formats RFC 9110
// allows, as net/http's ParseTime does.
func parseTime(s string) (time.Time, error) {
	var err error
	for _, layout := range [...]string{"Mon, 02 Jan 2006 15:04:05 GMT", time.RFC850, time.ANSIC} {
		var t time.Time
		if t, err = time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, err
}
