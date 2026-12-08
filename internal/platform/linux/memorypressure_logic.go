package linux

import (
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const (
	psiSomeWarnPct     = 20.0
	psiFullWarnPct     = 5.0
	psiSomeCriticalPct = 60.0
	psiFullCriticalPct = 25.0
)

// parseMemoryPSI parses Linux /proc/pressure/memory contents and returns the
// corresponding MemoryPressure level when avg10 crosses warning or critical
// thresholds.
func parseMemoryPSI(content string) (driver.MemoryPressure, bool) {
	var someAvg10, fullAvg10 float64
	var seen bool
	for line := range strings.SplitSeq(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		var target *float64
		switch fields[0] {
		case "some":
			target = &someAvg10
		case "full":
			target = &fullAvg10
		default:
			continue
		}
		for _, field := range fields[1:] {
			val, ok := strings.CutPrefix(field, "avg10=")
			if !ok {
				continue
			}
			parsed, err := strconv.ParseFloat(val, 64)
			if err == nil && parsed >= 0 {
				*target = parsed
				seen = true
			}
			break
		}
	}
	if !seen {
		return 0, false
	}
	switch {
	case fullAvg10 >= psiFullCriticalPct || someAvg10 >= psiSomeCriticalPct:
		return driver.MemoryPressureCritical, true
	case someAvg10 >= psiSomeWarnPct || fullAvg10 >= psiFullWarnPct:
		return driver.MemoryPressureWarning, true
	default:
		return 0, false
	}
}

// memoryPSITracker emits an event immediately on upward pressure transitions
// and rate-limits sustained pressure to at most once per cooldown.
type memoryPSITracker struct {
	last     driver.MemoryPressure
	lastSent time.Time
	cooldown time.Duration
}

func (t *memoryPSITracker) step(level driver.MemoryPressure, now time.Time) (driver.MemoryPressure, bool) {
	if level == 0 {
		t.last = 0
		return 0, false
	}
	cooldown := t.cooldown
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	if level > t.last || t.lastSent.IsZero() || now.Sub(t.lastSent) >= cooldown {
		t.last = level
		t.lastSent = now
		return level, true
	}
	t.last = level
	return 0, false
}
