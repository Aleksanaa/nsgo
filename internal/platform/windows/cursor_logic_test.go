package windows

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSystemCursorCacheCoversAllCursors(t *testing.T) {
	var cache systemCursorCache
	loads := map[uintptr]int{}
	load := func(id uintptr) uintptr {
		loads[id]++
		return 0x100000 | id
	}

	for c := driver.CursorAuto; c < driver.CursorCount; c++ {
		id, ok := systemCursorID(c)
		if c == driver.CursorNone {
			if ok || id != 0 {
				t.Errorf("systemCursorID(CursorNone) = (%v, %v), want (0, false)", id, ok)
			}
			if h := cache.get(c, load); h != 0 {
				t.Errorf("cache.get(CursorNone) = %#x, want 0", h)
			}
			continue
		}
		if !ok || id == 0 {
			t.Errorf("systemCursorID(%v) = (%v, %v), want valid IDC_*", c, id, ok)
		}
		h := cache.get(c, load)
		want := 0x100000 | id
		if h != want {
			t.Errorf("cache.get(%v) = %#x, want %#x", c, h, want)
		}
		// Second lookup must reuse the cached handle.
		before := loads[id]
		if h2 := cache.get(c, load); h2 != h {
			t.Errorf("cached cache.get(%v) = %#x, want %#x", c, h2, h)
		}
		if loads[id] != before {
			t.Errorf("cache.get(%v) reloaded cursor ID %d", c, id)
		}
	}

	if id, ok := systemCursorID(driver.CursorNwseResize); !ok || id != idcSizeNWSE {
		t.Errorf("systemCursorID(CursorNwseResize) = (%v, %v), want (%v, true)", id, ok, idcSizeNWSE)
	}
	if id, ok := systemCursorID(driver.CursorNeswResize); !ok || id != idcSizeNESW {
		t.Errorf("systemCursorID(CursorNeswResize) = (%v, %v), want (%v, true)", id, ok, idcSizeNESW)
	}

	// Out-of-range values must fall back safely without panicking.
	for _, bad := range []driver.Cursor{driver.CursorCount, driver.CursorCount + 1, driver.Cursor(255)} {
		if h := cache.get(bad, load); h != (0x100000 | idcArrow) {
			t.Errorf("cache.get(%d) = %#x, want arrow handle %#x", bad, h, uintptr(0x100000|idcArrow))
		}
	}
}
