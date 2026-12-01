//go:build windows

package windows

import (
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

var (
	getSystemPowerStatus               = kernel32.NewProc("GetSystemPowerStatus")
	registerPowerSettingNotification   = user32.NewProc("RegisterPowerSettingNotification")
	unregisterPowerSettingNotification = user32.NewProc("UnregisterPowerSettingNotification")
	guidPowerSavingStatus              = syscall.GUID{Data1: 0xe00958c0, Data2: 0xc213, Data3: 0x4ace,
		Data4: [8]byte{0xac, 0x77, 0xfe, 0xcc, 0xed, 0x2e, 0xee, 0xa5}}
	guidBatteryPercentage = syscall.GUID{Data1: 0xa7ad8041, Data2: 0xb45a, Data3: 0x4cae,
		Data4: [8]byte{0x87, 0xa3, 0xee, 0xcb, 0xb4, 0x68, 0xa9, 0xe1}}
)

const (
	wmPowerBroadcast        = 0x0218
	pbtApmPowerStatusChange = 0x000A
	pbtPowerSettingChange   = 0x8013
)

// powerStatus is Win32's SYSTEM_POWER_STATUS.
type powerStatus struct {
	ac, battery, percent, saver uint8
	lifeTime, fullLifeTime      uint32
}

func lowPowerMode() driver.LowPowerMode {
	var status powerStatus
	ok, _, _ := getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status)))
	if ok != 0 {
		switch status.saver {
		case 0:
			return driver.LowPowerOff
		case 1:
			return driver.LowPowerOn
		}
	}
	return driver.LowPowerUnknown
}

// The engine's owning window receives battery-saver and battery-level changes for its surfaces, including embedded surfaces with their own engine.
func (w *window) watchPower() {
	const deviceNotifyWindowHandle = 0
	w.powerNotification, _, _ = registerPowerSettingNotification.Call(w.hwnd,
		uintptr(unsafe.Pointer(&guidPowerSavingStatus)), deviceNotifyWindowHandle)
	w.batteryNotification, _, _ = registerPowerSettingNotification.Call(w.hwnd,
		uintptr(unsafe.Pointer(&guidBatteryPercentage)), deviceNotifyWindowHandle)
}

func (w *window) stopPower() {
	if w.powerNotification != 0 {
		unregisterPowerSettingNotification.Call(w.powerNotification)
		w.powerNotification = 0
	}
	if w.batteryNotification != 0 {
		unregisterPowerSettingNotification.Call(w.batteryNotification)
		w.batteryNotification = 0
	}
}

func (w *window) powerChanged(kind, data uintptr) bool {
	if kind == pbtApmPowerStatusChange {
		// A level or charging state changed without a setting notification.
		w.refreshPowerSurfaces()
		return true
	}
	// The setting GUID is the first member of POWERBROADCAST_SETTING.
	if kind != pbtPowerSettingChange || data == 0 {
		return false
	}
	if guid := **(**syscall.GUID)(unsafe.Pointer(&data)); guid != guidPowerSavingStatus && guid != guidBatteryPercentage {
		return false
	}
	w.refreshPowerSurfaces()
	return true
}

func (w *window) refreshPowerSurfaces() {
	for _, surface := range windows {
		if surface.engine != nil && (surface == w || surface.hostWindow == w) {
			surface.updateEnvironment()
		}
	}
}

// battery reads the system's battery as GetSystemPowerStatus reports it.
func battery() driver.Battery {
	var status powerStatus
	ok, _, _ := getSystemPowerStatus.Call(uintptr(unsafe.Pointer(&status)))
	if ok == 0 {
		return driver.Battery{}
	}
	return batteryOf(status)
}

func batteryOf(status powerStatus) driver.Battery {
	const (
		noBatterySystem = 128
		unknownFlag     = 255
		chargingFlag    = 8
		offline         = 0
		online          = 1
		unknownAC       = 255
	)
	if status.battery&noBatterySystem != 0 {
		return driver.Battery{}
	}
	b := driver.Battery{Level: -1}
	if status.percent != unknownFlag {
		b.Level = float32(status.percent) / 100
	}
	switch status.ac {
	case online:
		b.State = driver.BatteryFull
		if status.battery&chargingFlag != 0 {
			b.State = driver.BatteryCharging
		}
	case offline:
		b.State = driver.BatteryUnplugged
	case unknownAC:
		return driver.Battery{}
	}
	return b
}
