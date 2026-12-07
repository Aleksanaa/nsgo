//go:build js && wasm

package web

func init() {
	var s *surface
	s.EnableShaders()
	s.EnableCanvas()
	s.EnableVideo()
	s.EnableWebView()
	s.EnableNative()
	s.EnableGPU()
	s.EnableImages()
	s.EnableImageSizes()
	s.EnableCanvasImages()
	s.EnableCanvasVertices()
	s.EnableRenderDrawing()
	s.EnableOffscreen()
	s.EnableAuthSessions()
	s.EnableClipboardImages()
	s.EnableAudio()
	s.EnablePermissions()
	s.EnableSensors()
	s.EnableSpeech()
	s.EnableSpeak()
	s.EnableCamera()
	s.EnableNotifications()
	s.EnableCapture()
	s.EnableFilePickers()
	s.EnablePointerLock()
	s.EnableDiskSpace()
	s.EnableAwake()
}
