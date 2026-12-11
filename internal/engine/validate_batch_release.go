//go:build !nsgodev && !nsgotest && !nsgocheck

package engine

import "github.com/nsgo-dev/nsgo/internal/driver"

// Release builds inline this empty helper away so protocol validation adds
// zero release-mode cost or binary size.
func validateMountBatch(*driver.MountBatch) {}
