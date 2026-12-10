package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

func writeTestJPEG(t *testing.T, path string, w, h int) []byte {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{R: 0x22, G: 0x55, B: 0x88, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTestPNG(t *testing.T, path string, w, h int) []byte {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTestGIF(t *testing.T, path string, w, h int) []byte {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.Black, color.White})
	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWebMetaAbsentLeavesIndexHTMLUnchanged(t *testing.T) {
	p := &project{}
	p.Name = "Plain"
	p.Web.Offline = projectcfg.WebOfflineConfig{Enabled: true, PrecacheAll: true}
	p.Web.Storage = "indexeddb"
	p.Web.Base = "/app/"

	meta, err := p.webPageMeta("/app/", func(string, []byte) (string, error) {
		t.Fatal("write must not be called when no web metadata is set")
		return "", nil
	})
	if err != nil {
		t.Fatalf("webPageMeta: %v", err)
	}
	if meta != nil {
		t.Fatalf("webPageMeta = %+v, want nil", meta)
	}

	var withNil, withoutKey bytes.Buffer
	basePage := map[string]any{
		"Name":   "Plain",
		"Base":   "/app/",
		"Style":  "page.css",
		"Exec":   "wasm_exec.js",
		"Module": "mount.js",
	}
	if err := indexHTML.Execute(&withoutKey, basePage); err != nil {
		t.Fatal(err)
	}
	basePage["Meta"] = meta
	if err := indexHTML.Execute(&withNil, basePage); err != nil {
		t.Fatal(err)
	}
	if withNil.String() != withoutKey.String() {
		t.Fatalf("index.html changed with nil Meta:\n%s", withNil.String())
	}
	for _, unexpected := range []string{`name="description"`, `rel="canonical"`, `property="og:`, `name="twitter:`} {
		if strings.Contains(withNil.String(), unexpected) {
			t.Errorf("index.html unexpectedly contains %q:\n%s", unexpected, withNil.String())
		}
	}
}

func TestWebMetaTemplateAndEscaping(t *testing.T) {
	dir := t.TempDir()
	imgBytes := writeTestJPEG(t, filepath.Join(dir, "assets", "share.jpg"), 1200, 630)
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": `name: Bob's <Game> & Co
web:
  url: https://example.com/game/
  description: Play "now" & win <big>.
  image: assets/share.jpg
  title: '建造大作战 <Game> & "Co"'
  locale: zh_CN
`,
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}

	written := map[string][]byte{}
	write := func(name string, data []byte) (string, error) {
		name = hashedName(name, data)
		written[name] = append([]byte(nil), data...)
		return name, nil
	}
	meta, err := p.webPageMeta("", write)
	if err != nil {
		t.Fatalf("webPageMeta: %v", err)
	}
	if meta == nil {
		t.Fatal("webPageMeta returned nil")
	}
	if len(written) != 1 {
		t.Fatalf("wrote %d files, want 1", len(written))
	}
	var imgName string
	for name, data := range written {
		imgName = name
		if !bytes.Equal(data, imgBytes) {
			t.Fatal("copied image bytes differ from source")
		}
	}
	if !regexp.MustCompile(`^og-image\.[0-9a-f]{10}\.jpg$`).MatchString(imgName) {
		t.Fatalf("hashed image name = %q, want og-image.<10hex>.jpg", imgName)
	}

	var out bytes.Buffer
	page := p.webPage("", false)
	page["Meta"] = meta
	if err := indexHTML.Execute(&out, page); err != nil {
		t.Fatal(err)
	}
	htmlOut := out.String()
	wantImageURL := "https://example.com/game/" + imgName
	wantTags := []string{
		`<meta name="description" content="Play &#34;now&#34; &amp; win &lt;big&gt;.">`,
		`<title>建造大作战 &lt;Game&gt; &amp; &#34;Co&#34;</title>`,
		`<link rel="canonical" href="https://example.com/game/">`,
		`<meta property="og:type" content="website">`,
		`<meta property="og:site_name" content="Bob&#39;s &lt;Game&gt; &amp; Co">`,
		`<meta property="og:title" content="建造大作战 &lt;Game&gt; &amp; &#34;Co&#34;">`,
		`<meta property="og:description" content="Play &#34;now&#34; &amp; win &lt;big&gt;.">`,
		`<meta property="og:url" content="https://example.com/game/">`,
		`<meta property="og:image" content="` + wantImageURL + `">`,
		`<meta property="og:image:type" content="image/jpeg">`,
		`<meta property="og:image:width" content="1200">`,
		`<meta property="og:image:height" content="630">`,
		`<meta property="og:locale" content="zh_CN">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<meta name="twitter:title" content="建造大作战 &lt;Game&gt; &amp; &#34;Co&#34;">`,
		`<meta name="twitter:description" content="Play &#34;now&#34; &amp; win &lt;big&gt;.">`,
		`<meta name="twitter:image" content="` + wantImageURL + `">`,
	}
	for _, want := range wantTags {
		if !strings.Contains(htmlOut, want) {
			t.Errorf("index.html missing %s\nfull HTML:\n%s", want, htmlOut)
		}
	}
}

func TestWebMetaSummaryCardWithoutImageAndRelativeImageWithoutURL(t *testing.T) {
	t.Run("description only uses summary twitter card", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"nsgo.yaml": "name: Notes\nweb:\n  description: Fast native notes.\n",
		})
		p, err := load(dir)
		if err != nil {
			t.Fatal(err)
		}
		meta, err := p.webPageMeta("", func(string, []byte) (string, error) {
			t.Fatal("write should not be called without web.image")
			return "", nil
		})
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := indexHTML.Execute(&out, map[string]any{"Name": p.Name, "Meta": meta}); err != nil {
			t.Fatal(err)
		}
		htmlOut := out.String()
		if !strings.Contains(htmlOut, `<meta name="twitter:card" content="summary">`) {
			t.Errorf("expected summary card:\n%s", htmlOut)
		}
		for _, absent := range []string{`rel="canonical"`, `og:url`, `og:image`, `og:locale`, `twitter:image`} {
			if strings.Contains(htmlOut, absent) {
				t.Errorf("unexpected %q in HTML:\n%s", absent, htmlOut)
			}
		}
	})

	t.Run("image without url stays relative and detects png and gif", func(t *testing.T) {
		for _, tc := range []struct {
			file     string
			write    func(*testing.T, string, int, int) []byte
			wantExt  string
			wantMIME string
		}{
			{"assets/card.png", writeTestPNG, ".png", "image/png"},
			{"assets/card.gif", writeTestGIF, ".gif", "image/gif"},
		} {
			dir := t.TempDir()
			tc.write(t, filepath.Join(dir, tc.file), 640, 360)
			writeFiles(t, dir, map[string]string{
				"nsgo.yaml": "name: Cards\nweb:\n  image: " + tc.file + "\n",
			})
			p, err := load(dir)
			if err != nil {
				t.Fatal(err)
			}
			meta, err := p.webPageMeta("", func(name string, data []byte) (string, error) {
				return hashedName(name, data), nil
			})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(meta.Image, "og-image.") || !strings.HasSuffix(meta.Image, tc.wantExt) {
				t.Errorf("%s: Image = %q, want relative og-image.*%s", tc.file, meta.Image, tc.wantExt)
			}
			if meta.ImageType != tc.wantMIME || meta.ImageWidth != 640 || meta.ImageHeight != 360 {
				t.Errorf("%s: got %s %dx%d", tc.file, meta.ImageType, meta.ImageWidth, meta.ImageHeight)
			}
			if meta.TwitterCard != "summary_large_image" {
				t.Errorf("%s: TwitterCard = %q, want summary_large_image", tc.file, meta.TwitterCard)
			}
		}
	})
}

func TestResolveWebAssetURL(t *testing.T) {
	for _, tc := range []struct {
		pageURL, base, asset, want string
	}{
		{"https://example.com/", "", "og-image.0123456789.jpg", "https://example.com/og-image.0123456789.jpg"},
		{"https://example.com", "", "og-image.0123456789.jpg", "https://example.com/og-image.0123456789.jpg"},
		{"https://example.com/game/", "", "og-image.0123456789.jpg", "https://example.com/game/og-image.0123456789.jpg"},
		{"https://example.com/game", "", "og-image.0123456789.jpg", "https://example.com/game/og-image.0123456789.jpg"},
		{"https://example.com/game/index.html", "", "og-image.0123456789.jpg", "https://example.com/game/og-image.0123456789.jpg"},
		{"https://example.com/game/?ref=share", "", "og-image.0123456789.jpg", "https://example.com/game/og-image.0123456789.jpg"},
		{"https://example.com/game/play", "/game/", "og-image.0123456789.jpg", "https://example.com/game/og-image.0123456789.jpg"},
		{"http://localhost:8080/app/", "", "og-image.jpg", "http://localhost:8080/app/og-image.jpg"},
	} {
		if got := resolveWebAssetURL(tc.pageURL, tc.base, tc.asset); got != tc.want {
			t.Errorf("resolveWebAssetURL(%q, %q, %q) = %q, want %q", tc.pageURL, tc.base, tc.asset, got, tc.want)
		}
	}
}

func TestBuildWebWritesPageMetadataAndHashedImage(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a tiny wasm binary")
	}
	t.Setenv("GOWORK", "off")
	makeApp := func(yamlBody string, withImage bool) string {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"go.mod":    "module example.com/webmeta\n\ngo 1.27\n",
			"main.go":   "package main\nfunc main() {}\n",
			"nsgo.yaml": yamlBody,
		})
		if withImage {
			writeTestJPEG(t, filepath.Join(dir, "assets", "share.jpg"), 800, 420)
		}
		return dir
	}

	// Build with metadata + offline enabled.
	dir := makeApp(`name: Star Runner
id: com.example.starrunner
web:
  offline: true
  url: https://games.example.com/star/
  description: Arcade space racer in WebAssembly.
  image: assets/share.jpg
  locale: en_US
`, true)
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Release = true
	out := t.TempDir()
	if err := buildWeb(t.Context(), p, out, false); err != nil {
		t.Fatalf("buildWeb: %v", err)
	}

	indexData, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	indexStr := string(indexData)
	re := regexp.MustCompile(`og-image\.[0-9a-f]{10}\.jpg`)
	imgName := re.FindString(indexStr)
	if imgName == "" {
		t.Fatalf("index.html missing hashed og-image:\n%s", indexStr)
	}
	if _, err := os.Stat(filepath.Join(out, imgName)); err != nil {
		t.Fatalf("hashed share image %s not written: %v", imgName, err)
	}
	wantAbs := "https://games.example.com/star/" + imgName
	for _, want := range []string{
		`<title>Star Runner</title>`,
		`<meta name="description" content="Arcade space racer in WebAssembly.">`,
		`<link rel="canonical" href="https://games.example.com/star/">`,
		`<meta property="og:site_name" content="Star Runner">`,
		`<meta property="og:title" content="Star Runner">`,
		`<meta property="og:description" content="Arcade space racer in WebAssembly.">`,
		`<meta property="og:url" content="https://games.example.com/star/">`,
		`<meta property="og:image" content="` + wantAbs + `">`,
		`<meta property="og:image:type" content="image/jpeg">`,
		`<meta property="og:image:width" content="800">`,
		`<meta property="og:image:height" content="420">`,
		`<meta property="og:locale" content="en_US">`,
		`<meta name="twitter:title" content="Star Runner">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`<meta name="twitter:image" content="` + wantAbs + `">`,
	} {
		if !strings.Contains(indexStr, want) {
			t.Errorf("index.html missing %s\n%s", want, indexStr)
		}
	}

	// Offline service worker includes the hashed share image.
	swData, err := os.ReadFile(filepath.Join(out, offlineWorkerName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(swData), imgName) {
		t.Errorf("%s does not cache %s", offlineWorkerName, imgName)
	}

	// manifest.webmanifest carries the description.
	manifestData, err := os.ReadFile(filepath.Join(out, "manifest.webmanifest"))
	if err != nil {
		t.Fatal(err)
	}
	var m webManifest
	if err := json.Unmarshal(manifestData, &m); err != nil {
		t.Fatal(err)
	}
	if m.Description != "Arcade space racer in WebAssembly." {
		t.Errorf("manifest description = %q", m.Description)
	}

	// Build without metadata omits all new tags and manifest description.
	plainDir := makeApp("name: Star Runner\nid: com.example.starrunner\n", false)
	plainProj, err := load(plainDir)
	if err != nil {
		t.Fatal(err)
	}
	plainProj.Release = true
	plainOut := t.TempDir()
	if err := buildWeb(t.Context(), plainProj, plainOut, false); err != nil {
		t.Fatalf("buildWeb plain: %v", err)
	}
	plainHTML, err := os.ReadFile(filepath.Join(plainOut, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(plainHTML), `<title>Star Runner</title>`) {
		t.Errorf("plain index.html missing app name title:\n%s", plainHTML)
	}
	for _, unexpected := range []string{`name="description"`, `rel="canonical"`, `property="og:`, `name="twitter:`} {
		if strings.Contains(string(plainHTML), unexpected) {
			t.Errorf("plain index.html unexpectedly contains %q:\n%s", unexpected, plainHTML)
		}
	}
	plainManifest, err := os.ReadFile(filepath.Join(plainOut, "manifest.webmanifest"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plainManifest), `"description"`) {
		t.Errorf("plain manifest.webmanifest unexpectedly contains description:\n%s", plainManifest)
	}
}

func TestBuildWebTitleDoesNotRenamePackage(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles a tiny wasm binary")
	}
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":  "module example.com/webtitle\n\ngo 1.27\n",
		"main.go": "package main\nfunc main() {}\n",
		"nsgo.yaml": `name: ci-status
version: 1.2.3
web:
  title: 'CI 建造大作战 <prod> & "ops"'
`,
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Release = true
	if _, err := buildPackages(t.Context(), p, []string{"web"}, 1); err != nil {
		t.Fatal(err)
	}

	out := filepath.Join(dir, "dist", "ci-status-1.2.3-web")
	page, err := os.ReadFile(filepath.Join(out, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	const title = `CI 建造大作战 &lt;prod&gt; &amp; &#34;ops&#34;`
	for _, want := range []string{
		`<title>` + title + `</title>`,
		`<meta property="og:title" content="` + title + `">`,
		`<meta name="twitter:title" content="` + title + `">`,
		`<meta name="twitter:card" content="summary">`,
		`<meta property="og:site_name" content="ci-status">`,
		`<div class="nsgo-launch-name">ci-status</div>`,
	} {
		if !strings.Contains(string(page), want) {
			t.Errorf("index.html missing %s", want)
		}
	}
	manifest, err := os.ReadFile(filepath.Join(out, "manifest.webmanifest"))
	if err != nil {
		t.Fatal(err)
	}
	var m webManifest
	if err := json.Unmarshal(manifest, &m); err != nil {
		t.Fatal(err)
	}
	if m.Name != "ci-status" || m.ShortName != "ci-status" {
		t.Errorf("manifest name = %q, short_name = %q; want ci-status", m.Name, m.ShortName)
	}

	archive, err := zip.OpenReader(filepath.Join(dir, "dist", "releases", "ci-status-1.2.3-web.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	archivedPage, err := fs.ReadFile(archive, "index.html")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(archivedPage, page) {
		t.Error("archived index.html differs from the built page")
	}
}

func TestCheckReportsInvalidWebMetadata(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Run("missing image", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"go.mod":    "module example.com/checkmeta\n\ngo 1.27\n",
			"main.go":   "package main\nfunc main() {}\n",
			"nsgo.yaml": "name: App\nweb:\n  image: assets/missing.jpg\n",
		})
		if _, err := loadOrDir(dir); err == nil || !strings.Contains(err.Error(), "web.image") {
			t.Fatalf("loadOrDir missing image = %v, want web.image error", err)
		}
	})

	t.Run("relative url", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"go.mod":    "module example.com/checkmeta\n\ngo 1.27\n",
			"main.go":   "package main\nfunc main() {}\n",
			"nsgo.yaml": "name: App\nweb:\n  url: /game/\n",
		})
		if _, err := loadOrDir(dir); err == nil || !strings.Contains(err.Error(), "web.url") {
			t.Fatalf("loadOrDir relative url = %v, want web.url error", err)
		}
	})

	t.Run("corrupt image fails check", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"go.mod":           "module example.com/checkmeta\n\ngo 1.27\n",
			"main.go":          "package main\nfunc main() {}\n",
			"nsgo.yaml":        "name: App\nweb:\n  image: assets/share.jpg\n",
			"assets/share.jpg": "not a jpeg",
		})
		p, err := loadOrDir(dir)
		if err != nil {
			t.Fatalf("loadOrDir: %v", err)
		}
		if err := check(t.Context(), p, "", 0); err == nil || !strings.Contains(err.Error(), "web.image") {
			t.Fatalf("check corrupt image = %v, want web.image error", err)
		}
	})

	t.Run("valid metadata passes check", func(t *testing.T) {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{
			"go.mod":  "module example.com/checkmeta\n\ngo 1.27\n",
			"main.go": "package main\nfunc main() {}\n",
			"nsgo.yaml": `name: App
web:
  url: https://example.com/
  description: Example app.
  image: assets/share.png
  locale: en_US
`,
		})
		writeTestPNG(t, filepath.Join(dir, "assets", "share.png"), 1200, 630)
		p, err := loadOrDir(dir)
		if err != nil {
			t.Fatalf("loadOrDir: %v", err)
		}
		if err := check(t.Context(), p, "", 0); err != nil {
			t.Fatalf("check valid metadata: %v", err)
		}
	})
}
