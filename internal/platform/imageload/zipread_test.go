package imageload

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenZipIndexAndEntry(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.apk")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	zw.SetComment("apk-comment")

	// Stored entry
	h1 := &zip.FileHeader{Name: "assets/plain.txt", Method: zip.Store}
	w1, err := zw.CreateHeader(h1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w1.Write([]byte("hello stored")); err != nil {
		t.Fatal(err)
	}

	// Deflated entry
	h2 := &zip.FileHeader{Name: "assets/nsgo_asset_packs/pack1/data.bin", Method: zip.Deflate}
	w2, err := zw.CreateHeader(h2)
	if err != nil {
		t.Fatal(err)
	}
	big := bytes.Repeat([]byte("nsgo-deflate-payload-0123456789\n"), 200)
	if _, err := w2.Write(big); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	idx, err := OpenZipIndex(path)
	if err != nil {
		t.Fatalf("OpenZipIndex: %v", err)
	}
	defer idx.Close()

	rc, err := idx.Open("assets/plain.txt")
	if err != nil {
		t.Fatalf("Open stored: %v", err)
	}
	got1, err := io.ReadAll(rc)
	rc.Close()
	if err != nil || string(got1) != "hello stored" {
		t.Fatalf("stored = %q, %v", got1, err)
	}

	rc2, err := OpenZipEntry(path, "assets/nsgo_asset_packs/pack1/data.bin")
	if err != nil {
		t.Fatalf("OpenZipEntry deflate: %v", err)
	}
	got2, err := io.ReadAll(rc2)
	rc2.Close()
	if err != nil || !bytes.Equal(got2, big) {
		t.Fatalf("deflate mismatch: len=%d err=%v", len(got2), err)
	}

	if _, err := idx.Open("assets/missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing entry err = %v, want fs.ErrNotExist", err)
	}
}
