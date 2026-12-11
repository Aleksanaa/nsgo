package harmonyos

import (
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPickedFolderReadsThroughTheHost(t *testing.T) {
	body := "hello folder"
	src := &folderSource{uri: "file://docs/tree/1", read: func(method, uri, name string) string {
		if uri != "file://docs/tree/1" {
			t.Fatalf("uri = %q", uri)
		}
		switch method + ":" + name {
		case "listdir:.":
			return `[{"n":"a.txt","d":false,"s":12},{"n":"sub","d":true,"s":0}]`
		case "listdir:sub":
			return `[{"n":"b.txt","d":false,"s":3}]`
		case "readfile:a.txt":
			return base64.StdEncoding.EncodeToString([]byte(body))
		case "readfile:sub/b.txt":
			return base64.StdEncoding.EncodeToString([]byte("xyz"))
		}
		t.Fatalf("unexpected %s %q", method, name)
		return ""
	}}
	fsys := driver.FolderFS(src, driver.FolderEntry{})

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name() != "a.txt" || entries[1].Name() != "sub" || !entries[1].IsDir() {
		t.Fatalf("entries = %+v", entries)
	}

	f, err := fsys.Open("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != body {
		t.Fatalf("a.txt = %q", got)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	info, err := fs.Stat(fsys, "sub")
	if err != nil || !info.IsDir() {
		t.Fatalf("stat sub = %v, %v", info, err)
	}
	r, err := fsys.Open("sub/b.txt")
	if err != nil {
		t.Fatal(err)
	}
	got, err = io.ReadAll(r)
	if err != nil || string(got) != "xyz" {
		t.Fatalf("sub/b.txt = %q, %v", got, err)
	}
}

func TestPickedFolderReportsReadAndListErrors(t *testing.T) {
	src := &folderSource{uri: "file://docs/tree/2", read: func(method, uri, name string) string {
		switch method + ":" + name {
		case "listdir:.":
			return `{"ok":true,"entries":[{"n":"empty.txt","d":false,"s":0},{"n":"empty-legacy.txt","d":false,"s":0},{"n":"ok.txt","d":false,"s":5},{"n":"song.flac","d":false,"s":41943040},{"n":"vanished.txt","d":false,"s":10},{"n":"denied.txt","d":false,"s":10},{"n":"unreadable","d":true,"s":0},{"n":"blank-list","d":true,"s":0}]}`
		case "listdir:unreadable":
			return `{"ok":false,"err":"permission denied","code":13900012}`
		case "listdir:blank-list":
			return ""
		case "readfile:empty.txt":
			return `{"ok":true,"data":""}`
		case "readfile:empty-legacy.txt":
			return ""
		case "readfile:ok.txt":
			return `{"ok":true,"data":"` + base64.StdEncoding.EncodeToString([]byte("hello")) + `"}`
		case "readfile:song.flac":
			// Legacy host returning "" on read failure for a 40 MiB file.
			return ""
		case "readfile:vanished.txt":
			return `{"ok":false,"err":"No such file or directory","code":13900002}`
		case "readfile:denied.txt":
			return `{"err":"Permission denied","code":13900012}`
		}
		t.Fatalf("unexpected %s %q", method, name)
		return ""
	}}
	fsys := driver.FolderFS(src, driver.FolderEntry{})

	// Successful envelope read and genuine empty files (both envelope and legacy).
	if data, err := fs.ReadFile(fsys, "ok.txt"); err != nil || string(data) != "hello" {
		t.Fatalf("ReadFile(ok.txt) = %q, %v; want hello, nil", data, err)
	}
	for _, name := range []string{"empty.txt", "empty-legacy.txt"} {
		data, err := fs.ReadFile(fsys, name)
		if err != nil || len(data) != 0 {
			t.Fatalf("ReadFile(%s) = %q, %v; want empty, nil", name, data, err)
		}
	}

	// Host read failures return errors from Open and ReadFile rather than empty data.
	if _, err := fsys.Open("song.flac"); err == nil {
		t.Fatal("Open(song.flac) = nil, want error for empty reply on 40 MiB file")
	}
	if _, err := fs.ReadFile(fsys, "song.flac"); err == nil {
		t.Fatal("ReadFile(song.flac) = nil, want error")
	}
	if _, err := fs.ReadFile(fsys, "vanished.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ReadFile(vanished.txt) err = %v, want fs.ErrNotExist", err)
	}
	if _, err := fsys.Open("denied.txt"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Open(denied.txt) err = %v, want fs.ErrPermission", err)
	}

	// Host list failures return errors from ReadDir rather than empty listings.
	if _, err := fs.ReadDir(fsys, "unreadable"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("ReadDir(unreadable) err = %v, want fs.ErrPermission", err)
	}
	if _, err := fs.ReadDir(fsys, "blank-list"); err == nil {
		t.Fatal("ReadDir(blank-list) err = nil, want error for empty response")
	}
}

func TestPickedFolderEnvelopeEdgeCases(t *testing.T) {
	src := &folderSource{uri: "file://docs/tree/3", read: func(method, uri, name string) string {
		switch method + ":" + name {
		case "listdir:.":
			return `{"ok":true,"entries":[` +
				`{"n":"emptydir","d":true,"s":0},` +
				`{"n":"bad-json-dir","d":true,"s":0},` +
				`{"n":"null-dir","d":true,"s":0},` +
				`{"n":"huge.flac","d":false,"s":41943040},` +
				`{"n":"bad-json.txt","d":false,"s":4},` +
				`{"n":"bad-b64.txt","d":false,"s":4},` +
				`{"n":"code-only.txt","d":false,"s":4},` +
				`{"n":"invalid.txt","d":false,"s":4},` +
				`{"n":"generic-fail.txt","d":false,"s":4}` +
				`]}`
		case "listdir:emptydir":
			return `{"ok":true,"entries":[]}`
		case "listdir:bad-json-dir":
			return `{"ok":true`
		case "listdir:null-dir":
			return `null`
		case "readfile:huge.flac":
			return `{"ok":false,"err":"file too large: 41943040 bytes exceeds 16777216 byte limit","code":13900024}`
		case "readfile:bad-json.txt":
			return `{"ok":true`
		case "readfile:bad-b64.txt":
			return `{"ok":true,"data":"not!base64!"}`
		case "readfile:code-only.txt":
			return `{"ok":false,"err":"","code":13900002}`
		case "readfile:invalid.txt":
			return `{"ok":false,"err":"invalid file size: -1","code":13900020}`
		case "readfile:generic-fail.txt":
			return `{"ok":false}`
		}
		t.Fatalf("unexpected %s %q", method, name)
		return ""
	}}
	fsys := driver.FolderFS(src, driver.FolderEntry{})

	// Genuine empty directory succeeds with zero entries.
	entries, err := fs.ReadDir(fsys, "emptydir")
	if err != nil || len(entries) != 0 {
		t.Fatalf("ReadDir(emptydir) = %v, %v; want [], nil", entries, err)
	}

	// Malformed listdir responses return *fs.PathError rather than an empty listing.
	for _, dir := range []string{"bad-json-dir", "null-dir"} {
		_, err := fs.ReadDir(fsys, dir)
		if pe, ok := errors.AsType[*fs.PathError](err); !ok || pe.Op != "readdir" || pe.Path != dir {
			t.Fatalf("ReadDir(%s) err = %v, want *fs.PathError(readdir, %s)", dir, err, dir)
		}
	}

	// Oversized file refusal surfaces as *fs.PathError without misclassifying as ErrNotExist/ErrPermission.
	_, err = fs.ReadFile(fsys, "huge.flac")
	if pe, ok := errors.AsType[*fs.PathError](err); !ok || pe.Op != "open" || pe.Path != "huge.flac" {
		t.Fatalf("ReadFile(huge.flac) err = %v, want *fs.PathError(open, huge.flac)", err)
	}
	if !strings.Contains(err.Error(), "file too large") {
		t.Fatalf("ReadFile(huge.flac) err = %v, want file too large message", err)
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
		t.Fatalf("ReadFile(huge.flac) err = %v, must not match ErrNotExist or ErrPermission", err)
	}

	// Malformed and generic error readfile responses return errors.
	for _, name := range []string{"bad-json.txt", "bad-b64.txt", "generic-fail.txt"} {
		if _, err := fs.ReadFile(fsys, name); err == nil {
			t.Fatalf("ReadFile(%s) = nil, want error", name)
		}
	}

	// Code-only ENOENT and EINVAL envelopes map to standard fs sentinels.
	if _, err := fsys.Open("code-only.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Open(code-only.txt) err = %v, want fs.ErrNotExist", err)
	}
	if _, err := fsys.Open("invalid.txt"); !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("Open(invalid.txt) err = %v, want fs.ErrInvalid", err)
	}
}

func TestPickedFolderRootListFailure(t *testing.T) {
	src := &folderSource{uri: "file://docs/tree/revoked", read: func(method, uri, name string) string {
		if method == "listdir" && name == "." {
			return `{"ok":false,"err":"Permission verification failed","code":201}`
		}
		t.Fatalf("unexpected %s %q", method, name)
		return ""
	}}
	fsys := driver.FolderFS(src, driver.FolderEntry{})

	if _, err := fs.ReadDir(fsys, "."); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("ReadDir(.) err = %v, want fs.ErrPermission", err)
	}
	if _, err := fs.Stat(fsys, "song.flac"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Stat(song.flac) err = %v, want fs.ErrPermission", err)
	}
	if _, err := fsys.Open("song.flac"); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("Open(song.flac) err = %v, want fs.ErrPermission", err)
	}
}
