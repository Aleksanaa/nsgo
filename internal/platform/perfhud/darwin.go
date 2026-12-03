//go:build darwin

package perfhud

import "github.com/nsgo-dev/nsgo/internal/platform/apple"

// ProcessMemory is the physical footprint, as Activity Monitor shows it.
func ProcessMemory() (uint64, bool) { return apple.ProcessMemory() }
