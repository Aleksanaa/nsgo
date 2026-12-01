//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestAccessoryWindowFullScreenNative(t *testing.T) {
	if testing.Short() {
		t.Skip("enters a native full screen Space")
	}
	// Run changes the process activation policy and owns the AppKit loop.
	const child = "NSGO_TEST_ACCESSORY_FULLSCREEN_PROCESS"
	if os.Getenv(child) != "1" {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1", "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}

	mounted := make(chan *core.Scope, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		cx.OpenWindow(core.WindowOptions{Title: "NSGo accessory full screen", Width: 320, Height: 200}, func(cx *core.Scope) core.Node {
			mounted <- cx
			return core.View{}
		})
	})
	done := make(chan error, 1)
	go func() {
		done <- exerciseAccessoryFullScreen(t, mounted)
		apple.OnMain(finish)
	}()
	onMain(func() { Run(app, Options{HideDock: true, ID: "dev.nsgo.test.accessory-fullscreen"}) })
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("AppKit loop exited before the full screen assertions finished")
	}
}

func exerciseAccessoryFullScreen(t *testing.T, mounted <-chan *core.Scope) error {
	await := func(check func() bool) bool {
		timeout := time.NewTimer(5 * time.Second)
		defer timeout.Stop()
		poll := time.NewTicker(10 * time.Millisecond)
		defer poll.Stop()
		result := make(chan bool, 1)
		for {
			apple.OnMain(func() { result <- check() })
			select {
			case ready := <-result:
				if ready {
					return true
				}
			case <-timeout.C:
				return false
			}
			select {
			case <-poll.C:
			case <-timeout.C:
				return false
			}
		}
	}

	var s *surface
	if !await(func() bool {
		app := nsApp()
		s = windowSurface(app.Send(sel("keyWindow")))
		return objc.Send[bool](app, sel("isActive")) && s != nil && !s.showFirst && objc.Send[bool](s.window, sel("isVisible"))
	}) {
		return fmt.Errorf("the fixture did not open a key window in a live AppKit session")
	}
	cx := <-mounted

	fullScreen := func() bool { return objc.Send[uint](s.window, selStyleMask)&maskFullScreen != 0 }
	if !await(func() bool {
		if got := objc.Send[int](nsApp(), sel("activationPolicy")); got != policyAccessory {
			t.Errorf("activation policy = %d, want accessory", got)
		}
		const roles = fullScreenPrimary | fullScreenAuxiliary | fullScreenNone
		const mask = roles | joinAllSpaces | ignoresCycle
		behavior := func() uint { return objc.Send[uint](s.window, sel("collectionBehavior")) }
		if got := behavior(); got&fullScreenPrimary == 0 {
			t.Errorf("new accessory window is not full screen primary: %#x", got)
		}
		reject := func(want uint) {
			if got := behavior() & mask; got != want {
				t.Errorf("collection behavior = %#x, want %#x among fullscreen and Spaces flags", got, want)
			}
			s.command(&driver.WindowCommand{Action: driver.WindowSetFullScreen, On: true})
			if fullScreen() || s.fullScreenTransition.busy {
				t.Errorf("window with collection behavior %#x attempted to enter full screen", want)
			}
		}
		s.setConstraints(driver.WindowConstraints{NoMaximize: true})
		reject(fullScreenNone)
		s.setConstraints(driver.WindowConstraints{})
		s.setWorkspaces(driver.WindowWorkspacesAll)
		reject(joinAllSpaces | fullScreenAuxiliary | ignoresCycle)
		s.setWorkspaces(driver.WindowWorkspacesCurrent)
		s.setLevel(driver.WindowLevelDesktop)
		reject(joinAllSpaces | ignoresCycle)
		s.setLevel(driver.WindowLevelNormal)
		s.setSkipTaskbar(true)
		if got, want := behavior()&mask, uint(fullScreenPrimary|ignoresCycle); got != want {
			t.Errorf("SkipTaskbar collection behavior = %#x, want %#x", got, want)
		}
		s.setSkipTaskbar(false)
		if got, want := behavior()&mask, uint(fullScreenPrimary); got != want {
			t.Errorf("restored collection behavior = %#x, want %#x", got, want)
		}
		return true
	}) {
		return fmt.Errorf("AppKit did not process the fullscreen exclusion checks")
	}

	for _, on := range []bool{true, false} {
		cx.Post(func() { desktop.SetFullScreen(cx, on) })
		if !await(func() bool { return !s.fullScreenTransition.busy && fullScreen() == on }) {
			return fmt.Errorf("SetFullScreen(%t) did not settle at the requested native full screen state", on)
		}
	}
	return nil
}
