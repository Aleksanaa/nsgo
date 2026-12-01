//go:build darwin

package apple

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	batteryIOKitPath     = "/System/Library/Frameworks/IOKit.framework/IOKit"
	batteryUIKitPath     = "/System/Library/Frameworks/UIKit.framework/UIKit"
	batteryCoreFoundPath = "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation"
)

var (
	batteryOnce                         sync.Once
	iopsCopyPowerSourcesInfo            func() uintptr
	iopsCopyPowerSourcesList            func(uintptr) uintptr
	iopsGetPowerSourceDescription       func(uintptr, uintptr) uintptr
	iopsNotificationCreateRunLoopSource func(uintptr, uintptr) uintptr
	cfArrayGetCountBattery              func(uintptr) int
	cfArrayGetValueAtIndexBattery       func(uintptr, int) uintptr
	cfDictionaryGetValueBattery         func(uintptr, uintptr) uintptr
	cfNumberGetValueBattery             func(uintptr, int, unsafe.Pointer) bool
	cfReleaseBattery                    func(uintptr)
	cfRunLoopGetMainBattery             func() uintptr
	cfRunLoopAddSourceBattery           func(uintptr, uintptr, uintptr)
	kIOPSCurrentCapacityKey             uintptr
	kIOPSMaxCapacityKey                 uintptr
	kIOPSIsChargingKey                  uintptr
	kIOPSExternalConnectedKey           uintptr
	kIOPSIsPresentKey                   uintptr
	kCFBooleanTrueBattery               uintptr
	kCFRunLoopCommonModesBattery        uintptr
)

func loadBattery() {
	batteryOnce.Do(func() {
		cf := load(batteryCoreFoundPath)
		iokit := load(batteryIOKitPath)
		reg := purego.RegisterLibFunc
		reg(&cfArrayGetCountBattery, cf, "CFArrayGetCount")
		reg(&cfArrayGetValueAtIndexBattery, cf, "CFArrayGetValueAtIndex")
		reg(&cfDictionaryGetValueBattery, cf, "CFDictionaryGetValue")
		reg(&cfNumberGetValueBattery, cf, "CFNumberGetValue")
		reg(&cfReleaseBattery, cf, "CFRelease")
		reg(&cfRunLoopGetMainBattery, cf, "CFRunLoopGetMain")
		reg(&cfRunLoopAddSourceBattery, cf, "CFRunLoopAddSource")
		reg(&iopsCopyPowerSourcesInfo, iokit, "IOPSCopyPowerSourcesInfo")
		reg(&iopsCopyPowerSourcesList, iokit, "IOPSCopyPowerSourcesList")
		reg(&iopsGetPowerSourceDescription, iokit, "IOPSGetPowerSourceDescription")
		reg(&iopsNotificationCreateRunLoopSource, iokit, "IOPSNotificationCreateRunLoopSource")
		kIOPSCurrentCapacityKey = uintptr(Global(batteryIOKitPath, "kIOPSCurrentCapacityKey"))
		kIOPSMaxCapacityKey = uintptr(Global(batteryIOKitPath, "kIOPSMaxCapacityKey"))
		kIOPSIsChargingKey = uintptr(Global(batteryIOKitPath, "kIOPSIsChargingKey"))
		kIOPSExternalConnectedKey = uintptr(Global(batteryIOKitPath, "kIOPSExternalConnectedKey"))
		kIOPSIsPresentKey = uintptr(Global(batteryIOKitPath, "kIOPSIsPresentKey"))
		kCFBooleanTrueBattery = uintptr(Global(batteryCoreFoundPath, "kCFBooleanTrue"))
		kCFRunLoopCommonModesBattery = uintptr(Global(batteryCoreFoundPath, "kCFRunLoopCommonModes"))
	})
}

// ProcessBattery reads the device's battery as the platform reports it.
func ProcessBattery() driver.Battery {
	switch runtime.GOOS {
	case "darwin":
		return macBattery()
	case "ios":
		return deviceBattery()
	case "watchos":
		return watchBattery()
	}
	return driver.Battery{}
}

// macBattery reads the first present power source IOKit lists.
func macBattery() driver.Battery {
	loadBattery()
	info := iopsCopyPowerSourcesInfo()
	if info == 0 {
		return driver.Battery{}
	}
	defer cfReleaseBattery(info)
	list := iopsCopyPowerSourcesList(info)
	if list == 0 {
		return driver.Battery{}
	}
	defer cfReleaseBattery(list)
	for i, n := 0, cfArrayGetCountBattery(list); i < n; i++ {
		desc := iopsGetPowerSourceDescription(info, cfArrayGetValueAtIndexBattery(list, i))
		if desc == 0 || !batteryBool(desc, kIOPSIsPresentKey) {
			continue
		}
		max := batteryNumber(desc, kIOPSMaxCapacityKey)
		if max <= 0 {
			continue
		}
		level := float32(batteryNumber(desc, kIOPSCurrentCapacityKey) / max)
		state := driver.BatteryUnplugged
		switch {
		case batteryBool(desc, kIOPSIsChargingKey):
			state = driver.BatteryCharging
		case batteryBool(desc, kIOPSExternalConnectedKey):
			state = driver.BatteryFull
		}
		return driver.Battery{Level: level, State: state}
	}
	return driver.Battery{}
}

func batteryNumber(dict, key uintptr) float64 {
	var v float64
	if key == 0 {
		return 0
	}
	if n := cfDictionaryGetValueBattery(dict, key); n != 0 {
		const float64Type = 6
		cfNumberGetValueBattery(n, float64Type, unsafe.Pointer(&v))
	}
	return v
}

func batteryBool(dict, key uintptr) bool {
	return key != 0 && kCFBooleanTrueBattery != 0 && cfDictionaryGetValueBattery(dict, key) == kCFBooleanTrueBattery
}

// deviceBattery reads UIDevice's battery, which reports a level in 0 to 1 or -1.
func deviceBattery() driver.Battery {
	device := objc.ID(Class("UIDevice")).Send(sel("currentDevice"))
	if device == 0 {
		return driver.Battery{}
	}
	device.Send(sel("setBatteryMonitoringEnabled:"), true)
	state := batteryStateOf(objc.Send[int](device, sel("batteryState")))
	if state == driver.BatteryUnknown {
		return driver.Battery{}
	}
	return driver.Battery{Level: float32(objc.Send[float64](device, sel("batteryLevel"))), State: state}
}

// watchBattery reads WKInterfaceDevice's battery on a watch.
func watchBattery() driver.Battery {
	class := Class("WKInterfaceDevice")
	if class == 0 {
		return driver.Battery{}
	}
	device := objc.ID(class).Send(sel("currentDevice"))
	if device == 0 {
		return driver.Battery{}
	}
	state := batteryStateOf(objc.Send[int](device, sel("batteryState")))
	if state == driver.BatteryUnknown {
		return driver.Battery{}
	}
	return driver.Battery{Level: float32(objc.Send[float64](device, sel("batteryLevel"))), State: state}
}

// batteryStateOf maps UIDevice's and WKInterfaceDevice's battery state.
func batteryStateOf(state int) driver.BatteryState {
	switch state {
	case 1:
		return driver.BatteryUnplugged
	case 2:
		return driver.BatteryCharging
	case 3:
		return driver.BatteryFull
	}
	return driver.BatteryUnknown
}

// ObserveBattery calls changed on the main thread when the battery changes, until the returned function stops it. watchOS and tvOS post no such change.
func ObserveBattery(changed func()) func() {
	switch runtime.GOOS {
	case "darwin":
		return observeMacBattery(changed)
	case "ios":
		device := objc.ID(Class("UIDevice")).Send(sel("currentDevice"))
		if device == 0 {
			return func() {}
		}
		device.Send(sel("setBatteryMonitoringEnabled:"), true)
		center := objc.ID(Class("NSNotificationCenter")).Send(sel("defaultCenter"))
		refresh := func(objc.ID) { changed() }
		stopLevel := Observe(center, Global(batteryUIKitPath, "UIDeviceBatteryLevelDidChangeNotification"), refresh)
		stopState := Observe(center, Global(batteryUIKitPath, "UIDeviceBatteryStateDidChangeNotification"), refresh)
		return func() {
			stopLevel()
			stopState()
		}
	}
	return func() {}
}

type batteryHandler struct {
	fn     func()
	active bool
}

var (
	batteryHandlersMu sync.Mutex
	batteryHandlers   []*batteryHandler
	batterySourceOnce sync.Once
	batterySource     uintptr
	batteryCallback   = purego.NewCallback(func(uintptr) {
		batteryHandlersMu.Lock()
		handlers := make([]func(), 0, len(batteryHandlers))
		for _, h := range batteryHandlers {
			if h.active {
				handlers = append(handlers, h.fn)
			}
		}
		batteryHandlersMu.Unlock()
		for _, fn := range handlers {
			fn()
		}
	})
)

// observeMacBattery follows IOKit's power source changes on the main run loop.
func observeMacBattery(changed func()) func() {
	loadBattery()
	handler := &batteryHandler{fn: changed, active: true}
	batteryHandlersMu.Lock()
	batteryHandlers = append(batteryHandlers, handler)
	batteryHandlersMu.Unlock()
	batterySourceOnce.Do(func() {
		batterySource = iopsNotificationCreateRunLoopSource(batteryCallback, 0)
		if batterySource != 0 && kCFRunLoopCommonModesBattery != 0 {
			cfRunLoopAddSourceBattery(cfRunLoopGetMainBattery(), batterySource, kCFRunLoopCommonModesBattery)
		}
	})
	return func() {
		batteryHandlersMu.Lock()
		handler.active = false
		batteryHandlersMu.Unlock()
	}
}
