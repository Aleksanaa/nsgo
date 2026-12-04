//go:build darwin && !ios

package macos

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestWebSnapshotRendersThePage snapshots a page taller than its view, whole and as its viewport, from a view in the window and from one placed outside it, and compares the pixels with the page's red top and blue bottom. Run ends a process's app for good, so the test runs in a process of its own.
func TestWebSnapshotRendersThePage(t *testing.T) {
	if os.Getenv("NSGO_TEST_WEB_PROCESS") != t.Name() {
		cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_WEB_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const page = `<!doctype html><body style="margin:0"><div style="height:2000px;background:#f00"></div><div style="height:2000px;background:#00f"></div></body>`
	type shot struct {
		name string
		img  image.Image
		err  error
	}
	var shots []shot
	var inside, outside core.Ref
	app := func(cx *core.Scope) core.Node {
		loaded := 0
		onLoad := func(core.WebNavigation) {
			if loaded++; loaded < 2 {
				return
			}
			pending := 0
			take := func(name string, ref *core.Ref, full bool) {
				pending++
				ref.Snapshot(core.WebSnapshot{FullPage: full}, func(data []byte, err error) {
					s := shot{name: name, err: err}
					if err == nil {
						s.img, s.err = png.Decode(bytes.NewReader(data))
					}
					shots = append(shots, s)
					if pending--; pending == 0 {
						cx.Quit()
					}
				})
			}
			take("inside, viewport", &inside, false)
			take("inside, full page", &inside, true)
			take("outside, full page", &outside, true)
		}
		size := core.Style{Width: core.Pt(200), Height: core.Pt(150)}
		far := size
		far.Position, far.Left, far.Top = core.Absolute, core.Pt(5000), core.Pt(0)
		return core.View{Children: []core.Node{
			core.WebView{Ref: &inside, Source: core.WebHTML(page, ""), Style: size, OnLoad: onLoad},
			core.WebView{Ref: &outside, Source: core.WebHTML(page, ""), Style: far, OnLoad: onLoad},
		}}
	}
	watchdog := time.AfterFunc(30*time.Second, func() { panic("the web views did not answer their snapshots") })
	defer watchdog.Stop()
	onMain(func() { Run(app, Options{Title: "Web snapshot", Width: 400, Height: 300}) })
	if len(shots) != 3 {
		t.Fatalf("%d snapshots answered, want 3", len(shots))
	}
	// The viewport shot is the view's whole width, so it gives the backing scale. A full-page shot is the document's width, which is narrower by the vertical scroll bar when the system shows legacy scroll bars, as it does on a Mac without a trackpad.
	scale := 0.0
	for _, s := range shots {
		if s.name == "inside, viewport" && s.err == nil {
			scale = float64(s.img.Bounds().Dx()) / 200
		}
	}
	if scale == 0 {
		t.Fatal("the viewport snapshot gave no image")
	}
	for _, s := range shots {
		if s.err != nil {
			t.Errorf("%s: %v", s.name, s.err)
			continue
		}
		b := s.img.Bounds()
		wantHeight := 150 * scale
		if s.name != "inside, viewport" {
			wantHeight = 4000 * scale
			if w := float64(b.Dx()); w > 200*scale+2 || w < 180*scale-2 {
				t.Errorf("%s: %dx%d pixels, want a width between %g and %g", s.name, b.Dx(), b.Dy(), 180*scale, 200*scale)
			}
		}
		if diff := float64(b.Dy()) - wantHeight; diff < -2 || diff > 2 {
			t.Errorf("%s: %dx%d pixels, want a height of %g", s.name, b.Dx(), b.Dy(), wantHeight)
		}
		at := func(y int) string {
			r, g, bl, _ := s.img.At(b.Dx()/2, y).RGBA()
			return fmt.Sprintf("%02x%02x%02x", r>>8, g>>8, bl>>8)
		}
		if top := at(1); top != "ff0000" {
			t.Errorf("%s: the top is #%s, want #ff0000", s.name, top)
		}
		if s.name != "inside, viewport" {
			if bottom := at(b.Dy() - 2); bottom != "0000ff" {
				t.Errorf("%s: the bottom is #%s, want #0000ff", s.name, bottom)
			}
		}
	}
}
