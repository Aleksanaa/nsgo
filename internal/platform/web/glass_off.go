//go:build js && wasm && nsgo_noglass

package web

import "github.com/nsgo-dev/nsgo/internal/driver"

const glassStageCSS = ""

type glassStage struct {
	dirty  bool
	active bool
}

func (s *surface) shownDark() bool {
	a := s.forced
	if a == driver.AppearanceSystem {
		a = s.hosted
	}
	switch a {
	case driver.AppearanceDark:
		return true
	case driver.AppearanceLight:
		return false
	default:
		return s.env.Dark
	}
}

func (*surface) syncGlassView(*view)     {}
func (*surface) removeGlassView(*view)   {}
func (*surface) markGlassDirty()         {}
func (*surface) refreshGlassAppearance() {}
func (*surface) syncGlass()              {}
func (*surface) teardownGlass()          {}
func (*surface) requestGlassPaint()      {}
