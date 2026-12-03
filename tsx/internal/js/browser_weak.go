//go:build js

package js

import (
	goruntime "runtime"
	"weak"
)

// WeakObject holds an object without keeping it alive. On the page's
// engine it holds the Go handle, which lives as long as Go keeps it.
type WeakObject struct{ p weak.Pointer[Object] }

// MakeWeak holds o weakly.
func MakeWeak(o *Object) WeakObject { return WeakObject{p: weak.Make(o)} }

// Value is the object, nil once it is collected.
func (w WeakObject) Value() *Object { return w.p.Value() }

// AddCleanup runs cleanup with arg once o is collected.
func AddCleanup[S any](o *Object, cleanup func(S), arg S) {
	goruntime.AddCleanup(o, cleanup, arg)
}
