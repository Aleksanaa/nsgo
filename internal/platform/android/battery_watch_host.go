//go:build nsgoandroidhost && !android

package android

// watchBattery reports nothing on a host, where no device battery changes.
func watchBattery(func()) func() { return func() {} }
