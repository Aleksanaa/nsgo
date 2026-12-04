//go:build darwin && !ios

package apple

import "github.com/ebitengine/purego/objc"

// RunMainLoop services the main dispatch queue without starting AppKit.
// The caller must be on the process's original thread.
func RunMainLoop() {
	foundation := load("/System/Library/Frameworks/Foundation.framework/Foundation")
	loop := objc.ID(Class("NSRunLoop")).Send(sel("mainRunLoop"))
	// Keep the default mode alive even when the dispatch queue is empty.
	WithPool(func() {
		port := objc.ID(Class("NSMachPort")).Send(sel("port"))
		loop.Send(sel("addPort:forMode:"), port, objc.ID(constant(foundation, "NSDefaultRunLoopMode")))
	})
	loop.Send(sel("run"))
}
