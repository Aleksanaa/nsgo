package core

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// ErrChunkVersionMismatch reports that a lazy WebAssembly chunk could not be
// loaded because the running page is older than the deployed release.
var ErrChunkVersionMismatch = driver.ErrChunkVersionMismatch

// ChunkVersionMismatchError describes a lazy WebAssembly chunk load failure
// caused by deployment skew, so apps can prompt for a reload instead of
// treating it as a transient network error. It unwraps to
// ErrChunkVersionMismatch.
type ChunkVersionMismatchError struct {
	Chunk    string
	Expected string
	Latest   string
	Status   int
	Message  string
}

func (e *ChunkVersionMismatchError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Chunk != "" {
		return "core: chunk " + e.Chunk + " no longer matches the deployed release; reload required"
	}
	return ErrChunkVersionMismatch.Error()
}

func (e *ChunkVersionMismatchError) Unwrap() error { return ErrChunkVersionMismatch }

func wrapChunkLoadError(err error) error {
	if err == nil {
		return nil
	}
	var mismatch *driver.ChunkVersionMismatchError
	if errors.As(err, &mismatch) {
		return &ChunkVersionMismatchError{
			Chunk:    mismatch.Chunk,
			Expected: mismatch.Expected,
			Latest:   mismatch.Latest,
			Status:   mismatch.Status,
			Message:  mismatch.Message,
		}
	}
	return err
}

// LoadChunk ensures the named split WebAssembly code chunk is loaded and
// instantiated before code belonging to it runs. On native targets, or when
// the build does not emit a lazy chunk with that name, it returns nil
// immediately.
//
//go:noinline
func LoadChunk(ctx context.Context, name string) error {
	if !validChunkName(name) {
		return fmt.Errorf("core: invalid chunk name %q: %w", name, fs.ErrInvalid)
	}
	loader, ok := driver.ChunkHost.(driver.ChunkLoader)
	if !ok {
		return nil
	}
	if checker, ok := loader.(driver.ChunkReadyChecker); ok && checker.ChunkReady(name) {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return wrapChunkLoadError(loader.LoadChunk(ctx, name))
}

// Deferred loads the named split WebAssembly code chunk before building
// Content, showing Fallback while the chunk loads and Error if loading fails
// (with retry starting another load). On native targets and builds that do not
// split Chunk, Content is built synchronously with no overhead.
type Deferred struct {
	Chunk    string
	Content  func(cx *Scope) Node
	Fallback func(cx *Scope) Node
	Error    func(cx *Scope, err error, retry func()) Node
}

// Render implements Node.
func (d Deferred) Render(cx *Scope) Node {
	if d.Content == nil {
		return nil
	}
	if d.Chunk == "" {
		return d.Content(cx)
	}
	loader, ok := driver.ChunkHost.(driver.ChunkLoader)
	if !ok {
		return d.Content(cx)
	}
	if checker, ok := loader.(driver.ChunkReadyChecker); ok && checker.ChunkReady(d.Chunk) {
		return d.Content(cx)
	}

	const (
		chunkLoading = iota
		chunkReady
		chunkFailed
	)

	state := NewSignal(cx, chunkLoading)
	loadErr := NewSignal[error](cx, nil)

	var mu sync.Mutex
	var cancel context.CancelFunc
	var seq uint64

	stopCurrent := func() {
		mu.Lock()
		c := cancel
		cancel = nil
		mu.Unlock()
		if c != nil {
			c()
		}
	}
	cx.Cleanup(stopCurrent)

	var start func()
	start = func() {
		if !validChunkName(d.Chunk) {
			loadErr.Set(fmt.Errorf("core: invalid chunk name %q: %w", d.Chunk, fs.ErrInvalid))
			state.Set(chunkFailed)
			return
		}
		if checker, ok := loader.(driver.ChunkReadyChecker); ok && checker.ChunkReady(d.Chunk) {
			loadErr.Set(nil)
			state.Set(chunkReady)
			return
		}
		stopCurrent()
		ctx, c := context.WithCancel(context.Background())
		mu.Lock()
		seq++
		mySeq := seq
		cancel = c
		mu.Unlock()

		loadErr.Set(nil)
		state.Set(chunkLoading)

		go func() {
			err := wrapChunkLoadError(loader.LoadChunk(ctx, d.Chunk))
			if ctx.Err() != nil {
				return
			}
			cx.Post(func() {
				mu.Lock()
				stale := mySeq != seq
				if !stale {
					cancel = nil
				}
				mu.Unlock()
				if stale {
					return
				}
				if err != nil {
					loadErr.Set(err)
					state.Set(chunkFailed)
				} else {
					loadErr.Set(nil)
					state.Set(chunkReady)
				}
			})
		}()
	}

	start()

	return Dynamic(func(cx *Scope) Node {
		switch state.Get() {
		case chunkReady:
			return d.Content(cx)
		case chunkFailed:
			if d.Error != nil {
				return d.Error(cx, loadErr.Get(), start)
			}
			return nil
		default:
			if d.Fallback != nil {
				return d.Fallback(cx)
			}
			return nil
		}
	})
}

func (d Deferred) wrapBuilt(wrap func(cx *Scope, built Node) Node) Node {
	d.Content = wrapBuild(d.Content, wrap)
	d.Fallback = wrapBuild(d.Fallback, wrap)
	if onErr := d.Error; onErr != nil {
		d.Error = func(cx *Scope, err error, retry func()) Node { return wrap(cx, onErr(cx, err, retry)) }
	}
	return d
}

func validChunkName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for i := range len(name) {
		c := name[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-'
		if !ok {
			return false
		}
	}
	return true
}
