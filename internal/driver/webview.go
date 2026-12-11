package driver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// WebSource is what a web view shows: the page at Src, or HTML, whose relative links resolve against BaseURL, instead when it is set. With neither Src nor HTML it loads about:blank, with the usual load events (ResolveWebSource).
type WebSource struct {
	Src     string
	HTML    string
	BaseURL string
}

// ResolveWebSource is the source a backend loads for s: s itself, or about:blank for a source with neither Src nor HTML, whose BaseURL then has nothing to resolve. Core resolves sources before sending a WebConfig or WebLoad to any backend.
func ResolveWebSource(s WebSource) WebSource {
	if s.Src == "" && s.HTML == "" {
		return WebSource{Src: "about:blank"}
	}
	return s
}

// Origin is the origin of the page the source loads, as WebOrigin writes it: Src's, or for HTML, BaseURL's, which is "null" without one. An empty source loads about:blank, whose origin is "null".
func (s WebSource) Origin() string {
	s = ResolveWebSource(s)
	switch {
	case s.HTML != "" && s.BaseURL == "":
		return "null"
	case s.HTML != "":
		return WebOrigin(s.BaseURL)
	case s.Src != "":
		return WebOrigin(s.Src)
	}
	return ""
}

// Shows reports whether rawURL is the page s loads, which tells apart the pages of an opaque origin ("null"), as every one of them has the same: HTML without a base URL is at about:blank (about:srcdoc on the web), other HTML at BaseURL and a Src at itself, fragments aside. A page the view went to, such as a data: URL a frame sent it to, is not.
func (s WebSource) Shows(rawURL string) bool {
	s = ResolveWebSource(s)
	page, _, _ := strings.Cut(rawURL, "#")
	switch {
	case s.HTML != "" && s.BaseURL == "":
		u, err := url.Parse(page)
		return err == nil && strings.EqualFold(u.Scheme, "about") && (u.Opaque == "blank" || u.Opaque == "srcdoc")
	case s.HTML != "":
		return sameURL(page, s.BaseURL)
	case s.Src != "":
		return sameURL(page, s.Src)
	}
	return false
}

// sameURL reports whether page and want, a source's URL, are one URL, as platforms escape a data: URL's characters their own ways.
func sameURL(page, want string) bool {
	want, _, _ = strings.Cut(want, "#")
	if page == want {
		return true
	}
	p, err1 := url.PathUnescape(page)
	w, err2 := url.PathUnescape(want)
	return err1 == nil && err2 == nil && p == w
}

// WebOrigin is the origin of the page at rawURL as browsers write one: scheme://host, with the port when it is not the scheme's own, in lower case, such as "https://example.com" or "app://bundle". A blob: URL has the origin of the URL it holds and every file: URL "file://"; a URL with no host, such as about:blank or a data: URL, or one that does not parse, has an opaque origin, written "null". No URL ("") has no origin ("").
func WebOrigin(rawURL string) string {
	if rawURL == "" {
		return ""
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "null"
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "blob":
		return WebOrigin(u.Opaque)
	case "file":
		return "file://"
	case "":
		return "null"
	}
	if u.Host == "" || u.Opaque != "" {
		return "null"
	}
	host := strings.ToLower(u.Host)
	if p := u.Port(); p != "" && p == defaultPorts[scheme] {
		host = strings.TrimSuffix(host, ":"+p)
	}
	return scheme + "://" + host
}

// defaultPorts are the ports WebOrigin leaves out, by scheme.
var defaultPorts = map[string]string{"http": "80", "https": "443", "ws": "80", "wss": "443", "ftp": "21"}

// WebNavigation is a web view's page and history.
type WebNavigation struct {
	URL          string
	Title        string
	Loading      bool
	CanGoBack    bool
	CanGoForward bool
}

// WebDownload is a download of a web view: its State, and where it is
// saved. Bytes is what it wrote once finished, and Message why it failed.
type WebDownload struct {
	State    WebDownloadState
	ID       string
	URL      string
	Filename string
	Path     string
	Bytes    int64
	Message  string
}

// WebDownloadState is how far a WebDownload got.
type WebDownloadState uint8

const (
	WebDownloadStarted WebDownloadState = iota
	WebDownloadFinished
	WebDownloadFailed
)

// WebSchemeRequest is a request for a URL of a scheme the app serves (WebConfig.SchemeHandlers).
type WebSchemeRequest struct {
	URL string
	// Method is the request's HTTP method in upper case, such as GET or
	// OPTIONS. It is empty where the platform reports none.
	Method string
	// Headers are the request's, nil where the platform gives none.
	Headers map[string]string
}

// Header returns the value of request header name, matched without case.
func (r *WebSchemeRequest) Header(name string) string {
	if r == nil {
		return ""
	}
	return webSchemeHeader(r.Headers, name)
}

// WebSchemeResponse is what a WebSchemeHandler answers: Status as HTTP's (0 is 200), the response's Headers and its Body. The response's Content-Type is Headers's when it names one, else what the platform infers from the request's URL and Body.
type WebSchemeResponse struct {
	Status  int
	Headers map[string]string
	Body    []byte
}

// Header returns the value of response header name, matched without case.
func (r *WebSchemeResponse) Header(name string) string {
	if r == nil {
		return ""
	}
	return webSchemeHeader(r.Headers, name)
}

// webSchemeHeader is headers[name], matched without case as HTTP header
// names compare.
func webSchemeHeader(headers map[string]string, name string) string {
	if v, ok := headers[name]; ok {
		return v
	}
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

// WebSchemeHandler answers a request for a URL of a scheme the app serves: nil
// is 404, an empty body. It runs on the platform's UI thread.
type WebSchemeHandler func(*WebSchemeRequest) *WebSchemeResponse

// WebFailure identifies the platform error behind an EventError. Domain is empty for an error the engine produced itself, such as a refused navigation or an unavailable host. Err, when set, is wrapped by core.WebError (such as errors.ErrUnsupported).
type WebFailure struct {
	Domain string
	Code   int
	Err    error
}

// WebConfig is everything a web view loads and allows (ItemWeb).
// Platforms load the source again when it or the scripts change.
type WebConfig struct {
	Source                          WebSource
	InjectedJavaScript              string
	InjectedJavaScriptBeforeContent string
	UserAgent                       string
	UserAgentSuffix                 string
	// Headers are sent with the initial URL request where the platform
	// supports custom request headers. HTML sources do not make one.
	Headers map[string]string
	// Incognito keeps website data in memory for this view. Platforms read
	// this when the native view is first made.
	Incognito bool
	// DataStore names a persistent website data store kept apart from the
	// app's default store and from other named stores. Empty uses the
	// default store; Incognito takes precedence. Platforms read this when
	// the native view is first made.
	DataStore string
	// Proxy routes network traffic through a proxy server. Platforms read
	// this when the native view is first made.
	Proxy WebProxy
	// SchemeHandlers are app-owned URL schemes and their responders.
	// Platforms read them when the native view is first made.
	SchemeHandlers map[string]WebSchemeHandler
	NoScroll       bool
	NoJavaScript   bool
	// Muted silences web audio or suspends playback, where supported.
	Muted bool
	// PinchZoom enables the platform web view's pinch magnification where it has a setting for it. Platforms without one keep their native behavior.
	PinchZoom           bool
	BackForwardGestures bool
	// Mobile presents the page as a phone sees it on desktop platforms: a phone's user agent unless UserAgent is set, touch support and touches from the mouse. Platforms load the source again when it changes.
	Mobile bool
	// DownloadDir is where the view saves what its pages download, a
	// directory of its own for each (<id>/<file name>); "" saves nothing.
	DownloadDir string
	// Restricted has the platform refuse the top-level navigations
	// Navigable refuses, as they start, reporting EventError.
	Restricted bool
	// Hosts are the hosts Navigable allows, space-separated patterns:
	// "*", "*.example.com" or a host.
	Hosts string
	// Schemes are the PageSchemes Navigable allows, space-separated in lower case.
	Schemes string
	// Media is what the pages may capture through getUserMedia; the
	// platform refuses the rest as the page asks.
	Media WebMedia
	// Subresources, when set, are the only subresources the pages may load; the platform refuses the rest as they start. Platforms read it when the native view is first made.
	Subresources *WebSubresources
	// PreserveState opts into checkpointing and restoring non-sensitive navigation state across native surface detach/reattach on Android. Ignored when Incognito is true; form state is never persisted.
	PreserveState bool
}

// WebProxy routes a web view's network traffic through a proxy server.
type WebProxy struct {
	// URL is the proxy server URL: "http://host:port", "https://host:port" or "socks5://host:port".
	// Empty uses the system's default network settings.
	URL string
	// Bypass lists hosts or domain patterns that connect directly instead of through the proxy,
	// such as "localhost", "127.0.0.1" or "*.internal".
	Bypass []string
}

// Equal reports whether p and q name the same proxy configuration.
func (p WebProxy) Equal(q WebProxy) bool {
	return p.URL == q.URL && slices.Equal(p.Bypass, q.Bypass)
}

// Clone copies p so later changes to its Bypass slice do not affect what a backend holds.
func (p WebProxy) Clone() WebProxy {
	return WebProxy{URL: p.URL, Bypass: slices.Clone(p.Bypass)}
}

// ParsedWebProxy is a validated, normalized WebProxy ready for a backend.
type ParsedWebProxy struct {
	Scheme   string // "http", "https" or "socks5"
	Host     string // unbracketed hostname or IP literal
	Port     string // numeric port 1..65535
	Username string
	Password string
	HasAuth  bool
	Bypass   []string
}

// joinHostPort formats host and port without importing net (keeping core free of net).
func joinHostPort(host, port string) string {
	if strings.Contains(host, ":") {
		return "[" + host + "]:" + port
	}
	return host + ":" + port
}

// ServerURL returns "scheme://host:port" without credentials (with IPv6 hosts bracketed).
func (p ParsedWebProxy) ServerURL() string {
	if p.Scheme == "" {
		return ""
	}
	return p.Scheme + "://" + joinHostPort(p.Host, p.Port)
}

// URI returns the full proxy URI including optional userinfo.
func (p ParsedWebProxy) URI() string {
	if p.Scheme == "" {
		return ""
	}
	u := url.URL{Scheme: p.Scheme, Host: joinHostPort(p.Host, p.Port)}
	if p.HasAuth {
		if p.Password != "" {
			u.User = url.UserPassword(p.Username, p.Password)
		} else {
			u.User = url.User(p.Username)
		}
	}
	return u.String()
}

// ParseWebProxy validates p and returns its normalized components. An empty URL returns a zero ParsedWebProxy and nil error.
func ParseWebProxy(p WebProxy) (ParsedWebProxy, error) {
	if p.URL == "" {
		return ParsedWebProxy{}, nil
	}
	badChars := func(s string) bool {
		return strings.ContainsFunc(s, func(r rune) bool {
			return r <= 0x20 || r == 0x7f || r == '"' || r == '\'' || r == ';'
		})
	}
	if badChars(p.URL) {
		return ParsedWebProxy{}, fmt.Errorf("nsgo: invalid web view proxy URL %q", p.URL)
	}
	u, err := url.Parse(p.URL)
	if err != nil || u.Opaque != "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return ParsedWebProxy{}, fmt.Errorf("nsgo: invalid web view proxy URL %q", p.URL)
	}
	var scheme, defaultPort string
	switch strings.ToLower(u.Scheme) {
	case "http":
		scheme, defaultPort = "http", "80"
	case "https":
		scheme, defaultPort = "https", "443"
	case "socks5", "socks5h":
		scheme, defaultPort = "socks5", "1080"
	default:
		return ParsedWebProxy{}, fmt.Errorf("nsgo: unsupported web view proxy scheme %q (want http, https or socks5)", u.Scheme)
	}
	host := u.Hostname()
	if host == "" || badChars(host) {
		return ParsedWebProxy{}, fmt.Errorf("nsgo: web view proxy URL %q has no host", p.URL)
	}
	port := u.Port()
	if port == "" {
		port = defaultPort
	} else {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return ParsedWebProxy{}, fmt.Errorf("nsgo: web view proxy URL %q has invalid port %q", p.URL, port)
		}
		port = strconv.Itoa(n)
	}
	out := ParsedWebProxy{Scheme: scheme, Host: host, Port: port}
	if u.User != nil {
		out.HasAuth = true
		out.Username = u.User.Username()
		out.Password, _ = u.User.Password()
	}
	for _, entry := range p.Bypass {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if badChars(entry) {
			return ParsedWebProxy{}, fmt.Errorf("nsgo: invalid web view proxy bypass rule %q", entry)
		}
		out.Bypass = append(out.Bypass, entry)
	}
	return out, nil
}

// WebDataStoreKey returns a deterministic, filesystem- and profile-safe ASCII key for a named web view data store.
func WebDataStoreKey(name string) string {
	sum := sha256.Sum256([]byte("nsgo-web-datastore:" + name))
	return "nsgo-" + hex.EncodeToString(sum[:16])
}

// WebDataStoreUUID returns a deterministic RFC 9562 UUIDv8 string for a named web view data store, used by Apple's WKWebsiteDataStore(forIdentifier:).
func WebDataStoreUUID(name string) string {
	sum := sha256.Sum256([]byte("nsgo-web-datastore-uuid:" + name))
	var b [16]byte
	copy(b[:], sum[:16])
	b[6] = (b[6] & 0x0f) | 0x80 // version 8
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122/9562 variant
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// WebProxyKey returns a deterministic ASCII key identifying p, used to isolate per-proxy WebView2 environments on Windows.
func WebProxyKey(p ParsedWebProxy) string {
	h := sha256.New()
	h.Write([]byte("nsgo-web-proxy:"))
	h.Write([]byte(p.URI()))
	for _, b := range p.Bypass {
		h.Write([]byte{0})
		h.Write([]byte(b))
	}
	return "proxy-" + hex.EncodeToString(h.Sum(nil)[:16])
}

// WebSubresources says what a web view's pages may load besides the top-level page: scripts, stylesheets, images, fonts, media, fetch and XMLHttpRequest, WebSockets and frames.
type WebSubresources struct {
	// Hosts are the hosts of the http, https, ws and wss URLs allowed: "*", "*.example.com", which leaves out example.com itself, or a host.
	Hosts []string
	// Schemes are the other schemes allowed, such as "data" and "blob", in any case. Windows and Android load data: and blob: URLs whether or not Schemes names them, as WebView2 and Android WebView raise no request for them to refuse.
	Schemes []string
}

// Allows reports whether a page may load rawURL as a subresource; a nil p allows everything.
func (p *WebSubresources) Allows(rawURL string) bool {
	if p == nil {
		return true
	}
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if webHostSchemes[scheme] {
		return AllowsHost(p.Hosts, u.Hostname())
	}
	return slices.ContainsFunc(p.Schemes, func(s string) bool { return strings.EqualFold(s, scheme) })
}

// Equal reports whether p and q allow the same.
func (p *WebSubresources) Equal(q *WebSubresources) bool {
	if p == nil || q == nil {
		return p == q
	}
	return slices.Equal(p.Hosts, q.Hosts) && slices.Equal(p.Schemes, q.Schemes)
}

// webHostSchemes are the schemes WebSubresources.Hosts govern.
var webHostSchemes = map[string]bool{"http": true, "https": true, "ws": true, "wss": true}

// ContentRules is p as a WebKit content rule list (WKContentRuleList, WebKitUserContentFilter): block every load, then let the top frame's document, the allowed hosts and the allowed schemes through. WebKit's url-filter has no alternation, so each scheme and host takes a rule of its own.
func (p *WebSubresources) ContentRules() string {
	type trigger struct {
		URLFilter    string   `json:"url-filter"`
		ResourceType []string `json:"resource-type,omitempty"`
		LoadContext  []string `json:"load-context,omitempty"`
	}
	type action struct {
		Type string `json:"type"`
	}
	type rule struct {
		Trigger trigger `json:"trigger"`
		Action  action  `json:"action"`
	}
	allow := func(filter string) rule { return rule{trigger{URLFilter: filter}, action{"ignore-previous-rules"}} }
	rules := []rule{
		{trigger{URLFilter: ".*"}, action{"block"}},
		{trigger{URLFilter: ".*", ResourceType: []string{"document"}, LoadContext: []string{"top-frame"}}, action{"ignore-previous-rules"}},
	}
	for _, host := range p.Hosts {
		host = strings.ToLower(strings.TrimSuffix(host, "."))
		var re string
		switch suffix, sub := strings.CutPrefix(host, "*."); {
		case host == "*":
			re = ""
		case sub:
			re = `([^/@]*@)?[^/:@]*\.` + regexp.QuoteMeta(suffix) + "[:/]"
		default:
			re = `([^/@]*@)?` + regexp.QuoteMeta(host) + "[:/]"
		}
		for _, scheme := range []string{"https?", "wss?"} {
			rules = append(rules, allow("^"+scheme+"://"+re))
		}
	}
	for _, scheme := range p.Schemes {
		rules = append(rules, allow("^"+regexp.QuoteMeta(strings.ToLower(scheme))+":"))
	}
	data, _ := json.Marshal(rules)
	return string(data)
}

// ContentSecurityPolicy is p as a Content-Security-Policy for a document the platform writes itself: every fetch directive allows only p's sources, while the page's inline scripts and styles, which are no subresources, keep running.
func (p *WebSubresources) ContentSecurityPolicy() string {
	var sources []string
	for _, host := range p.Hosts {
		host = strings.ToLower(strings.TrimSuffix(host, "."))
		if host == "*" {
			sources = append(sources, "http:", "https:", "ws:", "wss:")
			continue
		}
		for _, scheme := range []string{"http", "https", "ws", "wss"} {
			sources = append(sources, scheme+"://"+host)
		}
	}
	for _, scheme := range p.Schemes {
		sources = append(sources, strings.ToLower(scheme)+":")
	}
	list := strings.Join(sources, " ")
	if list == "" {
		list = "'none'"
	}
	return "default-src " + list + "; script-src " + strings.TrimPrefix(list+" ", "'none' ") + "'unsafe-inline' 'unsafe-eval'; style-src " + strings.TrimPrefix(list+" ", "'none' ") + "'unsafe-inline'"
}

// WebUserAgent appends suffix to base with one separating space.
func WebUserAgent(base, suffix string) string {
	if suffix == "" {
		return base
	}
	if base == "" {
		return suffix
	}
	return base + " " + suffix
}

// WebMedia is a set of the devices a web view's pages may capture.
type WebMedia uint8

const (
	WebMicrophone WebMedia = 1 << iota
	WebCamera
)

// Allows reports whether m holds every device of want, so a page asking
// for both gets neither unless both are allowed.
func (m WebMedia) Allows(want WebMedia) bool { return want != 0 && m&want == want }

// PageSchemes are the schemes of the pages a page makes itself, which Schemes holds: about:, blob: and data:.
var PageSchemes = []string{"about", "blob", "data"}

// Navigable reports whether a restricted view's page may navigate to rawURL at its top level: a page of its own making (PageSchemes) whose scheme Schemes allows, an http or https one of a host Hosts allows, or one of a scheme the app serves (SchemeHandlers). Other schemes, file: among them, are refused.
func (c *WebConfig) Navigable(rawURL string) bool {
	return c.navigable(rawURL, false)
}

// SourceNavigable reports whether a restricted view may start the app's own load of its Source, at rawURL: as Navigable, except that a page of PageSchemes is the app's and not held to Schemes. A backend asks it for its own loads and trusted reloads or history traversals of app-owned entries, and Navigable for page-created navigations.
func (c *WebConfig) SourceNavigable(rawURL string) bool {
	return c.navigable(rawURL, true)
}

func (c *WebConfig) navigable(rawURL string, source bool) bool {
	if !c.Restricted {
		return true
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	switch scheme := strings.ToLower(u.Scheme); scheme {
	case "about", "data", "blob":
		return source || slices.Contains(strings.Fields(c.Schemes), scheme)
	case "http", "https":
		return AllowsHost(strings.Fields(c.Hosts), u.Hostname())
	}
	if _, ok := c.SchemeHandlers[strings.ToLower(u.Scheme)]; ok {
		return true
	}
	return false
}

// WebWindowRequest is a request by the page to open a URL in a new window.
type WebWindowRequest struct {
	URL           string
	UserInitiated bool
}

// OpenWindowEvent routes a new-window request through the page's navigation
// policy. The backend always suppresses creation of the new window.
func (c *WebConfig) OpenWindowEvent(r WebWindowRequest) Event {
	if !c.Navigable(r.URL) {
		return Event{Kind: EventError, Text: RefusedNavigation(r.URL), Navigation: &WebNavigation{URL: r.URL}}
	}
	return Event{Kind: EventWebOpenWindow, Data: r}
}

// RefusedNavigation is the message of EventError for a navigation Navigable refused.
func RefusedNavigation(url string) string {
	return "nsgo: the web view may not navigate to " + url + " (the webview capability's hosts or schemes)"
}

// AllowsHost reports whether one of patterns allows host: "*" any, "*.example.com"
// its subdomains, else the host itself. Hosts compare in lower case.
func AllowsHost(patterns []string, host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	for _, p := range patterns {
		if HostCovers(p, host) {
			return true
		}
	}
	return false
}

// IntersectSchemes returns the PageSchemes both lists name, in any case, in PageSchemes' order; an empty list names none.
func IntersectSchemes(a, b []string) []string {
	var out []string
	for _, scheme := range PageSchemes {
		if slices.ContainsFunc(a, func(s string) bool { return strings.EqualFold(s, scheme) }) &&
			slices.ContainsFunc(b, func(s string) bool { return strings.EqualFold(s, scheme) }) {
			out = append(out, scheme)
		}
	}
	return out
}

// HostCovers reports whether pattern covers other, a host or a pattern.
func HostCovers(pattern, other string) bool {
	pattern, other = strings.ToLower(pattern), strings.ToLower(other)
	if pattern == "*" {
		return true
	}
	if suffix, ok := strings.CutPrefix(pattern, "*."); ok {
		if inner, ok := strings.CutPrefix(other, "*."); ok && inner == suffix {
			return true
		}
		return strings.HasSuffix(other, "."+suffix)
	}
	return pattern == other
}

// IntersectHosts returns the patterns allowing what both a and b allow.
func IntersectHosts(a, b []string) []string {
	var out []string
	for _, x := range a {
		for _, y := range b {
			switch {
			case HostCovers(x, y):
				out = append(out, y)
			case HostCovers(y, x):
				out = append(out, x)
			}
		}
	}
	return out
}

// WebCommand is what ItemWebCommand asks a web view to do.
type WebCommand uint8

const (
	WebReload WebCommand = iota + 1
	WebGoBack
	WebGoForward
	WebStopLoading
	// WebPostMessage dispatches a MessageEvent carrying Value on the
	// page's window.
	WebPostMessage
	// WebInjectJavaScript runs Value in the page.
	WebInjectJavaScript
	// WebSendInput gives the page Data, a *WebInput, as the user's own
	// input.
	WebSendInput
	// WebLoad loads the WebSource in Data, even when it equals the current source. The current WebConfig's request headers still apply.
	WebLoad
	// WebSnapshotPage renders the page to a PNG, as Data, a *WebSnapshot, asks, and answers Count with EventFiles (CaptureResult), or with NoWebSnapshot where the platform cannot.
	WebSnapshotPage
)

// WebSnapshot is what a WebSnapshot command renders: the page's whole document when FullPage is set, else its viewport, either at the surface's pixel scale.
type WebSnapshot struct {
	FullPage bool
}

// NoWebSnapshot is how a platform that cannot render a web view's page reports it.
const NoWebSnapshot = "this platform cannot render a web view's page"

// WebInput is input a web view's page takes as the user's hands give it:
// its events are trusted (isTrusted), which no script it runs can make.
type WebInput struct {
	Kind WebInputKind
	// Point is where pointer input is, in CSS pixels from the viewport's top left, as getBoundingClientRect reports.
	Point Point
	// Button is what a click, a down or an up presses, none being the primary (left) button, and what a move holds down: none hovers, another drags.
	Button MouseButton
	// Clicks is a click's count: 0 or 1 is a single click, 2 a double click, each press before it sent as the user's would be.
	Clicks int
	// Delta is how far a wheel scrolls, in CSS pixels, as WheelEvent.deltaX and deltaY report: positive is right and down.
	Delta Point
	// Modifiers are the modifier keys held for a key or pointer input.
	Modifiers Modifiers
	// Text is what WebInputText types.
	Text string
	// Key is what WebInputKey presses, as KeyboardEvent.key names it: a character, or Enter, Tab, Escape, Backspace, Delete, ArrowLeft, ArrowRight, ArrowUp, ArrowDown, Home, End, PageUp, PageDown or F1 to F12.
	Key string
}

// WebInputKind is what a WebInput gives.
type WebInputKind uint8

const (
	// WebInputClick presses and releases Button at Point, Clicks times.
	WebInputClick WebInputKind = iota
	// WebInputText types Text into what has the page's focus.
	WebInputText
	// WebInputKey presses and releases Key.
	WebInputKey
	// WebInputMove moves the pointer to Point, holding Button.
	WebInputMove
	// WebInputDown presses Button at Point, starting a drag.
	WebInputDown
	// WebInputUp releases Button at Point, ending a drag.
	WebInputUp
	// WebInputWheel turns the wheel by Delta at Point.
	WebInputWheel
)

// WebInputFeatures are the trusted input a platform's web views take beyond what Environment.CanSendInput reports: a primary click, text and a key without modifiers.
type WebInputFeatures uint8

const (
	// WebInputFeatureButtons is the secondary and middle buttons.
	WebInputFeatureButtons WebInputFeatures = 1 << iota
	// WebInputFeatureMultiClick is a click's count above one.
	WebInputFeatureMultiClick
	// WebInputFeatureKeyModifiers is modifier keys held for a key.
	WebInputFeatureKeyModifiers
	// WebInputFeaturePointerModifiers is modifier keys held for pointer input.
	WebInputFeaturePointerModifiers
	// WebInputFeatureHover is a move with no button held.
	WebInputFeatureHover
	// WebInputFeatureDrag is a down, an up and a move holding a button.
	WebInputFeatureDrag
	// WebInputFeatureWheel is the wheel.
	WebInputFeatureWheel

	// WebInputFeaturesAll is every feature.
	WebInputFeaturesAll = WebInputFeatureButtons | WebInputFeatureMultiClick | WebInputFeatureKeyModifiers | WebInputFeaturePointerModifiers | WebInputFeatureHover | WebInputFeatureDrag | WebInputFeatureWheel
)

// Gives reports whether a platform with f delivers in. The back and forward buttons are never delivered.
func (f WebInputFeatures) Gives(in WebInput) bool {
	var need WebInputFeatures
	switch in.Kind {
	case WebInputText:
		return true
	case WebInputKey:
		if in.Modifiers != (Modifiers{}) {
			need = WebInputFeatureKeyModifiers
		}
		return f&need == need
	case WebInputClick:
		if in.Clicks > 1 {
			need = WebInputFeatureMultiClick
		}
	case WebInputDown, WebInputUp:
		need = WebInputFeatureDrag
	case WebInputMove:
		need = WebInputFeatureHover
		if in.Button != MouseButtonNone {
			need = WebInputFeatureDrag
		}
	case WebInputWheel:
		need = WebInputFeatureWheel
	default:
		return false
	}
	switch in.Button {
	case MouseButtonNone, MouseButtonLeft:
	case MouseButtonRight, MouseButtonMiddle:
		need |= WebInputFeatureButtons
	default:
		return false
	}
	if in.Modifiers != (Modifiers{}) {
		need |= WebInputFeaturePointerModifiers
	}
	return f&need == need
}

// WebBridge is the script a platform runs at the start of every page
// before the app's, given post, the JavaScript expression of a function
// that sends its string argument to the app.
func WebBridge(post string) string {
	return "window.nsgo = window.nsgo || { postMessage: function (data) { (" + post + ")(String(data)); } };"
}

// WebEvaluateScript is the script that runs script in a page as an
// expression and posts its answer through the bridge, marker first: its
// result as JSON, a promise's once settled, or what it threw (decoded by
// WebEvaluateAnswer).
func WebEvaluateScript(script, marker string) string {
	return webEvaluateHead + JSString(marker) + ` + JSON.stringify(answer)); };
  var fail = function (e) { send({ error: String(e && e.message !== undefined ? e.message : e) }); };
  try {
    Promise.resolve((0, eval)(` + JSString(script) + `)).then(function (v) {
      var json;
      try { json = JSON.stringify(v === undefined ? null : v); } catch (e) { fail(e); return; }
      if (json === undefined) { fail("the result is no JSON value"); return; }
      send({ json: json });
    }, fail);
  } catch (e) { fail(e); }
})();`
}

// webEvaluateHead starts every WebEvaluateScript, up to its marker.
const webEvaluateHead = `(function () {
  var bridge = window.nsgo, post = bridge && bridge.postMessage;
  if (!post) return;
  var send = function (answer) { post.call(bridge, `

// WebEvaluateMarker returns the marker of a script WebEvaluateScript made, for a backend that has no page to run it in and answers it with WebEvaluateFailure instead.
func WebEvaluateMarker(script string) (string, bool) {
	rest, ok := strings.CutPrefix(script, webEvaluateHead)
	if !ok || !strings.HasPrefix(rest, `"`) {
		return "", false
	}
	for i := 1; i < len(rest); i++ {
		switch rest[i] {
		case '\\':
			i++
		case '"':
			// JSString's literals are JSON's.
			var marker string
			if json.Unmarshal([]byte(rest[:i+1]), &marker) != nil {
				return "", false
			}
			return marker, true
		}
	}
	return "", false
}

// WebEvaluateFailure is what a page posts when the script after marker threw message, as WebEvaluateAnswer decodes it.
func WebEvaluateFailure(marker, message string) string {
	answer, _ := json.Marshal(map[string]string{"error": message})
	return marker + string(answer)
}

// WebEvaluateUnsupported is WebEvaluateFailure for a platform that provides no
// web view host, so WebEvaluateAnswer wraps errors.ErrUnsupported.
func WebEvaluateUnsupported(marker, message string) string {
	answer, _ := json.Marshal(struct {
		Error       string `json:"error"`
		Unsupported bool   `json:"unsupported"`
	}{Error: message, Unsupported: true})
	return marker + string(answer)
}

// WebEvaluateAnswer decodes what WebEvaluateScript posted after its
// marker: the result as JSON, or the error the script threw.
func WebEvaluateAnswer(answer string) (string, error) {
	var a struct {
		JSON        *string `json:"json"`
		Error       *string `json:"error"`
		Unsupported bool    `json:"unsupported"`
	}
	if err := json.Unmarshal([]byte(answer), &a); err != nil {
		return "", err
	}
	switch {
	case a.Error != nil:
		if a.Unsupported {
			return "", fmt.Errorf("%s: %w", *a.Error, errors.ErrUnsupported)
		}
		return "", errors.New(*a.Error)
	case a.JSON == nil:
		return "", errors.New("nsgo: a web view's answer holds no result")
	}
	return *a.JSON, nil
}

// WebMessageScript is the script WebPostMessage runs in the page.
func WebMessageScript(data string) string {
	return "window.dispatchEvent(new MessageEvent('message', { data: " + JSString(data) + " }));"
}

// JSString quotes s as a JavaScript string literal.
func JSString(s string) string {
	b := make([]byte, 0, len(s)+2)
	b = append(b, '"')
	for _, r := range s {
		switch {
		case r == '"':
			b = append(b, '\\', '"')
		case r == '\\':
			b = append(b, '\\', '\\')
		case r == '\n':
			b = append(b, '\\', 'n')
		case r == '\r':
			b = append(b, '\\', 'r')
		case r < 0x20 || r == 0x2028 || r == 0x2029:
			const hex = "0123456789abcdef"
			b = append(b, '\\', 'u', hex[r>>12&15], hex[r>>8&15], hex[r>>4&15], hex[r&15])
		default:
			b = append(b, string(r)...)
		}
	}
	return string(append(b, '"'))
}
