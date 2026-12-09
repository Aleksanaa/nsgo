//go:build windows && !nsgotui && (!nsgoandroidhost || !nsgoembed)

package backend

import "runtime"

// The window belongs to the thread that creates it: main's. Keep Go's startup goroutine on it; package windows leaves this to its importers, so a program that links only its headless GPU device (gpu/headless) keeps its main goroutine free.
func init() { runtime.LockOSThread() }
