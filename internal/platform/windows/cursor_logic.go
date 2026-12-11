package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

// Standard Windows cursor resource identifiers (IDC_*).
const (
	idcArrow       = 32512
	idcIBeam       = 32513
	idcWait        = 32514
	idcCross       = 32515
	idcSizeNWSE    = 32642
	idcSizeNESW    = 32643
	idcSizeWE      = 32644
	idcSizeNS      = 32645
	idcSizeAll     = 32646
	idcNo          = 32648
	idcHand        = 32649
	idcAppStarting = 32650
	idcHelp        = 32651
)

// systemCursorID returns the Windows IDC_* resource identifier for c, or
// false for CursorNone, which hides the pointer.
func systemCursorID(c driver.Cursor) (uintptr, bool) {
	if c == driver.CursorNone {
		return 0, false
	}
	switch c {
	case driver.CursorPointer, driver.CursorGrab, driver.CursorGrabbing:
		return idcHand, true
	case driver.CursorText:
		return idcIBeam, true
	case driver.CursorWait:
		return idcWait, true
	case driver.CursorProgress:
		return idcAppStarting, true
	case driver.CursorHelp:
		return idcHelp, true
	case driver.CursorCrosshair:
		return idcCross, true
	case driver.CursorMove:
		return idcSizeAll, true
	case driver.CursorNotAllowed:
		return idcNo, true
	case driver.CursorColResize:
		return idcSizeWE, true
	case driver.CursorRowResize:
		return idcSizeNS, true
	case driver.CursorNwseResize:
		return idcSizeNWSE, true
	case driver.CursorNeswResize:
		return idcSizeNESW, true
	default:
		return idcArrow, true
	}
}

// systemCursorCache keeps loaded Windows cursor handles indexed by
// driver.Cursor.
type systemCursorCache struct {
	handles [driver.CursorCount]uintptr
}

// get returns the cached cursor handle for c, loading it with load on first
// use. CursorNone returns 0; out-of-range values fall back to the default arrow.
func (s *systemCursorCache) get(c driver.Cursor, load func(id uintptr) uintptr) uintptr {
	id, ok := systemCursorID(c)
	if !ok {
		return 0
	}
	if int(c) >= len(s.handles) {
		c = driver.CursorDefault
	}
	if s.handles[c] == 0 {
		s.handles[c] = load(id)
	}
	return s.handles[c]
}
