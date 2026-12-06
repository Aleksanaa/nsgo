package miniprogram

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// fakeGL draws the views in kinds through GL, an effect's children on picture.
type fakeGL struct {
	kinds map[driver.NodeID]glKind
	pic   *recording
}

func (g *fakeGL) kind(v *view) glKind { return g.kinds[v.id] }

func (g *fakeGL) picture(v *view, w, h float64) (screenContext, affine, bool) {
	g.pic.log = append(g.pic.log, "picture")
	return g.pic, affine{2, 0, 0, 2, 0, 0}, true
}

// segments paints m once per segment as a mini game with WebGL does, returning each walk's log and the item that ended it.
func segments(t *testing.T, m *mounter, gl *fakeGL) ([][]string, []glItem) {
	t.Helper()
	var logs [][]string
	var items []glItem
	for segment := range 10 {
		r := &recording{}
		p := &screenPainter{m: m, ctx: r, content: &recordedContent{ctx: r, wait: map[driver.NodeID]bool{}}, ratio: 2, gl: gl, segment: segment}
		p.paint(driver.Size{Width: 375, Height: 600}, driver.RGB(0xffffff))
		logs = append(logs, r.log)
		if p.item.v == nil {
			return logs, items
		}
		items = append(items, p.item)
	}
	t.Fatal("the walks did not end")
	return nil, nil
}

// fills counts the fillRect and fill calls in log whose fillStyle is color.
func fills(log []string, color string) int {
	n, style := 0, ""
	for _, line := range log {
		if s, ok := strings.CutPrefix(line, "fillStyle="); ok {
			style = s
		}
		if (line == "fill()" || strings.HasPrefix(line, "fillRect(")) && style == color {
			n++
		}
	}
	return n
}

// glTree is a root with a red box, a shader view under a green one, and a blue box after them.
func glTree() *mounter {
	m := newMounter(&fakeHost{})
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindShader},
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 5, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemInsert, ID: 3, Parent: 1},
		{Kind: driver.ItemInsert, ID: 4, Parent: 3},
		{Kind: driver.ItemInsert, ID: 5, Parent: 1},
		frame(1, 0, 0, 375, 600), frame(2, 0, 0, 50, 50), frame(3, 10, 60, 100, 80), frame(4, 5, 5, 20, 20), frame(5, 0, 200, 50, 50),
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0xff0000)}},
		{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &driver.ViewStyle{Opacity: 1, Clip: true, BorderWidth: 2}},
		{Kind: driver.ItemViewStyle, ID: 4, ViewStyle: &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x00ff00)}},
		{Kind: driver.ItemViewStyle, ID: 5, ViewStyle: &driver.ViewStyle{Opacity: 1, Background: driver.RGB(0x0000ff)}},
	}})
	return m
}

func TestScreenSegmentsAroundGLItems(t *testing.T) {
	logs, items := segments(t, glTree(), &fakeGL{kinds: map[driver.NodeID]glKind{3: glFill}})
	if len(logs) != 2 || len(items) != 1 || items[0].v.id != 3 || items[0].kind != glFill {
		t.Fatalf("walks %d, items %v; want 2 walks around the shader view", len(logs), items)
	}
	red, green, blue := "rgba(255,0,0,1)", "rgba(0,255,0,1)", "rgba(0,0,255,1)"
	// The background and the red box go under the shader view, its child and the blue box over it, each in one walk only.
	if fills(logs[0], red) != 1 || fills(logs[0], green) != 0 || fills(logs[0], blue) != 0 {
		t.Fatalf("first walk:\n%s", strings.Join(logs[0], "\n"))
	}
	if fills(logs[1], red) != 0 || fills(logs[1], green) != 1 || fills(logs[1], blue) != 1 || slices.Contains(logs[1], "fillRect(0 0 375 600)") {
		t.Fatalf("second walk:\n%s", strings.Join(logs[1], "\n"))
	}
	it := items[0]
	// The shader fills view 3's content box, inside its 2-point border, at 2 pixels a point; it is clipped to its own box.
	if it.size != (driver.Size{Width: 96, Height: 76}) || it.mat != (affine{2, 0, 0, 2, 24, 124}) || it.clip != [4]float64{20, 120, 220, 280} || it.alpha != 1 {
		t.Fatalf("item = %+v", it)
	}
}

func TestScreenRefusesLayersHoldingGLAndMutesOthers(t *testing.T) {
	m := glTree()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &driver.ViewStyle{Opacity: 0.5}},
	}})
	logs, items := segments(t, m, &fakeGL{kinds: map[driver.NodeID]glKind{3: glFill}})
	for i, log := range logs {
		if slices.ContainsFunc(log, func(s string) bool { return strings.HasPrefix(s, "beginLayer") }) {
			t.Fatalf("walk %d drew a layer around a GL item:\n%s", i, strings.Join(log, "\n"))
		}
	}
	if items[0].alpha != 0.5 {
		t.Fatalf("the shader view's alpha is %v, want its group's 0.5", items[0].alpha)
	}
	// A faded group with no GL item in it is a layer in the walk that draws it, and none in the walk that does not.
	m = glTree()
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 6, View: driver.KindView},
		{Kind: driver.ItemInsert, ID: 6, Parent: 5},
		frame(6, 0, 0, 10, 10),
		{Kind: driver.ItemViewStyle, ID: 5, ViewStyle: &driver.ViewStyle{Opacity: 0.5, Background: driver.RGB(0x0000ff)}},
	}})
	logs, _ = segments(t, m, &fakeGL{kinds: map[driver.NodeID]glKind{3: glFill}})
	layers := func(log []string) int {
		return len(slices.DeleteFunc(slices.Clone(log), func(s string) bool { return !strings.HasPrefix(s, "beginLayer") }))
	}
	if layers(logs[0]) != 0 || layers(logs[1]) != 1 {
		t.Fatalf("layers per walk %d, %d; want 0, 1", layers(logs[0]), layers(logs[1]))
	}
}

func TestScreenPaintsEffectChildrenOnItsPicture(t *testing.T) {
	gl := &fakeGL{kinds: map[driver.NodeID]glKind{3: glEffect}, pic: &recording{}}
	logs, items := segments(t, glTree(), gl)
	if len(items) != 1 || items[0].kind != glEffect || items[0].size != (driver.Size{Width: 100, Height: 80}) || items[0].mat != (affine{2, 0, 0, 2, 20, 120}) {
		t.Fatalf("items = %+v", items)
	}
	green := "rgba(0,255,0,1)"
	// The effect's child goes on its picture once, in the walk the effect ends, and on the screen never.
	if fills(gl.pic.log, green) != 1 || gl.pic.log[0] != "picture" {
		t.Fatalf("picture:\n%s", strings.Join(gl.pic.log, "\n"))
	}
	for i, log := range logs {
		if fills(log, green) != 0 {
			t.Fatalf("walk %d drew the effect's child on the screen:\n%s", i, strings.Join(log, "\n"))
		}
	}
	if fills(logs[1], "rgba(0,0,255,1)") != 1 {
		t.Fatalf("the box after the effect is not drawn over it:\n%s", strings.Join(logs[1], "\n"))
	}
}

// TestScreenLeavesTheRankingToGL checks that in a game drawing with WebGL the friend ranking is a GL item, fitted in its content box and clipped to it and its scroll view, and that no walk draws it in 2D or puts its fading group in a layer.
func TestScreenLeavesTheRankingToGL(t *testing.T) {
	m := newMounter(&fakeHost{})
	m.mount(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 3, View: driver.KindImage},
		{Kind: driver.ItemInsert, ID: 2, Parent: 1},
		{Kind: driver.ItemInsert, ID: 3, Parent: 2},
		frame(1, 0, 0, 375, 600), frame(2, 10, 20, 100, 50), frame(3, 0, 0, 100, 200),
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &driver.ViewStyle{Opacity: 0.5, Clip: true}},
		{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &driver.ViewStyle{Opacity: 1}},
		{Kind: driver.ItemImage, ID: 3, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: driver.MiniProgramRankingURI}}},
	}})
	logs, items := segments(t, m, &fakeGL{kinds: map[driver.NodeID]glKind{3: glRanking}})
	if len(items) != 1 || items[0].v.id != 3 || items[0].kind != glRanking {
		t.Fatalf("items = %+v; want the ranking", items)
	}
	it := items[0]
	// At 2 pixels a point, the ranking's box starts at (20, 40) and its group clips it to 100 × 50 points.
	if it.size != (driver.Size{Width: 100, Height: 200}) || it.mat != (affine{2, 0, 0, 2, 20, 40}) || it.clip != [4]float64{20, 40, 220, 140} || it.alpha != 0.5 {
		t.Fatalf("item = %+v", it)
	}
	for i, log := range logs {
		if slices.ContainsFunc(log, func(s string) bool { return strings.HasPrefix(s, "beginLayer") || strings.HasPrefix(s, "image ") }) {
			t.Fatalf("walk %d drew the ranking or a layer around it:\n%s", i, strings.Join(log, "\n"))
		}
	}
}
