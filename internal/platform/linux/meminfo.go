package linux

import (
	"strconv"
	"strings"
)

// parseMemInfoGB parses MemTotal from Linux /proc/meminfo and returns physical RAM in GiB, or 0 when absent.
func parseMemInfoGB(data string) float32 {
	for line := range strings.Lines(data) {
		rest, ok := strings.CutPrefix(line, "MemTotal:")
		if !ok {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			return 0
		}
		kb, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil || kb == 0 {
			return 0
		}
		return float32(float64(kb) / (1024 * 1024))
	}
	return 0
}
