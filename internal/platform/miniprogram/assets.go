//go:build js && wasm

package miniprogram

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"
	"syscall/js"
)

// assetReader reads the app's packaged files for core.Scope.ReadAsset through the host's FileSystemManager, asynchronously with readFile and no encoding, so the bytes arrive as an ArrayBuffer. It looks for a path under each root in turn and answers fs.ErrNotExist when none has it. Mini programs read from the package's resources/ folder alone, where the build copies them and where imageURL points asset: paths; a mini game, whose resources may be in subpackages, sets locate instead (minigame_assets.go).
type assetReader struct {
	// api is the platform's APIs, with WeChat's names (nsgoMP.api).
	api js.Value
	// roots are the package folders to look in, in order, each ending in "/".
	roots []string
	// locate, when set, gives the roots for one path in place of roots, after loading what holds it, or the error that kept it from loading.
	locate func(ctx context.Context, p string) ([]string, error)
}

// packageResourceRoots are where a mini program's build puts resources/: both spellings, as hosts differ on whether a package path is read with a leading slash, the way readResource reads fonts.
var packageResourceRoots = []string{"/resources/", "resources/"}

func newAssetReader(api js.Value, roots ...string) *assetReader {
	return &assetReader{api: api, roots: roots}
}

// read answers engine.Options.ReadAsset: the bytes of p, a slash-separated path core has already validated, or an error. It asks every root whatever the earlier ones answered, as fonts' readResource does, because a host that refuses one spelling of a package path may report it as some other failure; the error is fs.ErrNotExist only when every root reported a missing file, and otherwise the first other failure. Cancelling ctx stops at once.
func (r *assetReader) read(ctx context.Context, p string) ([]byte, error) {
	roots := r.roots
	if r.locate != nil {
		var err error
		if roots, err = r.locate(ctx, p); err != nil {
			return nil, err
		}
	}
	var notFound, failed error
	for _, root := range roots {
		data, err := r.readFile(ctx, root+p)
		switch {
		case err == nil:
			return data, nil
		case ctx.Err() != nil:
			return nil, ctx.Err()
		case errors.Is(err, fs.ErrNotExist):
			if notFound == nil {
				notFound = err
			}
		case failed == nil:
			failed = err
		}
	}
	if failed != nil {
		return nil, failed
	}
	if notFound != nil {
		return nil, notFound
	}
	return nil, fs.ErrNotExist
}

type readResult struct {
	data []byte
	err  error
}

// readFile reads one package file, waiting for the host's answer or ctx. A host that throws instead of answering, from getFileSystemManager or readFile itself, gives an error rather than a panic on core's reading goroutine, which would end the app.
func (r *assetReader) readFile(ctx context.Context, name string) (data []byte, err error) {
	var success, fail js.Func
	// release frees both callbacks once, whether an answer or a throw comes first.
	release := sync.OnceFunc(func() {
		success.Release()
		fail.Release()
	})
	pending := false
	defer func() {
		if v := recover(); v != nil {
			// readFile threw, so the host may never call either callback.
			if pending {
				release()
			}
			data, err = nil, &fs.PathError{Op: "read", Path: name, Err: thrownError(v)}
		}
	}()
	if t := r.api.Get("getFileSystemManager").Type(); t != js.TypeFunction {
		return nil, &fs.PathError{Op: "read", Path: name, Err: errors.ErrUnsupported}
	}
	fsm := r.api.Call("getFileSystemManager")
	if fsm.Type() != js.TypeObject || fsm.Get("readFile").Type() != js.TypeFunction {
		return nil, &fs.PathError{Op: "read", Path: name, Err: errors.ErrUnsupported}
	}
	answer := make(chan readResult, 1)
	finish := func(res readResult) {
		release()
		answer <- res
	}
	success = js.FuncOf(func(_ js.Value, args []js.Value) any {
		data, err := bytesOf(first(args).Get("data"))
		if err != nil {
			err = &fs.PathError{Op: "read", Path: name, Err: err}
		}
		finish(readResult{data, err})
		return nil
	})
	fail = js.FuncOf(func(_ js.Value, args []js.Value) any {
		finish(readResult{nil, readFileError(name, first(args))})
		return nil
	})
	pending = true
	fsm.Call("readFile", map[string]any{"filePath": name, "success": success, "fail": fail})
	pending = false
	select {
	case res := <-answer:
		return res.data, res.err
	case <-ctx.Done():
		// The host still answers later; finish releases the callbacks then, into the buffered channel no one reads.
		return nil, ctx.Err()
	}
}

// thrownError is the error a recovered syscall/js panic carries: the js.Error of a thrown exception, or the panic value as text.
func thrownError(v any) error {
	if err, ok := v.(error); ok {
		return err
	}
	return fmt.Errorf("%v", v)
}

// bytesOf copies an ArrayBuffer, or a typed array over one, into Go.
func bytesOf(v js.Value) ([]byte, error) {
	if v.Type() != js.TypeObject {
		return nil, errors.New("host returned no data")
	}
	arr := js.Global().Get("Uint8Array").New(v)
	data := make([]byte, arr.Length())
	js.CopyBytesToGo(data, arr)
	return data, nil
}

// readFileErrnoNotFound is WeChat's errno for a file that does not exist ("no such file or directory").
const readFileErrnoNotFound = 1300002

// readFileError turns readFile's failure into an error that is fs.ErrNotExist for a missing file. WeChat, QQ and Douyin report it as errMsg "readFile:fail no such file or directory ..." (WeChat also as errno 1300002); api.js gives Alipay's errorMessage the same name.
func readFileError(name string, res js.Value) error {
	msg := ""
	errno := 0
	if res.Type() == js.TypeObject {
		if m := res.Get("errMsg"); m.Type() == js.TypeString {
			msg = m.String()
		}
		if n := res.Get("errno"); n.Type() == js.TypeNumber {
			errno = n.Int()
		}
	}
	if errno == readFileErrnoNotFound || isNotFoundMessage(msg) {
		return &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	if msg == "" {
		msg = "readFile failed"
	}
	return &fs.PathError{Op: "read", Path: name, Err: errors.New(msg)}
}

func isNotFoundMessage(msg string) bool {
	msg = strings.ToLower(msg)
	return strings.Contains(msg, "no such file") || strings.Contains(msg, "not exist") || strings.Contains(msg, "not found")
}
