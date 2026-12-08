//go:build darwin

package apple

import (
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

func TestMediaAccessibilitySymbolsAndNotifications(t *testing.T) {
	// Reading both preferences must succeed without panicking on macOS.
	_ = CaptionsEnabled()
	_ = DimFlashingLightsEnabled()

	loadMediaAccessibility()
	if maCaptionDisplayType == nil {
		t.Fatal("MACaptionAppearanceGetDisplayType did not load")
	}
	if OSVersion().AtLeast(13, 3) && maDimFlashingLightsCheck == nil {
		t.Fatal("MADimFlashingLightsEnabled did not load on macOS 13.3+")
	}

	captionsNote := Global(mediaAccessibilityPath, "kMACaptionAppearanceSettingsChangedNotification")
	if captionsNote == 0 {
		t.Fatal("kMACaptionAppearanceSettingsChangedNotification is nil")
	}
	flashingNote := Global(mediaAccessibilityPath, "kMADimFlashingLightsChangedNotification")
	if OSVersion().AtLeast(13, 3) && flashingNote == 0 {
		t.Fatal("kMADimFlashingLightsChangedNotification is nil on macOS 13.3+")
	}

	// Verify ObserveMediaAccessibility registers and stops cleanly (idempotently).
	stop := ObserveMediaAccessibility(func() {})
	stop()
	stop()

	// Verify CFNotificationCenterGetLocalCenter posts deliver to NSNotificationCenter.defaultCenter
	// synchronously (queue=nil) without needing a main run loop.
	cf := load("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	var getLocalCenter func() uintptr
	var postNote func(center uintptr, name objc.ID, object uintptr, userInfo uintptr, deliverImmediately bool)
	purego.RegisterLibFunc(&getLocalCenter, cf, "CFNotificationCenterGetLocalCenter")
	purego.RegisterLibFunc(&postNote, cf, "CFNotificationCenterPostNotification")

	var calls atomic.Int32
	block := objcblock.New(func(_ objc.Block, _ objc.ID) { calls.Add(1) })
	defer block.Release()
	center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
	tok1 := center.Send(selAddObserver, captionsNote, objc.ID(0), objc.ID(0), block).Send(sel("retain"))
	defer func() {
		center.Send(sel("removeObserver:"), tok1)
		tok1.Send(sel("release"))
	}()
	var tok2 objc.ID
	if flashingNote != 0 {
		tok2 = center.Send(selAddObserver, flashingNote, objc.ID(0), objc.ID(0), block).Send(sel("retain"))
		defer func() {
			center.Send(sel("removeObserver:"), tok2)
			tok2.Send(sel("release"))
		}()
	}

	localCenter := getLocalCenter()
	postNote(localCenter, captionsNote, 0, 0, true)
	if flashingNote != 0 {
		postNote(localCenter, flashingNote, 0, 0, true)
	}

	want := int32(1)
	if flashingNote != 0 {
		want = 2
	}
	if got := calls.Load(); got != want {
		t.Fatalf("CFNotificationCenterGetLocalCenter delivered %d callbacks to NSNotificationCenter.defaultCenter, want %d", got, want)
	}
}
