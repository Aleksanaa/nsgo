//go:build windows

package windows

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/engine"
)

// deliveryWait bounds how long a handoff may take. The owner's goroutine reads the message as soon as it is in the pipe, so this is far longer than delivery needs on a loaded runner, yet a lost message still fails the test in seconds rather than at the binary's timeout.
const deliveryWait = 30 * time.Second

// TestInstanceHandsOffByKey keeps the default instance and two keyed ones running together; a later launch must send its files and links to the owner of its own key, even while the other owners run.
func TestInstanceHandsOffByKey(t *testing.T) {
	id := "dev.nsgo.instance-test-" + t.TempDir()
	owners := map[string]chan []string{}
	for _, key := range []string{"", "one", "two"} {
		owner, already := claimInstance(id, key, launch{})
		if already || owner == nil {
			t.Fatalf("key %q claim = (%v, %v), want an independent owner", key, owner, already)
		}
		t.Cleanup(owner.close)
		got := make(chan []string, 1)
		owners[key] = got
		owner.setDelivery(func(l launch) { got <- append(l.Files, l.Links...) })
	}
	for key, got := range owners {
		path, link := `C:\Documents\`+key+".txt", "umapp://open/"+key
		other, already := claimInstance(id, key, launch{Files: []string{path}, Links: []string{link}})
		if !already || other != nil {
			other.close()
			t.Fatalf("same key %q claim = (%v, %v), want handoff", key, other, already)
		}
		select {
		case paths := <-got:
			if len(paths) != 2 || paths[0] != path || paths[1] != link {
				t.Fatalf("key %q received %v; want %q and %q", key, paths, path, link)
			}
		case <-time.After(deliveryWait):
			t.Fatalf("key %q did not receive its files within %v", key, deliveryWait)
		}
	}
}

// TestInstanceReceivesAClosedSender sends a launch that connects, writes and closes before the owner calls ConnectNamedPipe, which then fails with ERROR_NO_DATA; the message must still be read rather than dropped.
func TestInstanceReceivesAClosedSender(t *testing.T) {
	_, name := instanceNames("dev.nsgo.instance-test-"+t.TempDir(), "closed")
	pipe, err := createInstancePipe(name)
	if pipe == instanceInvalidHandle {
		t.Fatalf("create pipe: %v", err)
	}
	defer closeHandle.Call(pipe)
	path, link := `C:\Documents\closed.txt`, "umapp://open/closed"
	if err := sendInstance(name, launch{Files: []string{path}, Links: []string{link}, Task: "Open"}); err != nil {
		t.Fatalf("sendInstance failed: %v", err)
	}
	got, ok := receiveInstance(pipe)
	if !ok {
		t.Fatal("receiveInstance dropped the message of a sender that had already closed")
	}
	if len(got.Files) != 1 || got.Files[0] != path || len(got.Links) != 1 || got.Links[0] != link || got.Task != "Open" {
		t.Fatalf("received %+v; want %q, %q and task Open", got, path, link)
	}
}

// TestInstanceHandsOffLargeLaunch verifies a second launch whose JSON exceeds the pipe's 64 KiB buffer (for example many long CJK paths) is delivered intact.
func TestInstanceHandsOffLargeLaunch(t *testing.T) {
	id := "dev.nsgo.instance-large-" + t.TempDir()
	owner, already := claimInstance(id, "", launch{})
	if already || owner == nil {
		t.Fatalf("first claim = (%v, %v), want owner", owner, already)
	}
	defer owner.close()

	got := make(chan launch, 1)
	owner.setDelivery(func(l launch) { got <- l })

	files := make([]string, 0, 1200)
	for i := range 1200 {
		files = append(files, fmt.Sprintf(`C:\用户\文档\项目资料\第%04d份文件_测试长路径名称.txt`, i))
	}
	want := launch{
		Launch: engine.Launch{
			Files: files,
			Links: []string{"nsgo://open/中文链接"},
		},
		Task: "Open Batch",
	}
	if raw := engine.MarshalLaunchJSON(want.Launch, want.Task); len(raw) <= 64<<10 || len(raw) > engine.MaxLaunchPayload {
		t.Fatalf("test payload size = %d bytes, want in (64 KiB, %d]", len(raw), engine.MaxLaunchPayload)
	}

	other, already := claimInstance(id, "", want)
	if !already || other != nil {
		other.close()
		t.Fatalf("second claim = (%v, %v), want handoff", other, already)
	}

	select {
	case received := <-got:
		if !slices.Equal(received.Files, want.Files) || !slices.Equal(received.Links, want.Links) || received.Task != want.Task {
			t.Fatalf("received mismatch: files=%d (want %d) links=%v task=%q",
				len(received.Files), len(want.Files), received.Links, received.Task)
		}
	case <-time.After(deliveryWait):
		t.Fatalf("owner did not receive large launch within %v", deliveryWait)
	}
}

// TestInstanceRejectsOversizedLaunch verifies payloads over engine.MaxLaunchPayload are rejected with a clear error on the sender and a logged reason on the receiver.
func TestInstanceRejectsOversizedLaunch(t *testing.T) {
	_, name := instanceNames("dev.nsgo.instance-oversized-"+t.TempDir(), "cap")
	huge := launch{Launch: engine.Launch{Files: []string{strings.Repeat("x", engine.MaxLaunchPayload)}}}
	if err := sendInstance(name, huge); !errors.Is(err, errInstancePayloadTooLarge) {
		t.Fatalf("sendInstance(oversized) = %v, want errInstancePayloadTooLarge", err)
	}

	pipe, err := createInstancePipe(name)
	if pipe == instanceInvalidHandle {
		t.Fatalf("create pipe: %v", err)
	}
	defer closeHandle.Call(pipe)

	var logged bytes.Buffer
	prevLog := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(prevLog)

	raw := bytes.Repeat([]byte("a"), engine.MaxLaunchPayload+16)
	done := make(chan struct{})
	go func() {
		defer close(done)
		h, _, _ := createFileW.Call(uintptr(unsafe.Pointer(name)), instanceGenericWrite, 0, 0, instanceOpenExisting, 0, 0)
		if h == instanceInvalidHandle {
			return
		}
		var written uint32
		writeFile.Call(h, uintptr(unsafe.Pointer(&raw[0])), uintptr(len(raw)), uintptr(unsafe.Pointer(&written)), 0)
		closeHandle.Call(h)
	}()

	if _, ok := receiveInstance(pipe); ok {
		t.Fatal("receiveInstance accepted a payload exceeding engine.MaxLaunchPayload")
	}
	<-done
	if !strings.Contains(logged.String(), errInstancePayloadTooLarge.Error()) {
		t.Fatalf("receiveInstance log = %q, want reason containing %q", logged.String(), errInstancePayloadTooLarge.Error())
	}
}
