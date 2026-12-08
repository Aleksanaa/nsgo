package driver

import "sync"

// ScreenCaptureTest holds per-root hooks for package screencapture during
// headless nsgotest runs, keeping package screencapture's public API free of
// test-only types while allowing parallel tests to stay isolated.
type ScreenCaptureTest[Display, Window, Options, Frame, Recording any] struct {
	Supported func() bool
	Displays  func(done func([]Display, error))
	Windows   func(done func([]Window, error))
	Frames    func(o Options, frame func(Frame), done func(error)) (stop func())
	Record    func(name string, o Options, done func(Recording, error)) (stop func())
}

var boundScreenCaptures sync.Map // map[any]any

// BindScreenCapture binds a per-root synthetic screen capture host for
// nsgotest to key (a root *core.Scope) and returns a function that removes the
// binding.
func BindScreenCapture[B any](key any, host B) func() {
	if key == nil {
		return func() {}
	}
	boundScreenCaptures.Store(key, host)
	return func() { boundScreenCaptures.Delete(key) }
}

// ScreenCaptureFor returns the screen capture host bound to key, or the zero
// value of B when none is bound.
func ScreenCaptureFor[B any](key any) B {
	var zero B
	if key == nil {
		return zero
	}
	v, ok := boundScreenCaptures.Load(key)
	if !ok {
		return zero
	}
	b, _ := v.(B)
	return b
}
