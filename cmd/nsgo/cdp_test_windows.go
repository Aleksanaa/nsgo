//go:build windows

package main

import "os"

func openFakeCDPPipes(args []string) (*os.File, *os.File) {
	hr, hw, ok := parseCDPIOPipes(args)
	if !ok {
		return nil, nil
	}
	return os.NewFile(uintptr(hr), "cdp-in"), os.NewFile(uintptr(hw), "cdp-out")
}
