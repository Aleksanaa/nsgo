package updatedownload

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

func saveHTTPGlobals(t *testing.T) {
	t.Helper()
	wasHTTP := imageload.HTTP
	wasNoRedir := imageload.HTTPNoRedirect
	wasFile := imageload.HTTPToFile
	wasFileNoRedir := imageload.HTTPToFileNoRedirect
	wasVerify := VerifyPackage
	restoreLoopback := imageload.AllowLoopbackHTTPForTest(false)
	imageload.HTTP = nil
	imageload.HTTPNoRedirect = nil
	imageload.HTTPToFile = nil
	imageload.HTTPToFileNoRedirect = nil
	VerifyPackage = nil
	t.Cleanup(func() {
		imageload.HTTP = wasHTTP
		imageload.HTTPNoRedirect = wasNoRedir
		imageload.HTTPToFile = wasFile
		imageload.HTTPToFileNoRedirect = wasFileNoRedir
		VerifyPackage = wasVerify
		restoreLoopback()
	})
}

func signedUpdateFixture(t *testing.T, url string, body []byte) driver.Update {
	t.Helper()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	return driver.Update{
		Version:   "2.0",
		Download:  url,
		Size:      int64(len(body)),
		SHA256:    fmt.Sprintf("%x", sum),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(private, body)),
		Key:       base64.StdEncoding.EncodeToString(public),
	}
}

func TestDownloadVerifiesAndStagesPackageWithUnpredictableName(t *testing.T) {
	saveHTTPGlobals(t)
	body := []byte("signed update")
	u := signedUpdateFixture(t, "https://example.com/hello-2.0.apk", body)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
	dir := t.TempDir()
	path1, err := Download(context.Background(), u, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	base1 := filepath.Base(path1)
	if !strings.HasPrefix(base1, "nsgo-update-") || !strings.HasSuffix(base1, ".apk") || base1 == "hello-2.0.apk" {
		t.Fatalf("staged filename %q should be unpredictable with .apk suffix", base1)
	}
	if got, err := os.ReadFile(path1); err != nil || string(got) != string(body) {
		t.Fatalf("staged body %q, %v", got, err)
	}
	v, ok := LookupVerified(path1)
	if !ok || v.SHA256 != u.SHA256 || v.Size != int64(len(body)) {
		t.Fatalf("LookupVerified = %+v, %v; want sha256=%s size=%d", v, ok, u.SHA256, len(body))
	}
	ForgetVerified(path1)

	path2, err := Download(context.Background(), u, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	ForgetVerified(path2)
	if path1 == path2 {
		t.Fatalf("two downloads reused predictable filename %q", path1)
	}
}

func TestDownloadStreamsToFileWithProgress(t *testing.T) {
	saveHTTPGlobals(t)
	body := bytes.Repeat([]byte("streamed-update-payload-"), 8192)
	u := signedUpdateFixture(t, "https://example.com/hello-2.0-linux-x64.AppImage", body)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		t.Fatal("buffered HTTP called while HTTPToFile is available")
		return nil, nil
	}
	imageload.HTTPToFile = func(_ context.Context, _ string, _ imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		const chunk = 16 << 10
		var written int64
		for off := 0; off < len(body); off += chunk {
			end := min(off+chunk, len(body))
			n, err := f.Write(body[off:end])
			if err != nil {
				return nil, err
			}
			written += int64(n)
			// Simulate a server omitting Content-Length (total=0); Download falls back to update.Size.
			progress(written, 0)
		}
		return &imageload.Response{Status: 200}, nil
	}

	dir := t.TempDir()
	var events []driver.UpdateDownloadProgress
	path, err := Download(context.Background(), u, dir, func(p driver.UpdateDownloadProgress) {
		events = append(events, p)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ForgetVerified(path)
	if !strings.HasSuffix(filepath.Base(path), ".AppImage") || filepath.Base(path) == "hello-2.0-linux-x64.AppImage" {
		t.Fatalf("path %q should be unpredictable with .AppImage suffix", path)
	}
	if len(events) < 2 {
		t.Fatalf("progress events = %d, want multiple chunks", len(events))
	}
	for i, ev := range events {
		if ev.Total != int64(len(body)) {
			t.Fatalf("event[%d].Total = %d, want %d", i, ev.Total, len(body))
		}
		if i > 0 && ev.Loaded <= events[i-1].Loaded {
			t.Fatalf("progress not monotonic: %+v", events)
		}
	}
	if last := events[len(events)-1]; last.Loaded != int64(len(body)) {
		t.Fatalf("final loaded = %d, want %d", last.Loaded, len(body))
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, body) {
		t.Fatalf("staged file mismatch: err=%v len=%d", err, len(got))
	}
	// Only the committed package should remain in dir; no temp files left behind.
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Fatalf("dir entries = %v, %v", entries, err)
	}
}

func TestDownloadEnforcesHTTPSAndRejectsDowngradeRedirects(t *testing.T) {
	body := []byte("signed package payload")

	t.Run("rejects plaintext http URLs by default", func(t *testing.T) {
		saveHTTPGlobals(t)
		called := false
		imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
			called = true
			return &imageload.Response{Status: 200, Body: body}, nil
		}
		for _, rawURL := range []string{
			"http://example.com/hello-2.0.deb",
			"http://127.0.0.1:8080/hello-2.0.deb",
			"http://localhost:8080/hello-2.0.deb",
			"file:///tmp/hello-2.0.deb",
		} {
			u := signedUpdateFixture(t, rawURL, body)
			if _, err := Download(context.Background(), u, t.TempDir(), nil); err == nil {
				t.Errorf("Download accepted non-HTTPS URL %q", rawURL)
			}
		}
		if called {
			t.Fatal("HTTP transport was invoked for rejected non-HTTPS URL")
		}
	})

	t.Run("rejects HTTPS to HTTP redirect via HTTPToFileNoRedirect", func(t *testing.T) {
		saveHTTPGlobals(t)
		var hops []string
		imageload.HTTPToFileNoRedirect = func(_ context.Context, rawURL string, _ imageload.Header, dst string, _ imageload.Progress) (*imageload.Response, error) {
			hops = append(hops, rawURL)
			return &imageload.Response{
				Status: 302,
				Header: imageload.Header{"Location": {"http://mirror.example.com/hello-2.0.deb"}},
			}, nil
		}
		dir := t.TempDir()
		u := signedUpdateFixture(t, "https://example.com/hello-2.0.deb", body)
		if _, err := Download(context.Background(), u, dir, nil); err == nil {
			t.Fatal("HTTPS->HTTP redirect accepted")
		}
		if len(hops) != 1 {
			t.Fatalf("hops = %v, want stop at first hop", hops)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("rejected redirect left files: %v", entries)
		}
	})

	t.Run("allows HTTPS to HTTPS redirect via HTTPToFileNoRedirect", func(t *testing.T) {
		saveHTTPGlobals(t)
		var hops []string
		imageload.HTTPToFileNoRedirect = func(_ context.Context, rawURL string, _ imageload.Header, dst string, _ imageload.Progress) (*imageload.Response, error) {
			hops = append(hops, rawURL)
			if len(hops) == 1 {
				return &imageload.Response{
					Status: 302,
					Header: imageload.Header{"Location": {"https://objects.githubusercontent.com/hello-2.0.deb"}},
				}, nil
			}
			return &imageload.Response{Status: 200}, os.WriteFile(dst, body, 0o600)
		}
		dir := t.TempDir()
		u := signedUpdateFixture(t, "https://github.com/org/app/releases/download/v2.0/hello-2.0.deb", body)
		path, err := Download(context.Background(), u, dir, nil)
		if err != nil {
			t.Fatalf("HTTPS->HTTPS redirect failed: %v", err)
		}
		defer ForgetVerified(path)
		if len(hops) != 2 || hops[1] != "https://objects.githubusercontent.com/hello-2.0.deb" {
			t.Fatalf("hops = %v", hops)
		}
	})

	t.Run("loopback test hook allows redirecting local HTTP server but still rejects non-loopback HTTP, backslashes and HTTPS->HTTP", func(t *testing.T) {
		saveHTTPGlobals(t)
		t.Cleanup(imageload.AllowLoopbackHTTPForTest(true))
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/redirect-start":
				w.Header().Set("Location", "/hello-2.0.deb")
				w.WriteHeader(http.StatusFound)
			case "/backslash":
				w.Header().Set("Location", `/evil\hello-2.0.deb`)
				w.WriteHeader(http.StatusFound)
			case "/loop":
				w.Header().Set("Location", "/loop")
				w.WriteHeader(http.StatusFound)
			case "/hello-2.0.deb":
				_, _ = w.Write(body)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer srv.Close()

		imageload.HTTPNoRedirect = func(ctx context.Context, rawURL string, _ imageload.Header, _ imageload.Progress) (*imageload.Response, error) {
			client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
			if err != nil {
				return nil, err
			}
			resp, err := client.Do(req)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			data, err := io.ReadAll(resp.Body)
			if err != nil {
				return nil, err
			}
			h := imageload.Header{}
			for k, vs := range resp.Header {
				for _, v := range vs {
					h.Add(k, v)
				}
			}
			return &imageload.Response{Status: resp.StatusCode, Header: h, Body: data}, nil
		}

		// Local loopback HTTP server works under explicit test hook, including redirects.
		u := signedUpdateFixture(t, srv.URL+"/redirect-start", body)
		path, err := Download(context.Background(), u, t.TempDir(), nil)
		if err != nil {
			t.Fatalf("redirecting loopback test server download failed: %v", err)
		}
		ForgetVerified(path)

		// Redirect with backslash Location is rejected.
		uBackslash := signedUpdateFixture(t, srv.URL+"/backslash", body)
		if _, err := Download(context.Background(), uBackslash, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "backslash") {
			t.Fatalf("backslash redirect download err = %v, want backslash error", err)
		}

		// Redirect loop is capped cleanly.
		uLoop := signedUpdateFixture(t, srv.URL+"/loop", body)
		if _, err := Download(context.Background(), uLoop, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "too many redirects") {
			t.Fatalf("loop redirect download err = %v, want too many redirects", err)
		}

		// Non-loopback HTTP is STILL rejected even with the loopback test hook enabled.
		uRemote := signedUpdateFixture(t, "http://example.com/hello-2.0.deb", body)
		if _, err := Download(context.Background(), uRemote, t.TempDir(), nil); err == nil {
			t.Fatal("non-loopback HTTP accepted with loopback test hook")
		}

		// HTTPS -> loopback HTTP downgrade redirect is STILL rejected even with loopback test hook.
		imageload.HTTPNoRedirect = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
			return &imageload.Response{
				Status: 302,
				Header: imageload.Header{"Location": {srv.URL + "/hello-2.0.deb"}},
			}, nil
		}
		uHTTPS := signedUpdateFixture(t, "https://example.com/hello-2.0.deb", body)
		if _, err := Download(context.Background(), uHTTPS, t.TempDir(), nil); err == nil {
			t.Fatal("HTTPS->loopback HTTP downgrade accepted")
		}
	})
}

func TestDownloadStagingDirSecurity(t *testing.T) {
	saveHTTPGlobals(t)
	body := []byte("signed package")
	u := signedUpdateFixture(t, "https://example.com/hello-2.0.deb", body)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}

	t.Run("empty dir creates unique 0700 temp directory", func(t *testing.T) {
		tmpRoot := t.TempDir()
		t.Setenv("TMPDIR", tmpRoot)
		path, err := Download(context.Background(), u, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(filepath.Dir(path))
		defer ForgetVerified(path)

		parent := filepath.Dir(path)
		if parent == tmpRoot || parent == filepath.Join(tmpRoot, "nsgo.updater") {
			t.Fatalf("empty dir used predictable staging directory %q", parent)
		}
		if !strings.HasPrefix(filepath.Base(parent), "nsgo-updater-") {
			t.Fatalf("unexpected staging directory name %q", filepath.Base(parent))
		}
		if runtime.GOOS != "windows" {
			info, err := os.Lstat(parent)
			if err != nil || info.Mode().Perm() != 0o700 {
				t.Fatalf("staging dir mode = %o, err=%v; want 0700", info.Mode().Perm(), err)
			}
		}
	})

	if runtime.GOOS != "windows" {
		t.Run("rejects symlink and group/world-writable dir, tightens owned 0755 dir", func(t *testing.T) {
			realDir := t.TempDir()
			linkDir := filepath.Join(t.TempDir(), "link-stage")
			if err := os.Symlink(realDir, linkDir); err != nil {
				t.Fatal(err)
			}
			if _, err := Download(context.Background(), u, linkDir, nil); err == nil {
				t.Fatal("symlink staging directory accepted")
			}

			for _, badPerm := range []os.FileMode{0o775, 0o777} {
				wideDir := filepath.Join(t.TempDir(), fmt.Sprintf("wide-%o", badPerm))
				if err := os.Mkdir(wideDir, 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.Chmod(wideDir, badPerm); err != nil {
					t.Fatal(err)
				}
				if _, err := Download(context.Background(), u, wideDir, nil); err == nil {
					t.Fatalf("writable staging directory mode %o accepted", badPerm)
				}
			}

			readableDir := filepath.Join(t.TempDir(), "readable-0755")
			if err := os.Mkdir(readableDir, 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(readableDir, 0o755); err != nil {
				t.Fatal(err)
			}
			p, err := Download(context.Background(), u, readableDir, nil)
			if err != nil {
				t.Fatalf("owned 0755 directory failed: %v", err)
			}
			ForgetVerified(p)
			if info, err := os.Lstat(readableDir); err != nil || info.Mode().Perm() != 0o700 {
				t.Fatalf("staging dir was not tightened to 0700: mode=%o err=%v", info.Mode().Perm(), err)
			}
		})
	}
}

func TestDownloadVerifyPackageHookRejectsBeforeCommit(t *testing.T) {
	saveHTTPGlobals(t)
	body := []byte("validly signed older package")
	u := signedUpdateFixture(t, "https://example.com/hello-2.0.deb", body)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
	VerifyPackage = func(f *os.File, update driver.Update) error {
		return errors.New("updater: package version 1.0 is not newer than 2.0")
	}
	dir := t.TempDir()
	if _, err := Download(context.Background(), u, dir, nil); err == nil {
		t.Fatal("VerifyPackage rejection was ignored")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("rejected package left files in staging dir: %v", entries)
	}
}

func TestDownloadCleansUpPartialFilesOnCancelAndErrors(t *testing.T) {
	body := []byte("signed update package bytes")
	valid := signedUpdateFixture(t, "https://example.com/hello-2.0-linux-x64.pkg.tar.zst", body)

	cases := []struct {
		name   string
		update driver.Update
		stream func(ctx context.Context, dst string, progress imageload.Progress) (*imageload.Response, error)
		cancel bool
	}{
		{
			name:   "cancelled mid-stream",
			update: valid,
			cancel: true,
			stream: func(ctx context.Context, dst string, progress imageload.Progress) (*imageload.Response, error) {
				if err := os.WriteFile(dst, body[:10], 0o600); err != nil {
					return nil, err
				}
				progress(10, int64(len(body)))
				<-ctx.Done()
				return nil, ctx.Err()
			},
		},
		{
			name:   "non-200 status",
			update: valid,
			stream: func(_ context.Context, dst string, _ imageload.Progress) (*imageload.Response, error) {
				_ = os.WriteFile(dst, []byte("not found"), 0o600)
				return &imageload.Response{Status: 404}, nil
			},
		},
		{
			name:   "size mismatch",
			update: valid,
			stream: func(_ context.Context, dst string, _ imageload.Progress) (*imageload.Response, error) {
				return &imageload.Response{Status: 200}, os.WriteFile(dst, body[:len(body)-1], 0o600)
			},
		},
		{
			name: "sha256 mismatch",
			update: func() driver.Update {
				u := valid
				u.SHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
				return u
			}(),
			stream: func(_ context.Context, dst string, _ imageload.Progress) (*imageload.Response, error) {
				return &imageload.Response{Status: 200}, os.WriteFile(dst, body, 0o600)
			},
		},
		{
			name:   "bad Ed25519 signature",
			update: valid,
			stream: func(_ context.Context, dst string, _ imageload.Progress) (*imageload.Response, error) {
				tampered := append([]byte(nil), body...)
				tampered[0] ^= 0xff
				return &imageload.Response{Status: 200}, os.WriteFile(dst, tampered, 0o600)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			saveHTTPGlobals(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			imageload.HTTPToFile = func(ctx context.Context, _ string, _ imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
				if tc.cancel {
					cancel()
				}
				return tc.stream(ctx, dst, progress)
			}
			dir := t.TempDir()
			u := tc.update
			if tc.name == "bad Ed25519 signature" {
				// Clear SHA256 so verification reaches Ed25519 directly.
				u.SHA256 = ""
			}
			_, err := Download(ctx, u, dir, nil)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if tc.cancel {
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cancel error = %v, want context.Canceled", err)
				}
				// Interrupted downloads retain the non-empty .part file for resume
				// and never commit a final package.
				entries, _ := os.ReadDir(dir)
				if len(entries) != 1 || !strings.HasSuffix(entries[0].Name(), ".part") {
					t.Errorf("interrupted download dir entries = %v, want single .part file", entries)
				}
				return
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("failed download left files in staging dir: %v", entries)
			}
		})
	}
}

func TestDownloadRejectsBadSignature(t *testing.T) {
	saveHTTPGlobals(t)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: []byte("actual")}, nil
	}
	public, _, _ := ed25519.GenerateKey(nil)
	dir := t.TempDir()
	_, err := Download(context.Background(), driver.Update{
		Version: "2.0", Download: "https://example.com/update.apk", Signature: base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize)), Key: base64.StdEncoding.EncodeToString(public),
	}, dir, nil)
	if err == nil {
		t.Fatal("bad signature accepted")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("bad signature left files: %v", entries)
	}
}

func TestDownloadRefusesUnsignedPackage(t *testing.T) {
	saveHTTPGlobals(t)
	body := []byte("unsigned update")
	sum := sha256.Sum256(body)
	imageload.HTTP = func(context.Context, string, imageload.Header, imageload.Progress) (*imageload.Response, error) {
		return &imageload.Response{Status: 200, Body: body}, nil
	}
	public, _, _ := ed25519.GenerateKey(nil)
	dir := t.TempDir()
	for _, u := range []driver.Update{
		{Version: "2.0", Download: "https://example.com/update.deb", SHA256: fmt.Sprintf("%x", sum)},
		{Version: "2.0", Download: "https://example.com/update.deb", SHA256: fmt.Sprintf("%x", sum), Key: base64.StdEncoding.EncodeToString(public)},
	} {
		if _, err := Download(context.Background(), u, dir, nil); err == nil {
			t.Errorf("unsigned %+v accepted", u)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("an unsigned package left %v", entries)
	}
}

func installHTTPTestToFileNoRedirect(t *testing.T) {
	t.Helper()
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	imageload.HTTPToFileNoRedirect = func(ctx context.Context, rawURL string, header imageload.Header, dst string, progress imageload.Progress) (*imageload.Response, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		for k, vs := range header {
			for _, v := range vs {
				req.Header.Add(k, v)
			}
		}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		h := imageload.Header{}
		for k, vs := range resp.Header {
			for _, v := range vs {
				h.Add(k, v)
			}
		}
		out := &imageload.Response{Status: resp.StatusCode, Header: h}
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			return out, nil
		}
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
		if err != nil {
			return out, err
		}
		var written int64
		buf := make([]byte, 4096)
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := f.Write(buf[:n]); werr != nil {
					_ = f.Close()
					return out, werr
				}
				written += int64(n)
				if progress != nil {
					progress(written, max(resp.ContentLength, 0))
				}
			}
			if rerr != nil {
				_ = f.Close()
				if errors.Is(rerr, io.EOF) {
					return out, nil
				}
				return out, rerr
			}
		}
	}
}

func TestDownloadResumesFromPartialWithRangeAndFallbacks(t *testing.T) {
	body := bytes.Repeat([]byte("resumable-signed-update-payload!"), 1024) // 32 KiB
	cut := 12 << 10

	t.Run("resumes interrupted download with Range and If-Range", func(t *testing.T) {
		saveHTTPGlobals(t)
		t.Cleanup(imageload.AllowLoopbackHTTPForTest(true))
		installHTTPTestToFileNoRedirect(t)

		const etag = `"pkg-v2-strong"`
		var seenRange, seenIfRange string
		reqNum := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqNum++
			w.Header().Set("ETag", etag)
			w.Header().Set("Accept-Ranges", "bytes")
			if reqNum == 1 {
				// Advertise full Content-Length, send only the first `cut` bytes,
				// and hijack/close so the client observes an interrupted stream.
				w.Header().Set("Content-Length", fmt.Sprintf("%d", len(body)))
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(body[:cut])
				if fl, ok := w.(http.Flusher); ok {
					fl.Flush()
				}
				if hj, ok := w.(http.Hijacker); ok {
					if conn, _, err := hj.Hijack(); err == nil {
						_ = conn.Close()
					}
				}
				return
			}
			seenRange = r.Header.Get("Range")
			seenIfRange = r.Header.Get("If-Range")
			if seenRange != fmt.Sprintf("bytes=%d-", cut) {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			tail := body[cut:]
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", cut, len(body)-1, len(body)))
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(tail)))
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(tail)
		}))
		defer srv.Close()

		u := signedUpdateFixture(t, srv.URL+"/app-2.0.AppImage", body)
		dir := t.TempDir()
		if _, err := Download(context.Background(), u, dir, nil); err == nil {
			t.Fatal("first interrupted attempt unexpectedly succeeded")
		}
		path, err := Download(context.Background(), u, dir, nil)
		if err != nil {
			t.Fatalf("resumed download failed: %v", err)
		}
		defer ForgetVerified(path)
		if seenRange != fmt.Sprintf("bytes=%d-", cut) || seenIfRange != etag {
			t.Fatalf("resume headers = Range:%q If-Range:%q, want Range:%q If-Range:%q",
				seenRange, seenIfRange, fmt.Sprintf("bytes=%d-", cut), etag)
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, body) {
			t.Fatalf("resumed bytes mismatch: err=%v len=%d want=%d", err, len(got), len(body))
		}
		entries, _ := os.ReadDir(dir)
		if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
			t.Fatalf("dir entries after resume commit = %v, want only %s", entries, filepath.Base(path))
		}
	})

	t.Run("falls back cleanly when server returns 200 to Range request", func(t *testing.T) {
		saveHTTPGlobals(t)
		t.Cleanup(imageload.AllowLoopbackHTTPForTest(true))
		installHTTPTestToFileNoRedirect(t)

		var sawRange bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Range") != "" {
				sawRange = true
			}
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(body)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body)
		}))
		defer srv.Close()

		u := signedUpdateFixture(t, srv.URL+"/app-2.0.AppImage", body)
		dir := t.TempDir()
		_, partName, _ := partPaths(dir, u)
		if err := os.WriteFile(partName, body[:cut], 0o600); err != nil {
			t.Fatal(err)
		}
		path, err := Download(context.Background(), u, dir, nil)
		if err != nil {
			t.Fatalf("200 fallback failed: %v", err)
		}
		defer ForgetVerified(path)
		if !sawRange {
			t.Fatal("expected retry to send Range header")
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, body) {
			t.Fatalf("200 fallback bytes mismatch: err=%v len=%d", err, len(got))
		}
	})

	t.Run("falls back cleanly when validator changes or server returns 416", func(t *testing.T) {
		for _, mode := range []string{"changed-etag-200", "changed-etag-206", "status-416"} {
			t.Run(mode, func(t *testing.T) {
				saveHTTPGlobals(t)
				t.Cleanup(imageload.AllowLoopbackHTTPForTest(true))
				installHTTPTestToFileNoRedirect(t)

				requests := 0
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					requests++
					rng := r.Header.Get("Range")
					switch mode {
					case "changed-etag-200":
						if rng != "" && r.Header.Get("If-Range") != `"new-etag"` {
							w.Header().Set("ETag", `"new-etag"`)
							w.WriteHeader(http.StatusOK)
							_, _ = w.Write(body)
							return
						}
					case "changed-etag-206":
						if rng != "" {
							// Broken server returns 206 even though ETag changed.
							tail := body[cut:]
							w.Header().Set("ETag", `"different-etag"`)
							w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", cut, len(body)-1, len(body)))
							w.WriteHeader(http.StatusPartialContent)
							_, _ = w.Write(tail)
							return
						}
					case "status-416":
						if rng != "" {
							w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", len(body)))
							w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
							return
						}
					}
					w.Header().Set("ETag", `"new-etag"`)
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(body)
				}))
				defer srv.Close()

				u := signedUpdateFixture(t, srv.URL+"/app-2.0.AppImage", body)
				dir := t.TempDir()
				_, partName, metaName := partPaths(dir, u)
				if err := os.WriteFile(partName, bytes.Repeat([]byte("X"), cut), 0o600); err != nil {
					t.Fatal(err)
				}
				writePartMeta(metaName, partMeta{ETag: `"old-etag"`})

				path, err := Download(context.Background(), u, dir, nil)
				if err != nil {
					t.Fatalf("%s failed: %v", mode, err)
				}
				defer ForgetVerified(path)
				if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, body) {
					t.Fatalf("%s bytes mismatch: err=%v len=%d", mode, err, len(got))
				}
				if (mode == "changed-etag-206" || mode == "status-416") && requests != 2 {
					t.Fatalf("%s requests = %d, want 2 (range + full fallback)", mode, requests)
				}
			})
		}
	})

	t.Run("falls back cleanly when resumed partial file fails cryptographic verification", func(t *testing.T) {
		saveHTTPGlobals(t)
		t.Cleanup(imageload.AllowLoopbackHTTPForTest(true))
		installHTTPTestToFileNoRedirect(t)

		requests := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			if r.Header.Get("Range") != "" {
				tail := body[cut:]
				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", cut, len(body)-1, len(body)))
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write(tail)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(body)
		}))
		defer srv.Close()

		u := signedUpdateFixture(t, srv.URL+"/app-2.0.AppImage", body)
		dir := t.TempDir()
		_, partName, _ := partPaths(dir, u)
		// Corrupt prefix on disk with no validator; resume produces invalid hash,
		// triggering a single clean full re-download.
		if err := os.WriteFile(partName, bytes.Repeat([]byte("corrupt!"), cut/8), 0o600); err != nil {
			t.Fatal(err)
		}
		path, err := Download(context.Background(), u, dir, nil)
		if err != nil {
			t.Fatalf("verification fallback failed: %v", err)
		}
		defer ForgetVerified(path)
		if requests != 2 {
			t.Fatalf("requests = %d, want 2 (resumed + clean retry)", requests)
		}
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, body) {
			t.Fatalf("verified fallback bytes mismatch: err=%v len=%d", err, len(got))
		}
	})
}
