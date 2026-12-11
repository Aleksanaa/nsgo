package imageload

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCheckedImageRedirectsFollowAllowedAndRefuseUngranted(t *testing.T) {
	isolatedCache(t)

	var evilHits atomic.Int32
	evilSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		evilHits.Add(1)
		w.Write([]byte("evil-secret"))
	}))
	defer evilSrv.Close()

	var cdnHits atomic.Int32
	cdnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cdnHits.Add(1)
		w.Write([]byte("cdn-ok"))
	}))
	defer cdnSrv.Close()

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/to-cdn":
			http.Redirect(w, r, cdnSrv.URL+"/pic.png", http.StatusFound)
		case "/to-evil":
			http.Redirect(w, r, evilSrv.URL+"/secret.png", http.StatusFound)
		case "/to-file":
			http.Redirect(w, r, "file:///etc/passwd", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			w.Write([]byte("api-ok"))
		}
	}))
	defer apiSrv.Close()

	hostOf := func(raw string) string {
		u, _ := url.Parse(raw)
		return u.Host
	}
	allowHosts := func(hosts ...string) func(string) error {
		return func(raw string) error {
			u, err := url.Parse(raw)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
				return core.AccessDenied(core.AccessNetwork, raw)
			}
			if slices.Contains(hosts, u.Host) {
				return nil
			}
			return core.AccessDenied(core.AccessNetwork, raw)
		}
	}

	// Allowed redirect: api -> cdn succeeds when both are granted.
	srcAllowed := core.Src(apiSrv.URL + "/to-cdn")
	driver.SetImageSourceCheck(&srcAllowed, allowHosts(hostOf(apiSrv.URL), hostOf(cdnSrv.URL)))
	data, err := Load(context.Background(), srcAllowed, nil)
	if err != nil || string(data) != "cdn-ok" {
		t.Fatalf("allowed redirect = %q, %v; want cdn-ok", data, err)
	}
	if cdnHits.Load() != 1 {
		t.Fatalf("cdn hits = %d, want 1", cdnHits.Load())
	}

	// Cache re-validation: a stricter caller that only grants api (not cdn)
	// must NOT receive the cached bytes of api -> cdn.
	srcStricter := core.Src(apiSrv.URL + "/to-cdn")
	driver.SetImageSourceCheck(&srcStricter, allowHosts(hostOf(apiSrv.URL)))
	if data, err := Load(context.Background(), srcStricter, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
		t.Fatalf("stricter caller on cached redirect = %q, %v; want ERR_ACCESS_DENIED", data, err)
	}

	// Denied redirect: api -> evil is refused without contacting evilSrv.
	srcEvil := core.Src(apiSrv.URL + "/to-evil")
	driver.SetImageSourceCheck(&srcEvil, allowHosts(hostOf(apiSrv.URL)))
	if data, err := Load(context.Background(), srcEvil, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
		t.Fatalf("ungranted redirect = %q, %v; want ERR_ACCESS_DENIED", data, err)
	}
	if evilHits.Load() != 0 {
		t.Fatalf("ungranted redirect target was contacted %d times", evilHits.Load())
	}

	// Redirect to file:// scheme is refused.
	srcFile := core.Src(apiSrv.URL + "/to-file")
	driver.SetImageSourceCheck(&srcFile, allowHosts(hostOf(apiSrv.URL)))
	if data, err := Load(context.Background(), srcFile, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
		t.Fatalf("redirect to file:// = %q, %v; want ERR_ACCESS_DENIED", data, err)
	}

	// Redirect loop stops cleanly.
	srcLoop := core.Src(apiSrv.URL + "/loop")
	driver.SetImageSourceCheck(&srcLoop, allowHosts(hostOf(apiSrv.URL)))
	if _, err := Load(context.Background(), srcLoop, nil); err == nil || !strings.Contains(err.Error(), "too many redirects") {
		t.Fatalf("redirect loop = %v, want too many redirects", err)
	}

	// Cache poisoning prevention: an unrestricted load of api -> evil caches
	// bytes with hopsVerified=false; a subsequent restricted caller must not
	// be served that entry and must fail at the redirect check.
	unrestricted := core.Src(apiSrv.URL + "/to-evil")
	if data, err := Load(context.Background(), unrestricted, nil); err != nil || string(data) != "evil-secret" {
		t.Fatalf("unrestricted load = %q, %v", data, err)
	}
	hitsBefore := evilHits.Load()
	if data, err := Load(context.Background(), srcEvil, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
		t.Fatalf("restricted load after unrestricted cache fill = %q, %v; want ERR_ACCESS_DENIED", data, err)
	}
	if evilHits.Load() != hitsBefore {
		t.Fatalf("restricted load after cache fill contacted evil server (%d -> %d)", hitsBefore, evilHits.Load())
	}

	// Fail closed when backend has no HTTPNoRedirect client.
	savedNoRedirect := HTTPNoRedirect
	HTTPNoRedirect = nil
	defer func() { HTTPNoRedirect = savedNoRedirect }()
	srcNoClient := core.Src(apiSrv.URL + "/plain")
	driver.SetImageSourceCheck(&srcNoClient, allowHosts(hostOf(apiSrv.URL)))
	if _, err := Load(context.Background(), srcNoClient, nil); !errors.Is(err, errNoRedirectControl) {
		t.Fatalf("nil HTTPNoRedirect = %v, want %v", err, errNoRedirectControl)
	}
}

func TestCheckedLocalFileReverifiesBeforeRead(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no local filesystem on js")
	}
	isolatedCache(t)
	base := t.TempDir()
	allowedDir := filepath.Join(base, "allowed")
	secretDir := filepath.Join(base, "secret")
	if err := os.MkdirAll(allowedDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(secretDir, 0o755); err != nil {
		t.Fatal(err)
	}
	goodFile := filepath.Join(allowedDir, "a.png")
	secretFile := filepath.Join(secretDir, "s.png")
	if err := os.WriteFile(goodFile, []byte("good-png"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretFile, []byte("secret-png"), 0o644); err != nil {
		t.Fatal(err)
	}
	realAllowed, err := filepath.EvalSymlinks(allowedDir)
	if err != nil {
		t.Fatal(err)
	}
	win := runtime.GOOS == "windows"
	check := func(raw string) error {
		p, err := driver.ResolveLocalMediaPath(raw, win)
		if err != nil {
			return core.AccessDenied(core.AccessFS, raw)
		}
		rel, err := filepath.Rel(realAllowed, p)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return core.AccessDenied(core.AccessFS, raw)
		}
		return nil
	}

	// Allowed local file loads cleanly.
	src := core.Src(driver.CanonicalFileURL(goodFile, win))
	driver.SetImageSourceCheck(&src, check)
	if data, err := Load(context.Background(), src, nil); err != nil || string(data) != "good-png" {
		t.Fatalf("allowed local file = %q, %v", data, err)
	}

	// Simulate TOCTOU: replace goodFile with a symlink pointing to secretFile
	// after core already validated goodFile. imageload must re-verify and refuse.
	if err := os.Remove(goodFile); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretFile, goodFile); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if data, err := Load(context.Background(), src, nil); err == nil || core.ErrorCode(err) != core.CodeAccessDenied {
		t.Fatalf("symlink-swapped file = %q, %v; want ERR_ACCESS_DENIED", data, err)
	}
}

func TestIsRedirectStatus(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   bool
	}{
		{200, false},
		{204, false},
		{300, false},
		{301, true},
		{302, true},
		{303, true},
		{304, false},
		{305, false},
		{306, false},
		{307, true},
		{308, true},
		{404, false},
	} {
		if got := IsRedirectStatus(tc.status); got != tc.want {
			t.Errorf("IsRedirectStatus(%d) = %v, want %v", tc.status, got, tc.want)
		}
	}
}

func TestParseHTTPSURLAndResolveRedirect(t *testing.T) {
	baseHTTPS, err := url.Parse("https://example.com/feeds/appcast.xml")
	if err != nil {
		t.Fatal(err)
	}
	baseLoopback, err := url.Parse("http://127.0.0.1:8080/feeds/appcast.xml")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("ParseHTTPSURL", func(t *testing.T) {
		cases := []struct {
			name         string
			raw          string
			requireHTTPS bool
			loopbackHook bool
			want         string
			wantErr      string
		}{
			{
				name: "HTTPS accepted and canonicalized",
				raw:  "HTTPS://Example.COM:443/a/../releases/app.deb",
				want: "https://example.com/releases/app.deb",
			},
			{
				name:    "plain HTTP rejected",
				raw:     "http://example.com/appcast.xml",
				wantErr: "non-HTTPS",
			},
			{
				name:    "loopback HTTP rejected without hook",
				raw:     "http://127.0.0.1:8080/appcast.xml",
				wantErr: "non-HTTPS",
			},
			{
				name:         "loopback 127.0.0.1 accepted with hook before HTTPS",
				raw:          "http://127.0.0.1:8080/appcast.xml",
				loopbackHook: true,
				want:         "http://127.0.0.1:8080/appcast.xml",
			},
			{
				name:         "loopback localhost accepted with hook before HTTPS",
				raw:          "http://localhost:8080/appcast.xml",
				loopbackHook: true,
				want:         "http://localhost:8080/appcast.xml",
			},
			{
				name:         "loopback IPv6 accepted with hook before HTTPS",
				raw:          "http://[::1]:8080/appcast.xml",
				loopbackHook: true,
				want:         "http://[::1]:8080/appcast.xml",
			},
			{
				name:         "loopback HTTP rejected when requireHTTPS is true",
				raw:          "http://127.0.0.1:8080/appcast.xml",
				requireHTTPS: true,
				loopbackHook: true,
				wantErr:      "non-HTTPS",
			},
			{
				name:         "non-loopback HTTP rejected even with hook",
				raw:          "http://example.com/appcast.xml",
				loopbackHook: true,
				wantErr:      "non-HTTPS",
			},
			{
				name:    "control character rejected",
				raw:     "https://example.com/app\r\n.xml",
				wantErr: "control characters",
			},
			{
				name:    "backslash before query rejected",
				raw:     `https://example.com\evil/app.xml`,
				wantErr: "backslash",
			},
			{
				name:    "unsupported scheme rejected",
				raw:     "file:///tmp/app.deb",
				wantErr: "unsupported scheme",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				restore := AllowLoopbackHTTPForTest(tc.loopbackHook)
				defer restore()
				got, err := ParseHTTPSURL(tc.raw, tc.requireHTTPS)
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("ParseHTTPSURL(%q, %v) = %v, %v; want error containing %q", tc.raw, tc.requireHTTPS, got, err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("ParseHTTPSURL(%q, %v) unexpected error: %v", tc.raw, tc.requireHTTPS, err)
				}
				if got.String() != tc.want {
					t.Fatalf("ParseHTTPSURL(%q, %v) = %q, want %q", tc.raw, tc.requireHTTPS, got.String(), tc.want)
				}
			})
		}
	})

	t.Run("ResolveRedirect", func(t *testing.T) {
		cases := []struct {
			name         string
			base         *url.URL
			location     string
			requireHTTPS bool
			loopbackHook bool
			want         string
			wantErr      string
		}{
			{
				name:         "relative HTTPS redirect canonicalized",
				base:         baseHTTPS,
				location:     "../cdn/pkg.deb",
				requireHTTPS: true,
				want:         "https://example.com/cdn/pkg.deb",
			},
			{
				name:         "HTTPS to HTTP redirect rejected",
				base:         baseHTTPS,
				location:     "http://mirror.example.com/pkg.deb",
				requireHTTPS: true,
				wantErr:      "non-HTTPS",
			},
			{
				name:         "HTTPS to loopback HTTP redirect rejected even with hook",
				base:         baseHTTPS,
				location:     "http://127.0.0.1:8080/pkg.deb",
				requireHTTPS: true,
				loopbackHook: true,
				wantErr:      "non-HTTPS",
			},
			{
				name:         "loopback HTTP to loopback HTTP allowed with hook before HTTPS",
				base:         baseLoopback,
				location:     "/next/pkg.deb",
				requireHTTPS: false,
				loopbackHook: true,
				want:         "http://127.0.0.1:8080/next/pkg.deb",
			},
			{
				name:         "missing Location rejected",
				base:         baseHTTPS,
				location:     "   ",
				requireHTTPS: true,
				wantErr:      "redirect without Location",
			},
			{
				name:         "Location with CRLF rejected",
				base:         baseHTTPS,
				location:     "https://cdn.example.com/pkg.deb\r\nX-Injected: 1",
				requireHTTPS: true,
				wantErr:      "control characters",
			},
			{
				name:         "Location with NUL rejected",
				base:         baseHTTPS,
				location:     "https://cdn.example.com/pkg\x00.deb",
				requireHTTPS: true,
				wantErr:      "control characters",
			},
			{
				name:         "Location with backslash rejected",
				base:         baseHTTPS,
				location:     `https://cdn.example.com\evil/pkg.deb`,
				requireHTTPS: true,
				wantErr:      "backslash",
			},
			{
				name:         "relative Location with backslash rejected",
				base:         baseHTTPS,
				location:     `/foo\bar`,
				requireHTTPS: true,
				wantErr:      "backslash",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				restore := AllowLoopbackHTTPForTest(tc.loopbackHook)
				defer restore()
				got, err := ResolveRedirect(tc.base, tc.location, tc.requireHTTPS)
				if tc.wantErr != "" {
					if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
						t.Fatalf("ResolveRedirect(%q, %q, %v) = %v, %v; want error containing %q", tc.base, tc.location, tc.requireHTTPS, got, err, tc.wantErr)
					}
					return
				}
				if err != nil {
					t.Fatalf("ResolveRedirect(%q, %q, %v) unexpected error: %v", tc.base, tc.location, tc.requireHTTPS, err)
				}
				if got.String() != tc.want {
					t.Fatalf("ResolveRedirect(%q, %q, %v) = %q, want %q", tc.base, tc.location, tc.requireHTTPS, got.String(), tc.want)
				}
			})
		}
	})
}

func TestFollowHTTPSRedirects(t *testing.T) {
	t.Run("enforces redirect cap at MaxRedirects", func(t *testing.T) {
		start, _ := url.Parse("https://example.com/hop/0")
		// Exactly MaxRedirects hops succeeds.
		hops := 0
		resp, finalURL, err := FollowHTTPSRedirects(context.Background(), start, func(_ context.Context, cur *url.URL) (*Response, error) {
			if hops < MaxRedirects {
				hops++
				return &Response{
					Status: http.StatusFound,
					Header: Header{"Location": {strings.Replace(cur.String(), "/hop/", "/hop/next/", 1)}},
				}, nil
			}
			return &Response{Status: http.StatusOK, Body: []byte("ok")}, nil
		})
		if err != nil || resp.Status != http.StatusOK || string(resp.Body) != "ok" || finalURL == nil {
			t.Fatalf("MaxRedirects hops = resp:%+v url:%v err:%v; want 200 ok", resp, finalURL, err)
		}

		// MaxRedirects+1 redirects fails with too many redirects.
		calls := 0
		_, _, err = FollowHTTPSRedirects(context.Background(), start, func(_ context.Context, cur *url.URL) (*Response, error) {
			calls++
			return &Response{
				Status: http.StatusFound,
				Header: Header{"Location": {"https://example.com/loop"}},
			}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "too many redirects") {
			t.Fatalf("MaxRedirects+1 err = %v, want too many redirects", err)
		}
		if calls != MaxRedirects+1 {
			t.Fatalf("calls = %d, want %d", calls, MaxRedirects+1)
		}
	})

	t.Run("loopback HTTP upgraded to HTTPS cannot downgrade back to loopback HTTP", func(t *testing.T) {
		restore := AllowLoopbackHTTPForTest(true)
		defer restore()
		start, _ := url.Parse("http://127.0.0.1:8080/start")
		step := 0
		_, _, err := FollowHTTPSRedirects(context.Background(), start, func(_ context.Context, _ *url.URL) (*Response, error) {
			step++
			if step == 1 {
				return &Response{Status: http.StatusFound, Header: Header{"Location": {"https://example.com/mid"}}}, nil
			}
			return &Response{Status: http.StatusFound, Header: Header{"Location": {"http://127.0.0.1:8080/downgrade"}}}, nil
		})
		if err == nil || !strings.Contains(err.Error(), "non-HTTPS") {
			t.Fatalf("loopback->HTTPS->loopback err = %v, want non-HTTPS error", err)
		}
		if step != 2 {
			t.Fatalf("step = %d, want 2", step)
		}
	})
}
