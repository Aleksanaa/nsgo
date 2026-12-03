//go:build js && wasm && nsgoautomation

package miniprogram

import (
	"encoding/base64"
	"errors"
	"math"
	"strings"
	"sync"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

var (
	liveMu      sync.Mutex
	liveCurrent *surface
)

func init() { testhost.RegisterLive(liveSurfaceFor) }

func (s *surface) registerAutomation() {
	enableCanvasDrawer()
	liveMu.Lock()
	liveCurrent = s
	liveMu.Unlock()
}

// liveSurfaceFor returns the running mini program's live surface for surface 0 of its one graph, or nil for another graph or surface or before Run has started the engine.
func liveSurfaceFor(graph int, id uint32) testhost.Surface {
	if id != 0 {
		return nil
	}
	liveMu.Lock()
	s := liveCurrent
	liveMu.Unlock()
	if s == nil || s.engine == nil || s.engine.Graph() != graph {
		return nil
	}
	return &liveSurface{
		m: s.m,
		run: func(fn func()) {
			s.mu.Lock()
			defer s.unlock()
			fn()
		},
		syncFn:     func() { s.engine.Sync() },
		screenshot: s.capturePNG,
	}
}

// capturePNG paints the mounted views onto an offscreen 2D canvas with the screen painter a mini game paints its screen with (screen.go) and decodes its PNG data URL.
func (s *surface) capturePNG() (data []byte, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	defer func() {
		if r := recover(); r != nil {
			data, err = nil, errors.New("offscreen screenshot failed")
		}
	}()
	if !s.api.Truthy() || s.api.Get("createOffscreenCanvas").Type() != js.TypeFunction {
		return nil, errors.New("no offscreen canvas")
	}
	size := s.m.viewport
	if root := s.m.view(s.m.root); root != nil && (size.Width <= 0 || size.Height <= 0) {
		size = root.frame.Size
	}
	if size.Width <= 0 || size.Height <= 0 {
		return nil, errors.New("nothing shows")
	}
	ratio := float64(s.env.PixelRatio)
	if ratio <= 0 {
		ratio = 2
	}
	pw := max(1, int(math.Ceil(float64(size.Width)*ratio)))
	ph := max(1, int(math.Ceil(float64(size.Height)*ratio)))
	c := s.api.Call("createOffscreenCanvas", map[string]any{"type": "2d", "width": pw, "height": ph})
	ctx := c.Call("getContext", "2d")
	background := driver.Color(0xffffffff)
	if s.dark() {
		background = 0x000000ff
	}
	scr := &jsScreen{ctx: ctx, api: s.api, width: pw, height: ph, offscreen: true}
	p := screenPainter{m: s.m, ctx: scr, content: surfaceContent{s: s, screen: scr, ratio: ratio}, ratio: ratio}
	p.paint(size, background)
	s.images.endPass()
	url := c.Call("toDataURL", "image/png").String()
	const prefix = "data:image/png;base64,"
	raw, ok := strings.CutPrefix(url, prefix)
	if !ok {
		return nil, errors.New("canvas did not return a PNG data URL")
	}
	return base64.StdEncoding.DecodeString(raw)
}
