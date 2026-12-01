//go:build darwin && !ios

package microphone

import (
	"bytes"
	"fmt"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/platform/privacy"
)

// enterSession does nothing on macOS, whose recordings need no session
// and end only when stopped.
func enterSession(func(bool)) (leave func(), err error) { return func() {}, nil }

// checkUsageDescription stands in front of the permission prompt: macOS asks on behalf of the responsible process, which an app started from another app is not, and aborts this one when that process declares no usage description. Where the system cannot name that process, it lets the prompt go ahead.
func checkUsageDescription() error {
	if executable, ok := privacy.ResponsibleExecutable(); ok && !privacy.DeclaresUsage("NSMicrophoneUsageDescription") {
		return fmt.Errorf("%w: %s", ErrNoUsageDescription, executable)
	}
	return nil
}

const (
	kAudioObjectSystemObject                 = 1
	kAudioHardwarePropertyDevices            = 0x64657623 // 'dev#'
	kAudioHardwarePropertyDefaultInputDevice = 0x64496E20 // 'dIn '
	kAudioObjectPropertyScopeGlobal          = 0x676C6F62 // 'glob'
	kAudioDevicePropertyScopeInput           = 0x696E7074 // 'inpt'
	kAudioDevicePropertyStreams              = 0x73746D23 // 'stm#'
	kAudioDevicePropertyDeviceUID            = 0x75696420 // 'uid '
	kAudioObjectPropertyName                 = 0x6C6E616D // 'lnam'
	kAudioQueuePropertyCurrentDevice         = 0x61716364 // 'aqcd'
	kCFStringEncodingUTF8                    = 0x08000100
)

// propertyAddress is AudioObjectPropertyAddress.
type propertyAddress struct {
	_        structs.HostLayout
	selector uint32
	scope    uint32
	element  uint32
}

// coreAudio is the HAL, which lists the inputs and tells when they change, and the CoreFoundation strings its UIDs and names are.
var coreAudio struct {
	once         sync.Once
	err          error
	size         func(object uint32, address *propertyAddress, qualifierSize uint32, qualifier unsafe.Pointer, size *uint32) int32
	get          func(object uint32, address *propertyAddress, qualifierSize uint32, qualifier unsafe.Pointer, size *uint32, data unsafe.Pointer) int32
	addListener  func(object uint32, address *propertyAddress, listener, client uintptr) int32
	setQueue     func(queue uintptr, property uint32, data unsafe.Pointer, size uint32) int32
	newString    func(allocator uintptr, text *byte, encoding uint32) uintptr
	stringLength func(text uintptr) int
	stringMax    func(length int, encoding uint32) int
	copyString   func(text uintptr, buffer *byte, size int, encoding uint32) bool
	release      func(object uintptr)
}

func loadCoreAudio() error {
	coreAudio.once.Do(func() {
		hal, err := purego.Dlopen("/System/Library/Frameworks/CoreAudio.framework/CoreAudio", purego.RTLD_NOW)
		if err != nil {
			coreAudio.err = err
			return
		}
		toolbox, err := purego.Dlopen("/System/Library/Frameworks/AudioToolbox.framework/AudioToolbox", purego.RTLD_NOW)
		if err != nil {
			coreAudio.err = err
			return
		}
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW)
		if err != nil {
			coreAudio.err = err
			return
		}
		purego.RegisterLibFunc(&coreAudio.size, hal, "AudioObjectGetPropertyDataSize")
		purego.RegisterLibFunc(&coreAudio.get, hal, "AudioObjectGetPropertyData")
		purego.RegisterLibFunc(&coreAudio.addListener, hal, "AudioObjectAddPropertyListener")
		purego.RegisterLibFunc(&coreAudio.setQueue, toolbox, "AudioQueueSetProperty")
		purego.RegisterLibFunc(&coreAudio.newString, cf, "CFStringCreateWithCString")
		purego.RegisterLibFunc(&coreAudio.stringLength, cf, "CFStringGetLength")
		purego.RegisterLibFunc(&coreAudio.stringMax, cf, "CFStringGetMaximumSizeForEncoding")
		purego.RegisterLibFunc(&coreAudio.copyString, cf, "CFStringGetCString")
		purego.RegisterLibFunc(&coreAudio.release, cf, "CFRelease")
	})
	return coreAudio.err
}

// systemDevices lists the HAL's devices that have an input stream.
func systemDevices() []Device {
	if loadCoreAudio() != nil {
		return nil
	}
	all := &propertyAddress{selector: kAudioHardwarePropertyDevices, scope: kAudioObjectPropertyScopeGlobal}
	var size uint32
	if coreAudio.size(kAudioObjectSystemObject, all, 0, nil, &size) != 0 || size == 0 {
		return nil
	}
	ids := make([]uint32, size/4)
	if coreAudio.get(kAudioObjectSystemObject, all, 0, nil, &size, unsafe.Pointer(&ids[0])) != 0 {
		return nil
	}
	ids = ids[:size/4]
	var defaultID uint32
	size = 4
	coreAudio.get(kAudioObjectSystemObject, &propertyAddress{selector: kAudioHardwarePropertyDefaultInputDevice, scope: kAudioObjectPropertyScopeGlobal}, 0, nil, &size, unsafe.Pointer(&defaultID))
	var devices []Device
	for _, id := range ids {
		var streams uint32
		if coreAudio.size(id, &propertyAddress{selector: kAudioDevicePropertyStreams, scope: kAudioDevicePropertyScopeInput}, 0, nil, &streams) != 0 || streams == 0 {
			continue
		}
		uid := deviceString(id, kAudioDevicePropertyDeviceUID)
		if uid == "" {
			continue
		}
		devices = append(devices, Device{ID: uid, Name: deviceString(id, kAudioObjectPropertyName), Default: id == defaultID})
	}
	return devices
}

// deviceString reads a device's CFString property, "" when it has none.
func deviceString(id, selector uint32) string {
	var text uintptr
	size := uint32(unsafe.Sizeof(text))
	if coreAudio.get(id, &propertyAddress{selector: selector, scope: kAudioObjectPropertyScopeGlobal}, 0, nil, &size, unsafe.Pointer(&text)) != 0 || text == 0 {
		return ""
	}
	defer coreAudio.release(text)
	buffer := make([]byte, coreAudio.stringMax(coreAudio.stringLength(text), kCFStringEncodingUTF8)+1)
	if !coreAudio.copyString(text, &buffer[0], len(buffer), kCFStringEncodingUTF8) {
		return ""
	}
	return string(buffer[:bytes.IndexByte(buffer, 0)])
}

// useDevice points an input queue that has not started at the device whose UID is uid.
func useDevice(queue uintptr, uid string) error {
	if err := loadCoreAudio(); err != nil {
		return fmt.Errorf("microphone: %w", err)
	}
	text := coreAudio.newString(0, &append([]byte(uid), 0)[0], kCFStringEncodingUTF8)
	if text == 0 {
		return ErrNoDevice
	}
	defer coreAudio.release(text)
	if status := coreAudio.setQueue(queue, kAudioQueuePropertyCurrentDevice, unsafe.Pointer(&text), uint32(unsafe.Sizeof(text))); status != 0 {
		return fmt.Errorf("%w: AudioQueueSetProperty: %d", ErrNoDevice, status)
	}
	return nil
}

// watchSystemDevices has the HAL tell devicesChanged when its devices or its default input change, unless nsgotest's fake microphone is connected, for the life of the process, as a callback is never freed.
func watchSystemDevices() {
	if loadCoreAudio() != nil {
		return
	}
	listener := purego.NewCallback(func(_, _, _, _ uintptr) uintptr {
		// While nsgotest's fake microphone is connected, Devices lists the fake's inputs, so only the fake tells watchers of a change.
		if !reachable() {
			devicesChanged()
		}
		return 0
	})
	for _, selector := range []uint32{kAudioHardwarePropertyDevices, kAudioHardwarePropertyDefaultInputDevice} {
		coreAudio.addListener(kAudioObjectSystemObject, &propertyAddress{selector: selector, scope: kAudioObjectPropertyScopeGlobal}, listener, 0)
	}
}
