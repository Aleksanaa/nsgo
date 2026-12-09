//go:build windows

package main

import (
	"syscall"

	"golang.org/x/sys/windows"
)

// enableVT asks the Windows console to interpret ANSI escape sequences and
// reports whether stderr supports them: without VT mode, colors and in-place
// progress updates would print raw escape codes.
func enableVT() bool {
	h := windows.Handle(syscall.Stderr)
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return false
	}
	if mode&windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING != 0 {
		return true
	}
	return windows.SetConsoleMode(h, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}

// stderrWidth returns the visible column width of the Windows console attached
// to stderr, or 0 when unavailable.
func stderrWidth() int {
	var info windows.ConsoleScreenBufferInfo
	if err := windows.GetConsoleScreenBufferInfo(windows.Handle(syscall.Stderr), &info); err != nil {
		return 0
	}
	if w := int(info.Window.Right - info.Window.Left + 1); w > 0 {
		return w
	}
	return 0
}
