//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestColorFromNSColorRoundTrip(t *testing.T) {
	cases := []driver.Color{
		driver.RGB(0x007aff),
		driver.RGB(0x11111b),
		driver.RGBA(0x9b59b6, 0.5),
	}
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		if got := colorFromNSColor(0); got != 0 {
			t.Errorf("colorFromNSColor(0) = %#08x, want 0", uint32(got))
		}
		for _, want := range cases {
			if got := colorFromNSColor(nsColor(want)); got != want {
				t.Errorf("round-trip %#08x = %#08x", uint32(want), uint32(got))
			}
		}
	})
}

func TestSystemAccentFollowsAppleAccentColorDefault(t *testing.T) {
	var hasDefault bool
	var lightAccent, darkAccent driver.Color
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		defaults := objc.ID(apple.Class("NSUserDefaults")).Send(sel("standardUserDefaults"))
		hasDefault = defaults.Send(sel("objectForKey:"), apple.NSString("AppleAccentColor")) != 0

		prev := nsApp().Send(sel("appearance"))
		defer nsApp().Send(sel("setAppearance:"), prev)

		setAppearance(driver.AppearanceLight)
		lightAccent = systemAccent()
		setAppearance(driver.AppearanceDark)
		darkAccent = systemAccent()
	})
	if !hasDefault {
		if lightAccent != 0 || darkAccent != 0 {
			t.Errorf("without AppleAccentColor: got light=%#08x dark=%#08x, want 0", uint32(lightAccent), uint32(darkAccent))
		}
		return
	}
	if lightAccent == 0 || lightAccent&0xff != 0xff {
		t.Errorf("with AppleAccentColor: lightAccent = %#08x, want opaque non-zero color", uint32(lightAccent))
	}
	if lightAccent != darkAccent {
		t.Errorf("systemAccent changed across forced appearances: light=%#08x dark=%#08x", uint32(lightAccent), uint32(darkAccent))
	}
}
