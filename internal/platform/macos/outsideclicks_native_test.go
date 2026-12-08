//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestHideOnBlurPanelWatchesClicksWhileShown checks that a HideOnBlur panel that takes the keyboard watches other apps' clicks only while it shows, and a NoActivate one never does (#2946).
func TestHideOnBlurPanelWatchesClicksWhileShown(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		hideOnBlur, noActivate bool
		watched                bool
	}{
		{"hide on blur", true, false, true},
		{"no activate", true, true, false},
		{"stays", false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := core.View{Style: core.Style{FlexGrow: 1}}
			withFramePanel(t, core.PanelOptions{Width: 120, Height: 80}, content, func(s *surface) {
				s.hideOnBlur, s.noActivate = tc.hideOnBlur, tc.noActivate
				s.showPanel(0, driver.Bounds{}, driver.WindowPlaceDefault, driver.WindowAlignCenter)
				if got := s.outsideClicks != 0; got != tc.watched {
					t.Fatalf("watching clicks after showing: %v; want %v", got, tc.watched)
				}
				s.showPanel(0, driver.Bounds{}, driver.WindowPlaceDefault, driver.WindowAlignCenter)
				first := s.outsideClicks
				s.hidePanel(false)
				if s.outsideClicks != 0 {
					t.Fatal("still watching clicks after hiding")
				}
				if tc.watched && first == 0 {
					t.Fatal("showing again dropped the monitor")
				}
				s.showPanel(0, driver.Bounds{}, driver.WindowPlaceDefault, driver.WindowAlignCenter)
				s.destroy()
				if s.outsideClicks != 0 {
					t.Fatal("still watching clicks after closing")
				}
			})
		})
	}
}
