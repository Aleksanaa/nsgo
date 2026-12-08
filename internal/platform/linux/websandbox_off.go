//go:build linux && !android && nsgo_nowebview

package linux

const webKitUserNSRestriction = "/proc/sys/kernel/apparmor_restrict_unprivileged_userns"

func checkWebKitSandbox(string, string) error { return nil }
