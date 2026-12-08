package miniprogram

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// recording is a 2D context that writes down what is drawn on it.
type recording struct{ log []string }

func (r *recording) set(prop string, value any) {
	r.log = append(r.log, fmt.Sprintf("%s=%v", prop, value))
}
func (r *recording) call(method string, args ...any) {
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = fmt.Sprint(a)
	}
	r.log = append(r.log, method+"("+strings.Join(parts, " ")+")")
}
func (r *recording) gradient(p *driver.GradientPaint, w, h float64) any {
	return fmt.Sprintf("gradient%d[%gx%g]", p.Kind, w, h)
}
func (r *recording) textWidth(text string) float64 { return 6 * float64(len(text)) }
func (r *recording) beginLayer(m affine) bool {
	r.log = append(r.log, fmt.Sprintf("beginLayer(%g %g %g %g %g %g)", m[0], m[1], m[2], m[3], m[4], m[5]))
	return true
}
func (r *recording) endLayer(alpha float64, composite string) {
	r.log = append(r.log, fmt.Sprintf("endLayer(%g %s)", alpha, composite))
}

// has reports whether the log holds each of want, in order.
func (r *recording) has(want ...string) bool {
	i := 0
	for _, line := range r.log {
		if i < len(want) && line == want[i] {
			i++
		}
	}
	return i == len(want)
}

// recordedContent writes down the canvases and images painted, and waits on the views in wait.
type recordedContent struct {
	ctx  *recording
	wait map[driver.NodeID]bool
}

func (c *recordedContent) drawing(v *view, size driver.Size) bool {
	c.ctx.log = append(c.ctx.log, fmt.Sprintf("drawing %d %gx%g", v.id, size.Width, size.Height))
	return !c.wait[v.id]
}
func (c *recordedContent) image(v *view, _ *driver.ImageConfig, box driver.Size) bool {
	c.ctx.log = append(c.ctx.log, fmt.Sprintf("image %d %gx%g", v.id, box.Width, box.Height))
	return !c.wait[v.id]
}

func painted(m *mounter, wait ...driver.NodeID) (*screenPainter, *recording) {
	r := &recording{}
	content := &recordedContent{ctx: r, wait: map[driver.NodeID]bool{}}
	for _, id := range wait {
		content.wait[id] = true
	}
	p := &screenPainter{m: m, ctx: r, content: content, ratio: 2}
	p.paint(driver.Size{Width: 375, Height: 600}, driver.RGB(0xffffff))
	return p, r
}

func TestScreenPaintsBoxesAndText(t *testing.T) {
	m, _ := mounted()
	e := NewTextEngine(&approx{})
	at := plain("hello")
	at.Style.Color = driver.RGB(0x112233)
	at.Style.Decoration = driver.TextDecorationUnderline
	l := e.Prepare(at).Layout(driver.Size{Width: 100, Height: 20})
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 0.5, CornerRadius: 8, Background: driver.RGB(0xff0000),
			BorderWidth: 2, BorderColor: driver.RGB(0x00ff00), Clip: true, ShadowColor: driver.RGBA(0, 0.5), ShadowRadius: 3,
			ShadowOffset: driver.Point{Y: 2}, Effects: &driver.Effects{Gradients: []driver.GradientPaint{{Kind: driver.GradientLinear, Stops: []driver.GradientStop{{Color: 1}}}}}}},
		{Kind: driver.ItemText, ID: 3, Text: &driver.TextContent{Text: at.Text, Style: at.Style, Layout: l}},
	}})
	_, r := painted(m)
	steps := []string{
		"setTransform(2 0 0 2 0 0)", "clearRect(0 0 375 600)", "fillStyle=rgba(255,255,255,1)", "fillRect(0 0 375 600)",
		// View 2 at 10, 20, half opaque with its text as one layer, its shadow outside it, scaled to pixels.
		"translate(10 20)", "beginLayer(2 0 0 2 20 40)", "shadowBlur=12", "shadowOffsetY=4", "clip(evenodd)", "fill()",
		// Its rounded background, gradient over it, then its border inside its edge.
		"arcTo(200 0 200 8 8)", "fillStyle=rgba(255,0,0,1)", "fill()", "fillStyle=gradient0[200x100]", "fill()",
		"lineWidth=2", "strokeStyle=rgba(0,255,0,1)", "stroke()",
		// Clipped inside the border, then the text at its baseline, underlined.
		"clip()", "translate(5 6)", "fillStyle=rgba(17,34,51,1)",
		// The layer drawn at the view's opacity.
		"endLayer(0.5 source-over)",
	}
	if !r.has(steps...) {
		t.Fatalf("painted:\n%s\nwant in order:\n%s", strings.Join(r.log, "\n"), strings.Join(steps, "\n"))
	}
	var text string
	for _, line := range r.log {
		if strings.HasPrefix(line, "fillText(hello ") {
			text = line
		}
	}
	if text == "" || !slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "fillRect(0 ") && strings.HasSuffix(s, " 30 1)") }) {
		t.Fatalf("text not drawn with its underline:\n%s", strings.Join(r.log, "\n"))
	}
	if r.log[len(r.log)-1] != "restore()" {
		t.Fatalf("the painter left a state saved: %s", r.log[len(r.log)-1])
	}
}

func TestScreenScrollsHidesAndLayersModals(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindScroll},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindCanvas},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindModal},
		{Kind: driver.ItemCreate, ID: 5, View: driver.KindImage},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemInsert, ID: 3, Parent: 1},
		{Kind: driver.ItemInsert, ID: 4, Parent: 1},
		{Kind: driver.ItemInsert, ID: 5, Parent: 4},
		frame(1, 0, 0, 375, 600), frame(2, 0, 700, 100, 50), frame(3, 0, 0, 10, 10), frame(4, 0, 0, 375, 600), frame(5, 1, 2, 30, 40),
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 1, BorderWidth: 1}},
		{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &driver.ViewStyle{Opacity: 1, Hidden: true, Background: driver.RGB(0x0000ff)}},
		{Kind: driver.ItemCanvas, ID: 2, Drawing: &driver.Drawing{}},
		{Kind: driver.ItemImage, ID: 5, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "asset:a.png"}}},
	}})
	m.scrolled(1, driver.Point{Y: 650})
	p, r := painted(m, 5)
	if !r.has("translate(0 -650)", "translate(0 700)", "translate(1 1)", "drawing 2 98x48", "translate(1 2)", "image 5 30x40") {
		t.Fatalf("painted:\n%s", strings.Join(r.log, "\n"))
	}
	if slices.Contains(r.log, "fillStyle=rgba(0,0,255,1)") {
		t.Fatal("a hidden view was painted")
	}
	if !slices.Equal(p.waiting, []driver.NodeID{5}) {
		t.Fatalf("waiting = %v", p.waiting)
	}
}

func TestScreenRunsKeyframesAndModalEntrances(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		frame(1, 0, 0, 375, 600), frame(2, 0, 0, 100, 100),
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 1,
			Animation: driver.KeyframeAnimation{Keyframes: driver.KeyframesSpin, Duration: time.Second}}},
	}})
	m.tick(250 * time.Millisecond)
	p, r := painted(m)
	if !p.animating || !slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "rotate(") && s != "rotate(0)" }) ||
		!r.has("translate(50 50)", "translate(-50 -50)") {
		t.Fatalf("spin a quarter in: animating %v\n%s", p.animating, strings.Join(r.log, "\n"))
	}

	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindModal},
		{Kind: driver.ItemModal, ID: 3, Payload: &driver.ModalConfig{Animation: driver.ModalSlide}},
		frame(3, 0, 0, 375, 600),
		{Kind: driver.ItemInsert, ID: 3, Parent: 1},
	}})
	p, r = painted(m)
	if !p.animating || !r.has("translate(0 600)") {
		t.Fatalf("a modal sliding in starts below the screen:\n%s", strings.Join(r.log, "\n"))
	}
	m.tick(250*time.Millisecond + driver.ModalSlide.Duration())
	if _, r = painted(m); slices.Contains(r.log, "translate(0 600)") {
		t.Fatal("the modal is still coming in")
	}
}

func TestScreenSpreadShadowsPaintOnlyTheShadow(t *testing.T) {
	for _, inset := range []bool{false, true} {
		m, _ := mounted()
		m.mount(&driver.MountBatch{Items: []driver.MountItem{
			{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 1,
				Effects: &driver.Effects{Shadows: []driver.BoxShadow{{Inset: inset, Spread: 4, Blur: 6, Color: driver.RGBA(0, 0.5)}}}}},
		}})
		_, r := painted(m)
		// View 2's box, 200 wide at 10, 20, is at x 20 to 420 on the canvas at 2 pixels a point; what casts the shadow goes left of the canvas, and the shadow's offset brings the shadow back.
		var shift, moved float64
		for _, line := range r.log {
			fmt.Sscanf(line, "shadowOffsetX=%g", &shift)
			if strings.HasPrefix(line, "translate(-") {
				fmt.Sscanf(line, "translate(%g", &moved)
			}
		}
		right := 420 + 2*4.0
		if inset {
			right = 420 + 2*(2*6+4+1.0)
		}
		if shift != right+1 || moved != -shift/2 {
			t.Fatalf("inset %v: shadow offset %v, shape moved %v points; want %v and %v:\n%s", inset, shift, moved, right+1, -(right+1)/2, strings.Join(r.log, "\n"))
		}
	}
}

func TestScreenRoundsImagesAndLayersOnlyGroups(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindImage},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		frame(1, 0, 0, 375, 600), frame(2, 0, 0, 40, 40),
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 0.5, CornerRadius: 20}},
		{Kind: driver.ItemImage, ID: 2, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "asset:a.png"}}},
	}})
	_, r := painted(m)
	if !r.has("globalAlpha=0.5", "arcTo(40 0 40 20 20)", "clip()", "image 2 40x40") {
		t.Fatalf("a rounded image is drawn inside its corners:\n%s", strings.Join(r.log, "\n"))
	}
	if slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "beginLayer") }) {
		t.Fatalf("a view with no children drew a layer:\n%s", strings.Join(r.log, "\n"))
	}
}

// TestScreenDrawsTheRankingOnlyOnTheScreen checks that a fading group holding the friend ranking draws each part at its alpha rather than through a layer, as the ranking's shared canvas may not be drawn onto an offscreen canvas.
func TestScreenDrawsTheRankingOnlyOnTheScreen(t *testing.T) {
	for _, uri := range []string{"asset:a.png", driver.MiniProgramRankingURI} {
		h := &fakeHost{}
		m := newMounter(h)
		m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
			{Kind: driver.ItemCreate, ID: 3, View: driver.KindImage},
			{Kind: driver.ItemInsert, ID: 2, Parent: 1},
			{Kind: driver.ItemInsert, ID: 3, Parent: 2},
			frame(1, 0, 0, 375, 600), frame(2, 0, 0, 200, 200), frame(3, 0, 0, 100, 100),
			{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 0.5}},
			{Kind: driver.ItemImage, ID: 3, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: uri}}},
		}})
		_, r := painted(m)
		layered := slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "beginLayer") })
		ranking := uri == driver.MiniProgramRankingURI
		if layered == ranking || !r.has("image 3 100x100") {
			t.Fatalf("%s: layered %v:\n%s", uri, layered, strings.Join(r.log, "\n"))
		}
		if ranking && !r.has("globalAlpha=0.5", "image 3 100x100") {
			t.Fatalf("the ranking's group draws at its alpha:\n%s", strings.Join(r.log, "\n"))
		}
	}
}

func TestScreenStartsAnimationsMountedWhileIdleNow(t *testing.T) {
	h := &fakeHost{}
	m := newMounter(h)
	clock := time.Second
	m.clock = func() time.Duration { return clock }
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		frame(1, 0, 0, 375, 600),
	}})
	m.tick(time.Second)
	// Five seconds with nothing moving, so no frame, then a timer mounts a bounce and a modal.
	clock = 6 * time.Second
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		frame(2, 0, 0, 100, 100),
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 1,
			Animation: driver.KeyframeAnimation{Keyframes: driver.KeyframesSpin, Duration: time.Second, Iterations: 1}}},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindModal},
		{Kind: driver.ItemModal, ID: 3, Payload: &driver.ModalConfig{Animation: driver.ModalFade}},
		frame(3, 0, 0, 375, 600),
		{Kind: driver.ItemInsert, ID: 3, Parent: 1},
	}})
	if v := m.view(2); v.animationStart != 6*time.Second {
		t.Fatalf("the animation starts at %v, want 6s", v.animationStart)
	}
	m.tick(6*time.Second + 16*time.Millisecond)
	p, r := painted(m)
	if _, ok := m.presenting[3]; !ok || !p.animating {
		t.Fatalf("the modal finished coming in on its first frame:\n%s", strings.Join(r.log, "\n"))
	}
	if !slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "rotate(") }) {
		t.Fatalf("the spin was drawn as finished:\n%s", strings.Join(r.log, "\n"))
	}
}

func TestScreenDrawsCustomKeyframesAtStops(t *testing.T) {
	m, h := mounted()
	clock := time.Second
	m.clock = func() time.Duration { return clock }
	pulse := driver.KeyframeAnimation{
		Keyframes: driver.CustomKeyframes(
			driver.KeyframeStep{Offset: 0, Opacity: driver.Alpha(1)},
			driver.KeyframeStep{Offset: 0.5, Opacity: driver.Alpha(0.35), TranslateX: 0.25},
			driver.KeyframeStep{Offset: 1, Opacity: driver.Alpha(1)},
		),
		Duration: 1200 * time.Millisecond,
	}
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		frame(1, 0, 0, 200, 100),
		{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &driver.ViewStyle{
			Opacity: 1, Background: driver.RGB(0xff0000), Animation: pulse,
		}},
	}})
	if ka := h.ops("ka"); len(ka) != 1 || !strings.Contains(ka[0], `"opacity":0.35`) || !strings.Contains(ka[0], `"translateX":"25%"`) {
		t.Fatalf("custom ka op = %v", ka)
	}
	m.tick(time.Second + 600*time.Millisecond)
	_, r := painted(m)
	if !slices.ContainsFunc(r.log, func(s string) bool { return strings.HasPrefix(s, "globalAlpha=0.35") }) {
		t.Fatalf("custom keyframe opacity at 600ms not drawn:\n%s", strings.Join(r.log, "\n"))
	}
	if !slices.ContainsFunc(r.log, func(s string) bool { return s == "translate(50 0)" }) {
		t.Fatalf("custom keyframe translateX at 600ms not drawn:\n%s", strings.Join(r.log, "\n"))
	}
}
