//go:build !nsgo_steam

package updater

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestEmptyCacheDirNeverUsesPredictableTmpStagingDir(t *testing.T) {
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)

	root := core.NewRoot(core.RootOptions{CacheDir: ""})
	defer root.Dispose()
	tree := core.NewTree(root, nil)
	tree.SetEnvironment(core.Environment{OS: core.OSLinux})

	predictable := filepath.Join(tmpRoot, stagingDir)

	dir1, isTemp1, err := prepareStaging(root)
	if err != nil {
		t.Fatal(err)
	}
	dir2, isTemp2, err := prepareStaging(root)
	if err != nil {
		t.Fatal(err)
	}
	for i, d := range []struct {
		path   string
		isTemp bool
	}{{dir1, isTemp1}, {dir2, isTemp2}} {
		if !d.isTemp {
			t.Fatalf("run %d isTemp = false, want true", i)
		}
		if d.path == predictable || d.path == tmpRoot {
			t.Fatalf("run %d used predictable staging directory %q", i, d.path)
		}
		if !strings.HasPrefix(filepath.Base(d.path), "nsgo-updater-") {
			t.Fatalf("run %d staging directory %q lacks nsgo-updater- prefix", i, d.path)
		}
		if runtime.GOOS != "windows" {
			info, err := os.Lstat(d.path)
			if err != nil || info.Mode().Perm() != 0o700 {
				t.Fatalf("run %d staging dir mode = %o, err=%v; want 0700", i, info.Mode().Perm(), err)
			}
		}
	}
	if dir1 == dir2 {
		t.Fatalf("empty CacheDir reused staging directory %q", dir1)
	}

	// discardStaged cleans up all remembered temp staging directories.
	discardStaged(root)
	for _, d := range []string{dir1, dir2} {
		if _, err := os.Stat(d); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("temp staging directory %q stayed after discardStaged: %v", d, err)
		}
	}

	// When CacheDir is configured, prepareStaging uses CacheDir/nsgo.updater.
	cacheRoot := t.TempDir()
	cached := core.NewRoot(core.RootOptions{CacheDir: cacheRoot})
	defer cached.Dispose()
	dir3, isTemp3, err := prepareStaging(cached)
	if err != nil {
		t.Fatal(err)
	}
	if isTemp3 || dir3 != filepath.Join(cacheRoot, stagingDir) {
		t.Fatalf("configured CacheDir staging = %q (isTemp=%v), want %q", dir3, isTemp3, filepath.Join(cacheRoot, stagingDir))
	}
}
