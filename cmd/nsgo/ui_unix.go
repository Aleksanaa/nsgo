//go:build unix

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// enableVT reports that Unix terminals interpret escape sequences themselves.
func enableVT() bool { return true }

// stderrWidth returns the column width of stderr's terminal, or 0 when unavailable.
func stderrWidth() int {
	ws, err := unix.IoctlGetWinsize(int(os.Stderr.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return 0
	}
	return int(ws.Col)
}
