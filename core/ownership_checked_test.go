//go:build (nsgodev || nsgotest || nsgocheck) && !(js && wasm)

package core

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGraphOwnership(t *testing.T) {
	posts := make(chan func(), 1)
	cx := NewRoot(RootOptions{CheckCommits: true, Post: func(fn func()) { posts <- fn }})
	t.Cleanup(cx.Dispose)
	signal := NewSignal(cx, 0)
	memo := NewMemo(cx, signal.Get)
	tree := NewTree(cx, ApproxTextEngine{})
	tree.Mount(func(*Scope) Node { return Text{Content: "one"} })
	tree.Commit()
	first, last := cx.first, cx.last
	for name, call := range map[string]func(){
		"get":            func() { _ = signal.Get() },
		"get untracked":  func() { _ = signal.GetUntracked() },
		"memo get":       func() { _ = memo.Get() },
		"memo untracked": func() { _ = memo.GetUntracked() },
		"set":            func() { signal.Set(1) },
		"equal set":      func() { signal.Set(0) },
		"update":         func() { signal.Update(func(v int) int { return v + 1 }) },
		"effect":         func() { cx.Effect(func() {}) },
		"new memo":       func() { NewMemo(cx, func() int { return 1 }) },
		"run":            func() { cx.Run(func() {}) },
		"batch":          func() { cx.Batch(func() {}) },
		"dispose":        cx.Dispose,
		"quiet commit":   func() { tree.Commit() },
		"shared commit":  func() { tree.CommitShared() },
	} {
		t.Run(name, func(t *testing.T) {
			result := make(chan any, 1)
			go func() {
				defer func() { result <- recover() }()
				call()
			}()
			if r := <-result; r == nil || !strings.Contains(fmt.Sprint(r), "Scope.Post") {
				t.Fatalf("wrong-goroutine access panicked with %v, want Scope.Post diagnostic", r)
			}
			if cx.first != first || cx.last != last {
				t.Fatal("rejected access changed the graph's owned scopes")
			}
		})
	}
	posted := make(chan struct{})
	go func() { cx.Post(func() { signal.Set(2) }); close(posted) }()
	<-posted
	(<-posts)()
	if got := memo.Get(); got != 2 {
		t.Fatalf("posted Set: memo = %d, want 2", got)
	}
}

func TestGraphOwnershipFollowsTheRoot(t *testing.T) {
	if developmentOwnership {
		t.Skip("a development build checks every graph")
	}
	unchecked := NewRoot(RootOptions{})
	t.Cleanup(unchecked.Dispose)
	signal := NewSignal(unchecked, 0)
	result := make(chan any, 1)
	go func() {
		defer func() { result <- recover() }()
		signal.Set(1)
	}()
	if r := <-result; r != nil {
		t.Fatalf("a graph created without CheckCommits checked its owner: %v", r)
	}
}

func TestCrossGoroutinePostHandoffRace(t *testing.T) {
	const workers = 16
	posts := make(chan func(), workers*4)
	cx := NewRoot(RootOptions{CheckCommits: true, Post: func(fn func()) { posts <- fn }})
	t.Cleanup(cx.Dispose)

	seed := NewSignal(cx, 100)
	total := NewSignal(cx, 0)
	doubled := NewMemo(cx, func() int { return total.Get() * 2 })

	// Capture plain value snapshot and scope context on the engine goroutine
	// before spawning worker goroutines.
	base := seed.GetUntracked()
	ctx := cx.Context()

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 1; i <= workers; i++ {
		delta := base + i
		go func() {
			defer wg.Done()
			if ctx.Err() != nil || cx.Disposed() {
				return
			}
			cx.Post(func() {
				total.Update(func(v int) int { return v + delta })
			})
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	for {
		select {
		case fn := <-posts:
			fn()
		case <-done:
			for len(posts) > 0 {
				(<-posts)()
			}
			want := workers*base + workers*(workers+1)/2
			if got := total.GetUntracked(); got != want {
				t.Fatalf("total = %d, want %d", got, want)
			}
			if got := doubled.GetUntracked(); got != want*2 {
				t.Fatalf("doubled = %d, want %d", got, want*2)
			}
			return
		}
	}
}

func TestCrossGoroutinePostDisposedScopeRace(t *testing.T) {
	const workers = 32
	posts := make(chan func(), workers*2)
	root := NewRoot(RootOptions{CheckCommits: true, Post: func(fn func()) { posts <- fn }})
	t.Cleanup(root.Dispose)

	child := root.Child()
	sig := NewSignal(child, 0)
	ctx := child.Context()
	var ranAfterDispose atomic.Int32
	var disposed atomic.Bool

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			<-start
			// Reading Disposed and Context.Done is safe concurrently with disposal.
			_ = child.Disposed()
			child.Post(func() {
				if disposed.Load() {
					ranAfterDispose.Add(1)
				}
				sig.Update(func(v int) int { return v + 1 })
			})
		}()
	}

	close(start)
	// Dispose child on the engine goroutine while workers post concurrently.
	child.Dispose()
	disposed.Store(true)

	select {
	case <-ctx.Done():
	default:
		t.Fatal("child.Context() was not cancelled on Dispose")
	}

	wg.Wait()
	for len(posts) > 0 {
		(<-posts)()
	}
	if !child.Disposed() {
		t.Fatal("child.Disposed() = false after Dispose")
	}
	if n := ranAfterDispose.Load(); n != 0 {
		t.Fatalf("%d posted callbacks ran after child scope disposal", n)
	}
	if got := sig.GetUntracked(); got != 0 {
		t.Fatalf("signal mutated after disposal: got %d, want 0", got)
	}
}
