//go:build darwin && !ios

package microphone

import (
	"errors"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

// TestMacDevicesListInputs checks Devices against Core Audio: every input has a UID and a name, no two share a UID, and the system's default input, when it has one, is the one Default.
func TestMacDevicesListInputs(t *testing.T) {
	devices := Devices()
	t.Logf("inputs: %+v", devices)
	seen := map[string]bool{}
	defaults := 0
	for _, d := range devices {
		if d.ID == "" || d.Name == "" || seen[d.ID] {
			t.Errorf("input %+v: want a UID of its own and a name", d)
		}
		seen[d.ID] = true
		if d.Default {
			defaults++
			if !hasDevice(d.ID) {
				t.Errorf("hasDevice(%q) = false for a listed input", d.ID)
			}
		}
	}
	if defaults > 1 {
		t.Errorf("%d inputs are the default, want at most one", defaults)
	}
	if hasDevice("nsgo-no-such-device") {
		t.Error("hasDevice found an input that does not exist")
	}
}

// TestMacCaptureRefusesUnknownDevice checks that an ID no input has fails before the permission prompt, from Capture and from RecordWAV's capture alike.
func TestMacCaptureRefusesUnknownDevice(t *testing.T) {
	if _, err := CaptureFrom("nsgo-no-such-device", 16000, func([]int16) {}); !errors.Is(err, ErrNoDevice) {
		t.Errorf("CaptureFrom = %v, want ErrNoDevice", err)
	}
	if _, err := openWAVCapture("nsgo-no-such-device", 0, 1, func([]int16) {}, func(bool) {}, nil); !errors.Is(err, ErrNoDevice) {
		t.Errorf("openWAVCapture = %v, want ErrNoDevice", err)
	}
}

// TestMacCaptureFromChosenDevice records from an input by its ID, one other than the default where there is one, and checks that samples arrive and the system's default input stays as it was. It skips where the process has no input or may not record, so it never waits on a prompt.
func TestMacCaptureFromChosenDevice(t *testing.T) {
	devices := Devices()
	if len(devices) == 0 {
		t.Skip("no input device")
	}
	if !Allowed() {
		t.Skip("this process may not record")
	}
	defaultInput := func() string {
		for _, d := range Devices() {
			if d.Default {
				return d.ID
			}
		}
		return ""
	}
	chosen := devices[0]
	for _, d := range devices {
		if !d.Default {
			chosen = d
			break
		}
	}
	before := defaultInput()
	heard := make(chan struct{}, 1)
	s, err := CaptureFrom(chosen.ID, 16000, func(samples []int16) {
		if len(samples) > 0 {
			select {
			case heard <- struct{}{}:
			default:
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	select {
	case <-heard:
	case <-time.After(10 * time.Second):
		t.Fatalf("no samples from %+v", chosen)
	}
	if after := defaultInput(); after != before {
		t.Errorf("the default input changed from %q to %q", before, after)
	}
}

// TestMacWatchDevicesHearsTheHAL adds a private aggregate device, which only this process sees and which goes with it, and checks that WatchDevices hears Core Audio's device list change as it comes and goes.
func TestMacWatchDevicesHearsTheHAL(t *testing.T) {
	changed := make(chan struct{}, 1)
	stop := WatchDevices(func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	defer stop()
	wait := func(what string) {
		t.Helper()
		select {
		case <-changed:
		case <-time.After(10 * time.Second):
			t.Fatalf("WatchDevices did not hear the aggregate device %s", what)
		}
	}
	remove := addPrivateAggregateDevice(t)
	wait("come")
	remove()
	wait("go")
}

// addPrivateAggregateDevice creates an empty aggregate device private to this process and returns what destroys it.
func addPrivateAggregateDevice(t *testing.T) (remove func()) {
	t.Helper()
	if err := loadCoreAudio(); err != nil {
		t.Skip(err)
	}
	hal, _ := purego.Dlopen("/System/Library/Frameworks/CoreAudio.framework/CoreAudio", purego.RTLD_NOW)
	cf, _ := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW)
	var (
		create      func(description uintptr, device *uint32) int32
		destroy     func(device uint32) int32
		newNumber   func(allocator uintptr, kind int, value unsafe.Pointer) uintptr
		newDict     func(allocator uintptr, keys, values *uintptr, count int, keyCallbacks, valueCallbacks uintptr) uintptr
		keyCalls, _ = purego.Dlsym(cf, "kCFTypeDictionaryKeyCallBacks")
		valCalls, _ = purego.Dlsym(cf, "kCFTypeDictionaryValueCallBacks")
	)
	purego.RegisterLibFunc(&create, hal, "AudioHardwareCreateAggregateDevice")
	purego.RegisterLibFunc(&destroy, hal, "AudioHardwareDestroyAggregateDevice")
	purego.RegisterLibFunc(&newNumber, cf, "CFNumberCreate")
	purego.RegisterLibFunc(&newDict, cf, "CFDictionaryCreate")
	text := func(s string) uintptr { return coreAudio.newString(0, &append([]byte(s), 0)[0], kCFStringEncodingUTF8) }
	one := int32(1)
	keys := []uintptr{text("uid"), text("name"), text("private")}
	values := []uintptr{text("dev.nsgo.microphone-test"), text("NSGo microphone test"), newNumber(0, 3, unsafe.Pointer(&one))} // kCFNumberSInt32Type
	description := newDict(0, &keys[0], &values[0], len(keys), keyCalls, valCalls)
	for _, v := range append(keys, values...) {
		coreAudio.release(v)
	}
	defer coreAudio.release(description)
	var device uint32
	if status := create(description, &device); status != 0 {
		t.Skipf("AudioHardwareCreateAggregateDevice: %d", status)
	}
	destroyed := false
	remove = func() {
		if !destroyed {
			destroyed = true
			destroy(device)
		}
	}
	t.Cleanup(remove)
	return remove
}
