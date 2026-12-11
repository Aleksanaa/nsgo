//go:build unix

package nativeext

import (
	"fmt"
	"os"
	"syscall"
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
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	ffi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !ffi.Mode().IsRegular() {
		_ = f.Close()
		return nil, fmt.Errorf("source path %s is not a regular file", path)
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
	if fi.Mode().Perm()&0o022 != 0 {
		return fmt.Errorf("staging directory %s must not be group- or world-writable (mode %04o)", path, fi.Mode().Perm())
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Geteuid() {
		return fmt.Errorf("staging directory %s is owned by uid %d, want %d", path, st.Uid, os.Geteuid())
	}
	return nil
}

func lockdownStagedEntry(dirPath, filePath string) error {
	if err := os.Chmod(filePath, 0o500); err != nil {
		return err
	}
	if err := os.Chmod(dirPath, 0o500); err != nil {
		return err
	}
	return nil
}
