//go:build darwin && !ios

package macos

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestApplySpacesFullScreenBehavior(t *testing.T) {
	onMain(func() { exerciseApplySpacesFullScreenBehavior(t) })
}

func TestSetDockFalsePreservesFullScreenPrimary(t *testing.T) {
	// setDock changes the process activation policy.
	const child = "NSGO_TEST_SET_DOCK_FULLSCREEN_PRIMARY"
	if os.Getenv(child) != "1" {
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	onMain(func() {
		loadAppKit()
		app := nsApp()
		app.Send(sel("setActivationPolicy:"), policyRegular)

		win := newTestNSWindow()
		defer win.Send(selRelease)

		s := &surface{window: win, showFirst: true}
		s.applySpaces()
		if got := objc.Send[uint](win, sel("collectionBehavior")); got&fullScreenPrimary == 0 {
			t.Fatalf("regular-app window lacks fullScreenPrimary before setDock(false): %#x", got)
		}

		setDock(false)
		if got := objc.Send[int](app, sel("activationPolicy")); got != policyAccessory {
			t.Fatalf("activation policy after setDock(false) = %d, want accessory (%d)", got, policyAccessory)
		}
		if got := objc.Send[uint](win, sel("collectionBehavior")); got&fullScreenPrimary == 0 {
			t.Fatalf("existing window lost fullScreenPrimary after setDock(false): %#x", got)
		}
		s.fullScreenTransition = fullScreenTransition{}
		s.setFullScreen(true, "")
		if s.fullScreenTransition.next == nil || !s.fullScreenTransition.next.on || s.fullScreenTransition.busy {
			t.Fatalf("setFullScreen(true) after runtime setDock(false) did not accept the request: %+v", s.fullScreenTransition)
		}

		exerciseApplySpacesFullScreenBehavior(t)
	})
}

func newTestNSWindow() objc.ID {
	win := objc.ID(apple.Class("NSWindow")).Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"),
		apple.Rect(0, 0, 200, 100), uint(styleTitled|styleResizable), uint(2), false)
	win.Send(sel("setReleasedWhenClosed:"), false)
	return win
}

func exerciseApplySpacesFullScreenBehavior(t *testing.T) {
	t.Helper()
	loadAppKit()
	win := newTestNSWindow()
	defer win.Send(selRelease)

	const managed = joinAllSpaces | moveToActiveSpace | stationary | ignoresCycle | fullScreenPrimary | fullScreenAuxiliary | fullScreenNone
	behavior := func() uint { return objc.Send[uint](win, sel("collectionBehavior")) & managed }

	// showFirst lets setFullScreen record accepted requests in next without
	// invoking toggleFullScreen: on an offscreen window.
	s := &surface{window: win, showFirst: true}

	expectAccepted := func(name string, want uint) {
		t.Helper()
		if got := behavior(); got != want {
			t.Fatalf("%s: collectionBehavior = %#x, want %#x", name, got, want)
		}
		s.fullScreenTransition = fullScreenTransition{}
		s.setFullScreen(true, "")
		if s.fullScreenTransition.next == nil || !s.fullScreenTransition.next.on || s.fullScreenTransition.busy {
			t.Fatalf("%s: setFullScreen(true) did not accept request: %+v", name, s.fullScreenTransition)
		}
	}
	expectRejected := func(name string, want uint) {
		t.Helper()
		if got := behavior(); got != want {
			t.Fatalf("%s: collectionBehavior = %#x, want %#x", name, got, want)
		}
		s.fullScreenTransition = fullScreenTransition{}
		s.setFullScreen(true, "")
		if s.fullScreenTransition.next != nil || s.fullScreenTransition.busy {
			t.Fatalf("%s: setFullScreen(true) was not rejected: %+v", name, s.fullScreenTransition)
		}
	}

	s.applySpaces()
	expectAccepted("default own window", fullScreenPrimary)

	s.constraints = driver.WindowConstraints{NoMaximize: true}
	s.applySpaces()
	expectRejected("NoMaximize", fullScreenNone)
	s.constraints = driver.WindowConstraints{}
	s.applySpaces()
	expectAccepted("NoMaximize cleared", fullScreenPrimary)

	s.setWorkspaces(driver.WindowWorkspacesAll)
	expectRejected("WindowWorkspacesAll", joinAllSpaces|fullScreenAuxiliary|ignoresCycle)
	s.setWorkspaces(driver.WindowWorkspacesCurrent)
	expectAccepted("WindowWorkspacesCurrent", fullScreenPrimary)

	s.setLevel(driver.WindowLevelDesktop)
	expectRejected("WindowLevelDesktop", joinAllSpaces|stationary|ignoresCycle)
	s.setLevel(driver.WindowLevelNormal)
	expectAccepted("WindowLevelNormal", fullScreenPrimary)

	s.childAttached = true
	s.applySpaces()
	expectRejected("childAttached", fullScreenAuxiliary)
	s.childAttached = false
	s.applySpaces()
	expectAccepted("childAttached cleared", fullScreenPrimary)

	s.setSkipTaskbar(true)
	expectAccepted("SkipTaskbar on", fullScreenPrimary|ignoresCycle)
	s.setSkipTaskbar(false)
	expectAccepted("SkipTaskbar off", fullScreenPrimary)

	for _, tc := range []struct {
		name     string
		kind     driver.SurfaceKind
		embedded bool
	}{
		{name: "panel", kind: driver.SurfacePanel},
		{name: "embedded", kind: driver.SurfaceWindow, embedded: true},
	} {
		otherWin := newTestNSWindow()
		other := &surface{window: otherWin, kind: tc.kind, embedded: tc.embedded, showFirst: true}
		other.applySpaces()
		got := objc.Send[uint](otherWin, sel("collectionBehavior"))
		if got&fullScreenPrimary != 0 {
			otherWin.Send(selRelease)
			t.Fatalf("%s: unexpected fullScreenPrimary in collectionBehavior %#x", tc.name, got)
		}
		other.setFullScreen(true, "")
		if other.fullScreenTransition.next != nil || other.fullScreenTransition.busy {
			otherWin.Send(selRelease)
			t.Fatalf("%s: setFullScreen(true) was not rejected: %+v", tc.name, other.fullScreenTransition)
		}
		otherWin.Send(selRelease)
	}
}
