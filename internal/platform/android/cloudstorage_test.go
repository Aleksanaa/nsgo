//go:build android || nsgoandroidhost

package android

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestCloudStorageUnavailableReply keeps the reply Go makes up for a runtime without extended messages in the shape package cloud waits for: a "reply" to the command's ID with the "unavailable" error, which CloudStorage.java's replyError writes too.
func TestCloudStorageUnavailableReply(t *testing.T) {
	var r struct {
		Type  string `json:"type"`
		ID    uint64 `json:"id"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(cloudStorageUnavailable([]byte(`{"op":"get","id":7,"key":"k"}`)), &r); err != nil {
		t.Fatal(err)
	}
	if r.Type != "reply" || r.ID != 7 || r.Error != "unavailable" {
		t.Fatalf("reply %+v, want an unavailable reply to 7", r)
	}
	java, err := os.ReadFile("java/dev/oneo/nsgo/CloudStorage.java")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(java), `r.put("type", "reply");`) {
		t.Fatal(`CloudStorage.java no longer replies with type "reply"`)
	}
	view, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	// The environment's second capability byte carries the probed sign-in in the bit readEnvironment reads as CloudStorage.
	if !strings.Contains(string(view), "(CloudStorage.signedIn ? 128 : 0)") {
		t.Fatal("NsgoView does not carry Play Games' sign-in in bit 128 of the second capability byte")
	}
}

func TestCloudStorageServeDisconnectsBridgeOnPipeClose(t *testing.T) {
	var disconnected atomic.Bool
	driver.OnCloudStorageDisconnect(func() { disconnected.Store(true) })
	t.Cleanup(func() {
		driver.OnCloudStorageDisconnect(nil)
		driver.ConnectCloudStorage(nil)
	})
	driver.ConnectCloudStorage(func([]byte) {})

	s := &surface{
		in:      bytes.NewReader(nil),
		out:     folderTestPipe{write: func([]byte) (int, error) { return 0, io.ErrClosedPipe }},
		started: make(chan struct{}),
		textRPC: newTextRPC(func([]byte, time.Time) error { return io.ErrClosedPipe }),
	}
	s.serve(nil, Options{}, nil)

	if !disconnected.Load() {
		t.Fatal("surface.serve did not disconnect cloud storage bridge when runtime pipe closed")
	}
	if driver.CloudStorageConnected() {
		t.Fatal("driver.CloudStorageConnected() stayed true after pipe close")
	}
}
