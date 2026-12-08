// Package webload reads the browser loader's startup timing marks.
package webload

import (
	"math"
	"time"
)

// Read returns the web loader's startup milestones as durations since the
// page's time origin. All values are zero on non-web targets or when the
// loader did not record them.
func Read() (fetchStart, responseEnd, compileEnd, mainStart time.Duration) {
	return read()
}

func millisToDuration(millis float64) time.Duration {
	if !(millis > 0) || math.IsInf(millis, 1) || math.IsNaN(millis) {
		return 0
	}
	ns := millis * float64(time.Millisecond)
	if ns >= float64(math.MaxInt64) {
		return 0
	}
	return time.Duration(math.Round(ns))
}
