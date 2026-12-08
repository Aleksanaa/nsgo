package harmonyos

import "github.com/nsgo-dev/nsgo/internal/driver"

func memoryPressureLevel(raw int) (driver.MemoryPressure, bool) {
	switch driver.MemoryPressure(raw) {
	case driver.MemoryPressureWarning:
		return driver.MemoryPressureWarning, true
	case driver.MemoryPressureCritical:
		return driver.MemoryPressureCritical, true
	default:
		return 0, false
	}
}
