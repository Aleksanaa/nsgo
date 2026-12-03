package nsgotest

import "github.com/nsgo-dev/nsgo/internal/platform/perfhud"

// ProcessMemory returns the process's physical memory in bytes, as the
// platform's own tools show it: the physical footprint (phys_footprint) on
// macOS, iOS, tvOS and watchOS, the resident set on Linux and Android, and the
// working set on Windows. It reports false where the platform cannot say, such
// as on the web.
func ProcessMemory() (uint64, bool) { return perfhud.ProcessMemory() }
