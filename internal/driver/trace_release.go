//go:build nsgo_release && !nsgodev && !nsgoautomation && !nsgotest

package driver

// TraceCauses is always false in release builds so Go's compiler eliminates commit cause tracking.
const TraceCauses = false

// DevToolsAvailable is false in release builds so Go's compiler eliminates DevTools hooks and geometry observers.
const DevToolsAvailable = false
