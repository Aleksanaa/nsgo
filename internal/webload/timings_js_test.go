//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package webload

import (
	"os"
	"syscall/js"
	"testing"
	"time"
)

func TestReadPrefersLoaderObjectAndFallsBackToMarks(t *testing.T) {
	origKey := os.Getenv("NSGO_WASM")
	t.Cleanup(func() {
		if origKey == "" {
			os.Unsetenv("NSGO_WASM")
		} else {
			os.Setenv("NSGO_WASM", origKey)
		}
		js.Global().Delete("__nsgoTestTimings")
	})

	const key = "__nsgoTestTimings"
	obj := js.Global().Get("Object").New()
	timings := js.Global().Get("Object").New()
	timings.Set("fetchStart", 10.5)
	timings.Set("responseEnd", 25.0)
	timings.Set("compileEnd", 40.25)
	timings.Set("mainStart", 41.0)
	obj.Set("timings", timings)
	js.Global().Set(key, obj)
	os.Setenv("NSGO_WASM", key)

	fs, re, ce, ms := Read()
	if fs != 10500*time.Microsecond || re != 25*time.Millisecond || ce != 40250*time.Microsecond || ms != 41*time.Millisecond {
		t.Fatalf("Read() from loader = (%v, %v, %v, %v), want (10.5ms, 25ms, 40.25ms, 41ms)", fs, re, ce, ms)
	}

	// Clearing the loader object's timings falls back to performance marks.
	obj.Delete("timings")
	perf := js.Global().Get("performance")
	perf.Call("mark", "nsgo:wasm-fetch-start")
	perf.Call("mark", "nsgo:wasm-response-end")
	perf.Call("mark", "nsgo:wasm-compile-end")
	perf.Call("mark", "nsgo:main-start")

	fs, re, ce, ms = Read()
	if fs <= 0 || re <= 0 || ce <= 0 || ms <= 0 {
		t.Fatalf("Read() from marks = (%v, %v, %v, %v), want all positive", fs, re, ce, ms)
	}
	if fs > re || re > ce || ce > ms {
		t.Fatalf("Read() from marks = (%v, %v, %v, %v), want non-decreasing", fs, re, ce, ms)
	}
}
