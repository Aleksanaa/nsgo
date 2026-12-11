package main

import (
	"os"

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
