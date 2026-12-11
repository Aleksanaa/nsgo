//go:build linux && !android

package linux

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gosmallcaps"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

// goSmallcapsRegistered and goMediumRegistered say an earlier run in this process registered the test's family; fontconfig keeps a family's first registration for the life of the process, so a later run cannot measure the font before or after it registers.
var goSmallcapsRegistered, goMediumRegistered atomic.Bool

// TestRegisteredFontsLayOut registers a font file from the resources and
// checks that text in its family lays out in it: in small capitals, which
// the system's fallback draws narrower.
func TestRegisteredFontsLayOut(t *testing.T) {
	// The first run's file went with its temporary directory, and fontconfig keeps resolving the family to it.
	if goSmallcapsRegistered.Load() {
		t.Skip("Go Smallcaps remains registered from an earlier run in this process")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "fonts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "fonts", "smallcaps.ttf"), gosmallcaps.TTF, 0o644); err != nil {
		t.Fatal(err)
	}
	root := imageload.ResourceRoot
	imageload.ResourceRoot = dir
	defer func() { imageload.ResourceRoot = root }()
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	registerFonts([]string{"fonts/smallcaps.ttf"})
	goSmallcapsRegistered.Store(true)
	w := &window{}
	width := func(family string) driver.Points {
		p := w.Prepare(&driver.AttributedText{Text: "lowercase letters",
			Style: driver.TextStyle{Font: driver.Font{Family: family, Size: 20, Weight: 400}, Color: driver.RGB(0)}})
		defer p.Release()
		return p.Measure(driver.Auto).Width
	}
	fallback := width("Go Smallcaps Unregistered")
	if got := width("Go Smallcaps"); got <= fallback*1.05 {
		t.Fatalf("Go Smallcaps measures %v, the fallback %v: not its own glyphs", got, fallback)
	}
}

// TestAFontRegisteredLaterReplacesItsFallback registers a font after its
// family was measured, as a TSX module's import does as the app runs:
// text prepared after it lays out in it.
func TestAFontRegisteredLaterReplacesItsFallback(t *testing.T) {
	if goMediumRegistered.Load() {
		t.Skip("Go Medium remains registered from an earlier run in this process")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	w := &window{}
	// Not a monospaced font, which fontconfig's own rules would stand in
	// for by name.
	width := func() driver.Points {
		p := w.Prepare(&driver.AttributedText{Text: "iiiiiiii mmmm",
			Style: driver.TextStyle{Font: driver.Font{Family: "Go Medium", Size: 20, Weight: 500}, Color: driver.RGB(0)}})
		defer p.Release()
		return p.Measure(driver.Auto).Width
	}
	before := width()
	if err := w.RegisterFont(gomedium.TTF); err != nil {
		t.Fatal(err)
	}
	goMediumRegistered.Store(true)
	if after := width(); math.Abs(float64(after-before)) < float64(before)*0.03 {
		t.Fatalf("Go Medium measures %v after it registered, %v before: still the fallback", after, before)
	}
}

func TestWriteFontCacheFileReplacesTruncatedFile(t *testing.T) {
	if err := loadFontconfig(); err != nil {
		t.Skip(err)
	}
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	dir := filepath.Join(cache, "nsgo", "fonts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := fontCachePath(dir, gomedium.TTF)
	if err := os.WriteFile(target, gomedium.TTF[:64], 0o644); err != nil {
		t.Fatal(err)
	}
	file, err := writeFontCacheFile(gomedium.TTF)
	if err != nil {
		t.Fatalf("writeFontCacheFile: %v", err)
	}
	if file != target {
		t.Fatalf("file = %q, want %q", file, target)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, gomedium.TTF) {
		t.Fatalf("cached font len = %d, want %d", len(got), len(gomedium.TTF))
	}
}

func TestWriteFontCacheFileConcurrent(t *testing.T) {
	if err := loadFontconfig(); err != nil {
		t.Skip(err)
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const workers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			file, err := writeFontCacheFile(gomedium.TTF)
			if err != nil {
				errs <- err
				return
			}
			got, err := os.ReadFile(file)
			if err != nil {
				errs <- err
				return
			}
			if !bytes.Equal(got, gomedium.TTF) {
				errs <- os.ErrInvalid
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent writeFontCacheFile: %v", err)
	}
}
