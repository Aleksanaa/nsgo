package driver

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseAssetURIAndValidAssetPath(t *testing.T) {
	for uri, want := range map[string]string{
		"asset:maps/level.bin":      "maps/level.bin",
		"asset:/data/file%20a.txt":  "data/file a.txt",
		"ASSET:/data/en.json?v=1#x": "data/en.json",
		"asset:data/literal%25.txt": "data/literal%.txt",
		"asset:logo@2x.png":         "logo@2x.png",
	} {
		got, err := ParseAssetURI(uri)
		if err != nil || got != want {
			t.Errorf("ParseAssetURI(%q) = %q, %v; want %q, nil", uri, got, err, want)
		}
		if !ValidAssetPath(got) {
			t.Errorf("ValidAssetPath(%q) = false, want true", got)
		}
	}

	for _, bad := range []string{
		"", "asset:", "asset:/", "asset:.", "asset:/.",
		"file:/data.txt", "asset://host/data.txt", "asset:///data.txt",
		"asset:../secret", "asset:/../../secret", "asset:sub/../../secret",
		"asset:/maps/%2e%2e/data.txt", "asset:maps/%2e%2e/data.txt",
		"asset:maps//data.txt", `asset:..\secret`, "asset:C:%5Cdata.txt",
		"asset:C:/Windows/win.ini", "asset:folder/%00name", "asset:folder/%xx",
		"ASSET:../secret",
	} {
		if got, err := ParseAssetURI(bad); err == nil {
			t.Errorf("ParseAssetURI(%q) = %q, nil; want error", bad, got)
		}
	}

	for _, badPath := range []string{
		"", ".", "..", "../secret", "/etc/passwd", "a/../b", "a/./b",
		"a//b", "a/", `..\secret`, "C:foo", "a\x00b",
	} {
		if ValidAssetPath(badPath) {
			t.Errorf("ValidAssetPath(%q) = true, want false", badPath)
		}
	}
}

func TestReadAssetFileAndResolveAssetPathConfinement(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no local filesystem on js")
	}
	base := t.TempDir()
	root := filepath.Join(base, "resources")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "ok.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret"), []byte("parent-secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("outside-secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ReadAssetFile(context.Background(), root, "ok.txt")
	if err != nil || string(got) != "ok" {
		t.Fatalf("ReadAssetFile(ok.txt) = %q, %v; want ok", got, err)
	}
	if _, err := ReadAssetFile(context.Background(), root, "missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ReadAssetFile(missing.txt) = %v, want fs.ErrNotExist", err)
	}
	if _, err := ReadAssetFile(context.Background(), root, "sub"); err == nil {
		t.Fatal("ReadAssetFile(directory) succeeded, want error")
	}

	for _, bad := range []string{"../secret", "/etc/passwd", "sub/../../secret", `..\secret`} {
		if data, err := ReadAssetFile(context.Background(), root, bad); err == nil {
			t.Errorf("ReadAssetFile(%q) = %q, nil; want error", bad, data)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ReadAssetFile(ctx, root, "ok.txt"); !errors.Is(err, context.Canceled) {
		t.Fatalf("ReadAssetFile(cancelled) = %v, want context.Canceled", err)
	}

	inRootLink := filepath.Join(root, "inroot.txt")
	escapeLink := filepath.Join(root, "escape.txt")
	escapeDir := filepath.Join(root, "escape_dir")
	if err := os.Symlink("ok.txt", inRootLink); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, escapeDir); err != nil {
		t.Fatal(err)
	}

	if got, err := ReadAssetFile(context.Background(), root, "inroot.txt"); err != nil || string(got) != "ok" {
		t.Fatalf("ReadAssetFile(inroot.txt) = %q, %v; want ok", got, err)
	}
	for _, escape := range []string{"escape.txt", "escape_dir/secret.txt"} {
		if data, err := ReadAssetFile(context.Background(), root, escape); err == nil {
			t.Errorf("ReadAssetFile(%q) = %q, nil; want symlink escape error", escape, data)
		}
		if p, err := ResolveAssetPath(root, "asset:"+escape); err == nil {
			t.Errorf("ResolveAssetPath(asset:%s) = %q, nil; want symlink escape error", escape, p)
		}
	}
	if p, err := ResolveAssetPath(root, "asset:/ok.txt"); err != nil || p != filepath.Join(root, "ok.txt") {
		t.Fatalf("ResolveAssetPath(asset:/ok.txt) = %q, %v", p, err)
	}
	for _, badURI := range []string{"asset:../secret", "asset:/../../secret", "asset://host/ok.txt"} {
		if p, err := ResolveAssetPath(root, badURI); err == nil {
			t.Errorf("ResolveAssetPath(%q) = %q, nil; want error", badURI, p)
		}
	}
}
