//go:build nsgo_release && !nsgodev && !nsgoautomation && !nsgotest

package gpu

const logUnhandledRefusals = false

func logRefusal(string) {}
