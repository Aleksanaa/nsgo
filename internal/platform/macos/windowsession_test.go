//go:build darwin && !ios

package macos

import (
	"fmt"
	"os"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// windowServerMarker starts the line TestWindowServerProbe reports through.
const windowServerMarker = "window server: "

// probeAnswer bounds the probe's wait, so its step fails after a minute, not
// after go test's ten-minute timeout.
const probeAnswer = 60 * time.Second

// reported keeps the timer and the watchdog from printing two verdicts.
var reported sync.Once

// TestWindowServerProbe reports, as windowServerMarker and then either ok or
// what this machine cannot do, whether a plain window can be the session's: the
// apple and apple-window jobs run it before the tests that need a live window,
// to say in one line whether this instance can run them (#2771).
func TestWindowServerProbe(t *testing.T) {
	if os.Getenv("NSGO_TEST_WINDOW_SERVER") != "1" {
		t.Skip("the apple jobs run this probe with NSGO_TEST_WINDOW_SERVER=1 before the window tests")
	}
	// AppKit can hold its run loop before the check runs, so the probe answers
	// on its own when the timer never fires.
	time.AfterFunc(probeAnswer, func() {
		reportWindowServer("AppKit did not answer within " + probeAnswer.String() + ", so no window here takes part in the session")
	})
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		app := nsApp()
		app.Send(sel("setActivationPolicy:"), policyRegular)
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(200, 200, 240, 160), uint(styleTitled|styleMiniaturizable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		defer func() {
			window.Send(sel("close"))
			window.Send(selRelease)
		}()
		window.Send(sel("orderFrontRegardless"))
		app.Send(sel("activateIgnoringOtherApps:"), true)
		window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
		// Activation completes only once the app runs its loop, so each check waits
		// until the launch settles; a window that never becomes key is a machine
		// without a session rather than a slow one, so the wait is short.
		reason, checked, settle := "", false, time.Now().Add(4*time.Second)
		check := objcblock.New(func(_ objc.Block, _ objc.ID) {
			switch {
			case !objc.Send[bool](app, sel("isActive")) || !objc.Send[bool](window, sel("isKeyWindow")):
				if time.Now().Before(settle) {
					return
				}
				reason = "the app cannot become active and make a window key, so no window here takes part in the session"
			case !windowIsOnScreen(window):
				reason = "the window server draws no window this app orders front"
			default:
				window.Send(sel("miniaturize:"), objc.ID(0))
				if !panelTestPump(func() bool { return objc.Send[bool](window, sel("isMiniaturized")) }, 2*time.Second) {
					reason = "AppKit does not minimise a window here"
				}
			}
			checked = true
			verdict := reason
			if verdict == "" {
				verdict = "ok"
			}
			reportWindowServer(verdict)
		})
		objc.ID(apple.Class("NSTimer")).Send(sel("scheduledTimerWithTimeInterval:repeats:block:"), 0.1, true, check)
		app.Send(sel("run"))
		if !checked {
			reportWindowServer("the app's loop returned before the probe could check the session")
		}
	})
}

// reportWindowServer prints the probe's verdict and ends the process: a step of
// the apple job reads the exit code, and a caller inside the parent's test
// process reads the line. AppKit returns from its loop only after it processes
// an event, and a machine without a session may send none. The probe therefore
// ends itself instead of waiting. os.Exit(0) panics under testing, so the ok
// path uses syscall.Exit.
func reportWindowServer(verdict string) {
	reported.Do(func() {
		fmt.Println(windowServerMarker + verdict)
		if verdict != "ok" {
			os.Exit(1)
		}
		syscall.Exit(0)
	})
}

// windowIsOnScreen reports whether the window server lists window among the
// windows it shows, the same list whose picture CGWindowListCreateImage reads.
func windowIsOnScreen(window objc.ID) bool {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
	if err != nil {
		return false
	}
	if _, err := purego.Dlsym(cg, "CGWindowListCopyWindowInfo"); err != nil {
		return false
	}
	var windowList func(option, relativeToWindow uint32) uintptr
	purego.RegisterLibFunc(&windowList, cg, "CGWindowListCopyWindowInfo")
	const onScreenOnly = 1 << 0
	info := windowList(onScreenOnly, 0)
	if info == 0 {
		return false
	}
	// CFArray is toll free bridged, so the window dictionaries answer to NSArray's and NSDictionary's selectors.
	windows := objc.ID(info)
	defer windows.Send(selRelease)
	key := apple.NSString("kCGWindowNumber")
	number := objc.Send[int](window, sel("windowNumber"))
	for i, count := 0, int(objc.Send[uint](windows, sel("count"))); i < count; i++ {
		entry := windows.Send(sel("objectAtIndex:"), uint(i))
		if objc.Send[int](entry.Send(sel("objectForKey:"), key), sel("intValue")) == number {
			return true
		}
	}
	return false
}
