//go:build unix

package updatedownload

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// prepareStagingDir creates dir (or a fresh unique 0700 temp directory when
// dir is empty) and verifies on Unix that it is a non-symlink directory owned
// by the current effective UID, rejecting group/world-writable directories and
// tightening any remaining group/world read or execute bits to 0700.
func prepareStagingDir(dir string) (path string, createdTemp bool, err error) {
	if dir == "" {
		d, err := os.MkdirTemp("", "nsgo-updater-*")
		if err != nil {
			return "", false, fmt.Errorf("updater: create download directory: %w", err)
		}
		dir = d
		createdTemp = true
	} else {
		if info, statErr := os.Lstat(dir); statErr == nil {
			if err := verifyAndTightenStagingDir(dir, info); err != nil {
				return "", false, err
			}
			return dir, false, nil
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return "", false, fmt.Errorf("updater: stat download directory: %w", statErr)
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", false, fmt.Errorf("updater: create download directory: %w", err)
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		if createdTemp {
			_ = os.RemoveAll(dir)
		}
		return "", false, fmt.Errorf("updater: stat download directory: %w", err)
	}
	if err := verifyAndTightenStagingDir(dir, info); err != nil {
		if createdTemp {
			_ = os.RemoveAll(dir)
		}
		return "", false, err
	}
	return dir, createdTemp, nil
}

func verifyAndTightenStagingDir(dir string, info os.FileInfo) error {
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("updater: download directory is not a regular directory")
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("updater: cannot verify download directory ownership")
	}
	if st.Uid != uint32(os.Geteuid()) {
		return errors.New("updater: download directory is not owned by the current user")
	}
	perm := info.Mode().Perm()
	if perm&0o022 != 0 {
		return errors.New("updater: download directory is writable by group or others")
	}
	if perm&0o077 != 0 {
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("updater: tighten download directory permissions: %w", err)
		}
		info2, err := os.Lstat(dir)
		if err != nil {
			return fmt.Errorf("updater: stat download directory: %w", err)
		}
		if info2.Mode()&os.ModeSymlink != 0 || !info2.IsDir() || info2.Mode().Perm()&0o077 != 0 {
			return errors.New("updater: download directory permissions are too permissive")
		}
	}
	return nil
}
