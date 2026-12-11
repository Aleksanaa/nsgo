package core

import (
	"context"
	"errors"
	"io/fs"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type fakeChunkLoader struct {
	mu    sync.Mutex
	ready map[string]bool
	load  func(ctx context.Context, name string) error
	calls []string
}

func (f *fakeChunkLoader) ChunkReady(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ready[name]
}

func (f *fakeChunkLoader) LoadChunk(ctx context.Context, name string) error {
	f.mu.Lock()
	f.calls = append(f.calls, name)
	fn := f.load
	f.mu.Unlock()
	if fn != nil {
		if err := fn(ctx, name); err != nil {
			return err
		}
	}
	f.mu.Lock()
	if f.ready == nil {
		f.ready = map[string]bool{}
	}
	f.ready[name] = true
	f.mu.Unlock()
	return nil
}

func TestLoadChunkValidationAndNoHost(t *testing.T) {
	prev := driver.ChunkHost
	driver.ChunkHost = nil
	t.Cleanup(func() { driver.ChunkHost = prev })

	if err := LoadChunk(t.Context(), "editor"); err != nil {
		t.Fatalf("LoadChunk with nil host = %v, want nil", err)
	}
	for _, bad := range []string{"", "bad/name", "a b", "chunk.1"} {
		if err := LoadChunk(t.Context(), bad); !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("LoadChunk(%q) = %v, want fs.ErrInvalid", bad, err)
		}
	}
}

func TestDeferredSyncFastPathWhenNoHost(t *testing.T) {
	prev := driver.ChunkHost
	driver.ChunkHost = nil
	t.Cleanup(func() { driver.ChunkHost = prev })

	h := newHost(t, Size{Width: 200, Height: 200}, func(*Scope) Node {
		return Deferred{
			Chunk:    "editor",
			Fallback: func(*Scope) Node { return Text{Content: "loading", TestID: "fallback"} },
			Content:  func(*Scope) Node { return Text{Content: "ready", TestID: "content"} },
		}
	})
	h.commit()
	if h.exists("fallback") || !h.exists("content") || h.find("content").text.content != "ready" {
		t.Fatal("Deferred did not build Content synchronously without a chunk host")
	}
}

func TestDeferredAsyncLifecycleAndRetry(t *testing.T) {
	prev := driver.ChunkHost
	t.Cleanup(func() { driver.ChunkHost = prev })

	posts := make(chan func(), 4)
	release := make(chan error, 2)
	loader := &fakeChunkLoader{
		ready: map[string]bool{},
		load: func(ctx context.Context, name string) error {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case err := <-release:
				return err
			}
		},
	}
	driver.ChunkHost = loader

	var retryFn func()
	root := testRoot(RootOptions{Post: func(fn func()) { posts <- fn }})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Mount(func(*Scope) Node {
		return Deferred{
			Chunk:    "editor",
			Fallback: func(*Scope) Node { return Text{Content: "loading", TestID: "fallback"} },
			Content:  func(*Scope) Node { return Text{Content: "editor-ui", TestID: "content"} },
			Error: func(_ *Scope, err error, retry func()) Node {
				retryFn = retry
				return Text{Content: "err:" + err.Error(), TestID: "error"}
			},
		}
	})
	tree.Commit()
	findText := func(id string) (string, bool) {
		for _, n := range tree.nodes {
			if n != nil && !n.deleted && n.props.TestID == id {
				return n.text.content, true
			}
		}
		return "", false
	}
	if got, ok := findText("fallback"); !ok || got != "loading" {
		t.Fatalf("initial fallback = %q (%v), want loading", got, ok)
	}

	// First attempt fails -> Error view shown.
	release <- errors.New("offline")
	select {
	case fn := <-posts:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for error post")
	}
	tree.Commit()
	if got, ok := findText("error"); !ok || got != "err:offline" {
		t.Fatalf("after fail = %q (%v), want err:offline", got, ok)
	}
	if retryFn == nil {
		t.Fatal("retry callback was nil")
	}

	// Retry succeeds -> Fallback briefly, then Content.
	retryFn()
	tree.Commit()
	if _, ok := findText("fallback"); !ok {
		t.Fatal("retry did not return to fallback")
	}
	release <- nil
	select {
	case fn := <-posts:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for ready post")
	}
	tree.Commit()
	if got, ok := findText("content"); !ok || got != "editor-ui" {
		t.Fatalf("after ready = %q (%v), want editor-ui", got, ok)
	}
}

func TestDeferredWrapRegion(t *testing.T) {
	prev := driver.ChunkHost
	driver.ChunkHost = nil
	t.Cleanup(func() { driver.ChunkHost = prev })

	wrapped, ok := WrapRegion(Deferred{
		Chunk:   "editor",
		Content: func(*Scope) Node { return Text{Content: "inner", TestID: "inner"} },
	}, func(_ *Scope, built Node) Node {
		return View{TestID: "wrapper", Children: []Node{built}}
	})
	if !ok {
		t.Fatal("WrapRegion(Deferred) returned false")
	}
	h := newHost(t, Size{Width: 200, Height: 200}, func(*Scope) Node { return wrapped })
	h.commit()
	if !h.exists("wrapper") || !h.exists("inner") {
		t.Fatal("WrapRegion(Deferred) did not wrap Content")
	}
}

func TestLoadChunkAndDeferredVersionMismatchError(t *testing.T) {
	prev := driver.ChunkHost
	t.Cleanup(func() { driver.ChunkHost = prev })

	driverErr := &driver.ChunkVersionMismatchError{
		Chunk:    "editor",
		Expected: "chunk-editor.v1.wasm",
		Latest:   "chunk-editor.v2.wasm",
		Status:   404,
		Message:  `nsgo: chunk "editor" no longer matches the deployed release; reload required`,
	}
	driver.ChunkHost = &fakeChunkLoader{
		ready: map[string]bool{},
		load:  func(context.Context, string) error { return driverErr },
	}

	err := LoadChunk(t.Context(), "editor")
	if !errors.Is(err, ErrChunkVersionMismatch) {
		t.Fatalf("LoadChunk error = %v, want errors.Is(ErrChunkVersionMismatch)", err)
	}
	var mismatch *ChunkVersionMismatchError
	if !errors.As(err, &mismatch) {
		t.Fatalf("LoadChunk error = %T, want *ChunkVersionMismatchError", err)
	}
	if mismatch.Chunk != "editor" || mismatch.Expected != "chunk-editor.v1.wasm" || mismatch.Latest != "chunk-editor.v2.wasm" || mismatch.Status != 404 {
		t.Fatalf("mismatch = %+v, want %+v", mismatch, driverErr)
	}

	posts := make(chan func(), 2)
	var gotDeferredErr error
	root := testRoot(RootOptions{Post: func(fn func()) { posts <- fn }})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	tree.Mount(func(*Scope) Node {
		return Deferred{
			Chunk:   "editor",
			Content: func(*Scope) Node { return Text{Content: "ready"} },
			Error: func(_ *Scope, err error, _ func()) Node {
				gotDeferredErr = err
				return Text{Content: "reload"}
			},
		}
	})
	tree.Commit()
	select {
	case fn := <-posts:
		fn()
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for Deferred error post")
	}
	tree.Commit()
	if !errors.Is(gotDeferredErr, ErrChunkVersionMismatch) {
		t.Fatalf("Deferred error = %v, want ErrChunkVersionMismatch", gotDeferredErr)
	}
	var deferredMismatch *ChunkVersionMismatchError
	if !errors.As(gotDeferredErr, &deferredMismatch) {
		t.Fatalf("Deferred error = %T, want *ChunkVersionMismatchError", gotDeferredErr)
	}
	if deferredMismatch.Chunk != "editor" || deferredMismatch.Latest != "chunk-editor.v2.wasm" {
		t.Fatalf("deferredMismatch = %+v", deferredMismatch)
	}
}
