//go:build windows

package nsgotest

import (
	"image"
	"runtime"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/windows"
)

// Keep Go's startup goroutine on the main thread, as internal/backend does, since package windows locks none.
func init() { runtime.LockOSThread() }

// PlatformTextEngine returns the host's native text engine (DirectWrite on
// Windows), or nil where no windowless engine is available. Pass it to
// TextEngine for native metrics.
func PlatformTextEngine() core.TextEngine { return windows.PlatformTextEngine() }

// RegisterFont registers font data with the process's native text engine.
// Register fonts before preparing text or starting tests that use them.
func RegisterFont(data []byte) error { return windows.RegisterFont(data) }

// Render plays d into a transparent bitmap without opening a window. Size is
// in points and scale is pixels per point; both must be finite and positive,
// with at most 16 Mi output pixels. It waits for images for up to 30 seconds,
// uses animated images' first frames, and reports load and decode failures.
// The drawing must have resolved its view paints and animation slots.
// macOS, Windows and Linux are supported; other targets return ErrNoPlayer.
func Render(d *core.Drawing, size core.Size, scale float64) (*image.RGBA, error) {
	// Render bypasses core, which enables canvas shading before an ItemRenderDrawing of a drawing that shades, so it enables it itself: until then the player draws shaded ops plain.
	windows.EnableCanvasShaders()
	return windows.RenderDrawing(d, size, scale)
}

func canRenderDrawings() bool { return true }
