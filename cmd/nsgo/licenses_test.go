package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	licenseclassifier "github.com/google/licenseclassifier/v2"
	"github.com/google/licenseclassifier/v2/assets"
)

func TestLicenseNoticesFollowBuildTags(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	dir := t.TempDir()
	app := filepath.Join(dir, "app")
	dep := filepath.Join(dir, "dep")
	files := map[string]string{
		filepath.Join(app, "go.mod"):        "module go.example/app\ngo 1.27.5\nrequire go.example/dep v0.0.0\nreplace go.example/dep => ../dep\n",
		filepath.Join(app, "main.go"):       "package main\nfunc main() {}\n",
		filepath.Join(app, "extra.go"):      "//go:build extras\n\npackage main\nimport _ \"go.example/dep/sub\"\n",
		filepath.Join(dep, "go.mod"):        "module go.example/dep\ngo 1.27.5\n",
		filepath.Join(dep, "sub", "dep.go"): "package sub\n",
		filepath.Join(dep, "LICENSE"):       "A test license specific to this dependency.\n",
	}
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p := &project{Dir: app}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(p.thirdPartyNotices, "go.example/dep") {
		t.Fatal("included a dependency excluded by the build tags")
	}

	tags := []string{"extras"}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, tags, nil, ""); err == nil || !strings.Contains(err.Error(), "go.example/dep has unrecognized license text in LICENSE") {
		t.Fatalf("unrecognized license = %v", err)
	}
	p.Licenses.Allow = []string{"go.example/dep"}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, tags, nil, ""); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"go.example/dep v0.0.0 (local replacement)", files[filepath.Join(dep, "LICENSE")]} {
		if !strings.Contains(p.thirdPartyNotices, want) {
			t.Errorf("notice text lacks %q", want)
		}
	}
	if strings.Contains(p.thirdPartyNotices, dir) {
		t.Fatal("notice text reveals the local replacement path")
	}
	p.Mobile.ExcludeResources = []string{noticesName}
	var resource string
	if err := walkMobileResources(p, func(name string, data []byte) error {
		if name == noticesName {
			resource = string(data)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if resource != p.thirdPartyNotices {
		t.Fatal("the package's notice resource differs from the generated notices")
	}
}

func TestLicenseNoticesCopyleftPolicy(t *testing.T) {
	data, err := assets.ReadLicenseFile("License/MPL-2.0/pristine.txt")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	const name = "go.example/module"
	sources := map[string]*licenseSource{
		name: {name: name, label: name, root: dir, dirs: map[string]bool{dir: true}},
	}
	p := &project{Licenses: licensePolicy{Copyleft: "error"}}
	if _, err := p.renderLicenseNotices(t.Context(), sources, nil); err == nil || !strings.Contains(err.Error(), "copyleft license text (MPL-2.0)") {
		t.Fatalf("copyleft license = %v", err)
	}
	p.Licenses.Copyleft = "warn"
	if text, err := p.renderLicenseNotices(t.Context(), sources, nil); err != nil || !strings.Contains(text, string(data)) {
		t.Fatalf("copyleft warning did not preserve the text, err = %v", err)
	}
}

func TestLicenseNoticesWorkspaceModules(t *testing.T) {
	t.Setenv("GOWORK", "")
	t.Setenv("GOFLAGS", "")
	copyleftText, err := assets.ReadLicenseFile("License/MPL-2.0/pristine.txt")
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	app := filepath.Join(dir, "app")
	lib := filepath.Join(dir, "lib")
	dep := filepath.Join(dir, "dep")
	files := map[string]string{
		filepath.Join(dir, "go.work"):           "go 1.27.5\n\nuse (\n\t./app\n\t./lib\n)\n\nreplace go.example/dep => ./dep\n",
		filepath.Join(app, "go.mod"):            "module go.example/app\n\ngo 1.27.5\n\nrequire go.example/dep v0.0.0\n",
		filepath.Join(app, "main.go"):           "package main\n\nimport _ \"go.example/lib/sub\"\n\nfunc main() {}\n",
		filepath.Join(app, "dep.go"):            "//go:build withdep\n\npackage main\n\nimport _ \"go.example/dep/sub\"\n",
		filepath.Join(lib, "go.mod"):            "module go.example/lib\n\ngo 1.27.5\n",
		filepath.Join(lib, "sub", "sub.go"):     "package sub\n",
		filepath.Join(lib, "unused", "u.go"):    "package unused\n",
		filepath.Join(lib, "unused", "LICENSE"): "Unused package license text.\n",
		filepath.Join(dep, "go.mod"):            "module go.example/dep\n\ngo 1.27.5\n",
		filepath.Join(dep, "sub", "dep.go"):     "package sub\n",
	}
	for name, data := range files {
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// A sibling workspace module without a license file is first-party:
	// no error, and omitted from the notices when it has no license documents.
	p := &project{Dir: app, Licenses: licensePolicy{Unknown: "error", Copyleft: "error"}}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, nil, nil, ""); err != nil {
		t.Fatalf("workspace sibling without license failed: %v", err)
	}
	if strings.Contains(p.thirdPartyNotices, "go.example/lib") {
		t.Fatalf("workspace sibling without license documents should be omitted:\n%s", p.thirdPartyNotices)
	}

	// A nested license document in an imported package of a workspace module is
	// included in notices without triggering unknown or copyleft policy errors.
	nestedLicense := filepath.Join(lib, "sub", "LICENSE")
	if err := os.WriteFile(nestedLicense, copyleftText, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, nil, nil, ""); err != nil {
		t.Fatalf("workspace sibling with nested copyleft license failed: %v", err)
	}
	for _, want := range []string{"go.example/lib", "sub/LICENSE", string(copyleftText)} {
		if !strings.Contains(p.thirdPartyNotices, want) {
			t.Errorf("notices lack %q", want)
		}
	}
	for _, unwanted := range []string{"License identification incomplete.", "unused/LICENSE"} {
		if strings.Contains(p.thirdPartyNotices, unwanted) {
			t.Errorf("notices should not contain %q", unwanted)
		}
	}

	// A root license with unrecognized text in a workspace module is also
	// included without failing unknown-license checks.
	if err := os.Remove(nestedLicense); err != nil {
		t.Fatal(err)
	}
	const customLicense = "Proprietary workspace module license.\n"
	if err := os.WriteFile(filepath.Join(lib, "LICENSE"), []byte(customLicense), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, nil, nil, ""); err != nil {
		t.Fatalf("workspace sibling with custom license failed: %v", err)
	}
	for _, want := range []string{"go.example/lib", customLicense} {
		if !strings.Contains(p.thirdPartyNotices, want) {
			t.Errorf("notices lack %q", want)
		}
	}
	if strings.Contains(p.thirdPartyNotices, "License identification incomplete.") {
		t.Error("workspace sibling should not be marked incomplete")
	}

	// A module replaced by go.work (not listed in use) stays third-party and is
	// still subject to unknown-license checks.
	tags := []string{"withdep"}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, tags, nil, ""); err == nil || !strings.Contains(err.Error(), "go.example/dep has no recognized license text") {
		t.Fatalf("replaced third-party module in go.work = %v", err)
	}
	p.Licenses.Allow = []string{"go.example/dep"}
	if _, err := p.collectLicenseNotices(t.Context(), "", nil, tags, nil, ""); err != nil {
		t.Fatalf("allowed replaced third-party module failed: %v", err)
	}
}

func TestLicenseNoticesGoLayouts(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "go")
	brew := filepath.Join(dir, "homebrew")
	libexec := filepath.Join(brew, "libexec")
	bsd, err := assets.ReadLicenseFile("License/BSD-3-Clause/pristine.txt")
	if err != nil {
		t.Fatal(err)
	}
	mit, err := assets.ReadLicenseFile("License/MIT/pristine.txt")
	if err != nil {
		t.Fatal(err)
	}
	goLicense := "Copyright 2009 The Go Authors.\n\n" + string(bsd)
	const (
		version     = "go1.27.4"
		vendorPath  = "src/vendor/golang.org/x/fixture"
		patentsText = "Go distribution patent terms.\n"
		noticeText  = "Notice from a vendored Go dependency.\n"
	)
	for _, root := range []string{plain, libexec} {
		writeFiles(t, root, map[string]string{
			"VERSION":                version + "\ntime 2026-11-01T00:00:00Z\n",
			vendorPath + "/LICENSE":  string(mit),
			vendorPath + "/NOTICE":   noticeText,
			vendorPath + "/sub/f.go": "package sub\n",
		})
	}
	for _, root := range []string{plain, brew} {
		writeFiles(t, root, map[string]string{"LICENSE": goLicense, "PATENTS": patentsText})
	}
	// A distribution's own file takes precedence over a same-named fallback.
	writeFiles(t, brew, map[string]string{"NOTICE": "Not the notice selected from GOROOT.\n"})
	for _, root := range []string{plain, libexec} {
		writeFiles(t, root, map[string]string{"NOTICE": "Go distribution notice.\n"})
	}
	p := &project{Licenses: licensePolicy{Unknown: "error"}}
	render := func(root string) string {
		t.Helper()
		sources := map[string]*licenseSource{}
		addGoLicensePackage(sources, licensePackage{Root: root, ImportPath: "runtime"})
		addGoLicensePackage(sources, licensePackage{
			Root: root, ImportPath: "vendor/golang.org/x/fixture/sub",
			Dir: filepath.Join(root, filepath.FromSlash(vendorPath), "sub"),
		})
		text, err := p.renderLicenseNotices(t.Context(), sources, []string{"GOOS=js"})
		if err != nil {
			t.Fatal(err)
		}
		return text
	}
	want := render(plain)
	if got := render(libexec); got != want {
		t.Fatalf("notices differ between toolchain layouts:\nplain:\n%s\nHomebrew:\n%s", want, got)
	}
	pos := 0
	for _, part := range []string{
		"\nGo runtime and standard library (" + version + ")\n",
		"\nLICENSE\n\n" + goLicense,
		"\nNOTICE\n\nGo distribution notice.\n",
		"\nPATENTS\n\n" + patentsText,
		"\n" + vendorPath + "/LICENSE\n\n" + string(mit),
		"\n" + vendorPath + "/NOTICE\n\n" + noticeText,
	} {
		index := strings.Index(want[pos:], part)
		if index < 0 {
			t.Fatalf("ordered license section lacks %q:\n%s", part, want)
		}
		pos += index + len(part)
	}
	if strings.Contains(want, dir) || strings.Contains(want, "libexec/") {
		t.Fatalf("notice text leaks the Go installation layout:\n%s", want)
	}

	// An unrelated parent directory must not supply the license and notices.
	writeFiles(t, brew, map[string]string{"LICENSE": string(mit)})
	if got := render(libexec); strings.Contains(got, "\nLICENSE\n\n") || strings.Contains(got, patentsText) || !strings.Contains(got, vendorPath+"/LICENSE") {
		t.Fatalf("unrelated parent license affected Go's notices:\n%s", got)
	}
}

func TestLicenseNoticesWasmOverlay(t *testing.T) {
	if testing.Short() {
		t.Skip("runs small Wasm builds")
	}
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")
	dir := t.TempDir()
	env := []string{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0"}
	const coreFixture = `package core

var notices string

func SetBundledThirdPartyNotices(text string) { notices = text }
func ThirdPartyNotices() string { return notices }
`
	build := func(app, notice string) []byte {
		t.Helper()
		writeFiles(t, app, map[string]string{
			"go.mod":       "module " + nsgoModule + "\n\ngo 1.27.5\n",
			"main.go":      "package main\nimport \"" + corePath + "\"\nfunc main() { println(core.ThirdPartyNotices()) }\n",
			"core/core.go": coreFixture,
			"NOTICE":       notice,
		})
		p := &project{Dir: app, Name: "Fixture", Version: "1.0.0", Release: true, packageLicenses: true}
		path := filepath.Join(app, "app.wasm")
		if err := goBuild(t.Context(), p, path, env); err != nil {
			t.Fatal(err)
		}
		wasm, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(wasm, []byte(nsgoModule+"/zz_nsgo_notices.go")) {
			t.Fatal("linked Wasm lacks the stable in-package notices source name")
		}
		for _, unexpected := range []string{filepath.ToSlash(app), ".nsgo/notices-", "nsgo-notices-"} {
			if bytes.Contains(wasm, []byte(unexpected)) {
				t.Errorf("linked Wasm retains the notices backing path %q", unexpected)
			}
		}
		if !bytes.Contains(wasm, []byte(notice)) {
			t.Fatalf("linked Wasm lacks notice %q", notice)
		}
		return wasm
	}

	const before = "Fixture upstream notice, original."
	one := build(filepath.Join(dir, "one"), before)
	two := build(filepath.Join(dir, "two"), before)
	if !bytes.Equal(one, two) {
		t.Error("release Wasm differs across app directories")
	}
	// Reuse Go's build cache, but the new notice must replace the old one.
	after := build(filepath.Join(dir, "one"), "Fixture upstream notice, edited.")
	if bytes.Contains(after, []byte(before)) {
		t.Error("release Wasm retained the previous notice")
	}
}

func TestAndroidReviewNotices(t *testing.T) {
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	f, err := z.Create("META-INF/nsgo-play-review-NOTICE.txt")
	if err != nil {
		t.Fatal(err)
	}
	const notice = "Play Core Software Development Kit Terms of Service\nSDK license text\n"
	if _, err := f.Write([]byte(notice)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := androidReviewNotices(data.Bytes())
	if err != nil || !strings.Contains(got, notice) {
		t.Fatalf("SDK notices lost from packaged runtime: %q, %v", got, err)
	}
}

func TestLicenseClassificationDiskCache(t *testing.T) {
	mit, err := assets.ReadLicenseFile("License/MIT/pristine.txt")
	if err != nil {
		t.Fatal(err)
	}
	// Unique payload so this test exercises a fresh disk cache entry.
	data := append([]byte("Copyright 2026 Cache Fixture\n\n"), mit...)
	sum := sha256.Sum256(data)
	licenseMemCache.Delete(sum)
	t.Cleanup(func() { licenseMemCache.Delete(sum) })

	cacheHome := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cacheHome)
	t.Setenv("HOME", cacheHome)

	first, err := classifyLicenseData(data)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(first, "MIT") {
		t.Fatalf("first classification = %v, want MIT", first)
	}

	// Evict in-memory cache and make classifier fail if invoked: warm disk cache must serve it.
	licenseMemCache.Delete(sum)
	orig := licenseClassifier
	licenseClassifier = func() (*licenseclassifier.Classifier, error) {
		return nil, errors.New("classifier should not be called on disk cache hit")
	}
	t.Cleanup(func() { licenseClassifier = orig })

	second, err := classifyLicenseData(data)
	if err != nil {
		t.Fatalf("warm disk cache hit failed: %v", err)
	}
	if !slices.Equal(first, second) {
		t.Fatalf("cached classification = %v, want %v", second, first)
	}
}

func TestLicenseClassificationMIT0(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	const mit0WithHeader = `MIT No Attribution

Copyright 2023 Segment

Permission is hereby granted, free of charge, to any person obtaining a copy of this
software and associated documentation files (the "Software"), to deal in the Software
without restriction, including without limitation the rights to use, copy, modify,
merge, publish, distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED,
INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A
PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT
HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION
OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
`
	for _, tc := range []struct {
		name string
		text string
	}{
		{"with header and copyright", mit0WithHeader},
		{"body only", spdxMIT0License},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.text)
			sum := sha256.Sum256(data)
			licenseMemCache.Delete(sum)
			t.Cleanup(func() { licenseMemCache.Delete(sum) })

			got, err := classifyLicenseData(data)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(got, "MIT-0") {
				t.Fatalf("classifyLicenseData() = %v, want MIT-0", got)
			}
			if copyleftLicense("MIT-0") {
				t.Fatal("MIT-0 should not be classified as copyleft")
			}
		})
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte(mit0WithHeader), 0o644); err != nil {
		t.Fatal(err)
	}
	const modName = "github.com/segmentio/asm"
	sources := map[string]*licenseSource{
		modName: {name: modName, label: modName, root: dir, dirs: map[string]bool{dir: true}},
	}
	p := &project{}
	text, err := p.renderLicenseNotices(t.Context(), sources, nil)
	if err != nil {
		t.Fatalf("renderLicenseNotices failed for MIT-0 dependency: %v", err)
	}
	if !strings.Contains(text, "MIT No Attribution") {
		t.Fatalf("rendered notices missing MIT-0 license text")
	}
}
