//go:build windows

package nativeext

import (
	"fmt"
	"os"
)

func openSourceNoFollow(path string) (*os.File, error) {
	lfi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if lfi.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("source path %s is a symlink (rejected)", path)
	}
	if !lfi.Mode().IsRegular() {
		return nil, fmt.Errorf("source path %s is not a regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	ffi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !ffi.Mode().IsRegular() || !os.SameFile(lfi, ffi) {
		_ = f.Close()
		return nil, fmt.Errorf("source path %s changed during open", path)
	}
	return f, nil
}

func validateStagingDir(path string, fi os.FileInfo) error {
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("staging directory %s must not be a symlink", path)
	}
	if !fi.IsDir() {
		return fmt.Errorf("staging path %s is not a directory", path)
	}
	return nil
}

func lockdownStagedEntry(_, filePath string) error {
	// Clearing the write bit sets FILE_ATTRIBUTE_READONLY on Windows.
	return os.Chmod(filePath, 0o500)
}
