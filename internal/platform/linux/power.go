//go:build linux && !android

package linux

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	gDBusProxyNewForBus         func(bus int32, flags uint32, info uintptr, name, path, iface *byte, cancel, callback, data uintptr)
	gDBusProxyNewForBusFinish   func(result uintptr, err *uintptr) uintptr
	gDBusProxyGetCachedProperty func(proxy uintptr, name *byte) uintptr
	gDBusProxyGetNameOwner      func(proxy uintptr) uintptr
	gVariantGetDoubleBattery    func(v uintptr) float64
	gVariantGetUint32Battery    func(v uintptr) uint32
	gVariantGetBoolBattery      func(v uintptr) int32
	powerProfiles               [2]struct {
		proxy uintptr
		mode  driver.LowPowerMode
	}
	upower struct {
		proxy   uintptr
		active  bool
		battery driver.Battery
	}
)

// powerSupplyRoot lists the machine's power supplies.
const powerSupplyRoot = "/sys/class/power_supply"

// GDBusProxy follows both names used by power-profiles-daemon on the system bus. It caches ActiveProfile and drops it if the service goes away. Creation and notification callbacks run on GTK's thread.
var followPowerProfilesOnce sync.Once

func followPowerProfiles() {
	followPowerProfilesOnce.Do(func() {
		bindInputSources()
		purego.RegisterLibFunc(&gDBusProxyNewForBus, gioLib, "g_dbus_proxy_new_for_bus")
		purego.RegisterLibFunc(&gDBusProxyNewForBusFinish, gioLib, "g_dbus_proxy_new_for_bus_finish")
		purego.RegisterLibFunc(&gDBusProxyGetCachedProperty, gioLib, "g_dbus_proxy_get_cached_property")
		purego.RegisterLibFunc(&gDBusProxyGetNameOwner, gioLib, "g_dbus_proxy_get_name_owner")
		purego.RegisterLibFunc(&gVariantGetDoubleBattery, glibLib, "g_variant_get_double")
		purego.RegisterLibFunc(&gVariantGetUint32Battery, glibLib, "g_variant_get_uint32")
		purego.RegisterLibFunc(&gVariantGetBoolBattery, glibLib, "g_variant_get_boolean")
		const systemBus = 1
		const (
			doNotAutoStart           = 1 << 2
			getInvalidatedProperties = 1 << 3
		)
		for i, endpoint := range [...]struct{ name, path string }{
			{"org.freedesktop.UPower.PowerProfiles", "/org/freedesktop/UPower/PowerProfiles"},
			{"net.hadess.PowerProfiles", "/net/hadess/PowerProfiles"},
		} {
			gDBusProxyNewForBus(systemBus, doNotAutoStart|getInvalidatedProperties, 0, cstr(endpoint.name), cstr(endpoint.path), cstr(endpoint.name), 0,
				cbPowerProfilesReady, uintptr(i))
		}
		// UPower's display device is the battery its panel shows.
		gDBusProxyNewForBus(systemBus, doNotAutoStart|getInvalidatedProperties, 0, cstr("org.freedesktop.UPower"), cstr("/org/freedesktop/UPower/devices/DisplayDevice"), cstr("org.freedesktop.UPower.Device"), 0,
			cbUPowerReady, 0)
	})
}

var cbPowerProfilesReady = purego.NewCallback(func(source, result, index uintptr) {
	var err uintptr
	proxy := gDBusProxyNewForBusFinish(result, &err)
	if err != 0 {
		gErrorFree(err)
	}
	if proxy == 0 {
		return
	}
	powerProfiles[index].proxy = proxy
	gSignalConnect(proxy, "g-properties-changed", cbPowerProfileChanged, index)
	gSignalConnect(proxy, "notify::g-name-owner", cbPowerProfileOwner, index)
	updatePowerProfile(index)
})

var cbPowerProfileChanged = purego.NewCallback(func(proxy, changed, invalidated, index uintptr) {
	updatePowerProfile(index)
})

var cbPowerProfileOwner = purego.NewCallback(func(proxy, pspec, index uintptr) {
	updatePowerProfile(index)
})

func lowPowerMode() driver.LowPowerMode {
	for _, profile := range powerProfiles {
		if profile.mode != driver.LowPowerUnknown {
			return profile.mode
		}
	}
	return driver.LowPowerUnknown
}

func updatePowerProfile(index uintptr) {
	before := lowPowerMode()
	profile := &powerProfiles[index]
	profile.mode = driver.LowPowerUnknown
	if p := gDBusProxyGetCachedProperty(profile.proxy, cstr("ActiveProfile")); p != 0 {
		if goString(gVariantGetTypeString(p)) == "s" {
			switch goString(gVariantGetString(p, 0)) {
			case "power-saver":
				profile.mode = driver.LowPowerOn
			case "balanced", "performance":
				profile.mode = driver.LowPowerOff
			}
		}
		gVariantUnref(p)
	}
	if before != lowPowerMode() {
		refreshPowerWindows()
	}
}

var cbUPowerReady = purego.NewCallback(func(source, result, index uintptr) {
	var err uintptr
	proxy := gDBusProxyNewForBusFinish(result, &err)
	if err != 0 {
		gErrorFree(err)
	}
	if proxy == 0 {
		return
	}
	upower.proxy = proxy
	gSignalConnect(proxy, "g-properties-changed", cbUPowerChanged, 0)
	gSignalConnect(proxy, "notify::g-name-owner", cbUPowerOwner, 0)
	updateUPower()
})

var cbUPowerChanged = purego.NewCallback(func(proxy, changed, invalidated, index uintptr) {
	updateUPower()
})

var cbUPowerOwner = purego.NewCallback(func(proxy, pspec, index uintptr) {
	updateUPower()
})

// updateUPower reads the display device's cached properties and refreshes the windows when the battery changes.
func updateUPower() {
	before := battery()
	upower.active = false
	upower.battery = driver.Battery{}
	if upower.proxy != 0 {
		if owner := gDBusProxyGetNameOwner(upower.proxy); owner != 0 {
			gFree(owner)
			upower.active = true
			present := true
			if p := gDBusProxyGetCachedProperty(upower.proxy, cstr("IsPresent")); p != 0 {
				if goString(gVariantGetTypeString(p)) == "b" {
					present = gVariantGetBoolBattery(p) != 0
				}
				gVariantUnref(p)
			}
			var state uint32
			if p := gDBusProxyGetCachedProperty(upower.proxy, cstr("State")); p != 0 {
				if goString(gVariantGetTypeString(p)) == "u" {
					state = gVariantGetUint32Battery(p)
				}
				gVariantUnref(p)
			}
			var pct float64
			hasPct := false
			if p := gDBusProxyGetCachedProperty(upower.proxy, cstr("Percentage")); p != 0 {
				if goString(gVariantGetTypeString(p)) == "d" {
					pct = gVariantGetDoubleBattery(p)
					hasPct = true
				}
				gVariantUnref(p)
			}
			upower.battery = upowerBattery(present, state, pct, hasPct)
		}
	}
	if before != battery() {
		refreshPowerWindows()
	}
}

// battery reads UPower's display device, or the machine's power supply files where UPower does not answer.
func battery() driver.Battery {
	if upower.active {
		return upower.battery
	}
	return sysfsBattery(powerSupplyRoot)
}

// upowerBattery converts UPower DisplayDevice properties to a validated battery reading.
func upowerBattery(present bool, state uint32, percentage float64, hasPercentage bool) driver.Battery {
	if !present {
		return driver.Battery{}
	}
	s := upowerState(state)
	if s == driver.BatteryUnknown {
		return driver.Battery{}
	}
	level := float32(-1)
	if hasPercentage && !math.IsNaN(percentage) && !math.IsInf(percentage, 0) && percentage >= 0 {
		if percentage > 100 {
			percentage = 100
		}
		level = float32(percentage) / 100
	}
	return driver.Battery{Level: level, State: s}
}

// upowerState maps UPower's device state to the battery state.
func upowerState(state uint32) driver.BatteryState {
	switch state {
	case 1, 5: // charging, pending charge
		return driver.BatteryCharging
	case 2, 3, 6: // discharging, empty, pending discharge
		return driver.BatteryUnplugged
	case 4: // fully charged
		return driver.BatteryFull
	}
	return driver.BatteryUnknown
}

// sysfsBattery reads the first system battery under root, such as /sys/class/power_supply.
func sysfsBattery(root string) driver.Battery {
	entries, err := os.ReadDir(root)
	if err != nil {
		return driver.Battery{}
	}
	for _, entry := range entries {
		dir := filepath.Join(root, entry.Name())
		kind, err := os.ReadFile(filepath.Join(dir, "type"))
		if err != nil || strings.TrimSpace(string(kind)) != "Battery" {
			continue
		}
		// Skip peripheral batteries such as wireless mice, keyboards or headsets.
		scope, _ := os.ReadFile(filepath.Join(dir, "scope"))
		if strings.TrimSpace(string(scope)) == "Device" {
			continue
		}
		capacity, err := os.ReadFile(filepath.Join(dir, "capacity"))
		if err != nil {
			continue
		}
		level, err := strconv.Atoi(strings.TrimSpace(string(capacity)))
		if err != nil || level < 0 || level > 100 {
			continue
		}
		status, _ := os.ReadFile(filepath.Join(dir, "status"))
		state := sysfsBatteryState(strings.TrimSpace(string(status)))
		if state == driver.BatteryUnknown {
			continue
		}
		return driver.Battery{Level: float32(level) / 100, State: state}
	}
	return driver.Battery{}
}

// sysfsBatteryState maps a power supply's status to the battery state.
func sysfsBatteryState(status string) driver.BatteryState {
	switch status {
	case "Charging":
		return driver.BatteryCharging
	case "Full":
		return driver.BatteryFull
	case "Discharging":
		return driver.BatteryUnplugged
	case "Not charging":
		// A device on external power that takes no charge, as at its limit.
		return driver.BatteryFull
	}
	return driver.BatteryUnknown
}

func refreshPowerWindows() {
	windowHandles.Range(func(_, v any) bool {
		if w := v.(*window); !w.closing.Load() {
			w.updateEnvironment()
		}
		return true
	})
}
