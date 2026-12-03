//go:build !(js && wasm && nsgominiprogram)

package miniprogram

// platformHost is nil outside mini programs and mini games.
func platformHost() host { return nil }
