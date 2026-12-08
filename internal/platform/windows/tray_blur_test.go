//go:build windows

package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTrayPanelBlurUsesBlurTray(t *testing.T) {
	host := &window{
		trays: map[uint32]*trayIcon{
			1: {cfg: driver.TrayConfig{ID: 1}},
			2: {cfg: driver.TrayConfig{ID: 2}},
		},
	}
	panel := &window{
		kind:       driver.SurfacePanel,
		hideOnBlur: true,
		hostWindow: host,
		visible:    true,
		focused:    true,
		blurTray:   1,
	}

	// Blurring a ShowAt panel opened from tray 1's OnClick (anchor 0, blurTray 1) marks tray 1 and clears blurTray.
	panel.windowFocus(false)
	if panel.visible || panel.blurTray != 0 {
		t.Fatalf("after blur: visible=%v blurTray=%d, want false and 0", panel.visible, panel.blurTray)
	}
	if host.trays[1].blurred.IsZero() {
		t.Fatal("blurring a tray OnClick panel did not mark tray 1")
	}
	if !host.trays[2].blurred.IsZero() {
		t.Fatal("blurring tray 1's panel marked tray 2")
	}

	// With blurTray cleared and anchor 0 (e.g. shown outside a tray click), blurring marks no tray.
	host.trays[1].blurred = host.trays[2].blurred
	panel.visible, panel.focused = true, true
	panel.windowFocus(false)
	if !host.trays[1].blurred.IsZero() {
		t.Fatal("blurring a panel with no tray guard marked tray 1")
	}

	// Fallback to anchor still guards panels shown directly under a tray icon.
	panel.anchor, panel.visible, panel.focused = 2, true, true
	panel.windowFocus(false)
	if host.trays[2].blurred.IsZero() {
		t.Fatal("blurring a tray-anchored panel did not fall back to anchor")
	}
}
