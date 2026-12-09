//go:build windows

package windows

import "runtime"

// Keep Go's startup goroutine on the main thread in this package's tests, as the programs that run windows do (internal/backend, nsgotest).
func init() { runtime.LockOSThread() }
