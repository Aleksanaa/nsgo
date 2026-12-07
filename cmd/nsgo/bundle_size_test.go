package main

import (
	"archive/zip"
	"os"
	"path/filepath"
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
	if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package main\nimport \"github.com/nsgo-dev/nsgo/core\"\nvar _ = core.Text{Content: \"hi\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs := []licensePackage{{
		ImportPath: "example.com/app",
		Dir:        dir,
		GoFiles:    []string{"app.go"},
		Imports:    []string{"github.com/nsgo-dev/nsgo/core"},
	}}
	useSel, useTW, useCur := listedPackagesCoreFeatures(pkgs, nil)
	if useSel || useTW || useCur {
		t.Fatalf("plain app features = (%v, %v, %v), want all false", useSel, useTW, useCur)
	}

	if err := os.WriteFile(filepath.Join(dir, "feats.go"), []byte("package main\nimport \"github.com/nsgo-dev/nsgo/core\"\nvar _ = core.View{Class: \"p-4\", Style: core.Style{CursorImage: &core.CustomCursor{}}, SelectionBlock: &core.SelectionBlock{}}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs[0].GoFiles = append(pkgs[0].GoFiles, "feats.go")
	useSel, useTW, useCur = listedPackagesCoreFeatures(pkgs, nil)
	if !useSel || !useTW || !useCur {
		t.Fatalf("feature app = (%v, %v, %v), want all true", useSel, useTW, useCur)
	}
}

func TestZipMethodFor(t *testing.T) {
	for _, stored := range []string{"app.wasm.br", "app.wasm.gz", "icon.png", "photo.JPG", "font.woff2", "a.zip"} {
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
