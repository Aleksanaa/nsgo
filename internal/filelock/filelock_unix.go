//go:build darwin || linux || freebsd || netbsd || openbsd || dragonfly

package filelock

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"syscall"
)

const supported = true

// Lock takes f's exclusive lock, blocking until it is available. The system
// drops the lock when its process ends, however it ends.
func Lock(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		runtime.KeepAlive(f)
		if err == nil {
			return nil
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		return err
	}
}

// TryLock takes f's exclusive lock without waiting, reporting false when
// another open file holds it. The system drops the lock when its process ends,
// however it ends.
func TryLock(f *os.File) (bool, error) {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		runtime.KeepAlive(f)
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, syscall.EINTR):
			continue
		case errors.Is(err, syscall.EWOULDBLOCK):
			return false, nil
		}
		return false, err
	}
}

// Unlock releases f's lock.
func Unlock(f *os.File) error {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	runtime.KeepAlive(f)
	return err
}

// ChmodFile sets f's permissions to mode on Unix.
func ChmodFile(f *os.File, mode os.FileMode) error {
	return f.Chmod(mode)
}

// TightenDir strips group and other permission bits from dir on Unix without
// widening owner permissions (so read-only directories remain read-only).
func TightenDir(dir string) {
	if fi, err := os.Stat(dir); err == nil && fi.IsDir() && fi.Mode().Perm()&0o077 != 0 {
		_ = os.Chmod(dir, fi.Mode().Perm()&^0o077)
	}
}

func tightenFile(f *os.File) {
	if fi, err := f.Stat(); err == nil && fi.Mode().Perm()&0o077 != 0 {
		_ = f.Chmod(0o600)
	}
}

// ReplaceFile atomically replaces dst with src.
func ReplaceFile(src, dst string) error {
	return os.Rename(src, dst)
}

// SyncDir flushes directory metadata for dir on Unix so renames are durable.
func SyncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	err = d.Sync()
	if cerr := d.Close(); err == nil {
		err = cerr
	}
	if errors.Is(err, syscall.EINVAL) || errors.Is(err, syscall.ENOSYS) || errors.Is(err, syscall.ENOTSUP) || errors.Is(err, syscall.EROFS) {
		return nil
	}
	return err
}

func isReadOnlyErr(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EROFS)
}
