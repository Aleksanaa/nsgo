//go:build windows && nsgo_noglass

package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

type glassProgram struct{}

type glassView struct{}

func (*glassView) release() {}

func (*painter) drawGlass(*view, *driver.ViewStyle, *box, matrix) bool { return false }
