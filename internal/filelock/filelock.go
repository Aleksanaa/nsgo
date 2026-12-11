// Package filelock provides cross-process advisory file locks and atomic
// durable file replacement shared by internal/engine and cmd/nsgo.
package filelock

import (
	"errors"
	"io/fs"
	"os"
)

// WithLock opens or creates path with mode 0600, takes an exclusive
// cross-process advisory lock on it, runs fn, and releases the lock.
// On targets without OS file locking (such as js/wasm), fn runs directly.
func WithLock(path string, fn func() error) error {
	if !supported {
		return fn()
	}
	f, err := openLockFile(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := Lock(f); err != nil {
		return err
	}
	defer func() { _ = Unlock(f) }()
	return fn()
}

// WithLockIfWritable takes the exclusive lock at path when its parent
// directory exists and is writable. When the parent directory is missing or
// read-only, fn runs without creating the lock file so read-only loads succeed.
// On targets without OS file locking (such as js/wasm), fn runs directly.
func WithLockIfWritable(path string, fn func() error) error {
	if !supported {
		return fn()
	}
	f, err := openLockFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || isReadOnlyErr(err) {
			return fn()
		}
		return err
	}
	defer f.Close()
	if err := Lock(f); err != nil {
		return err
	}
	defer func() { _ = Unlock(f) }()
	return fn()
}

func openLockFile(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	tightenFile(f)
	return f, nil
}
