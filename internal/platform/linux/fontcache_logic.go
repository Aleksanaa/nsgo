package linux

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fontCachePath returns the content-addressed font cache path for data under dir.
func fontCachePath(dir string, data []byte) string {
	sum := driver.Sum256(data)
	return filepath.Join(dir, hex.EncodeToString(sum[:12])+".font")
}

// fontCacheFileMatches reports whether path exists as a regular file whose
// contents match data byte-for-byte.
func fontCacheFileMatches(path string, data []byte) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(data)) {
		return false
	}
	existing, err := os.ReadFile(path)
	return err == nil && bytes.Equal(existing, data)
}

// writeFontCacheFileIn atomically writes data to its content-addressed file in
// dir using a unique temporary file and rename, replacing any existing file
// whose length or contents do not match data.
func writeFontCacheFileIn(dir string, data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("linux: empty font data")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	file := fontCachePath(dir, data)
	if fontCacheFileMatches(file, data) {
		return file, nil
	}
	tmp, err := os.CreateTemp(dir, ".font-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	keep := false
	defer func() {
		if !keep {
			os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, file); err != nil {
		if fontCacheFileMatches(file, data) {
			return file, nil
		}
		return "", err
	}
	keep = true
	return file, nil
}
