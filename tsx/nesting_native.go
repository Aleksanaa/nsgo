//go:build !js

package tsx

// limitNesting does nothing on moejs, whose built-ins count the levels they go down against its call depth and throw a RangeError past it.
func (r *runtime) limitNesting() {}
