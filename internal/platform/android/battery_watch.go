//go:build android

package android

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

// watchBattery calls changed when the battery's power supply files change, until stop runs. A device whose kernel sends no change event reports its battery with the next environment instead.
func watchBattery(changed func()) func() {
	dir := batteryDir()
	if dir == "" {
		return func() {}
	}
	fd, err := syscall.InotifyInit1(syscall.IN_CLOEXEC)
	if err != nil {
		return func() {}
	}
	if _, err := syscall.InotifyAddWatch(fd, dir, syscall.IN_MODIFY|syscall.IN_ATTRIB|syscall.IN_CREATE); err != nil {
		syscall.Close(fd)
		return func() {}
	}
	stop := make(chan struct{})
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := syscall.Read(fd, buf)
			if err != nil {
				return
			}
			if n > 0 {
				select {
				case <-stop:
					return
				default:
					changed()
				}
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(stop)
			syscall.Close(fd)
		})
	}
}

// batteryDir returns the directory of the device's first battery, or "".
func batteryDir() string {
	entries, err := os.ReadDir(powerSupplyRoot)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		dir := filepath.Join(powerSupplyRoot, entry.Name())
		kind, err := os.ReadFile(filepath.Join(dir, "type"))
		if err != nil || strings.TrimSpace(string(kind)) != "Battery" {
			continue
		}
		return dir
	}
	return ""
}
