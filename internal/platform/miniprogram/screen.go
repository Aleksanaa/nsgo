package miniprogram

import (
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webstyle"
)

// A mini game has no render layer: the screen painter draws the mounted views onto a 2D context, the game's screen canvas, every frame something changed, as the render layer's CSS would. It draws each view's box (shadows, background, gradients, border and outline, with its corners), its animated values, transform and opacity, its text, field, image or canvas, and its children, clipped and scrolled, then the modals over the root. It is plain Go over a context, so tests run it against a recording; nsgo dev -automation's screenshots draw with it too.

// screenContext is a 2D context: a canvas's, or a test's recording.
type screenContext interface {
	set(prop string, value any)
	call(method string, args ...any)
	// gradient returns a fill style painting p over a box of w × h at the origin.
	gradient(p *driver.GradientPaint, w, h float64) any
	// textWidth measures text in the context's font.
	textWidth(text string) float64
}

// screenContent draws what a view holds besides its box and text, its origin at the context's: a canvas's drawing at its content size, and an image view's picture fitted in box. Each reports false while an image it draws loads.
type screenContent interface {
	drawing(v *view, size driver.Size) bool
	image(v *view, c *driver.ImageConfig, box driver.Size) bool
}

// screenPainter paints a mounter's views.
type screenPainter struct {
	m       *mounter
	ctx     screenContext
	content screenContent
	// ratio is the context's pixels per point.
	ratio float64
	// animating is set by paint when what it drew moves on by itself: a keyframe animation or a modal coming in.
	animating bool
	// waiting are the views paint left unfinished as an image they draw loads.
	waiting []driver.NodeID
}

// paint draws the views over size points of background.
func (p *screenPainter) paint(size driver.Size, background driver.Color) {
	p.animating = false
	p.waiting = p.waiting[:0]
	c := p.ctx
	ratio := p.ratio
	if ratio <= 0 {
		ratio = 1
	}
	c.call("setTransform", ratio, 0.0, 0.0, ratio, 0.0, 0.0)
	c.set("globalAlpha", 1.0)
	c.set("globalCompositeOperation", "source-over")
	w, h := float64(size.Width), float64(size.Height)
	c.call("clearRect", 0.0, 0.0, w, h)
	if background&0xff != 0 {
		c.set("fillStyle", webstyle.Color(background))
		c.call("fillRect", 0.0, 0.0, w, h)
	}
	if root := p.m.view(p.m.root); root != nil {
		p.view(root, 1)
	}
	for _, modal := range p.m.modals {
		p.view(modal, 1)
	}
}

// view paints v and its children at alpha, in its parent's coordinates.
func (p *screenPainter) view(v *view, alpha float64) {
	m := p.m
	st := m.shownStyle(v)
	if st.Hidden {
		return
	}
	f := m.shownFrame(v)
	w, h := float64(f.Size.Width), float64(f.Size.Height)
	c := p.ctx
	c.call("save")
	defer c.call("restore")
	c.call("translate", float64(f.Origin.X), float64(f.Origin.Y))
	if a, b, cc, d, e, ff, ok := st.Matrix(f.Size).Affine(); ok && (a != 1 || b != 0 || cc != 0 || d != 1 || e != 0 || ff != 0) {
		c.call("transform", a, b, cc, d, e, ff)
	}
	alpha *= p.presented(v, w, h)
	alpha *= p.keyframe(v, &st, w, h)
	alpha *= math.Min(math.Max(float64(st.Opacity), 0), 1)
	if alpha <= 0 {
		return
	}
	c.set("globalAlpha", alpha)
	if st.BlendMode != driver.BlendNormal {
		c.set("globalCompositeOperation", compositeOf(st.BlendMode))
	}
	radii := st.Radii(f.Size)
	p.shadows(&st, w, h, radii, false)
	if st.Background&0xff != 0 {
		roundRect(c, 0, 0, w, h, radii)
		c.set("fillStyle", webstyle.Color(st.Background))
		c.call("fill")
	}
	if e := st.Effects; e != nil {
		for i := len(e.Gradients) - 1; i >= 0; i-- {
			roundRect(c, 0, 0, w, h, radii)
			c.set("fillStyle", c.gradient(&e.Gradients[i], w, h))
			c.call("fill")
		}
	}
	p.shadows(&st, w, h, radii, true)
	p.border(&st, w, h, radii)
	p.outline(st.Outline, w, h, radii)
	border := st.BorderWidths()
	if st.Clip || v.kind == driver.KindScroll {
		x, y, cw, ch, inner := st.ClipBox(f.Size)
		roundRect(c, x, y, cw, ch, driver.Corners{TopLeft: driver.Points(min(inner[0][0], inner[0][1])),
			TopRight: driver.Points(min(inner[1][0], inner[1][1])), BottomRight: driver.Points(min(inner[2][0], inner[2][1])),
			BottomLeft: driver.Points(min(inner[3][0], inner[3][1]))})
		c.call("clip")
	}
	content := driver.Size{Width: max(f.Size.Width-border.Left-border.Right, 0), Height: max(f.Size.Height-border.Top-border.Bottom, 0)}
	switch {
	case v.kind == driver.KindText && v.layout != nil && v.text != nil:
		p.text(v)
	case v.kind == driver.KindInput && v.inputConfig != nil:
		p.input(v)
	case v.kind == driver.KindCanvas && v.drawing != nil && content.Width > 0 && content.Height > 0:
		c.call("save")
		c.call("translate", float64(border.Left), float64(border.Top))
		if !p.content.drawing(v, content) {
			p.waiting = append(p.waiting, v.id)
		}
		c.call("restore")
	case v.image != nil && (v.image.Source.URI != "" || len(v.image.Source.Data) > 0 || v.image.Source.Pixels != nil):
		c.call("save")
		c.call("translate", float64(border.Left), float64(border.Top))
		if !p.content.image(v, v.image, content) {
			p.waiting = append(p.waiting, v.id)
		}
		c.call("restore")
	}
	if v.kind == driver.KindScroll {
		c.call("translate", 0-float64(v.offset.X), 0-float64(v.offset.Y))
	}
	for _, child := range v.children {
		if child.kind != driver.KindModal {
			p.view(child, alpha)
		}
	}
}

// presented is the opacity of a modal coming in, which it moves as it slides in.
func (p *screenPainter) presented(v *view, w, h float64) float64 {
	if v.kind != driver.KindModal {
		return 1
	}
	pr, ok := p.m.presenting[v.id]
	if !ok {
		return 1
	}
	p.animating = true
	t := 0.0
	if pr.started && pr.dur > 0 {
		t = math.Min(math.Max(1-float64(pr.end-p.m.now)/float64(pr.dur), 0), 1)
	}
	anim := v.modal
	if anim == driver.ModalSlide && p.m.reduce {
		anim = driver.ModalFade
	}
	if anim == driver.ModalSlide {
		e := driver.Curve{X1: 0.2, Y1: 0.8, X2: 0.2, Y2: 1}.At(t)
		p.ctx.call("translate", 0.0, (1-e)*h)
		return 1
	}
	return driver.EaseOut.At(t)
}

// keyframe moves v as its keyframe animation is now, and returns the opacity it multiplies.
func (p *screenPainter) keyframe(v *view, st *driver.ViewStyle, w, h float64) float64 {
	a := st.Animation
	if d, _ := a.Cycle(); d <= 0 || p.m.reduce {
		return 1
	}
	k, running := a.At(p.m.now - v.animationStart)
	if running {
		p.animating = true
	}
	c := p.ctx
	if k.TranslateY != 0 {
		c.call("translate", 0.0, float64(k.TranslateY)*h)
	}
	if k.Rotate != 0 || k.Scale != 1 {
		c.call("translate", w/2, h/2)
		if k.Rotate != 0 {
			c.call("rotate", float64(k.Rotate)*math.Pi/180)
		}
		if k.Scale != 1 {
			c.call("scale", float64(k.Scale), float64(k.Scale))
		}
		c.call("translate", -w/2, -h/2)
	}
	return math.Min(math.Max(float64(k.Opacity), 0), 1)
}

// shadows draws st's outer shadows, outside its box, or its inset ones, inside it, the first on top.
func (p *screenPainter) shadows(st *driver.ViewStyle, w, h float64, radii driver.Corners, inset bool) {
	var list []driver.BoxShadow
	if e := st.Effects; e != nil {
		list = append(list, e.Shadows...)
	}
	if st.ShadowColor&0xff != 0 && !inset {
		// React Native's radius is the blur's standard deviation, half CSS's blur radius.
		list = append(list, driver.BoxShadow{Offset: st.ShadowOffset, Blur: 2 * st.ShadowRadius, Color: st.ShadowColor})
	}
	c := p.ctx
	const far = 1 << 14
	for _, s := range slices.Backward(list) {
		if s.Inset != inset || s.Color&0xff == 0 {
			continue
		}
		spread := float64(s.Spread)
		c.call("save")
		c.set("shadowColor", webstyle.Color(s.Color))
		c.set("shadowBlur", float64(s.Blur)*p.ratio)
		c.set("shadowOffsetX", float64(s.Offset.X)*p.ratio)
		c.set("shadowOffsetY", float64(s.Offset.Y)*p.ratio)
		c.set("fillStyle", "#000")
		if inset {
			roundRect(c, 0, 0, w, h, radii)
			c.call("clip")
			c.call("beginPath")
			c.call("rect", -far, -far, 2*far, 2*far)
			subpath(c, spread, spread, w-2*spread, h-2*spread, grow(radii, -spread))
			c.call("fill", "evenodd")
		} else {
			// Only what falls outside the box shows, as CSS draws it.
			c.call("beginPath")
			c.call("rect", -far, -far, 2*far, 2*far)
			subpath(c, 0, 0, w, h, radii)
			c.call("clip", "evenodd")
			roundRect(c, 0-spread, 0-spread, w+2*spread, h+2*spread, grow(radii, spread))
			c.call("fill")
		}
		c.call("restore")
	}
}

// border draws st's border inside the box: one stroke along the corners when it is the same all round, else each side.
func (p *screenPainter) border(st *driver.ViewStyle, w, h float64, radii driver.Corners) {
	if st.BorderStyle == driver.BorderNone || st.BorderStyle == driver.BorderHidden {
		return
	}
	b := st.BorderWidths()
	if b == (driver.Edges{}) {
		return
	}
	colors := driver.AllColors(st.BorderColor)
	if st.Borders != (driver.Edges{}) {
		colors = st.BorderColors
	}
	c := p.ctx
	if b == driver.All(b.Top) && colors == driver.AllColors(colors.Top) {
		if colors.Top&0xff == 0 {
			return
		}
		bw := float64(b.Top)
		roundRect(c, bw/2, bw/2, w-bw, h-bw, grow(radii, -bw/2))
		c.set("lineWidth", bw)
		c.set("strokeStyle", webstyle.Color(colors.Top))
		switch st.BorderStyle {
		case driver.BorderDashed:
			c.call("setLineDash", []any{3 * bw, 3 * bw})
		case driver.BorderDotted:
			c.set("lineCap", "round")
			c.call("setLineDash", []any{0.0, 2 * bw})
		}
		c.call("stroke")
		if st.BorderStyle == driver.BorderDashed || st.BorderStyle == driver.BorderDotted {
			c.call("setLineDash", []any{})
			c.set("lineCap", "butt")
		}
		return
	}
	for _, side := range []struct {
		color      driver.Color
		x, y, w, h float64
	}{
		{colors.Top, 0, 0, w, float64(b.Top)},
		{colors.Right, w - float64(b.Right), 0, float64(b.Right), h},
		{colors.Bottom, 0, h - float64(b.Bottom), w, float64(b.Bottom)},
		{colors.Left, 0, 0, float64(b.Left), h},
	} {
		if side.w > 0 && side.h > 0 && side.color&0xff != 0 {
			c.set("fillStyle", webstyle.Color(side.color))
			c.call("fillRect", side.x, side.y, side.w, side.h)
		}
	}
}

// outline strokes o around the box, outside it by its offset.
func (p *screenPainter) outline(o driver.Outline, w, h float64, radii driver.Corners) {
	if !o.Visible() {
		return
	}
	d := float64(o.Offset) + float64(o.Width)/2
	c := p.ctx
	roundRect(c, -d, -d, w+2*d, h+2*d, grow(radii, d))
	c.set("lineWidth", float64(o.Width))
	c.set("strokeStyle", webstyle.Color(o.Color))
	c.call("stroke")
}

// text draws a text's span backgrounds and runs, each at its baseline, with their decorations.
func (p *screenPainter) text(v *view) {
	l, t := v.layout, v.text
	c := p.ctx
	ox, oy := float64(t.Content.Origin.X), float64(t.Content.Origin.Y)
	for _, bg := range l.under {
		r := min(bg.radius, bg.box.Size.Width/2, bg.box.Size.Height/2)
		roundRect(c, ox+float64(bg.box.Origin.X), oy+float64(bg.box.Origin.Y), float64(bg.box.Size.Width), float64(bg.box.Size.Height), driver.AllCorners(r))
		c.set("fillStyle", webstyle.Color(bg.color))
		c.call("fill")
	}
	c.call("save")
	defer c.call("restore")
	if s := t.Shadow; s.Color&0xff != 0 {
		c.set("shadowColor", webstyle.Color(s.Color))
		c.set("shadowBlur", 2*float64(s.Radius)*p.ratio)
		c.set("shadowOffsetX", float64(s.Offset.X)*p.ratio)
		c.set("shadowOffsetY", float64(s.Offset.Y)*p.ratio)
	}
	c.set("textBaseline", "alphabetic")
	c.set("textAlign", "left")
	spaced := false
	for _, r := range l.runs {
		if r.text == "" || r.style < 0 || r.style >= len(l.paints) {
			continue
		}
		pt := l.paints[r.style]
		c.set("font", pt.font)
		c.set("fillStyle", webstyle.Color(pt.color))
		if pt.letterSpacing != 0 || spaced {
			c.set("letterSpacing", webstyle.Px(pt.letterSpacing))
			spaced = pt.letterSpacing != 0
		}
		x, base := ox+float64(r.x), oy+float64(r.y+pt.above)
		c.call("fillText", r.text, x, base)
		if pt.decoration&(driver.TextDecorationUnderline|driver.TextDecorationLineThrough) == 0 {
			continue
		}
		width := c.textWidth(r.text)
		col := pt.decorationColor
		if col == 0 {
			col = pt.color
		}
		size := float64(pt.size)
		thick := math.Max(1, size/14)
		c.set("fillStyle", webstyle.Color(col))
		if pt.decoration&driver.TextDecorationUnderline != 0 {
			c.call("fillRect", x, base+size*0.1, width, thick)
		}
		if pt.decoration&driver.TextDecorationLineThrough != 0 {
			c.call("fillRect", x, base-size*0.3, width, thick)
		}
	}
}

// input draws a text field's value, or its placeholder while it is empty, in its content box: one line centered down it, or a multiline field's lines from its top. The focused field the user can edit has a caret after its text, the host's keyboard editing the text whole; a single line wider than the box is drawn with its end, where the caret is, in view.
func (p *screenPainter) input(v *view) {
	cfg := v.inputConfig
	text, col := v.value, cfg.Style.Color
	if text != "" && cfg.Masked {
		text = strings.Repeat("•", utf8.RuneCountInString(text))
	}
	value := text
	if text == "" {
		text, col = cfg.Placeholder, cfg.PlaceholderColor
		if col == 0 {
			col = cfg.Style.Color&0xffffff00 | (cfg.Style.Color&0xff)/2
		}
	}
	caret := p.m.focused == v && !cfg.HideCaret && !v.inputReadonly && !v.inputDisabled
	if text == "" && !caret {
		return
	}
	c := p.ctx
	box := cfg.Content
	x, y, w, h := float64(box.Origin.X), float64(box.Origin.Y), float64(box.Size.Width), float64(box.Size.Height)
	c.call("save")
	defer c.call("restore")
	c.call("beginPath")
	c.call("rect", x, y, w, h)
	c.call("clip")
	c.set("font", canvasFont(cfg.Style.Font))
	c.set("fillStyle", webstyle.Color(col))
	align, at := "left", x
	switch cfg.Style.Align {
	case driver.TextAlignCenter:
		align, at = "center", x+w/2
	case driver.TextAlignEnd, driver.TextAlignRight:
		align, at = "right", x+w
	}
	if caret && align == "right" {
		// The caret goes after the text, inside the box.
		at -= caretWidth
	}
	c.set("textAlign", align)
	size := float64(cfg.Style.Font.Size)
	lh := float64(cfg.Style.LineHeight)
	if lh <= 0 {
		lh = size * 1.2
	}
	// last is the line the caret ends, and top where that line starts down the box.
	last, top := value, y+h/2-lh/2
	if !cfg.Multiline {
		if caret && align == "left" && value != "" {
			if over := c.textWidth(value) + caretWidth - w; over > 0 {
				at -= over
			}
		}
		if text != "" {
			c.set("textBaseline", "middle")
			c.call("fillText", text, at, y+h/2)
		}
	} else {
		c.set("textBaseline", "top")
		for i, line := range strings.Split(text, "\n") {
			c.call("fillText", line, at, y+float64(i)*lh)
		}
		lines := strings.Split(value, "\n")
		last, top = lines[len(lines)-1], y+float64(len(lines)-1)*lh
	}
	if !caret {
		return
	}
	end := at
	if last != "" {
		switch width := c.textWidth(last); align {
		case "left":
			end += width
		case "center":
			end += width / 2
		}
	}
	c.set("fillStyle", webstyle.Color(caretColor(cfg)))
	c.call("fillRect", end, top+(lh-size*1.2)/2, caretWidth, size*1.2)
}

// caretWidth is how wide a text field's caret is drawn, in points.
const caretWidth = 2.0

// caretColor is the color of cfg's caret: its own, else its selection's, else its accent's, else its text's.
func caretColor(cfg *driver.InputConfig) driver.Color {
	for _, col := range []driver.Color{cfg.CaretColor, cfg.SelectionColor, cfg.AccentColor} {
		if col != 0 {
			return col
		}
	}
	return cfg.Style.Color
}

// compositeOf is the canvas's composite operation for a blend mode, CSS's name but for the two canvases call otherwise.
func compositeOf(b driver.BlendMode) string {
	switch b {
	case driver.BlendPlusLighter:
		return "lighter"
	case driver.BlendPlusDarker:
		return "source-over"
	}
	return b.Name()
}

// grow returns r with each rounded corner d larger, none below 0, as CSS grows a shadow's spread and an outline.
func grow(r driver.Corners, d float64) driver.Corners {
	g := func(x driver.Points) driver.Points {
		if x <= 0 {
			return 0
		}
		return driver.Points(math.Max(0, float64(x)+d))
	}
	return driver.Corners{TopLeft: g(r.TopLeft), TopRight: g(r.TopRight), BottomRight: g(r.BottomRight), BottomLeft: g(r.BottomLeft)}
}

// roundRect begins a path of the box x, y, w × h with corners r.
func roundRect(c screenContext, x, y, w, h float64, r driver.Corners) {
	c.call("beginPath")
	subpath(c, x, y, w, h, r)
}

// subpath adds the box x, y, w × h with corners r to the path.
func subpath(c screenContext, x, y, w, h float64, r driver.Corners) {
	w, h = math.Max(w, 0), math.Max(h, 0)
	if r == (driver.Corners{}) {
		c.call("rect", x, y, w, h)
		return
	}
	half := math.Min(w, h) / 2
	tl := math.Min(float64(r.TopLeft), half)
	tr := math.Min(float64(r.TopRight), half)
	br := math.Min(float64(r.BottomRight), half)
	bl := math.Min(float64(r.BottomLeft), half)
	c.call("moveTo", x+tl, y)
	c.call("lineTo", x+w-tr, y)
	c.call("arcTo", x+w, y, x+w, y+tr, tr)
	c.call("lineTo", x+w, y+h-br)
	c.call("arcTo", x+w, y+h, x+w-br, y+h, br)
	c.call("lineTo", x+bl, y+h)
	c.call("arcTo", x, y+h, x, y+h-bl, bl)
	c.call("lineTo", x, y+tl)
	c.call("arcTo", x, y, x+tl, y, tl)
	c.call("closePath")
}
