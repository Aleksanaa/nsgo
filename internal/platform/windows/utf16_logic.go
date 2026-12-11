package windows

import (
	"strings"
	"unicode/utf16"
)

// truncateAtNUL returns s up to its first NUL byte, matching C-string / Win32
// truncation semantics so app-supplied strings with embedded NULs never panic
// or split double-NUL-terminated buffers.
func truncateAtNUL(s string) string {
	if i := strings.IndexByte(s, 0); i >= 0 {
		return s[:i]
	}
	return s
}

// utf16Terminated encodes s as a NUL-terminated UTF-16 slice, truncating at
// the first NUL byte so it can never panic on app-supplied text.
func utf16Terminated(s string) []uint16 {
	return append(utf16.Encode([]rune(truncateAtNUL(s))), 0)
}

// copyUTF16Terminated writes s into fixed-size UTF-16 buffer dst, truncating at
// the first NUL byte or dst's capacity while always preserving a trailing NUL
// terminator when len(dst) > 0.
func copyUTF16Terminated(dst []uint16, s string) {
	if len(dst) == 0 {
		return
	}
	u := utf16Terminated(s)
	n := min(len(u)-1, len(dst)-1)
	copy(dst[:n], u[:n])
	dst[n] = 0
}

// openDialogFilter builds a Win32 OPENFILENAMEW double-NUL-terminated filter
// buffer for label name and extensions exts. Any NUL byte inside name or an
// extension truncates that component rather than panicking or terminating the
// filter pair early; if no non-empty extensions remain, the pattern falls back
// to *.*.
func openDialogFilter(name string, exts []string) []uint16 {
	filter := utf16Terminated(name)
	var pattern []uint16
	for _, ext := range exts {
		ext = truncateAtNUL(ext)
		if ext == "" {
			continue
		}
		if len(pattern) > 0 {
			pattern = append(pattern, ';')
		}
		pattern = append(pattern, '*', '.')
		pattern = append(pattern, utf16.Encode([]rune(ext))...)
	}
	if len(pattern) == 0 {
		pattern = append(pattern, '*', '.', '*')
	}
	filter = append(filter, pattern...)
	return append(filter, 0, 0)
}
