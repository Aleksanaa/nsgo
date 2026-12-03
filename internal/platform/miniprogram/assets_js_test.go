//go:build js && wasm

package miniprogram

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"syscall/js"
	"testing"
	"time"
)

// standInFiles is a FileSystemManager over files, answering readFile asynchronously as hosts do; fail answers every read with that errMsg instead.
type standInFiles struct {
	files map[string][]byte
	fail  map[string]any
	// asked are the paths read, in order, and opts their options.
	asked []string
	opts  []js.Value
	funcs []js.Func
}

func (f *standInFiles) api(t *testing.T) js.Value {
	t.Helper()
	readFile := js.FuncOf(func(_ js.Value, args []js.Value) any {
		o := args[0]
		name := o.Get("filePath").String()
		f.asked = append(f.asked, name)
		f.opts = append(f.opts, o)
		var answer func()
		if data, ok := f.files[name]; ok && f.fail == nil {
			buf := js.Global().Get("Uint8Array").New(len(data))
			js.CopyBytesToJS(buf, data)
			answer = func() { o.Call("success", map[string]any{"data": buf.Get("buffer")}) }
		} else {
			res := f.fail
			if res == nil {
				res = map[string]any{"errMsg": "readFile:fail no such file or directory, open " + name}
			}
			answer = func() { o.Call("fail", res) }
		}
		var later js.Func
		later = js.FuncOf(func(js.Value, []js.Value) any { later.Release(); answer(); return nil })
		js.Global().Call("setTimeout", later, 0)
		return nil
	})
	fsm := js.Global().Get("Object").New()
	fsm.Set("readFile", readFile)
	getFSM := js.FuncOf(func(js.Value, []js.Value) any { return fsm })
	f.funcs = append(f.funcs, readFile, getFSM)
	t.Cleanup(func() {
		for _, fn := range f.funcs {
			fn.Release()
		}
	})
	api := js.Global().Get("Object").New()
	api.Set("getFileSystemManager", getFSM)
	return api
}

func TestAssetReaderReadsPackageResources(t *testing.T) {
	files := &standInFiles{files: map[string][]byte{
		"/resources/data/x.yaml": []byte("hp: 3\n"),
		"resources/only-relative.bin": {0, 1, 2, 255},
	}}
	r := newAssetReader(files.api(t), packageResourceRoots...)
	data, err := r.read(context.Background(), "data/x.yaml")
	if err != nil || string(data) != "hp: 3\n" {
		t.Fatalf("read = %q, %v", data, err)
	}
	if !slices.Equal(files.asked, []string{"/resources/data/x.yaml"}) {
		t.Errorf("asked %q, want the absolute resources path alone", files.asked)
	}
	if enc := files.opts[0].Get("encoding"); !enc.IsUndefined() {
		t.Errorf("readFile got encoding %v, want none so the data is an ArrayBuffer", enc)
	}
	files.asked = nil
	data, err = r.read(context.Background(), "only-relative.bin")
	if err != nil || !slices.Equal(data, []byte{0, 1, 2, 255}) {
		t.Fatalf("read = %v, %v", data, err)
	}
	if !slices.Equal(files.asked, []string{"/resources/only-relative.bin", "resources/only-relative.bin"}) {
		t.Errorf("asked %q", files.asked)
	}
}

func TestAssetReaderMoreRoots(t *testing.T) {
	files := &standInFiles{files: map[string][]byte{
		"/subpackages/level1/resources/level1/map.tmx": []byte("<map/>"),
	}}
	r := newAssetReader(files.api(t), "/resources/", "/subpackages/level1/resources/")
	data, err := r.read(context.Background(), "level1/map.tmx")
	if err != nil || string(data) != "<map/>" {
		t.Fatalf("read = %q, %v", data, err)
	}
}

func TestAssetReaderMissingIsNotExist(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail map[string]any
	}{
		{"message", nil},
		{"errno", map[string]any{"errMsg": "readFile:fail", "errno": readFileErrnoNotFound}},
		{"alipay", map[string]any{"errMsg": "文件不存在 file not exist"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := &standInFiles{fail: tc.fail}
			r := newAssetReader(files.api(t), packageResourceRoots...)
			_, err := r.read(context.Background(), "missing.png")
			if !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("err = %v, want fs.ErrNotExist", err)
			}
			if len(files.asked) != len(packageResourceRoots) {
				t.Errorf("asked %q, want every root", files.asked)
			}
		})
	}
}

func TestAssetReaderOtherFailureStops(t *testing.T) {
	files := &standInFiles{fail: map[string]any{"errMsg": "readFile:fail permission denied"}}
	r := newAssetReader(files.api(t), packageResourceRoots...)
	_, err := r.read(context.Background(), "secret.bin")
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want a failure other than not-exist", err)
	}
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Path != "/resources/secret.bin" || pe.Err.Error() != "readFile:fail permission denied" {
		t.Errorf("err = %#v", err)
	}
	if len(files.asked) != 1 {
		t.Errorf("asked %q, want the first root alone", files.asked)
	}
}

func TestAssetReaderCancelled(t *testing.T) {
	files := &standInFiles{files: map[string][]byte{"/resources/a": []byte("a")}}
	r := newAssetReader(files.api(t), packageResourceRoots...)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.read(ctx, "a"); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	// The host's late answer lands in the buffered channel without blocking.
	time.Sleep(10 * time.Millisecond)
}

func TestAssetReaderWithoutReadFile(t *testing.T) {
	api := js.Global().Get("Object").New()
	getFSM := js.FuncOf(func(js.Value, []js.Value) any { return js.Global().Get("Object").New() })
	defer getFSM.Release()
	api.Set("getFileSystemManager", getFSM)
	_, err := newAssetReader(api, packageResourceRoots...).read(context.Background(), "a")
	if !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("err = %v, want errors.ErrUnsupported", err)
	}
}
