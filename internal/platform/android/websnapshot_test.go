//go:build android || nsgoandroidhost

package android

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWriteWebSnapshotCommand writes a WebSnapshot command's request, its count and FullPage flag, after the command's value, where WebNode.snapshot reads them. writeWebCommand is built only with the web view feature, so this test is too.
func TestWriteWebSnapshotCommand(t *testing.T) {
	snapshot := driver.MountItem{Kind: driver.ItemWebCommand, ID: 3, WebCommand: driver.WebSnapshotPage, Count: 9, Payload: &driver.WebSnapshot{FullPage: true}}
	var w writer
	writeWebCommand(&w, &snapshot)
	r := reader{w.buf}
	if c, value, count, flags := r.byte(), r.str(), r.u32(), r.byte(); c != byte(driver.WebSnapshotPage) || value != "" || count != 9 || flags != 1 || len(r.buf) != 0 {
		t.Fatalf("wrote command %d, value %q, count %d, flags %d with %d bytes left", c, value, count, flags, len(r.buf))
	}
}
