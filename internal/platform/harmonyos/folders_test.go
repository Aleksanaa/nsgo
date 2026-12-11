package harmonyos

import (
	"encoding/base64"
	"errors"
	"io"
	"io/fs"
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
