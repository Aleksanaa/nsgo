//go:build nsgo_noscancode

package codescan

import "github.com/nsgo-dev/nsgo/internal/driver"

// Reads reports whether codescan reads codes of kind k.
func Reads(driver.CodeKind) bool { return false }

// HasReader reports whether codescan reads at least one kind r asks for.
func HasReader(driver.ScanRequest) bool { return false }

// LuminanceBGRA is inactive in release builds that omit code scanning (nsgo_noscancode).
func LuminanceBGRA([]byte, int, int, int, int) ([]byte, int, int) { return nil, 0, 0 }

// DecodeBGRA is inactive in release builds that omit code scanning (nsgo_noscancode).
func DecodeBGRA([]byte, int, int, int, driver.ScanRequest) *driver.ScannedCode { return nil }

// Decode is inactive in release builds that omit code scanning (nsgo_noscancode).
func Decode([]byte, int, int, driver.ScanRequest) *driver.ScannedCode { return nil }
