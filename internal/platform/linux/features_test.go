//go:build linux && !android

package linux

func init() {
	var w *window
	w.EnableShaders()
	w.EnableCanvas()
	w.EnableCanvasShaders()
	w.EnableImages()
	w.EnableImageSizes()
	w.EnableCanvasImages()
	w.EnableCanvasVertices()
	w.EnableRenderDrawing()
	w.EnableOffscreen()
	w.EnableAwake()
	w.EnableCustomCursors()
	w.EnableMenuIcons()
	w.EnableVideo()
	w.EnableWebView()
	w.EnableNative()
	w.EnableGPU()
}
