package microphone

import (
	"slices"
	"sync"
)

// Device is an input the system records from, such as the built-in microphone, a headset or a USB interface.
type Device struct {
	// ID names the device to RecordOptions.Device and CaptureFrom. On macOS it is Core Audio's UID, which stays the same across connections and restarts.
	ID string
	// Name is the device's name as the system shows it, such as "MacBook Pro Microphone".
	Name string
	// Default says the system records from this device when none is named.
	Default bool
}

// Devices lists the inputs the app can record from, the system's default among them, in the system's order. It lists them on macOS, and the fake's while nsgotest's fake microphone is connected; elsewhere it lists none, so only the default input records there. Listing needs no permission. The fake's inputs are for RecordWAV, which the fake records; CaptureFrom, which it does not stand in for, always checks the ID against the system's inputs and records from them, so an ID only the fake lists fails there with ErrNoDevice.
func Devices() []Device {
	if reachable() {
		return recorderDevices()
	}
	return systemDevices()
}

// hasDevice says the system lists an input with id.
func hasDevice(id string) bool {
	return slices.ContainsFunc(systemDevices(), func(d Device) bool { return d.ID == id })
}

var deviceWatchers struct {
	once sync.Once
	mu   sync.Mutex
	next uint64
	wake map[uint64]chan struct{}
}

// WatchDevices calls onChange, on a goroutine of microphone's, never an engine's, whenever an input connects or disconnects or the system's default input changes, until stop is called; an app that updates its views from it hops with Scope.Post, reads Devices again, and hands stop to Scope.Cleanup. Changes that come while onChange runs call it once more after. It hears changes on macOS and from nsgotest's fake microphone, only the fake's while it is connected; elsewhere onChange never runs.
func WatchDevices(onChange func()) (stop func()) {
	deviceWatchers.once.Do(watchSystemDevices)
	if reachable() {
		listen()
	}
	wake := make(chan struct{}, 1)
	done := make(chan struct{})
	deviceWatchers.mu.Lock()
	if deviceWatchers.wake == nil {
		deviceWatchers.wake = map[uint64]chan struct{}{}
	}
	deviceWatchers.next++
	id := deviceWatchers.next
	deviceWatchers.wake[id] = wake
	deviceWatchers.mu.Unlock()
	go func() {
		for {
			select {
			case <-wake:
			case <-done:
				return
			}
			select {
			case <-done:
				return
			default:
				onChange()
			}
		}
	}()
	return sync.OnceFunc(func() {
		deviceWatchers.mu.Lock()
		delete(deviceWatchers.wake, id)
		deviceWatchers.mu.Unlock()
		close(done)
	})
}

// devicesChanged wakes every watcher, without waiting on any.
func devicesChanged() {
	deviceWatchers.mu.Lock()
	defer deviceWatchers.mu.Unlock()
	for _, wake := range deviceWatchers.wake {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
}
