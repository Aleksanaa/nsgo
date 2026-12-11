package linux

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestWriteFontCacheFileInAtomicAndSelfHealing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	data := bytes.Repeat([]byte("OTTO-font-data-payload-0123456789"), 256)

	if _, err := writeFontCacheFileIn(dir, nil); err == nil {
		t.Fatal("writeFontCacheFileIn(empty) = nil, want error")
	}

	// Plant a truncated file at the final content-addressed path.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	target := fontCachePath(dir, data)
	if err := os.WriteFile(target, data[:16], 0o644); err != nil {
		t.Fatal(err)
	}

	gotPath, err := writeFontCacheFileIn(dir, data)
	if err != nil {
		t.Fatalf("writeFontCacheFileIn over truncated file: %v", err)
	}
	if gotPath != target {
		t.Fatalf("path = %q, want %q", gotPath, target)
	}
	gotData, err := os.ReadFile(gotPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotData, data) {
		t.Fatalf("cached file bytes len=%d do not match input len=%d", len(gotData), len(data))
	}

	// Plant a same-length corrupted file at the final path and verify digest/content mismatch is healed.
	corrupt := append([]byte(nil), data...)
	corrupt[len(corrupt)/2] ^= 0xff
	if err := os.WriteFile(target, corrupt, 0o644); err != nil {
		t.Fatal(err)
	}
	gotPath, err = writeFontCacheFileIn(dir, data)
	if err != nil {
		t.Fatalf("writeFontCacheFileIn over corrupted file: %v", err)
	}
	gotData, err = os.ReadFile(gotPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotData, data) {
		t.Fatal("same-length corrupted cache file was not replaced")
	}

	// Ensure no stray temporary files remain.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("leftover temp file %q in %q", e.Name(), dir)
		}
	}
}

func TestWriteFontCacheFileInCleansUpTempOnError(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	data := []byte("fake-font-bytes-for-error-test")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Make the target path a non-empty directory so os.Rename fails.
	target := fontCachePath(dir, data)
	if err := os.MkdirAll(filepath.Join(target, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := writeFontCacheFileIn(dir, data); err == nil {
		t.Fatal("writeFontCacheFileIn over directory target = nil, want error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("leftover temp file %q after failed rename", e.Name())
		}
	}
}

func TestWriteFontCacheFileInConcurrent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fonts")
	data := bytes.Repeat([]byte("concurrent-font-cache-bytes-"), 512)
	target := fontCachePath(dir, data)

	const workers = 16
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, workers*4)

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for range 4 {
				p, err := writeFontCacheFileIn(dir, data)
				if err != nil {
					errs <- err
					return
				}
				if p != target {
					errs <- os.ErrInvalid
					return
				}
				got, err := os.ReadFile(p)
				if err != nil {
					errs <- err
					return
				}
				if !bytes.Equal(got, data) {
					errs <- os.ErrInvalid
					return
				}
			}
		}()
	}

	// Concurrent reader verifying the target path never contains partial bytes once visible.
	stopReaders := make(chan struct{})
	var readerWG sync.WaitGroup
	readerWG.Add(1)
	go func() {
		defer readerWG.Done()
		<-start
		for {
			select {
			case <-stopReaders:
				return
			default:
				got, err := os.ReadFile(target)
				if err == nil && !bytes.Equal(got, data) {
					errs <- os.ErrInvalid
					return
				}
			}
		}
	}()

	close(start)
	wg.Wait()
	close(stopReaders)
	readerWG.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent writeFontCacheFileIn failed: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("leftover temp file %q after concurrent writes", e.Name())
		}
	}
}
