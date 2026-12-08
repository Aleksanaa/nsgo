package nsgotest

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A test host whose target asks for files (NSGO_TEST_SCREENSHOT_DIR) saves each screenshot under its home and returns the path relative to it, a new file for every shot.
func TestWriteScreenshotFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("NSGO_CACHE_DIR", "")
	t.Setenv("NSGO_DATA_DIR", "")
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

// On Android, Go's os.UserHomeDir falls back to /sdcard when HOME is unset, which scoped storage forbids writing. screenshotFileRootFor resolves the app's private data directory from NSGO_CACHE_DIR or NSGO_DATA_DIR instead, matching run-as's working directory (#3449).
func TestScreenshotFileRootForAndroid(t *testing.T) {
	container := filepath.Join(t.TempDir(), "data", "user", "0", "dev.example.app.nsgotest")
	cacheDir := filepath.Join(container, "cache")
	dataDir := filepath.Join(container, "files")
	homeFallback := func() (string, error) { return "/sdcard", nil }

	cases := []struct {
		name string
		goos string
		env  map[string]string
		want string
	}{
		{
			name: "android prefers NSGO_CACHE_DIR parent",
			goos: "android",
			env:  map[string]string{"NSGO_CACHE_DIR": cacheDir, "NSGO_DATA_DIR": dataDir},
			want: container,
		},
		{
			name: "android cleans trailing slash on NSGO_CACHE_DIR",
			goos: "android",
			env:  map[string]string{"NSGO_CACHE_DIR": cacheDir + string(filepath.Separator)},
			want: container,
		},
		{
			name: "android ignores HOME when NSGO_CACHE_DIR is set",
			goos: "android",
			env:  map[string]string{"HOME": "/", "NSGO_CACHE_DIR": cacheDir},
			want: container,
		},
		{
			name: "android falls back to NSGO_DATA_DIR parent",
			goos: "android",
			env:  map[string]string{"NSGO_DATA_DIR": dataDir},
			want: container,
		},
		{
			name: "android falls back to UserHomeDir without runtime dirs",
			goos: "android",
			env:  map[string]string{},
			want: "/sdcard",
		},
		{
			name: "ios uses UserHomeDir even when NSGO_CACHE_DIR is set",
			goos: "ios",
			env:  map[string]string{"NSGO_CACHE_DIR": cacheDir},
			want: "/sdcard",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := screenshotFileRootFor(tc.goos, func(k string) string { return tc.env[k] }, homeFallback)
			if err != nil {
				t.Fatalf("screenshotFileRootFor: %v", err)
			}
			if got != tc.want {
				t.Fatalf("root = %q, want %q", got, tc.want)
			}
		})
	}

	// Writing a large screenshot under Android's container root puts it under cache/nsgo-screenshots and returns the relative slash path for adb exec-out run-as.
	png := bytes.Repeat([]byte("\x89PNG\r\n\x1a\n0123456789abcdef"), 10000)
	rel, err := writeScreenshotFileAt(container, "cache/nsgo-screenshots", png)
	if err != nil {
		t.Fatalf("writeScreenshotFileAt: %v", err)
	}
	if !strings.HasPrefix(rel, "cache/nsgo-screenshots/shot-") || filepath.IsAbs(rel) {
		t.Fatalf("rel = %q, want relative path under cache/nsgo-screenshots/", rel)
	}
	if got, err := os.ReadFile(filepath.Join(container, filepath.FromSlash(rel))); err != nil || !bytes.Equal(got, png) {
		t.Fatalf("saved file mismatch: len=%d err=%v, want %d bytes", len(got), err, len(png))
	}

	// An unwritable target returns an error so App.Screenshot falls back to logcat chunks.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := writeScreenshotFileAt(blocker, "cache/nsgo-screenshots", png); err == nil {
		t.Fatal("writeScreenshotFileAt succeeded over a regular file blocker")
	}
	wantErr := errors.New("no home")
	if _, err := screenshotFileRootFor("ios", func(string) string { return "" }, func() (string, error) { return "", wantErr }); !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
}
