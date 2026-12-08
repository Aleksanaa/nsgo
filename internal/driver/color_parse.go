package driver

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// parseSVGColor reads a hex color, rgb(), rgba(), hsl(), hsla(), a CSS
// color name or transparent. A malformed hex color is an error; anything
// else it does not read reports ok false.
func parseSVGColor(v string) (c Color, ok bool, err error) {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, "#") {
		c, err := parseSVGHex(v[1:])
		return c, err == nil, err
	}
	lower := strings.ToLower(v)
	if open := strings.IndexByte(lower, '('); open > 0 && strings.HasSuffix(lower, ")") && strings.TrimSpace(lower[:open]) == "color-mix" {
		return cssColorMix(lower[open+1 : len(lower)-1])
	}
	if open := strings.IndexByte(lower, '('); open > 0 && strings.HasSuffix(lower, ")") {
		args := strings.FieldsFunc(lower[open+1:len(lower)-1], func(r rune) bool {
			return r == ',' || r == '/' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
		})
		switch strings.TrimSpace(lower[:open]) {
		case "rgb", "rgba":
			return cssRGB(args)
		case "hsl", "hsla":
			return cssHSL(args)
		case "oklab":
			return cssOklab(args, ColorSpaceOklab)
		case "oklch":
			return cssOklab(args, ColorSpaceOklch)
		}
		return 0, false, nil
	}
	if lower == "transparent" {
		return 0, true, nil
	}
	if i := strings.Index(cssColorNames, " "+lower+":"); i >= 0 {
		hex := cssColorNames[i+len(lower)+2:]
		n, err := strconv.ParseUint(hex[:6], 16, 32)
		if err == nil {
			return RGB(uint32(n)), true, nil
		}
	}
	return 0, false, nil
}

func parseSVGHex(h string) (Color, error) {
	var r, g, b, a uint32
	a = 0xff
	switch len(h) {
	case 3, 4:
		v, err := strconv.ParseUint(h, 16, 16)
		if err != nil {
			return 0, err
		}
		n := func(shift uint) uint32 { return uint32(v>>shift&0xf) * 0x11 }
		r, g, b = n(8), n(4), n(0)
		if len(h) == 4 {
			r, g, b = n(12), n(8), n(4)
			a = n(0)
		}
	case 6, 8:
		v, err := strconv.ParseUint(h, 16, 64)
		if err != nil {
			return 0, err
		}
		if len(h) == 8 {
			r, g, b, a = uint32(v>>24&0xff), uint32(v>>16&0xff), uint32(v>>8&0xff), uint32(v&0xff)
		} else {
			v <<= 8
			r, g, b = uint32(v>>24&0xff), uint32(v>>16&0xff), uint32(v>>8&0xff)
		}
	default:
		return 0, fmt.Errorf("bad color %q", h)
	}
	return Color(r<<24 | g<<16 | b<<8 | a), nil
}

// cssChannel reads a channel: a number up to scale, or a percentage.
func cssChannel(v string, scale float64) (float64, bool) {
	pct := strings.HasSuffix(v, "%")
	if pct {
		v = v[:len(v)-1]
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil || n != n {
		return 0, false
	}
	if pct {
		n = n / 100 * scale
	}
	return min(max(n/scale, 0), 1), true
}

// cssAlpha reads the optional alpha argument at args[i].
func cssAlpha(args []string, i int) (float64, bool) {
	if len(args) <= i {
		return 1, true
	}
	return cssChannel(args[i], 1)
}

func cssRGB(args []string) (Color, bool, error) {
	if len(args) < 3 || len(args) > 4 {
		return 0, false, nil
	}
	var ch [4]float64
	for i := range 3 {
		n, ok := cssChannel(args[i], 255)
		if !ok {
			return 0, false, nil
		}
		ch[i] = n
	}
	a, ok := cssAlpha(args, 3)
	if !ok {
		return 0, false, nil
	}
	ch[3] = a
	return packColor(ch), true, nil
}

func cssHSL(args []string) (Color, bool, error) {
	if len(args) < 3 || len(args) > 4 {
		return 0, false, nil
	}
	hue := args[0]
	turns := 1.0 / 360
	for _, u := range []struct {
		suffix string
		turns  float64
	}{{"deg", 1.0 / 360}, {"grad", 1.0 / 400}, {"rad", 1 / (2 * math.Pi)}, {"turn", 1}} {
		if strings.HasSuffix(hue, u.suffix) {
			hue, turns = hue[:len(hue)-len(u.suffix)], u.turns
			break
		}
	}
	h, err := strconv.ParseFloat(hue, 64)
	if err != nil || h != h || math.IsInf(h, 0) {
		return 0, false, nil
	}
	h *= turns
	h -= math.Floor(h)
	s, ok1 := cssChannel(args[1], 100)
	l, ok2 := cssChannel(args[2], 100)
	a, ok3 := cssAlpha(args, 3)
	if !ok1 || !ok2 || !ok3 {
		return 0, false, nil
	}
	f := func(n float64) float64 {
		k := math.Mod(n+h*12, 12)
		return l - s*min(l, 1-l)*max(-1, min(k-3, 9-k, 1))
	}
	return packColor([4]float64{f(0), f(8), f(4), a}), true, nil
}

func packColor(ch [4]float64) Color {
	var c uint32
	for _, v := range ch {
		c = c<<8 | uint32(min(max(v, 0), 1)*255+0.5)
	}
	return Color(c)
}

// cssColorNames are CSS's named colors, each as " name:rrggbb".
const cssColorNames = " aliceblue:f0f8ff antiquewhite:faebd7 aqua:00ffff aquamarine:7fffd4" +
	" azure:f0ffff beige:f5f5dc bisque:ffe4c4 black:000000 blanchedalmond:ffebcd blue:0000ff" +
	" blueviolet:8a2be2 brown:a52a2a burlywood:deb887 cadetblue:5f9ea0 chartreuse:7fff00" +
	" chocolate:d2691e coral:ff7f50 cornflowerblue:6495ed cornsilk:fff8dc crimson:dc143c" +
	" cyan:00ffff darkblue:00008b darkcyan:008b8b darkgoldenrod:b8860b darkgray:a9a9a9" +
	" darkgreen:006400 darkgrey:a9a9a9 darkkhaki:bdb76b darkmagenta:8b008b darkolivegreen:556b2f" +
	" darkorange:ff8c00 darkorchid:9932cc darkred:8b0000 darksalmon:e9967a darkseagreen:8fbc8f" +
	" darkslateblue:483d8b darkslategray:2f4f4f darkslategrey:2f4f4f darkturquoise:00ced1" +
	" darkviolet:9400d3 deeppink:ff1493 deepskyblue:00bfff dimgray:696969 dimgrey:696969" +
	" dodgerblue:1e90ff firebrick:b22222 floralwhite:fffaf0 forestgreen:228b22 fuchsia:ff00ff" +
	" gainsboro:dcdcdc ghostwhite:f8f8ff gold:ffd700 goldenrod:daa520 gray:808080 green:008000" +
	" greenyellow:adff2f grey:808080 honeydew:f0fff0 hotpink:ff69b4 indianred:cd5c5c" +
	" indigo:4b0082 ivory:fffff0 khaki:f0e68c lavender:e6e6fa lavenderblush:fff0f5" +
	" lawngreen:7cfc00 lemonchiffon:fffacd lightblue:add8e6 lightcoral:f08080 lightcyan:e0ffff" +
	" lightgoldenrodyellow:fafad2 lightgray:d3d3d3 lightgreen:90ee90 lightgrey:d3d3d3" +
	" lightpink:ffb6c1 lightsalmon:ffa07a lightseagreen:20b2aa lightskyblue:87cefa" +
	" lightslategray:778899 lightslategrey:778899 lightsteelblue:b0c4de lightyellow:ffffe0" +
	" lime:00ff00 limegreen:32cd32 linen:faf0e6 magenta:ff00ff maroon:800000" +
	" mediumaquamarine:66cdaa mediumblue:0000cd mediumorchid:ba55d3 mediumpurple:9370db" +
	" mediumseagreen:3cb371 mediumslateblue:7b68ee mediumspringgreen:00fa9a" +
	" mediumturquoise:48d1cc mediumvioletred:c71585 midnightblue:191970 mintcream:f5fffa" +
	" mistyrose:ffe4e1 moccasin:ffe4b5 navajowhite:ffdead navy:000080 oldlace:fdf5e6" +
	" olive:808000 olivedrab:6b8e23 orange:ffa500 orangered:ff4500 orchid:da70d6" +
	" palegoldenrod:eee8aa palegreen:98fb98 paleturquoise:afeeee palevioletred:db7093" +
	" papayawhip:ffefd5 peachpuff:ffdab9 peru:cd853f pink:ffc0cb plum:dda0dd powderblue:b0e0e6" +
	" purple:800080 rebeccapurple:663399 red:ff0000 rosybrown:bc8f8f royalblue:4169e1" +
	" saddlebrown:8b4513 salmon:fa8072 sandybrown:f4a460 seagreen:2e8b57 seashell:fff5ee" +
	" sienna:a0522d silver:c0c0c0 skyblue:87ceeb slateblue:6a5acd slategray:708090" +
	" slategrey:708090 snow:fffafa springgreen:00ff7f steelblue:4682b4 tan:d2b48c teal:008080" +
	" thistle:d8bfd8 tomato:ff6347 turquoise:40e0d0 violet:ee82ee wheat:f5deb3 white:ffffff" +
	" whitesmoke:f5f5f5 yellow:ffff00 yellowgreen:9acd32"

// ParseColor reads a CSS color: hex, rgb(), rgba(), hsl(), hsla(), a
// color name, transparent or currentColor, which is CurrentColor, as is
// a color-mix() of it a mark ResolveCurrent reads.
func ParseColor(s string) (Color, error) {
	c, ok, err := parseCSSColor(s)
	if err == nil && !ok {
		err = fmt.Errorf("driver: %q is no CSS color", s)
	}
	return c, err
}

// cssOklab reads oklab(L a b [/ alpha]) or oklch(L C H [/ alpha]): L a
// number from 0 to 1 or a percentage, a and b or C numbers (a percentage
// of 0.4), H in degrees.
func cssOklab(args []string, space ColorSpace) (Color, bool, error) {
	if len(args) != 3 && len(args) != 4 {
		return 0, false, nil
	}
	var v [3]float64
	for i := range 3 {
		a := strings.TrimSuffix(args[i], "deg")
		pct := strings.HasSuffix(a, "%")
		n, err := strconv.ParseFloat(strings.TrimSuffix(a, "%"), 64)
		if err != nil {
			if a == "none" {
				continue
			}
			return 0, false, nil
		}
		if pct {
			n /= 100
			if i > 0 {
				n *= 0.4
			}
		}
		v[i] = n
	}
	alpha := 1.0
	if len(args) == 4 {
		a, ok := cssChannel(args[3], 1)
		if !ok {
			return 0, false, nil
		}
		alpha = a
	}
	r, g, b := fromSpace(v, space)
	clamp := func(x float64) float64 { return math.Min(math.Max(x, 0), 1) }
	return packColor([4]float64{clamp(r), clamp(g), clamp(b), clamp(alpha)}), true, nil
}

// cssColorMix reads color-mix()'s arguments: "in <space>, <color> [p%],
// <color> [p%]", as CSS Color 5 mixes them.
func cssColorMix(args string) (Color, bool, error) {
	var parts []string
	depth, start := 0, 0
	for i, c := range args {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(args[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(args[start:]))
	if len(parts) != 3 || !strings.HasPrefix(parts[0], "in ") {
		return 0, false, nil
	}
	method := strings.Fields(parts[0])
	space := map[string]ColorSpace{"srgb": ColorSpaceSRGB, "srgb-linear": ColorSpaceLinearSRGB,
		"oklab": ColorSpaceOklab, "oklch": ColorSpaceOklch, "xyz": ColorSpaceLinearSRGB,
		"xyz-d65": ColorSpaceLinearSRGB, "hsl": ColorSpaceSRGB, "hwb": ColorSpaceSRGB, "lab": ColorSpaceOklab,
		"lch": ColorSpaceOklch}
	sp, ok := space[method[1]]
	if !ok {
		return 0, false, nil
	}
	read := func(p string) (Color, float64, bool, bool) {
		pct, has := 0.0, false
		if i := strings.LastIndexByte(p, ' '); i > 0 && strings.HasSuffix(p, "%") && !strings.HasSuffix(p, ")") {
			n, err := strconv.ParseFloat(strings.TrimSuffix(p[i+1:], "%"), 64)
			if err != nil {
				return 0, 0, false, false
			}
			pct, has, p = n/100, true, strings.TrimSpace(p[:i])
		}
		c, ok, err := parseCSSColor(p)
		if err != nil || !ok {
			return 0, 0, false, false
		}
		return c, pct, has, true
	}
	c1, p1, has1, ok1 := read(parts[1])
	c2, p2, has2, ok2 := read(parts[2])
	if !ok1 || !ok2 {
		return 0, false, nil
	}
	switch {
	case !has1 && !has2:
		p1, p2 = 0.5, 0.5
	case !has2:
		p2 = 1 - p1
	case !has1:
		p1 = 1 - p2
	}
	sum := p1 + p2
	if sum <= 0 {
		return 0, false, nil
	}
	m := colorMix{a: c1, b: c2, t: float32(p2 / sum), scale: float32(min(sum, 1)), space: sp}
	if hasCurrent(c1) || hasCurrent(c2) {
		return m.mark(), true, nil
	}
	return m.color(), true, nil
}

// parseCSSColor is parseSVGColor with currentColor, which SVG's paints
// read themselves.
func parseCSSColor(s string) (Color, bool, error) {
	if strings.EqualFold(strings.TrimSpace(s), "currentColor") {
		return CurrentColor, true, nil
	}
	return parseSVGColor(s)
}

// CurrentColor, in a style's colors other than the text color itself, is the text color the view has: its own, else the one it inherits, else the engine's default text color, as CSS's currentColor. It never draws as itself.
const CurrentColor Color = 0x00000001

// A color-mix() of currentColor waits for the text color as a mark: a
// color with no alpha, which draws nothing and so is free, in the range
// of mixMark, holding its index in currentMixes.
const (
	mixMark Color = 0x7f000000
	mixMask Color = 0xff0000ff
)

// colorMix is a color-mix(): b at t over a, its alpha scaled by scale,
// as percentages that add to less than 100% do.
type colorMix struct {
	a, b     Color
	t, scale float32
	space    ColorSpace
}

func (m colorMix) color() Color {
	c := MixColors(m.a, m.b, m.t, m.space)
	if m.scale >= 1 {
		return c
	}
	r, g, b, a := c.Components()
	return packColor([4]float64{r, g, b, a * float64(m.scale)})
}

var currentMixes struct {
	sync.RWMutex
	list  []colorMix
	index map[colorMix]int
}

// mark returns m's mark, the same for the same mix. Apps that write
// more mixes than a mark holds get transparent for the rest.
func (m colorMix) mark() Color {
	mixes := &currentMixes
	mixes.Lock()
	defer mixes.Unlock()
	i, ok := mixes.index[m]
	if !ok {
		if len(mixes.list) >= 1<<16 {
			return 0
		}
		if mixes.index == nil {
			mixes.index = map[colorMix]int{}
		}
		i = len(mixes.list)
		mixes.list = append(mixes.list, m)
		mixes.index[m] = i
	}
	return mixMark | Color(i)<<8
}

func isCurrentMix(c Color) bool { return c&mixMask == mixMark }

func hasCurrent(c Color) bool { return c == CurrentColor || isCurrentMix(c) }

// ResolveCurrent returns c with CurrentColor, or the marks of its mixes,
// replaced by color.
func ResolveCurrent(c, color Color) Color {
	switch {
	case c == CurrentColor:
		return color
	case !isCurrentMix(c):
		return c
	}
	mixes := &currentMixes
	mixes.RLock()
	i := int(c >> 8 & 0xffff)
	if i >= len(mixes.list) {
		mixes.RUnlock()
		return c
	}
	m := mixes.list[i]
	mixes.RUnlock()
	m.a, m.b = ResolveCurrent(m.a, color), ResolveCurrent(m.b, color)
	return m.color()
}
