//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestTextContentLayerUsesRGBA8Format(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		s.env.PixelRatio = 2

		const qc = "/System/Library/Frameworks/QuartzCore.framework/QuartzCore"
		wantID := apple.Global(qc, "kCAContentsFormatRGBA8Uint")
		want := apple.GoString(wantID)
		if want == "" {
			t.Fatal("kCAContentsFormatRGBA8Uint symbol missing")
		}

		// Verify SetContentsFormatRGBA8 switches a layer back from RGBA16Float
		// even on non-XDR displays where CALayer already defaults to RGBA8Uint.
		if f16 := apple.Global(qc, "kCAContentsFormatRGBA16Float"); f16 != 0 {
			probe := objc.ID(apple.Class("CALayer")).Send(selNew)
			defer probe.Send(selRelease)
			apple.Msg(probe, sel("setContentsFormat:"), uintptr(f16))
			if got := apple.GoString(probe.Send(sel("contentsFormat"))); got == want {
				t.Fatalf("probe layer did not accept RGBA16Float, stayed %q", got)
			}
			apple.SetContentsFormatRGBA8(probe)
			if got := apple.GoString(probe.Send(sel("contentsFormat"))); got != want {
				t.Fatalf("SetContentsFormatRGBA8 left contentsFormat = %q, want %q", got, want)
			}
		}

		v := s.create(driver.KindText, 1)
		s.views, s.root = []*view{nil, v}, 1
		defer s.delete(v, false)
		prepared := apple.TextEngine{}.Prepare(&driver.AttributedText{
			Text:  "rgba8 text",
			Style: driver.TextStyle{Font: driver.Font{Size: 14}, Color: driver.RGB(0)},
		})
		size := prepared.Measure(driver.Auto)
		v.layout = prepared.Layout(size).(*apple.Layout)
		prepared.Release()
		v.box = driver.Bounds{Size: size}
		v.frame.Size = size
		v.display()
		if got := apple.GoString(v.contentLayer.Send(sel("contentsFormat"))); got != want {
			t.Fatalf("text contentLayer contentsFormat = %q, want %q", got, want)
		}
	})
}
