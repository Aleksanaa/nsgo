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
	// beginLayer has what is drawn next go to a transparent layer the size of the context at transform m, until endLayer; it reports false where the context has no layers, and what is drawn next goes straight on.
	beginLayer(m affine) bool
	// endLayer draws the layer begun last onto what it was begun over, at alpha with the composite operation.
	endLayer(alpha float64, composite string)
}

// affine is a 2D context's transform, a, b, c, d, e and f as setTransform takes them.
type affine [6]float64

// times is m followed by n, as a context's transform(n) leaves it at m.
func (m affine) times(n affine) affine {
	return affine{m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1], m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5]}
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
	// mat is the context's transform as the painter has moved it, which shadows need to place what they draw.
	mat affine
	// gl, set in a mini game built with shaders, draws shader views, GPU views and effects; without it the painter leaves them out.
	gl screenGL
	// segment is the run of 2D drawing this walk draws where gl is set: what comes after that many GL items and before the next, item. The game walks the views once per segment, drawing GL's item between them, so GL's pictures stay in their place among the views (minigame_gl.go).
	segment int
	seen    int
	item    glItem
	// real is the context paint was given, which a muted one draws nothing on (muted).
	real screenContext
	// clip is the box of the screen's pixels the views being drawn are clipped to, x0, y0, x1 and y1, as far as their boxes go.
	clip [4]float64
}

// glKind is how a view draws through GL: not at all, its own picture (a shader or a GPU view), its children through an effect, or the friend ranking's shared canvas.
type glKind uint8

const (
	glNone glKind = iota
	glFill
	glEffect
	// glRanking is an image view showing the friend ranking (package miniprogram's RankingImage): its shared canvas may not be drawn onto the offscreen 2D canvas a game drawing with WebGL paints on, so GL takes it as a texture, which WeChat's open data guide allows.
	glRanking
)

// glItem is a view GL draws, where the painter came to it: its box of size points at the pixels' transform mat, its clip and its alpha.
type glItem struct {
	v     *view
	kind  glKind
	size  driver.Size
	mat   affine
	clip  [4]float64
	alpha float64
}

// screenGL is what a mini game draws through WebGL.
type screenGL interface {
	// kind is how v draws through it.
	kind(v *view) glKind
	// picture returns the context an effect's children are painted into for v of w × h points, cleared, with the transform from v's points to its pixels; false where v has none.
	picture(v *view, w, h float64) (screenContext, affine, bool)
}

// muted is a context that draws nothing and keeps its state: the views of a segment the walk does not draw.
type muted struct{ screenContext }

func (c muted) call(method string, args ...any) {
	switch method {
	case "fill", "stroke", "fillRect", "strokeRect", "clearRect", "fillText", "strokeText", "drawImage", "putImageData":
		return
	}
	c.screenContext.call(method, args...)
}

// beginLayer draws no layer: a layer draws itself on the context it ends on, which a view the walk does not draw must not.
func (muted) beginLayer(affine) bool { return false }

// paint draws the views over size points of background.
func (p *screenPainter) paint(size driver.Size, background driver.Color) {
	p.animating = false
	p.waiting = p.waiting[:0]
	ratio := p.ratio
	if ratio <= 0 {
		ratio = 1
	}
	p.real, p.seen, p.item = p.ctx, 0, glItem{}
	p.clip = [4]float64{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}
	defer func() { p.ctx = p.real }()
	if p.gl != nil && p.segment > 0 {
		p.ctx = muted{p.real}
	}
	c := p.ctx
	c.call("setTransform", ratio, 0.0, 0.0, ratio, 0.0, 0.0)
	p.mat = affine{ratio, 0, 0, ratio, 0, 0}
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
	saved := p.mat
	defer func() { p.mat = saved }()
	p.translate(float64(f.Origin.X), float64(f.Origin.Y))
	if a, b, cc, d, e, ff, ok := st.Matrix(f.Size).Affine(); ok && (a != 1 || b != 0 || cc != 0 || d != 1 || e != 0 || ff != 0) {
		p.transform(affine{a, b, cc, d, e, ff})
	}
	own := p.presented(v, w, h)
	own *= p.keyframe(v, &st, w, h)
	own *= math.Min(math.Max(float64(st.Opacity), 0), 1)
	alpha *= own
	if alpha <= 0 {
		return
	}
	composite := "source-over"
	if st.BlendMode != driver.BlendNormal {
		composite = compositeOf(st.BlendMode)
	}
	// A view fading or blending with children draws as one, as CSS's opacity and mix-blend-mode composite the group: its box and children go to a layer drawn once at its alpha, not each at it over the others.
	gk := glNone
	if p.gl != nil {
		gk = p.gl.kind(v)
	}
	// A layer is a 2D canvas, which GL's pictures cannot go into, and the friend ranking's shared canvas may not be drawn onto: a group holding either draws each part at its alpha.
	if (own < 1 || composite != "source-over") && hasChildren(v) && !p.holdsGL(v) && !holdsRanking(v) && c.beginLayer(p.mat) {
		defer c.endLayer(alpha, composite)
		alpha = 1
	} else {
		c.set("globalAlpha", alpha)
		if composite != "source-over" {
			c.set("globalCompositeOperation", composite)
		}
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
	clipped := st.Clip || v.kind == driver.KindScroll
	if clipped {
		clipInside(c, &st, f.Size)
		savedClip := p.clip
		defer func() { p.clip = savedClip }()
		p.clipTo(w, h)
	}
	content := driver.Size{Width: max(f.Size.Width-border.Left-border.Right, 0), Height: max(f.Size.Height-border.Top-border.Bottom, 0)}
	switch {
	case gk == glFill:
		if content.Width > 0 && content.Height > 0 {
			m := p.mat.times(affine{1, 0, 0, 1, float64(border.Left), float64(border.Top)})
			p.glItem(glItem{v: v, kind: glFill, size: content, mat: m, clip: p.clip, alpha: alpha})
		}
	case gk == glRanking:
		if content.Width > 0 && content.Height > 0 {
			m := p.mat.times(affine{1, 0, 0, 1, float64(border.Left), float64(border.Top)})
			// The picture stays inside its box, as the 2D path clips it; GL clips to a rectangle, so rounded corners do not cut it.
			x0, y0, x1, y1 := m.bounds(float64(content.Width), float64(content.Height))
			clip := [4]float64{math.Max(p.clip[0], x0), math.Max(p.clip[1], y0), math.Min(p.clip[2], x1), math.Min(p.clip[3], y1)}
			p.glItem(glItem{v: v, kind: glRanking, size: content, mat: m, clip: clip, alpha: alpha})
		}
	case v.kind == driver.KindText && v.layout != nil && v.text != nil:
		p.text(v)
	case v.kind == driver.KindInput && v.inputConfig != nil:
		p.input(v)
	case p.muted():
		// What the context would draw here goes in another segment's walk.
	case v.kind == driver.KindCanvas && v.drawing != nil && content.Width > 0 && content.Height > 0:
		c.call("save")
		c.call("translate", float64(border.Left), float64(border.Top))
		if !p.content.drawing(v, content) {
			p.waiting = append(p.waiting, v.id)
		}
		c.call("restore")
	case v.image != nil && (v.image.Source.URI != "" || len(v.image.Source.Data) > 0 || v.image.Source.Pixels != nil):
		c.call("save")
		if !clipped && radii != (driver.Corners{}) {
			// The picture follows the view's corners, as the web's image layer inherits its border radius.
			clipInside(c, &st, f.Size)
		}
		c.call("translate", float64(border.Left), float64(border.Top))
		if !p.content.image(v, v.image, content) {
			p.waiting = append(p.waiting, v.id)
		}
		c.call("restore")
	}
	if v.kind == driver.KindScroll {
		p.refreshIndicator(v, w)
		p.translate(0-float64(v.offset.X), 0-float64(v.offset.Y))
	}
	if gk == glEffect {
		p.effect(v, f.Size, alpha)
		return
	}
	for _, child := range v.children {
		if child.kind != driver.KindModal {
			p.view(child, alpha)
		}
	}
}

// glItem records it, the next GL item of the walk, as the one that ends the walk's segment if it is, and draws the views after it only in the walk of the segment that follows it.
func (p *screenPainter) glItem(it glItem) {
	if p.seen == p.segment {
		p.item = it
	}
	p.seen++
	if p.seen == p.segment {
		p.ctx = p.real
	} else {
		p.ctx = muted{p.real}
	}
}

// effect leaves v's children of size points, at alpha, to its effect: in the walk the effect draws in, painted onto its picture.
func (p *screenPainter) effect(v *view, size driver.Size, alpha float64) {
	// The effect draws over v's box at v's origin, which the painter moved from to its content for a scroll view.
	m := p.mat
	if v.kind == driver.KindScroll {
		m = m.times(affine{1, 0, 0, 1, float64(v.offset.X), float64(v.offset.Y)})
	}
	if p.seen == p.segment {
		if pic, base, ok := p.gl.picture(v, float64(size.Width), float64(size.Height)); ok {
			ctx, mat, clip, gl, item, content := p.ctx, p.mat, p.clip, p.gl, p.item, p.content
			// What the picture holds is 2D only: GL's pictures inside an effect are left out.
			p.ctx, p.mat, p.gl = pic, base, nil
			if on, ok := content.(interface {
				on(screenContext) screenContent
			}); ok {
				p.content = on.on(pic)
			}
			p.clip = [4]float64{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}
			pic.call("setTransform", base[0], base[1], base[2], base[3], base[4], base[5])
			if v.kind == driver.KindScroll {
				p.translate(0-float64(v.offset.X), 0-float64(v.offset.Y))
			}
			for _, child := range v.children {
				if child.kind != driver.KindModal {
					p.view(child, 1)
				}
			}
			p.ctx, p.mat, p.clip, p.gl, p.item, p.content = ctx, mat, clip, gl, item, content
		}
	}
	p.glItem(glItem{v: v, kind: glEffect, size: size, mat: m, clip: p.clip, alpha: alpha})
}

// muted reports whether the walk draws nothing where it is.
func (p *screenPainter) muted() bool {
	_, ok := p.ctx.(muted)
	return ok
}

// holdsGL reports whether GL draws v or any of the views in it.
func (p *screenPainter) holdsGL(v *view) bool {
	if p.gl == nil {
		return false
	}
	if p.gl.kind(v) != glNone {
		return true
	}
	for _, child := range v.children {
		if child.kind != driver.KindModal && p.holdsGL(child) {
			return true
		}
	}
	return false
}

// clipTo narrows clip to the box of w × h points at the painter's transform.
func (p *screenPainter) clipTo(w, h float64) {
	x0, y0, x1, y1 := p.mat.bounds(w, h)
	p.clip = [4]float64{math.Max(p.clip[0], x0), math.Max(p.clip[1], y0), math.Min(p.clip[2], x1), math.Min(p.clip[3], y1)}
}

// bounds is the box, in m's space, of the box of w × h at the origin.
func (m affine) bounds(w, h float64) (x0, y0, x1, y1 float64) {
	x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, pt := range [][2]float64{{0, 0}, {w, 0}, {0, h}, {w, h}} {
		x := m[0]*pt[0] + m[2]*pt[1] + m[4]
		y := m[1]*pt[0] + m[3]*pt[1] + m[5]
		x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
	}
	return
}

// hasChildren reports whether v has children the painter draws with it.
func hasChildren(v *view) bool {
	for _, child := range v.children {
		if child.kind != driver.KindModal {
			return true
		}
	}
	return false
}

// holdsRanking reports whether v or a view it draws shows the friend ranking (package miniprogram's RankingImage). The ranking's shared canvas may be drawn onto the screen canvas only, never onto an offscreen one such as a layer's (WeChat's open data guide), so a group holding it draws each part at its alpha instead.
func holdsRanking(v *view) bool {
	if v.image != nil && v.image.Source.URI == driver.MiniProgramRankingURI {
		return true
	}
	for _, child := range v.children {
		if child.kind != driver.KindModal && holdsRanking(child) {
			return true
		}
	}
	return false
}

// clipInside clips c to st's box of size inside its border, with the corners left inside it, as CSS clips overflow and an image to the padding box.
func clipInside(c screenContext, st *driver.ViewStyle, size driver.Size) {
	x, y, cw, ch, inner := st.ClipBox(size)
	roundRect(c, x, y, cw, ch, driver.Corners{TopLeft: driver.Points(min(inner[0][0], inner[0][1])),
		TopRight: driver.Points(min(inner[1][0], inner[1][1])), BottomRight: driver.Points(min(inner[2][0], inner[2][1])),
		BottomLeft: driver.Points(min(inner[3][0], inner[3][1]))})
	c.call("clip")
}

// translate, transform, rotate and scale move the context's transform, keeping mat with it.
func (p *screenPainter) translate(x, y float64) {
	p.ctx.call("translate", x, y)
	p.mat = p.mat.times(affine{1, 0, 0, 1, x, y})
}

func (p *screenPainter) transform(n affine) {
	p.ctx.call("transform", n[0], n[1], n[2], n[3], n[4], n[5])
	p.mat = p.mat.times(n)
}

func (p *screenPainter) rotate(r float64) {
	p.ctx.call("rotate", r)
	sin, cos := math.Sincos(r)
	p.mat = p.mat.times(affine{cos, sin, -sin, cos, 0, 0})
}

func (p *screenPainter) scale(s float64) {
	p.ctx.call("scale", s, s)
	p.mat = p.mat.times(affine{s, 0, 0, s, 0, 0})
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
		p.translate(0.0, (1-e)*h)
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
	if k.TranslateX != 0 || k.TranslateY != 0 {
		p.translate(float64(k.TranslateX)*w, float64(k.TranslateY)*h)
	}
	if k.Rotate != 0 || k.Scale != 1 {
		p.translate(w/2, h/2)
		if k.Rotate != 0 {
			p.rotate(float64(k.Rotate) * math.Pi / 180)
		}
		if k.Scale != 1 {
			p.scale(float64(k.Scale))
		}
		p.translate(-w/2, -h/2)
	}
	return math.Min(math.Max(float64(k.Opacity), 0), 1)
}

// refreshIndicator draws a refreshable scroll view's indicator in the gap pulled open above its content w wide: an arc that grows as the pull nears refreshPull, turning while the app refreshes.
func (p *screenPainter) refreshIndicator(v *view, w float64) {
	gap := -float64(v.offset.Y)
	if !v.refreshable || v.horizontal || gap <= 0 {
		return
	}
	c := p.ctx
	const radius = 9.0
	start, sweep := -math.Pi/2, 2*math.Pi*math.Min(gap/refreshPull, 1)*0.85
	if v.refreshing {
		p.animating = true
		start += 2 * math.Pi * math.Mod(p.m.now.Seconds(), 1)
	}
	c.call("save")
	c.call("beginPath")
	c.call("arc", w/2, gap/2, radius, start, start+sweep)
	c.set("lineWidth", 2.5)
	c.set("lineCap", "round")
	c.set("strokeStyle", "rgba(128,128,128,0.9)")
	c.call("stroke")
	c.call("restore")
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
		// The shape that casts the shadow: the box grown by the spread outside it, or a ring around the box shrunk by it inside.
		x, y, sw, sh := 0-spread, 0-spread, w+2*spread, h+2*spread
		if inset {
			pad := 2*float64(s.Blur) + math.Abs(float64(s.Offset.X)) + math.Abs(float64(s.Offset.Y)) + math.Abs(spread) + 1
			x, y, sw, sh = -pad, -pad, w+2*pad, h+2*pad
		}
		// Canvas paints the shape as well as its shadow, and a shape grown past the box outside it, or shrunk inside it, would show through the clip. Such a shape goes off the canvas to its left, and the shadow's offset brings only the shadow back.
		var shift, ux, uy float64
		if spread > 0 {
			m := p.mat
			det := m[0]*m[3] - m[1]*m[2]
			if math.Abs(det) < 1e-9 {
				continue
			}
			right := math.Inf(-1)
			for _, pt := range [][2]float64{{x, y}, {x + sw, y}, {x, y + sh}, {x + sw, y + sh}} {
				right = math.Max(right, m[0]*pt[0]+m[2]*pt[1]+m[4])
			}
			shift = math.Max(right, 0) + 1
			ux, uy = -shift*m[3]/det, shift*m[1]/det
		}
		c.call("save")
		c.set("shadowColor", webstyle.Color(s.Color))
		c.set("shadowBlur", float64(s.Blur)*p.ratio)
		c.set("shadowOffsetX", float64(s.Offset.X)*p.ratio+shift)
		c.set("shadowOffsetY", float64(s.Offset.Y)*p.ratio)
		c.set("fillStyle", "#000")
		if inset {
			roundRect(c, 0, 0, w, h, radii)
			c.call("clip")
			if shift != 0 {
				c.call("translate", ux, uy)
			}
			c.call("beginPath")
			c.call("rect", x, y, sw, sh)
			subpath(c, spread, spread, w-2*spread, h-2*spread, grow(radii, -spread))
			c.call("fill", "evenodd")
		} else {
			// Only what falls outside the box shows, as CSS draws it.
			c.call("beginPath")
			c.call("rect", -far, -far, 2*far, 2*far)
			subpath(c, 0, 0, w, h, radii)
			c.call("clip", "evenodd")
			if shift != 0 {
				c.call("translate", ux, uy)
			}
			roundRect(c, x, y, sw, sh, grow(radii, spread))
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
