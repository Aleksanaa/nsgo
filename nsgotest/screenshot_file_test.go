package nsgotest

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A test host whose target asks for files (NSGO_TEST_SCREENSHOT_DIR) saves each screenshot under its home and returns the path relative to it, a new file for every shot.
func TestWriteScreenshotFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	png := []byte("png bytes")
	first, err := writeScreenshotFile("tmp/nsgo-screenshots", png)
	if err != nil {
		t.Fatal(err)
	}
	second, err := writeScreenshotFile("tmp/nsgo-screenshots", png)
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !strings.HasPrefix(first, "tmp/nsgo-screenshots/") || filepath.IsAbs(first) {
		t.Fatalf("files %q and %q, want two paths under tmp/nsgo-screenshots relative to home", first, second)
	}
	if got, err := os.ReadFile(filepath.Join(home, first)); err != nil || !bytes.Equal(got, png) {
		t.Fatalf("%s = %q, %v", first, got, err)
	}
}
