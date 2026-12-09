//go:build darwin && !ios

package apple

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/videoalpha/clips"
)

// TestVideoLayoutSyncsShownAndLayerFrames verifies that (*Video).Layout() synchronously updates both the layer-hosting view and AVPlayerLayer frames to holder bounds, including after moving into a clip holder and resizing it.
func TestVideoLayoutSyncsShownAndLayerFrames(t *testing.T) {
	src := filepath.Join(t.TempDir(), "alpha.mov")
	if err := os.WriteFile(src, clips.HEVCAlpha, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(holdMainLoop())

	var video *Video
	var holder, clipHolder objc.ID
	var shownBefore, layerBefore CGRect
	var shownAfter, layerAfter CGRect
	var clipShownAfter, clipLayerAfter CGRect
	var actionsCount int

	onMain(func() {
		if !loadAVFoundation() {
			return
		}
		holder = objc.ID(Class("NSView")).Send(sel("alloc")).Send(sel("initWithFrame:"), Rect(0, 0, 120, 80))
		holder.Send(sel("setWantsLayer:"), true)
		holder.Send(sel("setAutoresizesSubviews:"), false)

		clipHolder = objc.ID(Class("NSView")).Send(sel("alloc")).Send(sel("initWithFrame:"), Rect(0, 0, 320, 180))
		clipHolder.Send(sel("setWantsLayer:"), true)
		clipHolder.Send(sel("setAutoresizesSubviews:"), false)

		video = NewVideo(holder)
		video.Dispatch = func(driver.Event) {}
		video.Configure(&driver.VideoConfig{
			Source:           src,
			Paused:           true,
			Muted:            true,
			Rate:             1,
			ResizeMode:       driver.Contain,
			ProgressInterval: 100 * time.Millisecond,
		})
		if video.shown == 0 || video.layer == 0 {
			return
		}
		if actions := video.layer.Send(sel("actions")); actions != 0 {
			actionsCount = int(objc.Send[uint](actions, sel("count")))
		}
		shownBefore = objc.Send[CGRect](video.shown, sel("frame"))
		layerBefore = objc.Send[CGRect](video.layer, sel("frame"))

		holder.Send(sel("setFrame:"), Rect(0, 0, 320, 180))
		video.Layout()
		shownAfter = objc.Send[CGRect](video.shown, sel("frame"))
		layerAfter = objc.Send[CGRect](video.layer, sel("frame"))

		video.SetHolder(clipHolder)
		clipHolder.Send(sel("setFrame:"), Rect(0, 0, 480, 270))
		video.Layout()
		clipShownAfter = objc.Send[CGRect](video.shown, sel("frame"))
		clipLayerAfter = objc.Send[CGRect](video.layer, sel("frame"))
	})
	defer onMain(func() {
		if video != nil {
			video.Close()
		}
		if holder != 0 {
			holder.Send(sel("release"))
		}
		if clipHolder != 0 {
			clipHolder.Send(sel("release"))
		}
	})

	if video == nil || video.shown == 0 || video.layer == 0 {
		t.Fatal("expected shown view and AVPlayerLayer for uncontrolled video")
	}
	if actionsCount == 0 {
		t.Error("AVPlayerLayer.actions was empty, want NSNull entries")
	}
	if want := Rect(0, 0, 120, 80); shownBefore != want {
		t.Errorf("initial shown frame = %+v, want %+v", shownBefore, want)
	}
	if want := Rect(0, 0, 120, 80); layerBefore != want {
		t.Errorf("initial layer frame = %+v, want %+v", layerBefore, want)
	}
	if want := Rect(0, 0, 320, 180); shownAfter != want {
		t.Errorf("resized shown frame = %+v, want %+v", shownAfter, want)
	}
	if want := Rect(0, 0, 320, 180); layerAfter != want {
		t.Errorf("resized layer frame = %+v, want %+v", layerAfter, want)
	}
	if want := Rect(0, 0, 480, 270); clipShownAfter != want {
		t.Errorf("clip holder resized shown frame = %+v, want %+v", clipShownAfter, want)
	}
	if want := Rect(0, 0, 480, 270); clipLayerAfter != want {
		t.Errorf("clip holder resized layer frame = %+v, want %+v", clipLayerAfter, want)
	}
}
