//go:build darwin

package apple

import (
	"github.com/ebitengine/purego/objc"

	platform "github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// NewBlock returns a retained Objective-C block that calls fn, for an API that takes a block, such as a completion handler. fn's first argument must be objc.Block, followed by the block's own arguments, which may be scalars, pointers, objects or structs.
//
// Use it instead of purego's objc.NewBlock, whose block can point into a Go stack that has since moved. The block keeps fn until its last native reference is released. Release the returned reference with Block.Release once the receiving API has copied the block, which an API that keeps a block does before it returns, or once fn is no longer needed. Invoke the block through native APIs, not Block.Invoke.
func NewBlock(fn any) objc.Block { return objcblock.New(fn) }

// NewBlockWithCleanup is NewBlock with cleanup called once, on any thread, when the block's last native reference is released: after the receiving API has dropped its copy and the caller has released its own.
func NewBlockWithCleanup(fn any, cleanup func()) objc.Block {
	return objcblock.NewWithCleanup(fn, cleanup)
}

// OnMain runs fn on the main thread, after what is queued on the main dispatch queue already; functions passed from one goroutine run in the order they were passed. It never waits, so any goroutine may call it.
//
// The app's code runs on the engine's goroutine, not the main thread: call an API that only the main thread may call, such as AppKit's and UIKit's, through OnMain.
//
// The functions run only while the main thread's run loop runs, as it does in
// an app or in a test on an Apple target. A headless macOS test can run it
// without a window by calling nsgotest.Main or nsgotest.MainFunc from TestMain.
func OnMain(fn func()) { platform.OnMain(fn) }

// WithAutoreleasePool runs fn on one OS thread inside an autorelease pool, which releases the objects autoreleased in fn when fn returns. Wrap Objective-C calls a goroutine makes with it, such as a loop that appends a frame each pass: only the main thread's run loop drains a pool on each pass, and a goroutine's OS thread may have none, so what those calls autorelease would otherwise pile up.
func WithAutoreleasePool(fn func()) { platform.WithPool(fn) }
