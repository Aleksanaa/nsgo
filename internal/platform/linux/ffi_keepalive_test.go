//go:build linux && !android

package linux

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestGSettingsUnrefsSchemaAndReadsValues(t *testing.T) {
	gSettingsMu.Lock()
	prevSource := gSettingsSchemaSourceGetDefault
	prevLookup := gSettingsSchemaSourceLookup
	prevUnref := gSettingsSchemaUnref
	prevNew := gSettingsNew
	prevGetStr := gSettingsGetString
	prevGetBool := gSettingsGetBoolean
	prevReady := gnomeSettingsReady
	prevSettings := gnomeSettings
	prevA11yReady := gnomeA11yReady
	prevA11y := gnomeA11ySettings
	gSettingsMu.Unlock()
	prevFree := gFree

	t.Cleanup(func() {
		gSettingsMu.Lock()
		gSettingsSchemaSourceGetDefault = prevSource
		gSettingsSchemaSourceLookup = prevLookup
		gSettingsSchemaUnref = prevUnref
		gSettingsNew = prevNew
		gSettingsGetString = prevGetStr
		gSettingsGetBoolean = prevGetBool
		gnomeSettingsReady = prevReady
		gnomeSettings = prevSettings
		gnomeA11yReady = prevA11yReady
		gnomeA11ySettings = prevA11y
		gSettingsMu.Unlock()
		gFree = prevFree
	})

	const (
		fakeSource       = uintptr(0x1001)
		fakeInterfaceRef = uintptr(0x2001)
		fakeA11yRef      = uintptr(0x2002)
		fakeInterfaceObj = uintptr(0x3001)
		fakeA11yObj      = uintptr(0x3002)
	)
	var unreffed []uintptr
	var freed []uintptr
	clockVal := append([]byte("24h"), 0)

	gSettingsMu.Lock()
	gnomeSettingsReady, gnomeSettings = false, 0
	gnomeA11yReady, gnomeA11ySettings = false, 0
	gSettingsSchemaSourceGetDefault = func() uintptr { return fakeSource }
	gSettingsSchemaSourceLookup = func(src uintptr, schema *byte, recursive int32) uintptr {
		if src != fakeSource || recursive != 1 {
			t.Errorf("lookup(%#x, ..., %d), want src=%#x recursive=1", src, recursive, fakeSource)
		}
		runtime.GC()
		switch goString(uintptr(unsafe.Pointer(schema))) {
		case "org.gnome.desktop.interface":
			return fakeInterfaceRef
		case "org.gnome.desktop.a11y.interface":
			return fakeA11yRef
		default:
			return 0
		}
	}
	gSettingsSchemaUnref = func(schema uintptr) {
		unreffed = append(unreffed, schema)
	}
	gSettingsNew = func(schema *byte) uintptr {
		runtime.GC()
		switch goString(uintptr(unsafe.Pointer(schema))) {
		case "org.gnome.desktop.interface":
			return fakeInterfaceObj
		case "org.gnome.desktop.a11y.interface":
			return fakeA11yObj
		default:
			return 0
		}
	}
	gSettingsGetString = func(settings uintptr, key *byte) uintptr {
		runtime.GC()
		if settings != fakeInterfaceObj || goString(uintptr(unsafe.Pointer(key))) != "clock-format" {
			t.Errorf("getString(%#x, %q)", settings, goString(uintptr(unsafe.Pointer(key))))
			return 0
		}
		return uintptr(unsafe.Pointer(&clockVal[0]))
	}
	gSettingsGetBoolean = func(settings uintptr, key *byte) int32 {
		runtime.GC()
		if settings != fakeA11yObj || goString(uintptr(unsafe.Pointer(key))) != "high-contrast" {
			t.Errorf("getBoolean(%#x, %q)", settings, goString(uintptr(unsafe.Pointer(key))))
			return 0
		}
		return 1
	}
	gSettingsMu.Unlock()
	gFree = func(p uintptr) { freed = append(freed, p) }

	if got := gnomeClockFormat(); got != "24h" {
		t.Fatalf("gnomeClockFormat() = %q, want 24h", got)
	}
	runtime.KeepAlive(clockVal)
	if !gnomeHighContrast() {
		t.Fatal("gnomeHighContrast() = false, want true")
	}
	if len(unreffed) != 2 || unreffed[0] != fakeInterfaceRef || unreffed[1] != fakeA11yRef {
		t.Fatalf("unreffed schemas = %#x, want [%#x %#x]", unreffed, fakeInterfaceRef, fakeA11yRef)
	}
	if len(freed) != 1 || freed[0] != uintptr(unsafe.Pointer(&clockVal[0])) {
		t.Fatalf("freed pointers = %#x, want [%#x]", freed, uintptr(unsafe.Pointer(&clockVal[0])))
	}

	// Missing schemas do not unref nil or call g_settings_new.
	unreffed = nil
	newCalled := false
	gSettingsMu.Lock()
	gnomeSettingsReady, gnomeSettings = false, 0
	gnomeA11yReady, gnomeA11ySettings = false, 0
	gSettingsSchemaSourceLookup = func(uintptr, *byte, int32) uintptr { return 0 }
	gSettingsNew = func(*byte) uintptr {
		newCalled = true
		return fakeInterfaceObj
	}
	gSettingsMu.Unlock()
	if got := gnomeClockFormat(); got != "" {
		t.Fatalf("missing schema gnomeClockFormat() = %q, want empty", got)
	}
	if gnomeHighContrast() {
		t.Fatal("missing schema gnomeHighContrast() = true, want false")
	}
	if len(unreffed) != 0 || newCalled {
		t.Fatalf("missing schema unreffed=%v newCalled=%v, want none", unreffed, newCalled)
	}
}

func TestSettingHelpersPassTypedPointers(t *testing.T) {
	prevGet := gObjectGet
	prevFree := gFree
	t.Cleanup(func() {
		gObjectGet = prevGet
		gFree = prevFree
	})

	theme := append([]byte("Adwaita"), 0)
	var freed []uintptr
	gFree = func(p uintptr) { freed = append(freed, p) }

	gObjectGet = func(obj uintptr, args ...any) {
		runtime.GC()
		if len(args) != 3 {
			t.Fatalf("gObjectGet arg count = %d, want 3", len(args))
		}
		key, ok := args[0].(*byte)
		if !ok {
			t.Fatalf("gObjectGet key type = %T, want *byte", args[0])
		}
		if term, ok := args[2].(uintptr); !ok || term != 0 {
			t.Fatalf("gObjectGet terminator = %T(%v), want uintptr(0)", args[2], args[2])
		}
		switch name := goString(uintptr(unsafe.Pointer(key))); name {
		case "gtk-enable-animations":
			out, ok := args[1].(*int32)
			if !ok {
				t.Fatalf("settingBool out type = %T, want *int32", args[1])
			}
			*out = 1
		case "gtk-xft-dpi":
			out, ok := args[1].(*int32)
			if !ok {
				t.Fatalf("settingInt out type = %T, want *int32", args[1])
			}
			*out = 98304
		case "gtk-theme-name":
			out, ok := args[1].(*uintptr)
			if !ok {
				t.Fatalf("settingString out type = %T, want *uintptr", args[1])
			}
			*out = uintptr(unsafe.Pointer(&theme[0]))
		default:
			t.Fatalf("unexpected property %q", name)
		}
	}

	if !settingBool(0x1, "gtk-enable-animations") {
		t.Fatal("settingBool = false, want true")
	}
	if got := settingInt(0x1, "gtk-xft-dpi"); got != 98304 {
		t.Fatalf("settingInt = %d, want 98304", got)
	}
	if got := settingString(0x1, "gtk-theme-name"); got != "Adwaita" {
		t.Fatalf("settingString = %q, want Adwaita", got)
	}
	runtime.KeepAlive(theme)
	if len(freed) != 1 || freed[0] != uintptr(unsafe.Pointer(&theme[0])) {
		t.Fatalf("settingString freed %#x, want [%#x]", freed, uintptr(unsafe.Pointer(&theme[0])))
	}
}

// TestFFIKeepAliveStressGOGC1 stresses canvas shadows, GTK setting helpers,
// updateAccess GValue lifecycles, and GNOME GSettings helpers under GOGC=1.
func TestFFIKeepAliveStressGOGC1(t *testing.T) {
	prevGC := debug.SetGCPercent(1)
	defer debug.SetGCPercent(prevGC)

	t.Run("canvas_shadow", func(t *testing.T) {
		if err := openCanvasLibs(); err != nil {
			t.Skip(err)
		}
		w := &window{env: driver.Environment{PixelRatio: 2}}
		d := &driver.Drawing{}
		d.SetShadow(driver.RGBA(0x000000, 0.5), 4, 4, 12)
		d.SetFillColor(driver.RGB(0x224488))
		d.BeginPath()
		d.Rect(24, 24, 48, 48)
		d.Fill()

		for range 24 {
			img := playImage(w, d, 120, 120)
			// Verify shadow pixels outside the rect were painted cleanly.
			// Rect is [24..72] at scale 2 => [48..144]; shadow offset +4,+4 with blur 12 paints near (152, 152).
			c := img.RGBAAt(152, 152)
			if c.R == 255 && c.G == 255 && c.B == 255 {
				t.Fatalf("shadow pixel at (152,152) remained white: %+v", c)
			}
		}
	})

	t.Run("settings_and_gsettings", func(t *testing.T) {
		prevGet := gObjectGet
		prevFree := gFree
		gSettingsMu.Lock()
		prevSource := gSettingsSchemaSourceGetDefault
		prevLookup := gSettingsSchemaSourceLookup
		prevUnref := gSettingsSchemaUnref
		prevNew := gSettingsNew
		prevGetStr := gSettingsGetString
		prevGetBool := gSettingsGetBoolean
		prevReady := gnomeSettingsReady
		prevSettings := gnomeSettings
		prevA11yReady := gnomeA11yReady
		prevA11y := gnomeA11ySettings
		gSettingsMu.Unlock()

		t.Cleanup(func() {
			gObjectGet = prevGet
			gFree = prevFree
			gSettingsMu.Lock()
			gSettingsSchemaSourceGetDefault = prevSource
			gSettingsSchemaSourceLookup = prevLookup
			gSettingsSchemaUnref = prevUnref
			gSettingsNew = prevNew
			gSettingsGetString = prevGetStr
			gSettingsGetBoolean = prevGetBool
			gnomeSettingsReady = prevReady
			gnomeSettings = prevSettings
			gnomeA11yReady = prevA11yReady
			gnomeA11ySettings = prevA11y
			gSettingsMu.Unlock()
		})

		// Exercise real GIO GSettings and GTK settings when available.
		if err := openLibs(); err == nil {
			for range 32 {
				_ = gnomeClockFormat()
				_ = gnomeHighContrast()
			}
			if gtkDisplayReady() {
				if s := gtkSettingsGetDefault(); s != 0 {
					for range 32 {
						_ = settingBool(s, "gtk-enable-animations")
						_ = settingInt(s, "gtk-xft-dpi")
						_ = settingString(s, "gtk-theme-name")
					}
				}
			}
		}

		// Always run GC-aggressive stubbed verification even in headless environments.
		valStr := append([]byte("12h"), 0)
		gFree = func(uintptr) {}
		gObjectGet = func(_ uintptr, args ...any) {
			runtime.GC()
			key := args[0].(*byte)
			switch goString(uintptr(unsafe.Pointer(key))) {
			case "gtk-enable-animations":
				*args[1].(*int32) = 1
			case "gtk-theme-name":
				*args[1].(*uintptr) = uintptr(unsafe.Pointer(&valStr[0]))
			}
		}
		gSettingsMu.Lock()
		gnomeSettingsReady, gnomeSettings = false, 0
		gnomeA11yReady, gnomeA11ySettings = false, 0
		gSettingsSchemaSourceGetDefault = func() uintptr { return 1 }
		gSettingsSchemaSourceLookup = func(_ uintptr, schema *byte, _ int32) uintptr {
			runtime.GC()
			if goString(uintptr(unsafe.Pointer(schema))) == "" {
				t.Error("empty schema")
			}
			return 2
		}
		gSettingsSchemaUnref = func(uintptr) {}
		gSettingsNew = func(schema *byte) uintptr {
			runtime.GC()
			if goString(uintptr(unsafe.Pointer(schema))) == "" {
				t.Error("empty schema")
			}
			return 3
		}
		gSettingsGetString = func(_ uintptr, key *byte) uintptr {
			runtime.GC()
			if goString(uintptr(unsafe.Pointer(key))) != "clock-format" {
				t.Errorf("unexpected key %q", goString(uintptr(unsafe.Pointer(key))))
			}
			return uintptr(unsafe.Pointer(&valStr[0]))
		}
		gSettingsGetBoolean = func(_ uintptr, key *byte) int32 {
			runtime.GC()
			if goString(uintptr(unsafe.Pointer(key))) != "high-contrast" {
				t.Errorf("unexpected key %q", goString(uintptr(unsafe.Pointer(key))))
			}
			return 1
		}
		gSettingsMu.Unlock()

		for range 64 {
			if !settingBool(1, "gtk-enable-animations") {
				t.Fatal("settingBool returned false")
			}
			if got := settingString(1, "gtk-theme-name"); got != "12h" {
				t.Fatalf("settingString = %q, want 12h", got)
			}
			if got := gnomeClockFormat(); got != "12h" {
				t.Fatalf("gnomeClockFormat = %q, want 12h", got)
			}
			if !gnomeHighContrast() {
				t.Fatal("gnomeHighContrast returned false")
			}
		}
		runtime.KeepAlive(valStr)
	})

	t.Run("update_access", func(t *testing.T) {
		prevEnums := enums
		prevInit := gValueInit
		prevUnset := gValueUnset
		prevSetInt := gValueSetInt
		prevSetBool := gValueSetBoolean
		prevSetDouble := gValueSetDouble
		prevSetStr := gValueSetString
		prevUpdateProp := gtkAccessibleUpdatePropertyValue
		prevResetProp := gtkAccessibleResetProperty
		prevUpdateState := gtkAccessibleUpdateStateValue
		prevResetState := gtkAccessibleResetState
		prevUpdateRel := gtkAccessibleUpdateRelationValue
		prevResetRel := gtkAccessibleResetRelation
		t.Cleanup(func() {
			enums = prevEnums
			gValueInit = prevInit
			gValueUnset = prevUnset
			gValueSetInt = prevSetInt
			gValueSetBoolean = prevSetBool
			gValueSetDouble = prevSetDouble
			gValueSetString = prevSetStr
			gtkAccessibleUpdatePropertyValue = prevUpdateProp
			gtkAccessibleResetProperty = prevResetProp
			gtkAccessibleUpdateStateValue = prevUpdateState
			gtkAccessibleResetState = prevResetState
			gtkAccessibleUpdateRelationValue = prevUpdateRel
			gtkAccessibleResetRelation = prevResetRel
		})

		enums = map[string]map[string]int32{
			"property": {
				"label": 1, "description": 2, "value-text": 3, "level": 4,
				"multi-selectable": 5, "value-min": 6, "value-max": 7, "value-now": 8,
			},
			"state": {
				"disabled": 1, "selected": 2, "checked": 3, "pressed": 4,
				"expanded": 5, "hidden": 6, "busy": 7, "invalid": 8,
			},
			"relation": {
				"row-index": 1, "row-count": 2, "pos-in-set": 3, "set-size": 4,
			},
			"tristate": {"false": 0, "true": 1, "mixed": 2},
		}

		var inits, unsets int
		gValueInit = func(v *gValue, typ uintptr) {
			runtime.GC()
			v.gType = typ
			inits++
		}
		gValueUnset = func(v *gValue) {
			runtime.GC()
			if v.gType == 0 {
				t.Error("gValueUnset received zeroed GValue")
			}
			*v = gValue{}
			unsets++
		}
		gValueSetInt = func(v *gValue, n int32) { v.data[0] = uint64(uint32(n)) }
		gValueSetBoolean = func(v *gValue, n int32) { v.data[0] = uint64(uint32(n)) }
		gValueSetDouble = func(v *gValue, _ float64) {}
		gValueSetString = func(_ *gValue, s *byte) {
			runtime.GC()
			_ = goString(uintptr(unsafe.Pointer(s)))
		}
		gtkAccessibleUpdatePropertyValue = func(uintptr, int32, *int32, *gValue) {}
		gtkAccessibleResetProperty = func(uintptr, int32) {}
		gtkAccessibleUpdateStateValue = func(uintptr, int32, *int32, *gValue) {}
		gtkAccessibleResetState = func(uintptr, int32) {}
		gtkAccessibleUpdateRelationValue = func(uintptr, int32, *int32, *gValue) {}
		gtkAccessibleResetRelation = func(uintptr, int32) {}

		w := &window{}
		v := &view{widget: 1}
		for i := range 64 {
			v.props = driver.ViewProps{
				Role:            driver.RoleCheckbox,
				Label:           fmt.Sprintf("item-%d", i),
				Description:     fmt.Sprintf("help-%d", i),
				Level:           (i % 6) + 1,
				MultiSelectable: i%2 == 0,
				Disabled:        i%3 == 0,
				Selected:        i%2 == 1,
				Checked:         i%2 == 0,
				Expandable:      true,
				Expanded:        i%4 == 0,
				Value:           driver.AccessibilityValue{Min: 0, Max: 100, Now: float32(i), Text: fmt.Sprintf("%d%%", i)},
				Position:        driver.AccessibilityPosition{RowIndex: i + 1, RowCount: 64, PosInSet: i + 1, SetSize: 64},
			}
			w.updateAccess(v)
		}
		if inits == 0 || inits != unsets {
			t.Fatalf("gValue init/unset mismatch: inits=%d unsets=%d", inits, unsets)
		}
	})
}
