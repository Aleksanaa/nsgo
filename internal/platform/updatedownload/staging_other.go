//go:build !unix

package updatedownload

import (
	"errors"
	"fmt"
	"os"
)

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
			if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return "", false, errors.New("updater: download directory is not a regular directory")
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
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		if createdTemp {
			_ = os.RemoveAll(dir)
		}
		return "", false, errors.New("updater: download directory is not a regular directory")
	}
	return dir, createdTemp, nil
}
