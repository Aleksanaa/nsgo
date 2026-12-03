//go:build js && wasm

package miniprogram

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"syscall/js"
)

// assetReader reads the app's packaged files for core.Scope.ReadAsset through the host's FileSystemManager, asynchronously with readFile and no encoding, so the bytes arrive as an ArrayBuffer. It looks for a path under each root in turn and answers fs.ErrNotExist when none has it. Mini programs read from the package's resources/ folder alone, where the build copies them and where imageURL points asset: paths; a variant that knows more roots, such as subpackages' resources/ folders, passes them as well.
type assetReader struct {
	// api is the platform's APIs, with WeChat's names (nsgoMP.api).
	api js.Value
	// roots are the package folders to look in, in order, each ending in "/".
	roots []string
}

// packageResourceRoots are where a mini program's build puts resources/: both spellings, as hosts differ on whether a package path is read with a leading slash, the way readResource reads fonts.
var packageResourceRoots = []string{"/resources/", "resources/"}

func newAssetReader(api js.Value, roots ...string) *assetReader {
	return &assetReader{api: api, roots: roots}
}

// read answers engine.Options.ReadAsset: the bytes of p, a slash-separated path core has already validated, or an error that is fs.ErrNotExist when no root has the file.
func (r *assetReader) read(ctx context.Context, p string) ([]byte, error) {
	var last error = fs.ErrNotExist
	for _, root := range r.roots {
		data, err := r.readFile(ctx, root+p)
		if err == nil {
			return data, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		last = err
	}
	return nil, last
}

type readResult struct {
	data []byte
	err  error
}

// readFile reads one package file, waiting for the host's answer or ctx.
func (r *assetReader) readFile(ctx context.Context, name string) ([]byte, error) {
	fsm := r.api.Call("getFileSystemManager")
	if fsm.Type() != js.TypeObject || fsm.Get("readFile").Type() != js.TypeFunction {
		return nil, &fs.PathError{Op: "read", Path: name, Err: errors.ErrUnsupported}
	}
	answer := make(chan readResult, 1)
	var success, fail js.Func
	finish := func(res readResult) {
		success.Release()
		fail.Release()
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
	fsm.Call("readFile", map[string]any{"filePath": name, "success": success, "fail": fail})
	select {
	case res := <-answer:
		return res.data, res.err
	case <-ctx.Done():
		// The host still answers later; finish releases the callbacks then, into the buffered channel no one reads.
		return nil, ctx.Err()
	}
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
