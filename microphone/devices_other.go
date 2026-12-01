//go:build !darwin || ios

package microphone

// systemDevices lists no inputs: this target records from its default input alone.
func systemDevices() []Device { return nil }

// watchSystemDevices hears nothing, as systemDevices lists nothing to change.
func watchSystemDevices() {}
