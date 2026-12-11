//go:build !nsgodev && !nsgotest && !nsgocheck

package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// Release builds inline this empty helper away so protocol validation neither
// adds hot-path cost nor links unused driver payload type descriptors.
func validateCommitBatch(*driver.MountBatch) {}
