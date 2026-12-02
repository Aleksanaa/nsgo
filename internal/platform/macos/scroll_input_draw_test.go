//go:build darwin && !ios && nsgotest

package macos

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// TestAnInputScrolledIntoSightDrawsBeforeTheCommit checks that a text
// field a scroll brings into sight shows its text at once, not once the
// offset commits to the container's bounds.
func TestAnInputScrolledIntoSightDrawsBeforeTheCommit(t *testing.T) {
	onMain(func() {
		loadAppKit()
		const width, height = 300, 300
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(40, 40, width, height), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: width, Height: height}, false)
		s.window = window
		window.Send(sel("setContentView:"), s.native)
		defer func() {
			s.close()
			window.Send(sel("close"))
			window.Send(selRelease)
			delete(views, s.native)
			s.native.Send(selRelease)
		}()
		style := driver.DefaultViewStyle
		config := driver.ScrollConfig{ZoomScale: 1}
		field := driver.Bounds{Origin: driver.Point{X: 20, Y: 1200}, Size: driver.Size{Width: 260, Height: 40}}
		s.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
			{Kind: driver.ItemFrame, ID: 1, Frame: driver.Bounds{Size: driver.Size{Width: width, Height: height}}},
			{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: &style},
			{Kind: driver.ItemCreate, ID: 2, View: driver.KindScroll},
			{Kind: driver.ItemInsert, ID: 2, Parent: 1},
			{Kind: driver.ItemFrame, ID: 2, Frame: driver.Bounds{Size: driver.Size{Width: width, Height: height}}},
			{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: &style},
			{Kind: driver.ItemScrollConfig, ID: 2, Scroll: &config},
			{Kind: driver.ItemCreate, ID: 3, View: driver.KindInput},
			{Kind: driver.ItemInsert, ID: 3, Parent: 2},
			{Kind: driver.ItemFrame, ID: 3, Frame: field},
			{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &style},
			{Kind: driver.ItemInput, ID: 3, Input: &driver.InputConfig{
				Style:   driver.TextStyle{Font: driver.Font{Size: 28}, Color: 0x000000ff},
				Content: driver.Bounds{Size: field.Size}}},
			{Kind: driver.ItemInputValue, ID: 3, Value: "WWWWWWWWWW", Count: 1},
			{Kind: driver.ItemScrollContent, ID: 2, Size: driver.Size{Width: width, Height: 2000}},
		}})
		window.Send(sel("orderFront:"), objc.ID(0))
		settle := func() {
			window.Send(sel("displayIfNeeded"))
			objc.ID(apple.Class("CATransaction")).Send(sel("flush"))
			until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.05)
			objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), until)
		}
		settle()
		// A user's scroll shows as the container's translation, which
		// the bounds take only once it rests; the field comes into sight.
		s.views[2].moveTo(1100)
		settle()
		if n := darkPixels(t, s); n < 500 {
			t.Errorf("the field scrolled into sight shows %d dark pixels; want its text", n)
		}
		// Further on, the translation alone moves it.
		s.views[2].moveTo(1110)
		if s.views[2].sc.shift == (driver.Point{}) {
			t.Error("a scroll that brings no input into sight committed")
		}
	})
}

// darkPixels counts the dark pixels of s's window as WindowServer shows
// it, leaving a scroll's translation uncommitted.
func darkPixels(t *testing.T, s *surface) int {
	armed := s.armed
	s.armed = nil
	defer func() { s.armed = armed }()
	ts := &testSurface{s: s, own: s, fixed: true}
	bounds := objc.Send[apple.CGRect](s.native, selBounds)
	for range 20 {
		data, retry := ts.compositedAttempt(bounds)
		if data == nil {
			if !retry {
				t.Fatal("no capture")
			}
			until := objc.ID(apple.Class("NSDate")).Send(sel("dateWithTimeIntervalSinceNow:"), 0.05)
			objc.ID(apple.Class("NSRunLoop")).Send(sel("mainRunLoop")).Send(sel("runUntilDate:"), until)
			continue
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		dark := 0
		b := img.Bounds()
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				if a > 0xc000 && r < 0x5000 && g < 0x5000 && bl < 0x5000 {
					dark++
				}
			}
		}
		return dark
	}
	t.Fatal("no capture")
	return 0
}
