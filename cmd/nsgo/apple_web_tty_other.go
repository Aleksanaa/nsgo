//go:build !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !windows

package main

import "errors"

func readSecretFromTerminal(string) (string, error) {
	return "", errors.New("reading a hidden password from a terminal is not supported on this platform; set NSGO_APPLE_PASSWORD")
}
