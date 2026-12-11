package filelock

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const supported = true

// LockFileEx and UnlockFileEx are reached through syscall rather than
// golang.org/x/sys/windows, which imports net and would link it into every
// offline app on Windows.
var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = kernel32.NewProc("LockFileEx")
	procUnlockFileEx = kernel32.NewProc("UnlockFileEx")
)

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
	errorAccessDenied       = syscall.Errno(5)
	errorWriteProtect       = syscall.Errno(19)
	errorSharingViolation   = syscall.Errno(32)
	errorLockViolation      = syscall.Errno(33)
)

// fileLockRange is the byte locked: one past 4 GiB, far beyond what the file
// holds, as Windows' locks keep other processes from reading the bytes they cover.
func fileLockRange() *syscall.Overlapped {
	return &syscall.Overlapped{OffsetHigh: 1}
}

// Lock takes f's exclusive lock, blocking until it is available. The system
// drops the lock when its process ends, however it ends.
func Lock(f *os.File) error {
	ov := fileLockRange()
	r, _, err := procLockFileEx.Call(f.Fd(), lockfileExclusiveLock, 0, 1, 0, uintptr(unsafe.Pointer(ov)))
	runtime.KeepAlive(f)
	if r != 0 {
		return nil
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return syscall.EINVAL
	}
	return err
}

// TryLock takes f's exclusive lock without waiting, reporting false when
// another open file holds it. The system drops the lock when its process ends,
// however it ends.
func TryLock(f *os.File) (bool, error) {
	ov := fileLockRange()
	r, _, err := procLockFileEx.Call(f.Fd(), lockfileExclusiveLock|lockfileFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(ov)))
	runtime.KeepAlive(f)
	if r != 0 {
		return true, nil
	}
	if errors.Is(err, errorLockViolation) {
		return false, nil
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return false, syscall.EINVAL
	}
	return false, err
}

// Unlock releases f's lock.
func Unlock(f *os.File) error {
	ov := fileLockRange()
	r, _, err := procUnlockFileEx.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(ov)))
	runtime.KeepAlive(f)
	if r != 0 {
		return nil
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		return syscall.EINVAL
	}
	return err
}

// ChmodFile is a no-op on Windows, where POSIX file permission bits do not
// govern per-user directory ACLs.
func ChmodFile(*os.File, os.FileMode) error { return nil }

// TightenDir is a no-op on Windows.
func TightenDir(string) {}

func tightenFile(*os.File) {}

// ReplaceFile atomically replaces dst with src via MoveFileExW (os.Rename),
// retrying briefly when a transient Windows sharing or access violation
// (for example from a filesystem filter or antivirus scanner) interferes.
func ReplaceFile(src, dst string) error {
	backoff := 10 * time.Millisecond
	var err error
	for attempt := range 5 {
		err = os.Rename(src, dst)
		if err == nil {
			return nil
		}
		if !errors.Is(err, errorSharingViolation) && !errors.Is(err, errorAccessDenied) {
			return err
		}
		if attempt == 4 {
			return err
		}
		time.Sleep(backoff)
		backoff *= 2
	}
	return err
}

// SyncDir is a no-op on Windows, where directory handles cannot be synced via
// FlushFileBuffers in Go's os package.
func SyncDir(string) error { return nil }

func isReadOnlyErr(err error) bool {
	return errors.Is(err, fs.ErrPermission) || errors.Is(err, errorWriteProtect)
}
