//go:build android || nsgoandroidhost

package android

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// powerSupplyRoot lists the device's power supplies.
const powerSupplyRoot = "/sys/class/power_supply"

// readBattery reads the device's battery from its power supply files.
func readBattery() driver.Battery {
	return batteryAt(powerSupplyRoot)
}

// batteryAt reads the first battery under root.
func batteryAt(root string) driver.Battery {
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
		capacity, err := os.ReadFile(filepath.Join(dir, "capacity"))
		if err != nil {
			continue
		}
		level, err := strconv.Atoi(strings.TrimSpace(string(capacity)))
		if err != nil || level < 0 || level > 100 {
			continue
		}
		status, _ := os.ReadFile(filepath.Join(dir, "status"))
		state := batteryState(strings.TrimSpace(string(status)))
		if state == driver.BatteryUnknown {
			continue
		}
		return driver.Battery{Level: float32(level) / 100, State: state}
	}
	return driver.Battery{}
}

// batteryState maps a power supply's status to the battery state.
func batteryState(status string) driver.BatteryState {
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

// batteryChanged reports a new battery reading to the engine.
func (s *surface) batteryChanged() {
	b := readBattery()
	s.envMu.Lock()
	if s.env.OS == "" || s.env.Battery == b {
		s.envMu.Unlock()
		return
	}
	s.env.Battery = b
	env := s.env
	s.envMu.Unlock()
	if s.engine != nil {
		s.engine.SetEnvironment(env)
	}
}
