//go:build linux && !android

package linux

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// The default title bar's style paints it in the content's color, with a title that reads on it (#2852).
func TestTitleBarCSS(t *testing.T) {
	for _, c := range []struct {
		bg    driver.Color
		bgCSS string
		fgCSS string
	}{
		{driver.RGB(0x1e2030), "#1e2030", "#ffffff"},
		{driver.RGB(0xfafafa), "#fafafa", "rgba(0, 0, 0, 0.8)"},
	} {
		css := titleBarCSS("nsgo-window-1", c.bg)
		if !strings.Contains(css, "#nsgo-window-1 .titlebar") || !strings.Contains(css, "background: "+c.bgCSS+";") || !strings.Contains(css, "color: "+c.fgCSS+";") {
			t.Errorf("titleBarCSS(%08x) = %q", uint32(c.bg), css)
		}
	}
}

// applyLook keeps TitleBarSystem on a window opened with it so WindowSetBackground leaves the title bar to the theme (#2852).
func TestApplyLookPreservesTitleBarSystem(t *testing.T) {
	w := &window{win: 1, kind: driver.SurfaceWindow}
	w.applyLook(Options{TitleBar: driver.TitleBarSystem})
	if w.chrome.titleBar != driver.TitleBarSystem {
		t.Fatalf("chrome.titleBar = %v, want TitleBarSystem", w.chrome.titleBar)
	}
	w.chrome.background = driver.RGB(0x1e2030)
	w.applyTitleBarColor()
	if w.chrome.titleProvider != 0 {
		t.Error("a window opened with TitleBarSystem installed a titlebar CSS provider")
	}
}
