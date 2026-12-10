package windowsinstaller

import (
	"os"
	"path/filepath"
	"strings"
)

// The values desktop.SetLaunchAtLogin writes, named by the app's ID (internal/platform/windows/login.go).
const (
	loginRunKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	loginApprovedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
)

// removeLoginEntry deletes the app's login entry and Startup apps' switch for it when the entry starts the program in dir; another copy's stays. It runs before the program is deleted, whose identity also finds an entry that spells its path another way, such as with 8.3 names.
func removeLoginEntry(m Manifest, dir string) error {
	program := commandProgram(readString(loginRunKey, m.ID))
	if program == "" || !sameFile(program, filepath.Join(dir, m.Exe)) {
		return nil
	}
	if err := deleteValue(loginRunKey, m.ID); err != nil {
		return err
	}
	return deleteValue(loginApprovedKey, m.ID)
}

// commandProgram is the program a command line starts: its first word, quoted or not.
func commandProgram(command string) string {
	if quoted, ok := strings.CutPrefix(command, `"`); ok {
		program, _, _ := strings.Cut(quoted, `"`)
		return program
	}
	if i := strings.IndexAny(command, " \t"); i >= 0 {
		return command[:i]
	}
	return command
}

func sameFile(a, b string) bool {
	if strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) {
		return true
	}
	x, xerr := os.Stat(a)
	y, yerr := os.Stat(b)
	return xerr == nil && yerr == nil && os.SameFile(x, y)
}
