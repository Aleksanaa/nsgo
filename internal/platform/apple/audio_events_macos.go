//go:build darwin && !ios

package apple

import (
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

type macAudioRouteWatcher struct {
	audio *Audio
	mu    sync.Mutex
	prev  uint32
}

var (
	macRouteNextID atomic.Uintptr
	macRoutes      sync.Map // uintptr -> *macAudioRouteWatcher
	macRouteOnce   sync.Once
	macRouteFuncs  struct {
		add    func(uint32, *pcmHardwareProperty, uintptr, uintptr) int32
		remove func(uint32, *pcmHardwareProperty, uintptr, uintptr) int32
		get    func(uint32, *pcmHardwareProperty, uint32, unsafe.Pointer, *uint32, unsafe.Pointer) int32
		cb     uintptr
	}
	macPropDeviceAlive = pcmHardwareProperty{0x6c69766e, 0x676c6f62, 0} // 'livn', 'glob', main element
)

func loadMacRouteFuncs() {
	macRouteOnce.Do(func() {
		lib := load("/System/Library/Frameworks/CoreAudio.framework/CoreAudio")
		purego.RegisterLibFunc(&macRouteFuncs.add, lib, "AudioObjectAddPropertyListener")
		purego.RegisterLibFunc(&macRouteFuncs.remove, lib, "AudioObjectRemovePropertyListener")
		purego.RegisterLibFunc(&macRouteFuncs.get, lib, "AudioObjectGetPropertyData")
		macRouteFuncs.cb = purego.NewCallback(func(_, _ uint32, _ *pcmHardwareProperty, id uintptr) int32 {
			if v, ok := macRoutes.Load(id); ok {
				v.(*macAudioRouteWatcher).changed()
			}
			return 0
		})
	})
}

func macDefaultOutputDevice() uint32 {
	const systemObject = 1
	var dev uint32
	size := uint32(unsafe.Sizeof(dev))
	if macRouteFuncs.get(systemObject, &pcmDefaultDevice, 0, nil, &size, unsafe.Pointer(&dev)) != 0 {
		return 0
	}
	return dev
}

func macAudioDeviceAlive(dev uint32) bool {
	if dev == 0 {
		return false
	}
	var alive uint32
	size := uint32(unsafe.Sizeof(alive))
	if macRouteFuncs.get(dev, &macPropDeviceAlive, 0, nil, &size, unsafe.Pointer(&alive)) != 0 {
		return false
	}
	return alive != 0
}

// classifyMacRouteChange maps a default output device transition to DeviceUnavailable (previous device gone or none available) or NewDevice.
func classifyMacRouteChange(prev, next uint32, prevAlive bool) (driver.AudioRouteChange, bool) {
	if next == prev {
		return 0, false
	}
	if next == 0 || (prev != 0 && !prevAlive) {
		return driver.AudioRouteDeviceUnavailable, true
	}
	return driver.AudioRouteNewDevice, true
}

func (w *macAudioRouteWatcher) changed() {
	next := macDefaultOutputDevice()
	w.mu.Lock()
	prev := w.prev
	w.prev = next
	w.mu.Unlock()
	prevAlive := prev != 0 && macAudioDeviceAlive(prev)
	change, ok := classifyMacRouteChange(prev, next, prevAlive)
	if !ok {
		return
	}
	OnMain(func() {
		if !w.audio.closed {
			w.audio.report(0, driver.AudioEvent{Phase: driver.AudioRouteChanged, RouteChange: change})
		}
	})
}

// watchPlatformEvents listens for CoreAudio default output device changes on macOS.
func (a *Audio) watchPlatformEvents() {
	loadMacRouteFuncs()
	const systemObject = 1
	id := macRouteNextID.Add(1)
	w := &macAudioRouteWatcher{audio: a, prev: macDefaultOutputDevice()}
	macRoutes.Store(id, w)
	if macRouteFuncs.add(systemObject, &pcmDefaultDevice, macRouteFuncs.cb, id) != 0 {
		macRoutes.Delete(id)
		return
	}
	a.stopObservers = append(a.stopObservers, func() {
		macRouteFuncs.remove(systemObject, &pcmDefaultDevice, macRouteFuncs.cb, id)
		macRoutes.Delete(id)
	})
}
