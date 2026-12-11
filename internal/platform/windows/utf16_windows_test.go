//go:build windows

package windows

import (
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestAlertTextHandlesNUL(t *testing.T) {
	for _, tc := range []struct {
		name string
		text string
	}{
		{name: "middle_nul", text: "Cannot open\x00binary.dat"},
		{name: "leading_nul", text: "\x00error"},
		{name: "trailing_nul", text: "OK\x00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			layout, _ := alertText(tc.text, driver.Font{Size: 14}, 320, false)
			layout.release()
		})
	}
}

func TestTrayDataHandlesNUL(t *testing.T) {
	w := &window{hwnd: 0x1234}
	for _, tc := range []struct {
		name    string
		tooltip string
		want    string
	}{
		{name: "middle_nul", tooltip: "Status\x00hidden", want: "Status"},
		{name: "leading_nul", tooltip: "\x00hidden", want: ""},
		{name: "trailing_nul", tooltip: "Ready\x00", want: "Ready"},
		{name: "long_with_nul", tooltip: strings.Repeat("a", 200) + "\x00tail", want: strings.Repeat("a", 127)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := w.trayData(driver.TrayConfig{ID: 7, Tooltip: tc.tooltip}, 0)
			if d.Tip[len(d.Tip)-1] != 0 {
				t.Fatalf("tray Tip is not NUL-terminated at last slot")
			}
			if got := syscall.UTF16ToString(d.Tip[:]); got != tc.want {
				t.Fatalf("trayData(%q).Tip = %q, want %q", tc.tooltip, got, tc.want)
			}
		})
	}
}

func TestDialogFiltersHandleNUL(t *testing.T) {
	raw := openDialogFilter("Images\x00Hidden", []string{"png\x00exe", "\x00bad", "jpg"})
	if len(raw) < 3 || raw[len(raw)-1] != 0 || raw[len(raw)-2] != 0 {
		t.Fatalf("openDialogFilter not double-NUL terminated: %v", raw)
	}
	sep := slices.Index(raw, 0)
	if got := syscall.UTF16ToString(raw[:sep]); got != "Images" {
		t.Fatalf("filter label = %q, want %q", got, "Images")
	}
	if got := syscall.UTF16ToString(raw[sep+1 : len(raw)-1]); got != "*.png;*.jpg" {
		t.Fatalf("filter pattern = %q, want %q", got, "*.png;*.jpg")
	}

	name, pattern := fileFilter(driver.FilesRequest{
		TypesName: "Docs\x00Hidden",
		Types:     []string{".txt\x00exe", ".\x00", ".md"},
	})
	if name != "Docs" || pattern != "*.txt;*.md" {
		t.Fatalf("fileFilter = (%q, %q), want (%q, %q)", name, pattern, "Docs", "*.txt;*.md")
	}
}
