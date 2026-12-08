package main

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestListedPackagesUseThirdPartyNotices(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain.go")
	if err := os.WriteFile(plain, []byte("package main\nimport \"github.com/nsgo-dev/nsgo/core\"\nvar _ = core.View{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs := []licensePackage{{
		ImportPath: "example.com/app",
		Dir:        dir,
		GoFiles:    []string{"plain.go"},
		Imports:    []string{"github.com/nsgo-dev/nsgo/core"},
	}}
	if listedPackagesUseThirdPartyNotices(pkgs, nil) {
		t.Fatal("reported ThirdPartyNotices used when no package references it")
	}

	using := filepath.Join(dir, "notices.go")
	if err := os.WriteFile(using, []byte("package main\nimport \"github.com/nsgo-dev/nsgo/core\"\nfunc f() string { return core.ThirdPartyNotices() }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs[0].GoFiles = append(pkgs[0].GoFiles, "notices.go")
	if !listedPackagesUseThirdPartyNotices(pkgs, nil) {
		t.Fatal("missed ThirdPartyNotices reference")
	}
}

func TestListedPackagesCoreFeatures(t *testing.T) {
	dir := t.TempDir()
	thirdPartyDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package main\nimport \"github.com/nsgo-dev/nsgo/core\"\nvar _ = core.Text{Content: \"hi\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A third-party package that does not import NSGo (such as x/net/html with atom.Class) must not trigger optional NSGo features.
	if err := os.WriteFile(filepath.Join(thirdPartyDir, "html.go"), []byte("package html\nconst Class = \"class\"\nconst Busy = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs := []licensePackage{
		{
			ImportPath: "example.com/app",
			Dir:        dir,
			GoFiles:    []string{"app.go"},
			Imports:    []string{"github.com/nsgo-dev/nsgo/core"},
		},
		{
			ImportPath: "golang.org/x/net/html",
			Dir:        thirdPartyDir,
			GoFiles:    []string{"html.go"},
			DepOnly:    true,
		},
	}
	got := listedPackagesCoreFeatures(pkgs, nil)
	if got != (coreFeatureUsage{}) {
		t.Fatalf("plain app features = %+v, want all false", got)
	}

	if err := os.WriteFile(filepath.Join(dir, "feats.go"), []byte("package main\nimport \"github.com/nsgo-dev/nsgo/core\"\nvar _ = core.View{Class: \"p-4\", Style: core.Style{CursorImage: &core.CustomCursor{}, Display: core.DisplayGrid, GlassEffect: core.GlassRegular}, SelectionBlock: &core.SelectionBlock{}}\nvar _ = core.CompileWGSL\nfunc f(cx *core.Scope) { cx.ScanCode(core.ScanOptions{}, nil); cx.CallHost(\"x\", nil, nil); cx.AuthSession(nil, core.AuthSessionOptions{}, nil); cx.Speak(\"hi\", core.Voice{}, nil) }\nvar _ = core.WebView{}\nvar _ = core.Image{}\nvar _ = struct{ Busy func() bool }{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs[0].GoFiles = append(pkgs[0].GoFiles, "feats.go")
	got = listedPackagesCoreFeatures(pkgs, nil)
	want := coreFeatureUsage{
		selectionFormat: true,
		tailwind:        true,
		customCursor:    true,
		shaders:         true,
		grid:            true,
		scanCode:        true,
		buttonBusy:      true,
		hostBridge:      true,
		authSession:     true,
		speak:           true,
		webView:         true,
		glass:           true,
		imageDecode:     true,
	}
	if got != want {
		t.Fatalf("feature app = %+v, want %+v", got, want)
	}
}

func TestListedPackagesCoreFeaturesEffortPicker(t *testing.T) {
	chatDir, err := filepath.Abs(filepath.Join("..", "..", "ui", "chat"))
	if err != nil {
		t.Fatal(err)
	}
	chatPkg := licensePackage{
		ImportPath: nsgoModule + "/ui/chat",
		Dir:        chatDir,
		GoFiles:    []string{"effort.go"},
		Imports:    []string{corePath},
		DepOnly:    true,
	}

	// Importing ui/chat without referencing EffortPicker must not force shaders
	// to be linked just because ui/chat/effort.go compiles shaders internally.
	withoutDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(withoutDir, "app.go"), []byte("package main\nimport \"github.com/nsgo-dev/nsgo/ui/chat\"\nvar _ = chat.Chip{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := listedPackagesCoreFeatures([]licensePackage{
		{
			ImportPath: "example.com/app",
			Dir:        withoutDir,
			GoFiles:    []string{"app.go"},
			Imports:    []string{nsgoModule + "/ui/chat"},
		},
		chatPkg,
	}, nil)
	if got.shaders {
		t.Fatalf("app importing ui/chat without EffortPicker set shaders=true (%+v)", got)
	}

	// Referencing chat.EffortPicker without any direct core shader API must keep
	// shaders linked so release builds do not add -tags=nsgo_noshader.
	withDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(withDir, "app.go"), []byte("package main\nimport \"github.com/nsgo-dev/nsgo/ui/chat\"\nvar _ = chat.EffortPicker{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got = listedPackagesCoreFeatures([]licensePackage{
		{
			ImportPath: "example.com/app",
			Dir:        withDir,
			GoFiles:    []string{"app.go"},
			Imports:    []string{nsgoModule + "/ui/chat"},
		},
		chatPkg,
	}, nil)
	if !got.shaders {
		t.Fatalf("app using chat.EffortPicker had shaders=false (%+v)", got)
	}
}

// TestFrameworkShaderComponentsTracked guards listedPackagesCoreFeatures's
// shaderNeedles against new framework components that compile shaders
// internally: since framework packages are skipped when scanning for shader
// usage, any new file under base/, ui/, desktop/, mobile/, icons/ or updater/
// calling core's shader compilers must have its component name added to
// shaderNeedles in build.go and recorded here.
func TestFrameworkShaderComponentsTracked(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, root := range []string{"base", "ui", "desktop", "mobile", "icons", "updater"} {
		dir := filepath.Join(repoRoot, root)
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			if compilesShader(path) != "" {
				rel, err := filepath.Rel(repoRoot, path)
				if err != nil {
					return err
				}
				got = append(got, filepath.ToSlash(rel))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(got)
	want := []string{"ui/chat/effort.go"}
	if !slices.Equal(got, want) {
		t.Fatalf("framework files compiling shaders = %v, want %v; add any new component's name to shaderNeedles in cmd/nsgo/build.go", got, want)
	}
}

func TestExamplesHelloCoreFeatures(t *testing.T) {
	helloDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "hello"))
	if err != nil {
		t.Fatal(err)
	}
	listed, err := listLicensePackages(t.Context(), "go", helloDir, os.Environ(), []string{"nsgo_release"}, nil, "", []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	got := listedPackagesCoreFeatures(listed, nil)
	if got != (coreFeatureUsage{}) {
		for _, pkg := range listed {
			u := listedPackagesCoreFeatures([]licensePackage{pkg}, nil)
			if u != (coreFeatureUsage{}) {
				t.Logf("pkg %s triggered %+v (imports=%v)", pkg.ImportPath, u, pkg.Imports)
			}
		}
		t.Fatalf("examples/hello features = %+v, want all false", got)
	}
}

func TestZipMethodFor(t *testing.T) {
	for _, stored := range []string{"app.wasm.br", "app.wasm.brotli", "app.wasm.gz", "app.wasm.gzip", "icon.png", "photo.JPG", "font.woff2", "a.zip"} {
		if got := zipMethodFor(stored); got != zip.Store {
			t.Errorf("zipMethodFor(%q) = %d, want Store", stored, got)
		}
	}
	for _, deflated := range []string{"app.wasm", "index.html", "nsgo.js", "Hello", "THIRD_PARTY_NOTICES.txt"} {
		if got := zipMethodFor(deflated); got != zip.Deflate {
			t.Errorf("zipMethodFor(%q) = %d, want Deflate", deflated, got)
		}
	}
}
