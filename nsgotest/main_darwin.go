//go:build darwin && !ios

package nsgotest

import (
	"os"
	"runtime"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// Keep Go's startup goroutine on the original thread through TestMain.
func init() { runtime.LockOSThread() }

func mainHeadless(run func() int) {
	// As in the windowed host, exit from the test goroutine after its
	// deferred teardown, even if a native callback blocks the main thread.
	go func() { os.Exit(run()) }()
	apple.RunMainLoop()
	panic("nsgotest: macOS main run loop returned")
}
