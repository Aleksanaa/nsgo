//go:build linux && !android

package linux

import (
	"encoding/hex"
	"errors"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
)

var (
	fontGeneration atomic.Uint64
	fontconfig     struct {
		once    sync.Once
		err     error
		addFile func(config uintptr, file *byte) int32
	}
	// Pango's: the default font map the main thread draws with, and what
	// tells it fontconfig's fonts changed.
	pangoCairoFontMapGetDefault func() uintptr
	pangoFcFontMapConfigChanged func(fontMap uintptr)
)

// loadFontconfig loads fontconfig's application fonts.
func loadFontconfig() error {
	fontconfig.once.Do(func() {
		lib, err := purego.Dlopen("libfontconfig.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			fontconfig.err = err
			return
		}
		purego.RegisterLibFunc(&fontconfig.addFile, lib, "FcConfigAppFontAddFile")
	})
	return fontconfig.err
}

// registerFonts adds the app's font files, paths under its resources, to
// fontconfig's application fonts, which Pango finds by their families.
// It runs before GTK and the text engine make their font maps.
func registerFonts(paths []string) {
	if len(paths) == 0 {
		return
	}
	if err := loadFontconfig(); err != nil {
		log.Printf("nsgo: fonts: %v", err)
		return
	}
	addFile := fontconfig.addFile
	addAll := func() {
		for _, p := range paths {
			file := filepath.Join(imageload.ResourceRoot, filepath.FromSlash(p))
			if addFile(0, cstr(file)) == 0 {
				log.Printf("nsgo: font %s: fontconfig cannot read %s", p, file)
			}
		}
	}
	if onGtkThread() {
		addAll()
		return
	}
	headlessPangoMu.Lock()
	addAll()
	headlessPangoMu.Unlock()
}

// writeFontCacheFile writes font bytes to a content-addressed file in the user's
// cache directory so fontconfig can load it by path without touching C libraries.
func writeFontCacheFile(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("linux: empty font data")
	}
	if err := loadFontconfig(); err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = os.TempDir()
	}
	dir := filepath.Join(cache, "nsgo", "fonts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := driver.Sum256(data)
	file := filepath.Join(dir, hex.EncodeToString(sum[:12])+".font")
	if _, err := os.Stat(file); err != nil {
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return "", err
		}
	}
	return file, nil
}

// registerFontFileLocked adds file to fontconfig's application fonts and
// advances fontGeneration. Callers must be on the GTK main thread (windowed)
// or hold headlessPangoMu (windowless).
func registerFontFileLocked(file string) error {
	if fontconfig.addFile(0, cstr(file)) == 0 {
		return errors.New("fontconfig cannot read it")
	}
	fontGeneration.Add(1)
	return nil
}

// RegisterFont registers font data with fontconfig for the process (windowless).
func RegisterFont(data []byte) error {
	file, err := writeFontCacheFile(data)
	if err != nil {
		return err
	}
	headlessPangoMu.Lock()
	defer headlessPangoMu.Unlock()
	return registerFontFileLocked(file)
}

// RegisterFont implements driver.FontRegistrar: fontconfig takes a file, so the
// font is written to the user's cache on the caller's goroutine first; then
// fontconfig registration, Pango context invalidation and font map notification
// run atomically on the GTK main thread (or under headlessPangoMu when windowless).
func (w *window) RegisterFont(data []byte) error {
	file, err := writeFontCacheFile(data)
	if err != nil {
		return err
	}
	var regErr error
	if !w.runPangoOp(textOpRegisterFont, func() {
		regErr = registerFontFileLocked(file)
		if regErr != nil {
			return
		}
		w.releaseTextContextsLocked()
		if w.windowed {
			windowHandles.Range(func(_, v any) bool {
				if other := v.(*window); other != w && !other.closing.Load() {
					other.releaseTextContextsLocked()
				}
				return true
			})
		}
		if pangoFcFontMapConfigChanged != nil {
			pangoFcFontMapConfigChanged(pangoCairoFontMapGetDefault())
			clearMainFonts()
		}
	}) {
		return errors.New("linux: window closed")
	}
	return regErr
}
