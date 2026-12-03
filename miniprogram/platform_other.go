//go:build !(js && wasm && nsgominiprogram)

package miniprogram

// platformHost is nil outside mini programs and mini games.
func platformHost() host { return nil }

// current is the zero Container outside mini programs and mini games.
func current() Container { return Container{} }
