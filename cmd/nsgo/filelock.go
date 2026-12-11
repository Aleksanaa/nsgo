package main

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/nsgo/internal/filelock"
)

// tryLockFile takes f's exclusive lock without waiting, reporting false when another open file holds it. The system drops the lock when its process ends, however it ends.
func tryLockFile(f *os.File) (bool, error) {
	return filelock.TryLock(f)
}

// unlockFile releases f's lock.
func unlockFile(f *os.File) error {
	return filelock.Unlock(f)
}

// withFileLock acquires an exclusive cross-process lock at lockPath, honoring
// ctx cancellation while waiting, and runs fn while holding it.
func withFileLock(ctx context.Context, lockPath string, fn func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return err
	}
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	for {
		held, err := tryLockFile(lock)
		if err != nil {
			return err
		}
		if held {
			break
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	defer unlockFile(lock)
	if err := ctx.Err(); err != nil {
		return err
	}
	return fn()
}
