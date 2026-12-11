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

func TestDiscardCommittedStagedPreservesPartialFilesForResume(t *testing.T) {
	cacheRoot := t.TempDir()
	root := core.NewRoot(core.RootOptions{CacheDir: cacheRoot})
	defer root.Dispose()
	tree := core.NewTree(root, nil)
	tree.SetEnvironment(core.Environment{OS: core.OSLinux})

	dir := filepath.Join(cacheRoot, stagingDir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	committed := filepath.Join(dir, "nsgo-update-old.AppImage")
	part := filepath.Join(dir, ".nsgo-update-abc.part")
	meta := filepath.Join(dir, ".nsgo-update-abc.meta")
	for _, p := range []string{committed, part, meta} {
		if err := os.WriteFile(p, []byte("data"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	discardCommittedStaged(root)
	if _, err := os.Stat(committed); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("committed package %q was not removed: %v", committed, err)
	}
	for _, p := range []string{part, meta} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("resumable file %q was removed by discardCommittedStaged: %v", p, err)
		}
	}

	discardStaged(root)
	if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("staging dir %q stayed after discardStaged: %v", dir, err)
	}
}
