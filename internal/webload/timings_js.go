//go:build js && wasm && !nsgominiprogram && !nsgoharmony

package webload

import (
	"os"
	"syscall/js"
	"time"
)

func read() (fetchStart, responseEnd, compileEnd, mainStart time.Duration) {
	if key := os.Getenv("NSGO_WASM"); key != "" {
		if app := js.Global().Get(key); app.Type() == js.TypeObject {
			if t := app.Get("timings"); t.Type() == js.TypeObject {
				fetchStart = readNumberField(t, "fetchStart")
				responseEnd = readNumberField(t, "responseEnd")
				compileEnd = readNumberField(t, "compileEnd")
				mainStart = readNumberField(t, "mainStart")
			}
		}
	}
	if fetchStart == 0 {
		fetchStart = readMark("nsgo:wasm-fetch-start")
	}
	if responseEnd == 0 {
		responseEnd = readMark("nsgo:wasm-response-end")
	}
	if compileEnd == 0 {
		compileEnd = readMark("nsgo:wasm-compile-end")
	}
	if mainStart == 0 {
		mainStart = readMark("nsgo:main-start")
	}
	return fetchStart, responseEnd, compileEnd, mainStart
}

func readNumberField(obj js.Value, name string) time.Duration {
	v := obj.Get(name)
	if v.Type() != js.TypeNumber {
		return 0
	}
	return millisToDuration(v.Float())
}

func readMark(name string) time.Duration {
	perf := js.Global().Get("performance")
	if perf.Type() != js.TypeObject {
		return 0
	}
	getEntries := perf.Get("getEntriesByName")
	if getEntries.Type() != js.TypeFunction {
		return 0
	}
	entries := perf.Call("getEntriesByName", name, "mark")
	n := entries.Length()
	if n == 0 {
		return 0
	}
	return readNumberField(entries.Index(n-1), "startTime")
}
