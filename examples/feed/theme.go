package main

import (
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// Material 3 motion curves and transitions.
var (
	// emphasized is Material 3's emphasized decelerate curve.
	emphasized  = core.Curve{X1: 0.05, Y1: 0.7, X2: 0.1, Y2: 1}
	fadeThrough = core.Transition{
		Duration:   250 * time.Millisecond,
		Easing:     emphasized,
		Properties: core.TransitionOpacity | core.TransitionTransform,
	}
	pageTransition = core.Transition{
		Duration:   pageMotion,
		Easing:     emphasized,
		Properties: core.TransitionOpacity | core.TransitionTransform,
	}
)

// Material 3 type scale.
const (
	textTitle     core.Points = 22
	textHeading   core.Points = 18
	textBody      core.Points = 15
	textSecondary core.Points = 13.5
	textCaption   core.Points = 12
)

func lineHeight(size core.Points) core.Points {
	switch size {
	case textTitle:
		return 28
	case textHeading:
		return 24
	case textBody:
		return 22
	case textSecondary:
		return 19
	default:
		return 16
	}
}

func textStyle(size core.Points, weight core.FontWeight) core.Style {
	return core.Style{FontSize: size, LineHeight: lineHeight(size), FontWeight: weight}
}

type schemeRole struct {
	name        string
	light, dark core.Color
}

// Material 3 color roles derived from an emerald seed (#159A6C).
var schemeRoles = []schemeRole{
	{"primary", core.RGB(0x006D49), core.RGB(0x69DBA8)},
	{"on-primary", core.RGB(0xFFFFFF), core.RGB(0x003A22)},
	{"primary-container", core.RGB(0x86F8C3), core.RGB(0x005235)},
	{"on-primary-container", core.RGB(0x002310), core.RGB(0x86F8C3)},
	{"secondary", core.RGB(0x4D6357), core.RGB(0xB4CCBD)},
	{"on-secondary", core.RGB(0xFFFFFF), core.RGB(0x20352A)},
	{"secondary-container", core.RGB(0xCFE9D8), core.RGB(0x364B40)},
	{"on-secondary-container", core.RGB(0x0A1F16), core.RGB(0xCFE9D8)},
	{"tertiary", core.RGB(0x3D6473), core.RGB(0xA5CDDE)},
	{"tertiary-container", core.RGB(0xC0E9FB), core.RGB(0x244C5A)},
	{"on-tertiary-container", core.RGB(0x00202D), core.RGB(0xC0E9FB)},
	{"error", core.RGB(0xBA1A1A), core.RGB(0xFFB3AA)},
	{"background", core.RGB(0xF8FAF6), core.RGB(0x111412)},
	{"on-background", core.RGB(0x191C1A), core.RGB(0xE1E3DF)},
	{"surface", core.RGB(0xF8FAF6), core.RGB(0x111412)},
	{"on-surface", core.RGB(0x191C1A), core.RGB(0xE1E3DF)},
	{"surface-variant", core.RGB(0xDCE5DD), core.RGB(0x404943)},
	{"on-surface-variant", core.RGB(0x404943), core.RGB(0xC0C9C1)},
	{"outline", core.RGB(0x707973), core.RGB(0x8A938C)},
	{"outline-variant", core.RGB(0xC0C9C1), core.RGB(0x404943)},
	{"surface-container-lowest", core.RGB(0xFFFFFF), core.RGB(0x0C0F0D)},
	{"surface-container-low", core.RGB(0xF2F4F0), core.RGB(0x191C1A)},
	{"surface-container", core.RGB(0xECEEEA), core.RGB(0x1D201E)},
	{"surface-container-high", core.RGB(0xE7E9E5), core.RGB(0x272B28)},
	{"surface-container-highest", core.RGB(0xE1E3DF), core.RGB(0x323633)},
}

func newTheme() *core.Theme {
	t := core.DefaultTheme().Clone()
	for _, role := range schemeRoles {
		t.Light.SetColor(role.name, role.light)
		t.Dark.SetColor(role.name, role.dark)
	}
	for _, p := range []*core.Palette{&t.Light, &t.Dark} {
		role := func(name string) core.Color { c, _ := p.Color(name); return c }
		p.Background = role("surface")
		p.Surface = role("surface-container")
		p.SurfaceHover = role("surface-container-low")
		p.SurfacePressed = role("surface-container")
		p.Border = role("outline-variant")
		p.Text = role("on-surface")
		p.TextMuted = role("on-surface-variant")
		p.Accent = role("primary")
		p.AccentText = role("on-primary")
		p.AccentHover = p.AccentText.Faded(0.08).Over(p.Accent)
		p.AccentPressed = p.AccentText.Faded(0.12).Over(p.Accent)
		p.Selection = role("primary-container")
		p.Focus = p.Accent
		p.Scrollbar = role("outline")
		p.Danger = role("error")
	}
	t.Light.SetColor("star", core.RGB(0xF5A623))
	t.Dark.SetColor("star", core.RGB(0xFFC94D))
	return t
}

// Common layout helpers.
var (
	fill    = core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0), MinWidth: core.Pt(0)}
	fillAbs = core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0)}
	spacer  = core.View{Style: core.Style{FlexGrow: 1}}
)

func row(s core.Style, class string, children ...core.Node) core.View {
	s.Direction = core.Row
	return core.View{Class: class, Style: s, Children: children}
}

func column(s core.Style, class string, children ...core.Node) core.View {
	return core.View{Class: class, Style: s, Children: children}
}

func label(content string, size core.Points, weight core.FontWeight, class string) core.Text {
	return core.Text{Content: content, Class: class, Style: textStyle(size, weight)}
}

func icon(svg *core.SVG, size core.Points, class string) core.Icon {
	return core.Icon{SVG: svg, Class: class, Style: core.Style{Width: core.Pt(size), Height: core.Pt(size), FlexShrink: core.NoShrink}}
}

func iconToggle(svg *core.SVG, size core.Points, on func() bool, onClass, offClass string) core.Node {
	return core.Dynamic(func(*core.Scope) core.Node {
		if on() {
			return icon(svg, size, onClass)
		}
		return icon(svg, size, offClass)
	})
}

// pressable adds Material 3 feedback (Android ripple and desktop hover tint)
// without changing the system arrow cursor.
func pressable(v core.View, hoverable bool) core.View {
	v.Android.Ripple = &core.Ripple{}
	if !hoverable {
		return v
	}
	v.Style.Group = "press"
	layer := core.View{
		Class:         "bg-on-surface",
		PointerEvents: core.PointerEventsNone,
		Style: fillAbs.Merge(core.Style{
			CornerRadius: v.Style.CornerRadius,
			CornerRadii:  v.Style.CornerRadii,
			BorderCurve:  v.Style.BorderCurve,
			Opacity:      core.Alpha(0),
			GroupStyle: &core.GroupStyle{
				Name:  "press",
				Hover: &core.Style{Opacity: core.Alpha(0.06)},
			},
		}),
	}
	v.Children = append(v.Children[:len(v.Children):len(v.Children)], layer)
	return v
}

func absPoints(x core.Points) core.Points {
	if x < 0 {
		return -x
	}
	return x
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

func shown(on bool) float32 {
	if on {
		return 1
	}
	return 0
}
