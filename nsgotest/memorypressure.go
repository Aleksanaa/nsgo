package nsgotest

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SimulateMemoryPressure reports a system memory pressure event to the app,
// running all live core.Scope.OnMemoryPressure handlers on the engine goroutine,
// trimming NSGo's rebuildable caches (unkept canvas/encoded images and idle
// decoded sounds), and settling.
func (a *App) SimulateMemoryPressure(level core.MemoryPressure) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.SimulateMemoryPressure(level)
		return
	}
	if level != core.MemoryPressureWarning && level != core.MemoryPressureCritical {
		a.t.Fatalf("nsgotest: unknown memory pressure level %v", level)
	}
	a.dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(level)})
}
