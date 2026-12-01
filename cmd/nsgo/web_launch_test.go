package main

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
)

// writeLaunchPNG writes a w×h opaque PNG at path.
func writeLaunchPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	img.SetNRGBA(0, 0, color.NRGBA{R: 0xf2, G: 0xc1, B: 0x4e, A: 0xff})
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The web page opens on the launch screen nsgo.yaml gives iOS and Android: its colors and image are in index.html itself, so they hold from the first paint, and an appearance nsgo.yaml pins picks its colors whatever the system's.
func TestWebLaunchPage(t *testing.T) {
	for _, tc := range []struct {
		name, yaml string
		want       []string
		not        []string
	}{
		{
			name: "system",
			yaml: "launch_screen:\n  background: \"#0b1020\"\n  image: assets/Launch.png\n  progress: \"#f2c14e\"\n  dark:\n    background: \"#05070d\"\n    image: assets/LaunchDark.png\n",
			want: []string{
				":root { --nsgo-launch-background: #0b1020; --nsgo-launch-ink: #ffffff; --nsgo-launch-progress: #f2c14e; }",
				"@media (prefers-color-scheme: dark) { :root { --nsgo-launch-background: #05070d; --nsgo-launch-ink: #ffffff; --nsgo-launch-progress: #f2c14e; } }",
				"html { background: var(--nsgo-launch-background); }",
				`<link rel="preload" as="image" href="launch.png" media="(prefers-color-scheme: light)">`,
				`<link rel="preload" as="image" href="launch-dark.png" media="(prefers-color-scheme: dark)">`,
				`<source srcset="launch-dark.png" media="(prefers-color-scheme: dark)"><img class="nsgo-launch-image" src="launch.png" alt="">`,
				`<progress class="nsgo-load-progress" aria-label="Loading application"></progress>`,
			},
			not: []string{`class="nsgo-launch-name"`},
		},
		{
			name: "pinned dark",
			yaml: "appearance: dark\nlaunch_screen:\n  background: \"#F5F1EA\"\n  image: assets/Launch.png\n  dark:\n    background: \"#201C26\"\n",
			want: []string{
				":root { --nsgo-launch-background: #201C26; --nsgo-launch-ink: #ffffff; }",
				`<img class="nsgo-launch-image" src="launch.png" alt="">`,
			},
			not: []string{"prefers-color-scheme", "#F5F1EA", "launch-dark.png"},
		},
		{
			name: "light background",
			yaml: "launch_screen:\n  background: \"#F5F1EA\"\n",
			want: []string{
				":root { --nsgo-launch-background: #F5F1EA; --nsgo-launch-ink: #000000; }",
				`<img class="nsgo-launch-icon" src="icon.png" alt="">`,
				`<div class="nsgo-launch-name">Tom &amp; Jerry</div>`,
			},
			not: []string{`class="nsgo-launch-image"`, "prefers-color-scheme: dark"},
		},
		{
			name: "none",
			want: []string{`<div class="nsgo-launch-name">Tom &amp; Jerry</div>`, ".nsgo-launch {"},
			not:  []string{"html { background", "--nsgo-launch-background:"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			writeLaunchPNG(t, filepath.Join(dir, "assets", "Launch.png"), 1024, 512)
			writeLaunchPNG(t, filepath.Join(dir, "assets", "LaunchDark.png"), 64, 64)
			if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte("name: Tom & Jerry\n"+tc.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			p, err := load(dir)
			if err != nil {
				t.Fatal(err)
			}
			written := map[string][]byte{}
			launch, err := p.webLaunchScreen(func(name string, data []byte) (string, error) {
				written[name] = data
				return name, nil
			})
			if err != nil {
				t.Fatal(err)
			}
			var page bytes.Buffer
			if err := indexHTML.Execute(&page, map[string]any{"Name": p.Name, "Icon": "icon.png", "Style": "page.css", "Exec": "exec.js", "Module": "mount.js", "Launch": launch}); err != nil {
				t.Fatal(err)
			}
			html := page.String()
			for _, want := range tc.want {
				if !strings.Contains(html, want) {
					t.Errorf("index.html lacks %q:\n%s", want, html)
				}
			}
			for _, not := range tc.not {
				if strings.Contains(html, not) {
					t.Errorf("index.html has %q:\n%s", not, html)
				}
			}
			if style, link := strings.Index(html, ".nsgo-launch {"), strings.Index(html, `<link rel="stylesheet"`); style < 0 || style > link {
				t.Error("the launch screen's style is not inline before page.css")
			}
			if data, ok := written["launch.png"]; ok {
				img, err := png.Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				// Within 3× the 128 points it shows at, in proportion.
				if b := img.Bounds(); b.Dx() != 384 || b.Dy() != 192 {
					t.Errorf("launch.png is %v, want 384×192", b.Size())
				}
			}
			if data, ok := written["launch-dark.png"]; ok {
				img, err := png.Decode(bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				if b := img.Bounds(); b.Dx() != 64 {
					t.Errorf("a small launch image was resized to %v", b.Size())
				}
			}
		})
	}
}

// A published web app shows its launch background, image and themed bar from the first paint while its WebAssembly loads, the dark ones under a dark system appearance, and fades the screen away once the app draws.
func TestPublishedWebAppShowsLaunchScreen(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a published web app")
	}
	if _, err := findBrowser(); err != nil {
		t.Skip(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module example.com/weblaunch\n\ngo 1.27.3\n\nrequire github.com/nsgo-dev/nsgo v0.0.0\nreplace github.com/nsgo-dev/nsgo => " + root + "\n",
		"go.sum": string(sum),
		"nsgo.yaml": `name: Orbit
id: dev.nsgo.WebLaunch2901
launch_screen:
  background: "#0b1020"
  image: assets/Launch.png
  progress: "#f2c14e"
  dark:
    background: "#05070d"
`,
		"main.go": `package main
import (
 "github.com/nsgo-dev/nsgo"
 "github.com/nsgo-dev/nsgo/core"
)
func main(){ nsgo.Run(func(cx *core.Scope) core.Node { return core.Text{Content: "Orbit ready"} }) }
`,
	})
	writeLaunchPNG(t, filepath.Join(dir, "assets", "Launch.png"), 512, 512)
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOWORK", "off")
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Release = true
	out := t.TempDir()
	if err := buildWeb(ctx, p, out, false); err != nil {
		t.Fatal(err)
	}
	index, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	launchImage := regexp.MustCompile(`<img class="nsgo-launch-image" src="(launch\.[0-9a-f]{10}\.png)"`).FindSubmatch(index)
	if launchImage == nil || !bytes.Contains(index, []byte(`<link rel="preload" as="image" href="`+string(launchImage[1])+`">`)) {
		t.Fatalf("index.html does not show and preload a hashed launch image:\n%s", index)
	}
	if _, err := os.Stat(filepath.Join(out, string(launchImage[1]))); err != nil {
		t.Fatal(err)
	}

	// The module waits for the test, which holds the page on its launch screen.
	var mu sync.Mutex
	gate := make(chan struct{})
	site := webFiles(out)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if strings.Contains(r.URL.Path, ".wasm") {
			mu.Lock()
			wait := gate
			mu.Unlock()
			select {
			case <-wait:
			case <-r.Context().Done():
				return
			}
		}
		site.ServeHTTP(w, r)
	}))
	defer server.Close()
	browser, err := startBrowser(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer browser.close()
	var console strings.Builder
	page, closePage, err := openWebPage(browser, webPageOptions{url: server.URL + "/", width: 640, height: 480, out: &console})
	if err != nil {
		t.Fatal(err)
	}
	defer closePage()
	eval := func(expression string) any {
		t.Helper()
		raw, err := page.call("Runtime.evaluate", map[string]any{"expression": expression, "returnByValue": true})
		if err != nil {
			return nil
		}
		var result struct{ Result struct{ Value any } }
		if err := json.Unmarshal(raw, &result); err != nil {
			t.Fatal(err)
		}
		return result.Result.Value
	}
	waitFor := func(what, expression string) {
		t.Helper()
		deadline := time.Now().Add(60 * time.Second)
		for eval(expression) != true {
			if time.Now().After(deadline) {
				t.Fatalf("%s: %s stayed false; body=%q console=%s", what, expression, eval("document.body.innerHTML"), console.String())
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	const loading = `(() => { const img = document.querySelector(".nsgo-launch-image"); return img !== null && img.complete && img.naturalWidth > 0; })()`
	const drawn = `document.querySelector(".nsgo-launch") === null && document.body.innerText.includes("Orbit ready")`
	check := func(scheme, background string) {
		t.Helper()
		waitFor(scheme+" launch image", loading)
		got := eval(`[getComputedStyle(document.documentElement).backgroundColor, getComputedStyle(document.querySelector(".nsgo-launch")).backgroundColor, getComputedStyle(document.querySelector(".nsgo-launch > progress")).color, document.querySelector(".nsgo-launch-image").getBoundingClientRect().width].join(" | ")`)
		want := background + " | " + background + " | rgb(242, 193, 78) | 128"
		if got != want {
			t.Errorf("%s loading page = %q, want %q", scheme, got, want)
		}
		mu.Lock()
		close(gate)
		gate = make(chan struct{})
		mu.Unlock()
		waitFor(scheme+" app", drawn)
		if got := eval(`getComputedStyle(document.documentElement).backgroundColor`); got != background {
			t.Errorf("%s page background under the app = %v, want %s", scheme, got, background)
		}
	}
	check("light", "rgb(11, 16, 32)")
	if _, err := page.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": "dark"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := page.call("Page.navigate", map[string]any{"url": server.URL + "/"}); err != nil {
		t.Fatal(err)
	}
	check("dark", "rgb(5, 7, 13)")
	mu.Lock()
	close(gate)
	mu.Unlock()
}
