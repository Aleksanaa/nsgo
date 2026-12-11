//go:build linux && !android

package linux

import (
	"testing"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWindowMaterialFollowsCompositing verifies that Linux applies WindowMaterial
// via a per-window CSS provider orthogonal to transparency when the display
// composites, reports the active material in Environment.WindowMaterial, keeps
// window decorations and hidden-titlebar caption buttons intact, restores an
// opaque window on WindowMaterialNone, and degrades cleanly to opaque with
// WindowMaterialNone when no compositor is present (#3750).
func TestWindowMaterialFollowsCompositing(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	var (
		hasCSSClass  func(widget uintptr, class *byte) int32
		getDecorated func(window uintptr) int32
	)
	purego.RegisterLibFunc(&hasCSSClass, gtkLib, "gtk_widget_has_css_class")
	purego.RegisterLibFunc(&getDecorated, gtkLib, "gtk_window_get_decorated")

	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(160)}}
	}, Options{
		Title:    "nsgo-material",
		Width:    240,
		Height:   160,
		TitleBar: driver.TitleBarHidden,
		Material: driver.WindowMaterialSidebar,
	})

	w.onLoop(t, func() {
		// Material must remain orthogonal to transparency: decorations and
		// hidden-titlebar caption buttons stay active.
		if w.transparent || hasCSSClass(w.win, cstr("nsgo-transparent")) != 0 {
			t.Error("WindowMaterial unexpectedly toggled transparent mode")
		}
		if getDecorated(w.win) == 0 {
			t.Error("WindowMaterial undecorated the window")
		}
		if !w.captionButtons() {
			t.Error("WindowMaterial hid hidden-titlebar caption buttons")
		}

		composited := displayComposites()
		env := w.environment()
		if !composited {
			if env.WindowMaterial != driver.WindowMaterialNone {
				t.Errorf("non-compositing display reported WindowMaterial = %v, want None", env.WindowMaterial)
			}
			if w.materialProvider != 0 || hasCSSClass(w.win, cstr("nsgo-material")) != 0 {
				t.Error("non-compositing display installed material CSS provider or class")
			}
			return
		}

		if env.WindowMaterial != driver.WindowMaterialSidebar {
			t.Errorf("WindowMaterial = %v, want Sidebar", env.WindowMaterial)
		}
		if w.materialProvider == 0 || hasCSSClass(w.win, cstr("nsgo-material")) == 0 {
			t.Error("composited material window lacks material CSS provider or class")
		}

		// Runtime change via WindowSetMaterial.
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetMaterial, Material: driver.WindowMaterialAcrylic})
		if got := w.environment().WindowMaterial; got != driver.WindowMaterialAcrylic {
			t.Errorf("after WindowSetMaterial(Acrylic), WindowMaterial = %v, want Acrylic", got)
		}

		// Clearing to WindowMaterialNone removes provider and restores opaque state.
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetMaterial, Material: driver.WindowMaterialNone})
		if got := w.environment().WindowMaterial; got != driver.WindowMaterialNone {
			t.Errorf("after WindowSetMaterial(None), WindowMaterial = %v, want None", got)
		}
		if w.materialProvider != 0 || hasCSSClass(w.win, cstr("nsgo-material")) != 0 {
			t.Error("WindowMaterialNone left material CSS provider or class installed")
		}
	})
}
