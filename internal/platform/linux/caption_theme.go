package linux

import (
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/caption"
)

// Native Linux (GTK 4 / GNOME Adwaita) hidden-titlebar window control sizing.
// Each button sits in caption.ButtonSize's 32pt hit slot with a 24pt circular
// visual pill centered inside it, matching GTK 4's windowcontrols button
// (min-width: 24px; min-height: 24px; border-radius: 100%).
const (
	linuxCaptionCircleSize driver.Points = 24
	linuxCaptionGlyphSize  driver.Points = 9

	// Adwaita default light/dark foregrounds used only when GTK theme color
	// lookup is unavailable.
	adwaitaLightFg driver.Color = 0x2e3436ff
	adwaitaDarkFg  driver.Color = 0xeeeeecff
)

// captionPalette holds the theme-derived colors for Linux's hidden-titlebar
// window buttons.
type captionPalette struct {
	fg         driver.Color
	inactiveFg driver.Color
	disabledFg driver.Color
}

// resolveCaptionPalette builds a captionPalette from GTK named theme colors
// (headerbar_fg_color, window_fg_color, theme_fg_color,
// theme_unfocused_fg_color, insensitive_fg_color) and the window widget's
// resolved foreground color, falling back to Adwaita light/dark colors when
// GTK cannot supply them.
func resolveCaptionPalette(dark bool, lookup func(name string) (driver.Color, bool), widgetColor func() (driver.Color, bool)) captionPalette {
	var fg driver.Color
	if lookup != nil {
		for _, name := range []string{"headerbar_fg_color", "window_fg_color", "theme_fg_color"} {
			if c, ok := lookup(name); ok && c&0xff != 0 {
				fg = c
				break
			}
		}
	}
	if fg == 0 && widgetColor != nil {
		if c, ok := widgetColor(); ok && c&0xff != 0 {
			fg = c
		}
	}
	if fg == 0 {
		if dark {
			fg = adwaitaDarkFg
		} else {
			fg = adwaitaLightFg
		}
	}

	inactiveFg := colorWithAlpha(fg, 0.55)
	if lookup != nil {
		if c, ok := lookup("theme_unfocused_fg_color"); ok && c&0xff != 0 {
			inactiveFg = c
		}
	}

	disabledFg := colorWithAlpha(fg, 0.35)
	if lookup != nil {
		if c, ok := lookup("insensitive_fg_color"); ok && c&0xff != 0 {
			disabledFg = c
		}
	}

	return captionPalette{
		fg:         fg,
		inactiveFg: inactiveFg,
		disabledFg: disabledFg,
	}
}

// background returns the theme-derived fill behind a Linux caption button:
// subtle circular pill at rest in WindowControlsDefault, deepening on hover
// and press without Windows' hardcoded red close fill.
func (p captionPalette) background(style driver.WindowControlsStyle, hovered, pressed, enabled, inactive bool) driver.Color {
	if !enabled {
		return 0
	}
	switch {
	case hovered && pressed:
		return colorWithAlpha(p.fg, 0.28)
	case hovered:
		return colorWithAlpha(p.fg, 0.16)
	case style == driver.WindowControlsSystem:
		return 0
	case inactive:
		return colorWithAlpha(p.fg, 0.04)
	default:
		return colorWithAlpha(p.fg, 0.08)
	}
}

// foreground returns the glyph color for a Linux caption button.
func (p captionPalette) foreground(hovered, enabled, inactive bool) driver.Color {
	switch {
	case !enabled:
		return p.disabledFg
	case inactive && !hovered:
		return p.inactiveFg
	default:
		return p.fg
	}
}

// captionButtonVisual returns the drawn box for a Linux caption button inside
// its hit slot (x, y, w, h) and whether it is drawn as a full circle.
func captionButtonVisual(style driver.WindowControlsStyle, x, y, w, h, circle driver.Points) (bx, by, bw, bh driver.Points, circular bool) {
	if style == driver.WindowControlsSystem {
		return x, y, w, h, false
	}
	size := min(circle, w, h)
	if size <= 0 {
		return x, y, w, h, false
	}
	return x + (w-size)/2, y + (h-size)/2, size, size, true
}

// captionGlyphSize returns the glyph side length in points for style.
func captionGlyphSize(style driver.WindowControlsStyle) driver.Points {
	if style == driver.WindowControlsSystem {
		return caption.GlyphSize
	}
	return linuxCaptionGlyphSize
}

// colorWithAlpha scales c's alpha channel by factor, clamping to [0, 255].
func colorWithAlpha(c driver.Color, factor float64) driver.Color {
	a := math.Round(float64(c&0xff) * factor)
	switch {
	case a <= 0:
		return c &^ 0xff
	case a >= 255:
		return c&^0xff | 0xff
	default:
		return c&^0xff | driver.Color(uint32(a))
	}
}
