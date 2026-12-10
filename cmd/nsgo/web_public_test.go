package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	publicRobots   = "User-agent: *\r\nDisallow: /private/\r\n"
	publicSecurity = "Contact: mailto:security@example.com\nExpires: 2027-12-10T00:00:00Z"
)

func webPublicFixture(t *testing.T, web string) *project {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Public\nversion: 1.0.0\n" + web,
		"go.mod":    "module example.com/site\n\ngo 1.27.5\n",
		"main.go":   "package main\n\nfunc main() {}\n",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWebPublicPackagedFiles(t *testing.T) {
	p := webPublicFixture(t, "")
	p.Release = true
	out := p.packageDir("web")
	if _, err := buildPackages(t.Context(), p, []string{"web"}, 1); err != nil {
		t.Fatalf("build without public/: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "robots.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("robots.txt without public/: %v", err)
	}

	want := map[string]string{
		"robots.txt":               publicRobots,
		".well-known/security.txt": publicSecurity,
		"nested/raw.bin":           "\x00\xff\n",
	}
	writeFiles(t, filepath.Join(p.Dir, "public"), want)
	if _, err := buildPackages(t.Context(), p, []string{"web"}, 1); err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(filepath.Join(p.releaseDir(), p.releaseName("web", ".zip")))
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	for name, expected := range want {
		for _, output := range []fs.FS{os.DirFS(out), &archive.Reader} {
			if got, err := fs.ReadFile(output, name); err != nil || string(got) != expected {
				t.Errorf("%T %s = %q, %v; want %q", output, name, got, err, expected)
			}
		}
	}
}

func TestWebPublicDevHTTP(t *testing.T) {
	p := webPublicFixture(t, "web:\n  base: /app/\n  public: assets/site\n")
	site := filepath.Join(p.Dir, "assets", "site")
	writeFiles(t, p.Dir, map[string]string{"public/ignored.txt": "wrong directory"})
	writeFiles(t, site, map[string]string{
		"robots.txt":               publicRobots,
		".well-known/security.txt": publicSecurity,
		"module.wasm":              "\x00asm",
		"module.wasm.gz":           "not a negotiated representation",
	})
	srv, err := startDevServer("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.close()
	s := webSession(devOptions{server: srv})
	defer s.close()
	if err := s.build(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	a, err := s.start(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer a.stop()
	get := func(path string, status int, expected string) {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.url()+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Accept-Encoding", "gzip")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status || status == http.StatusOK && string(body) != expected {
			t.Errorf("GET %s: status %d, body %q, %v; want %d %q", path, res.StatusCode, body, err, status, expected)
		}
	}
	get("/robots.txt", 200, publicRobots)
	get("/app/.well-known/security.txt", 200, publicSecurity)
	get("/module.wasm", 200, "\x00asm")
	get("/ignored.txt", 404, "")

	before := s.watch(p)
	writeFiles(t, site, map[string]string{"robots.txt": "edited", "index.html/other.txt": "collision"})
	if s.watch(p) == before {
		t.Fatal("web dev did not detect modified public files")
	}
	if err := s.build(t.Context(), p); err == nil || !strings.Contains(err.Error(), `"index.html" conflicts with generated web output`) {
		t.Fatalf("rebuild with conflicting directory: %v", err)
	}
	get("/robots.txt", 200, publicRobots)

	if err := os.RemoveAll(filepath.Join(site, "index.html")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(site, ".well-known", "security.txt")); err != nil {
		t.Fatal(err)
	}
	if err := s.build(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	get("/robots.txt", 200, "edited")
	get("/app/.well-known/security.txt", 404, "")
}

func TestWebPublicGeneratedCollisions(t *testing.T) {
	p := webPublicFixture(t, "web:\n  offline: true\n")
	p.Release = true
	writeFiles(t, p.Dir, map[string]string{
		"resources/nested/generated.txt": "packaged",
		"public/first.txt":               "do not copy before finding the collision",
		"public/nsgo-sw.js":              "do not replace the worker",
	})
	out := t.TempDir()
	if err := buildWeb(t.Context(), p, out, false); err == nil || !strings.Contains(err.Error(), `"nsgo-sw.js" conflicts with generated web output`) {
		t.Fatalf("build with conflicting service worker: %v", err)
	}
	if worker, err := os.ReadFile(filepath.Join(out, offlineWorkerName)); err != nil || !strings.HasPrefix(string(worker), "// Written by nsgo.") {
		t.Fatalf("generated worker was not preserved: %q, %v", worker, err)
	}
	if _, err := os.Stat(filepath.Join(out, "first.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("first.txt exists after failed preflight: %v", err)
	}
	var app webApp
	data, err := os.ReadFile(filepath.Join(out, "nsgo.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &app); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "manifest.webmanifest", "nsgo.json", app.Wasm, "nested"} {
		t.Run(name, func(t *testing.T) {
			q := *p
			q.Web.Public = "candidate"
			path := filepath.Join(p.Dir, q.Web.Public)
			writeFiles(t, path, map[string]string{name: "conflicting input"})
			defer os.RemoveAll(path)
			if err := copyWebPublic(&q, out); err == nil || !strings.Contains(err.Error(), `"`+name+`" conflicts with generated web output`) {
				t.Fatalf("expected a collision at %s, got %v", name, err)
			}
		})
	}
}

func TestWebPublicRejectsUnsafeInputs(t *testing.T) {
	t.Run("missing explicit directory", func(t *testing.T) {
		p := webPublicFixture(t, "web:\n  public: not-there\n")
		if err := copyWebPublic(p, t.TempDir()); !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), `web.public "not-there"`) {
			t.Fatalf("copy missing directory: %v", err)
		}
	})
	t.Run("reserved dev endpoint", func(t *testing.T) {
		p := webPublicFixture(t, "")
		writeFiles(t, p.Dir, map[string]string{"public/_nsgo/events": "conflicting input"})
		if err := copyWebPublic(p, t.TempDir()); err == nil || !strings.Contains(err.Error(), `"_nsgo" is reserved`) {
			t.Fatalf("copy reserved path: %v", err)
		}
	})
	t.Run("symlink entry", func(t *testing.T) {
		p := webPublicFixture(t, "")
		writeFiles(t, p.Dir, map[string]string{"public/normal.txt": "included", "private.txt": "not public"})
		makeResourceSymlink(t, filepath.Join(p.Dir, "private.txt"), filepath.Join(p.Dir, "public", "alias.txt"))
		if err := copyWebPublic(p, t.TempDir()); err == nil || !strings.Contains(err.Error(), `"alias.txt"`) {
			t.Fatalf("copy symlink entry: %v", err)
		}
	})
	t.Run("symlink directory component", func(t *testing.T) {
		p := webPublicFixture(t, "web:\n  public: assets/site\n")
		outside := t.TempDir()
		writeFiles(t, outside, map[string]string{"site/private.txt": "not public"})
		makeResourceSymlink(t, outside, filepath.Join(p.Dir, "assets"))
		if err := copyWebPublic(p, t.TempDir()); err == nil || !strings.Contains(err.Error(), "symbolic link") {
			t.Fatalf("copy through symlink: %v", err)
		}
	})
	t.Run("special file", func(t *testing.T) {
		dir, err := os.MkdirTemp("", "np-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)
		writeFiles(t, dir, map[string]string{"nsgo.yaml": "name: Public\n", "public/regular.txt": "included"})
		ln, err := net.Listen("unix", filepath.Join(dir, "public", "socket"))
		if err != nil {
			t.Skipf("cannot create UNIX socket: %v", err)
		}
		defer ln.Close()
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := copyWebPublic(p, t.TempDir()); err == nil || !strings.Contains(err.Error(), `"socket" must be a regular file`) {
			t.Fatalf("copy socket: %v", err)
		}
	})
	t.Run("build output overlap", func(t *testing.T) {
		p := webPublicFixture(t, "web:\n  public: dist/releases\nbuild:\n  targets: [web]\n")
		name := filepath.Join(p.Dir, "dist", "releases", "robots.txt")
		writeFiles(t, filepath.Dir(name), map[string]string{"robots.txt": publicRobots})
		if err := buildAll(t.Context(), p); err == nil || !strings.Contains(err.Error(), "must not overlap build.output") {
			t.Fatalf("build with public files inside dist: %v", err)
		}
		if got, err := os.ReadFile(name); err != nil || string(got) != publicRobots {
			t.Fatalf("build changed public input: %q, %v", got, err)
		}
	})
}
