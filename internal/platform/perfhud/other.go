//go:build !darwin && !linux && !windows

package perfhud

import "time"

func cpuTime() (time.Duration, bool) { return 0, false }

// ProcessMemory reports false: the platform has no reading.
func ProcessMemory() (uint64, bool) { return 0, false }
