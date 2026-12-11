package filelock

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestTryLockContentionAndWithLock(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("js/wasm has no OS file locks")
	}
	dir := t.TempDir()
	lockPath := filepath.Join(dir, "test.lock")

	f1, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f1.Close()

	locked, err := TryLock(f1)
	if err != nil || !locked {
		t.Fatalf("first TryLock = (%v, %v), want (true, nil)", locked, err)
	}

	f2, err := os.OpenFile(lockPath, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f2.Close()

	locked2, err := TryLock(f2)
	if err != nil || locked2 {
		t.Fatalf("contended TryLock = (%v, %v), want (false, nil)", locked2, err)
	}

	if err := Unlock(f1); err != nil {
		t.Fatalf("Unlock: %v", err)
	}

	ran := false
	if err := WithLock(lockPath, func() error {
		ran = true
		return nil
	}); err != nil || !ran {
		t.Fatalf("WithLock = (%v, ran=%v), want (nil, true)", err, ran)
	}
}

func TestWithLockIfWritableMissingDir(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist", "test.lock")
	ran := false
	if err := WithLockIfWritable(missing, func() error {
		ran = true
		return nil
	}); err != nil || !ran {
		t.Fatalf("WithLockIfWritable missing dir = (%v, ran=%v), want (nil, true)", err, ran)
	}
	if _, err := os.Stat(filepath.Dir(missing)); !os.IsNotExist(err) {
		t.Fatalf("WithLockIfWritable created missing parent dir: %v", err)
	}
}

func TestTightenDirPreservesReadOnly(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "js" {
		t.Skip("POSIX directory permissions are Unix-only")
	}
	dir := filepath.Join(t.TempDir(), "loose")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	TightenDir(dir)
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o700 {
		t.Fatalf("TightenDir(0755) mode = %#o, want 0700", got)
	}

	ro := filepath.Join(t.TempDir(), "readonly")
	if err := os.Mkdir(ro, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ro, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o700) })
	TightenDir(ro)
	fi, err = os.Stat(ro)
	if err != nil {
		t.Fatal(err)
	}
	if got := fi.Mode().Perm(); got != 0o500 {
		t.Fatalf("TightenDir(0555) mode = %#o, want 0500", got)
	}
}

func TestReplaceFileAndSyncDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	dst := filepath.Join(dir, "dst")
	if err := os.WriteFile(dst, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceFile(src, dst); err != nil {
		t.Fatalf("ReplaceFile: %v", err)
	}
	if err := SyncDir(dir); err != nil {
		t.Fatalf("SyncDir: %v", err)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "new" {
		t.Fatalf("dst = %q, %v; want new", got, err)
	}
}
