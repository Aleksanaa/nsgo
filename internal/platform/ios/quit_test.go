//go:build ios && nsgotest

package ios_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestOnQuitRunsWhenEnteringBackground verifies that moving an iOS app to the
// background runs OnQuit handlers once (idempotently across scene and
// application background signals), keeps the app running, and runs them again
// on the next backgrounding after returning to the foreground (#3984).
func TestOnQuitRunsWhenEnteringBackground(t *testing.T) {
	const wait = 5 * time.Second
	var quitRuns atomic.Int32
	var presses atomic.Int32

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.OnQuit(func(context.Context) {
			quitRuns.Add(1)
		})
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
			core.View{
				TestID: "ping",
				Style:  core.Style{Width: core.Pt(160), Height: core.Pt(60)},
				OnPress: func(core.PressEvent) {
					presses.Add(1)
				},
			},
		}}
	})
	t.Cleanup(ios.EnterForegroundForTest)
	app.WaitFor("id:ping", wait)

	// First background transition runs OnQuit exactly once even though both
	// sceneDidEnterBackground: and UIApplicationDidEnterBackgroundNotification fire.
	ios.EnterBackgroundForTest()
	if got := quitRuns.Load(); got != 1 {
		t.Fatalf("after first background: OnQuit ran %d times, want 1", got)
	}

	// Duplicate background signal while already backgrounded does not double-run.
	ios.EnterBackgroundForTest()
	if got := quitRuns.Load(); got != 1 {
		t.Fatalf("after duplicate background: OnQuit ran %d times, want 1", got)
	}

	// Return to foreground: app is still alive and background quit is re-armed.
	ios.EnterForegroundForTest()
	app.Press("id:ping")
	app.WaitUntil(wait, func() bool { return presses.Load() == 1 })

	// Second background transition runs OnQuit a second time.
	ios.EnterBackgroundForTest()
	if got := quitRuns.Load(); got != 2 {
		t.Fatalf("after second background: OnQuit ran %d times, want 2", got)
	}
}
