//go:build !darwin && !linux && !freebsd && !netbsd && !openbsd && !dragonfly && !windows

package filelock

import "os"

const supported = false

// Lock takes no lock where the system offers none.
func Lock(*os.File) error { return nil }

// TryLock takes no lock where the system offers none.
func TryLock(*os.File) (bool, error) { return true, nil }

// Unlock does nothing, as Lock and TryLock took no lock.
func Unlock(*os.File) error { return nil }

// ChmodFile is a no-op on targets without POSIX chmod support (such as js/wasm).
func ChmodFile(*os.File, os.FileMode) error { return nil }

// TightenDir is a no-op on targets without POSIX chmod support.
func TightenDir(string) {}

func tightenFile(*os.File) {}

// ReplaceFile atomically replaces dst with src.
func ReplaceFile(src, dst string) error { return os.Rename(src, dst) }

// SyncDir is a no-op on targets without directory fsync support.
func SyncDir(string) error { return nil }

func isReadOnlyErr(error) bool { return false }
