package cloud

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func setupAndroidCloudBridge(t *testing.T, send func([]byte)) {
	t.Helper()
	listenAndroidCloud()
	driver.ConnectCloudStorage(send)
	driver.ReportCloudStorage([]byte(`{"type":"state","available":true}`))
	t.Cleanup(func() {
		driver.ConnectCloudStorage(nil)
	})
}

func TestAndroidBridgeTimeout(t *testing.T) {
	origTimeout := androidCloudTimeout
	androidCloudTimeout = 40 * time.Millisecond
	t.Cleanup(func() { androidCloudTimeout = origTimeout })

	sentID := make(chan uint64, 1)
	setupAndroidCloudBridge(t, func(msg []byte) {
		var cmd androidCommand
		if err := json.Unmarshal(msg, &cmd); err == nil {
			sentID <- cmd.ID
		}
	})

	start := time.Now()
	_, err := androidReadFile("save.bin")
	elapsed := time.Since(start)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("androidReadFile timeout err = %v, want ErrUnavailable", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("androidReadFile took %v, expected bounded timeout near %v", elapsed, androidCloudTimeout)
	}

	androidCloud.mu.Lock()
	pendingCount := len(androidCloud.pending)
	androidCloud.mu.Unlock()
	if pendingCount != 0 {
		t.Fatalf("pending map still has %d entries after timeout", pendingCount)
	}

	// A late reply arriving after timeout must be dropped cleanly without blocking.
	id := <-sentID
	late, _ := json.Marshal(androidReport{
		Type: "reply",
		ID:   id,
		Data: base64.StdEncoding.EncodeToString([]byte("late")),
	})
	driver.ReportCloudStorage(late)
}

func TestAndroidBridgeDisconnectFailsPendingCalls(t *testing.T) {
	origTimeout := androidCloudTimeout
	androidCloudTimeout = 10 * time.Second
	t.Cleanup(func() { androidCloudTimeout = origTimeout })

	sent := make(chan androidCommand, 8)
	setupAndroidCloudBridge(t, func(msg []byte) {
		var cmd androidCommand
		if err := json.Unmarshal(msg, &cmd); err == nil {
			sent <- cmd
		}
	})

	const callers = 3
	errs := make(chan error, callers)
	go func() { _, err := androidGet("k1"); errs <- err }()
	go func() { errs <- androidWriteFile("f1", []byte("abc")) }()
	go func() { errs <- androidDeleteFile("f2") }()

	// Wait until all 3 commands have been handed to the bridge.
	for i := range callers {
		select {
		case <-sent:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for command %d/%d", i+1, callers)
		}
	}

	// Disconnect the bridge; all pending calls must fail immediately.
	driver.ConnectCloudStorage(nil)

	for i := range callers {
		select {
		case err := <-errs:
			if !errors.Is(err, ErrUnavailable) {
				t.Errorf("caller %d err = %v, want ErrUnavailable", i, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("caller %d stayed blocked after disconnect", i)
		}
	}

	androidCloud.mu.Lock()
	pendingCount := len(androidCloud.pending)
	avail := androidCloud.available
	androidCloud.mu.Unlock()
	if pendingCount != 0 {
		t.Fatalf("pending map still has %d entries after disconnect", pendingCount)
	}
	if avail {
		t.Fatal("available stayed true after disconnect")
	}

	// Subsequent calls fail immediately without waiting for timeout.
	start := time.Now()
	if err := androidSet("k2", []byte("v")); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("post-disconnect androidSet = %v, want ErrUnavailable", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("post-disconnect call waited instead of failing immediately")
	}
}

func TestAndroidBridgeErrorMappingAndConflict(t *testing.T) {
	var mu sync.Mutex
	var resolved []byte
	setupAndroidCloudBridge(t, func(msg []byte) {
		var cmd androidCommand
		if err := json.Unmarshal(msg, &cmd); err != nil {
			t.Errorf("unmarshal cmd: %v", err)
			return
		}
		var rep androidReport
		rep.Type = "reply"
		rep.ID = cmd.ID
		switch cmd.Op {
		case "read_file":
			switch cmd.Name {
			case "missing":
				rep.Error = "not_found"
			case "offline":
				rep.Error = "unavailable"
				rep.Detail = "status 7: network error"
			case "broken":
				rep.Error = "failed"
				rep.Detail = "status 8: internal error"
			case "conflicted":
				conflictEvt, _ := json.Marshal(androidReport{
					Type:         "conflict",
					ConflictID:   "c-42",
					Name:         "conflicted",
					Local:        base64.StdEncoding.EncodeToString([]byte("local-data")),
					Remote:       base64.StdEncoding.EncodeToString([]byte("remote-data")),
					LocalTimeMs:  1000,
					RemoteTimeMs: 2000,
				})
				go driver.ReportCloudStorage(conflictEvt)
				rep.Error = "conflict"
				rep.Name = "conflicted"
				rep.Local = base64.StdEncoding.EncodeToString([]byte("local-data"))
				rep.Remote = base64.StdEncoding.EncodeToString([]byte("remote-data"))
				rep.LocalTimeMs = 1000
				rep.RemoteTimeMs = 2000
			}
		case "resolve":
			b, _ := base64.StdEncoding.DecodeString(cmd.Data)
			mu.Lock()
			resolved = b
			mu.Unlock()
		}
		raw, _ := json.Marshal(rep)
		go driver.ReportCloudStorage(raw)
	})

	if _, err := androidReadFile("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing = %v, want ErrNotFound", err)
	}
	if _, err := androidReadFile("offline"); !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), "status 7") {
		t.Fatalf("offline = %v, want wrapped ErrUnavailable with status 7", err)
	}
	if _, err := androidReadFile("broken"); err == nil || errors.Is(err, ErrNotFound) || errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "status 8") {
		t.Fatalf("broken = %v, want non-not-found error with status 8", err)
	}

	gotConflict := make(chan Conflict, 1)
	stop := androidOnConflict(func(c Conflict) {
		gotConflict <- c
	})
	defer stop()

	_, err := androidReadFile("conflicted")
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("conflicted = %v, want ErrConflict", err)
	}
	var ce *ConflictError
	if !errors.As(err, &ce) || ce.Key != "conflicted" || string(ce.Local) != "local-data" || string(ce.Remote) != "remote-data" {
		t.Fatalf("ConflictError = %+v", ce)
	}

	select {
	case c := <-gotConflict:
		if c.Name != "conflicted" || string(c.Local) != "local-data" || string(c.Remote) != "remote-data" {
			t.Fatalf("OnConflict payload = %+v", c)
		}
		if err := c.Resolve([]byte("merged")); err != nil {
			t.Fatalf("Resolve: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("OnConflict callback did not fire")
	}

	mu.Lock()
	gotResolved := string(resolved)
	mu.Unlock()
	if gotResolved != "merged" {
		t.Fatalf("resolved bytes = %q, want %q", gotResolved, "merged")
	}
}
