//go:build !windows

package main

import "os"

func openFakeCDPPipes(_ []string) (*os.File, *os.File) {
	return os.NewFile(3, "cdp-in"), os.NewFile(4, "cdp-out")
}
