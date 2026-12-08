package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// windowsMemoryPressureLevel maps a Windows GlobalMemoryStatusEx memory load
// percentage (0..100) while LowMemoryResourceNotification is signaled.
func windowsMemoryPressureLevel(memoryLoad uint32) driver.MemoryPressure {
	if memoryLoad >= 95 {
		return driver.MemoryPressureCritical
	}
	return driver.MemoryPressureWarning
}
