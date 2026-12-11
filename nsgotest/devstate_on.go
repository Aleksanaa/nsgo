//go:build nsgodev

package nsgotest

import "github.com/nsgo-dev/nsgo/internal/devtools"

// clearDevTestState drops in-memory dev-restart state left behind by an app
// under test when no dev state writer is active, so sequential tests compiled
// with -tags=nsgodev do not inherit each other's nav or kept state.
func clearDevTestState() {
	if !devtools.WindowStateEnabled() {
		devtools.LoadState(nil)
	}
}
