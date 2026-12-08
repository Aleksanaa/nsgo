//go:build !js || !wasm || nsgominiprogram || nsgoharmony

package webload

import "time"

func read() (fetchStart, responseEnd, compileEnd, mainStart time.Duration) {
	return 0, 0, 0, 0
}
