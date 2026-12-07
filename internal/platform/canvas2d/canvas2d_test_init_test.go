//go:build js && wasm

package canvas2d

func init() {
	EnableImages()
	EnableVertices()
}
