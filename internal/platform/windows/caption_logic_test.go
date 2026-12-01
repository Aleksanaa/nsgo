package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A blending caption takes the content's color, a title and buttons that read on it whatever the window's appearance, and the system's colors otherwise (#2852).
func TestCaptionLookFor(t *testing.T) {
	system := func(dark bool) captionLook {
		return captionLook{dark: dark, caption: dwmColorDefault, text: dwmColorDefault}
	}
	for _, c := range []struct {
		name       string
		blends     bool
		background driver.Color
		dark       bool
		want       captionLook
	}{
		{"dark content, light appearance", true, driver.RGB(0x1e2030), false, captionLook{dark: true, caption: 0x30201e, text: 0xffffff}},
		{"light content, dark appearance", true, driver.RGB(0xf3f3f3), true, captionLook{dark: false, caption: 0xf3f3f3, text: 0x000000}},
		{"unknown color", true, 0, true, system(true)},
		{"translucent color", true, driver.RGBA(0x1e2030, 0.5), false, system(false)},
		{"system style", false, driver.RGB(0x1e2030), false, system(false)},
	} {
		if got := captionLookFor(c.blends, c.background, c.dark); got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
