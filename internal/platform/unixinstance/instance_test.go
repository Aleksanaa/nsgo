//go:build (linux && !android) || (darwin && !ios)

package unixinstance

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestHandsOffFilesAndLinks(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", privateTempDir(t))
	first, already := Claim("dev.nsgo.instance-test", "", engine.Launch{})
	if already || first == nil {
		t.Fatalf("first claim = (%v, %v), want owner", first, already)
	}
	defer first.Close()

	got := make(chan engine.Launch, 1)
	want := engine.Launch{Files: []string{"/tmp/example.txt"}, Links: []string{"umapp://connect?endpoint=https%3A%2F%2Fx&key=1"}}
	second, already := Claim("dev.nsgo.instance-test", "", want)
	if !already || second != nil {
		t.Fatalf("second claim = (%v, %v), want handoff", second, already)
	}
	first.SetDelivery(func(l engine.Launch) { got <- l })

	select {
	case l := <-got:
		if !slices.Equal(l.Files, want.Files) || !slices.Equal(l.Links, want.Links) {
			t.Fatalf("handoff = %+v, want %+v", l, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for handoff")
	}
}

func TestKeySeparatesOwners(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", privateTempDir(t))
	const id = "dev.nsgo.instance-key-test"
	owners := map[string]chan []string{}
	for _, key := range []string{"", "one", "two"} {
		owner, already := Claim(id, key, engine.Launch{})
		if already || owner == nil {
			t.Fatalf("key %q claim = (%v, %v), want an independent owner", key, owner, already)
		}
		t.Cleanup(owner.Close)
		got := make(chan []string, 1)
		owners[key] = got
		owner.SetDelivery(func(l engine.Launch) { got <- l.Files })
	}
	for key, got := range owners {
		other, already := Claim(id, key, engine.Launch{Files: []string{"/tmp/" + key + ".txt"}})
		if !already || other != nil {
			other.Close()
			t.Fatalf("same key %q claim = (%v, %v), want handoff", key, other, already)
		}
		select {
		case paths := <-got:
			if len(paths) != 1 || paths[0] != "/tmp/"+key+".txt" {
				t.Fatalf("key %q received %v", key, paths)
			}
		case <-time.After(time.Second):
			t.Fatalf("key %q did not receive its files", key)
		}
	}
}

func TestDefaultPathStaysCompatible(t *testing.T) {
	dir := privateTempDir(t)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	const id = "dev.nsgo.compatible-instance"
	digest := sha256.Sum256([]byte(id))
	want := filepath.Join(dir, fmt.Sprintf("nsgo-%x.sock", digest[:12]))
	if got, err := Path(id, ""); err != nil || got != want {
		t.Fatalf("default path = %q, %v; want legacy path %q", got, err, want)
	}
}

func TestReplacesStaleSocket(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", privateTempDir(t))
	path, err := Path("dev.nsgo.stale-test", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	first, already := Claim("dev.nsgo.stale-test", "", engine.Launch{})
	if already || first == nil || !first.Listening() {
		t.Fatalf("claim over a stale socket = (%v, %v), want a listening owner", first, already)
	}
	first.Close()
	second, already := Claim("dev.nsgo.stale-test", "", engine.Launch{})
	if already || second == nil {
		t.Fatalf("claim after the owner closed = (%v, %v), want owner", second, already)
	}
	second.Close()
}

func TestDarwinUsesPrivateTmpDirDirectlyAndShortensLongPath(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS TMPDIR socket path behavior")
	}
	t.Setenv("XDG_RUNTIME_DIR", "")
	tmp := privateTempDir(t)
	t.Setenv("TMPDIR", tmp)
	path, err := Path("dev.nsgo.mac-private", "")
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if filepath.Dir(path) != tmp {
		t.Fatalf("Path dir = %q, want %q directly", filepath.Dir(path), tmp)
	}

	// Simulate a long App Sandbox container tmp directory where a 24-hex suffix would exceed 99 bytes.
	padLen := max(70-len(tmp)-1, 1)
	longDir := filepath.Join(tmp, strings.Repeat("a", padLen))
	if err := os.Mkdir(longDir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TMPDIR", longDir)
	shortPath, err := Path("dev.nsgo.mac-sandbox", "")
	if err != nil {
		t.Fatalf("Path in long sandbox TMPDIR: %v", err)
	}
	if len(shortPath) >= 100 || filepath.Dir(shortPath) != longDir {
		t.Fatalf("shortPath = %q (len=%d), want < 100 bytes inside %q", shortPath, len(shortPath), longDir)
	}
}

func TestHandsOffLargePayload(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", privateTempDir(t))
	first, already := Claim("dev.nsgo.instance-large-test", "", engine.Launch{})
	if already || first == nil {
		t.Fatalf("first claim = (%v, %v), want owner", first, already)
	}
	defer first.Close()

	got := make(chan engine.Launch, 1)
	first.SetDelivery(func(l engine.Launch) { got <- l })

	files := make([]string, 0, 1200)
	for i := range 1200 {
		files = append(files, fmt.Sprintf("/tmp/用户/文档/项目资料/第%04d份文件_测试长路径名称.txt", i))
	}
	want := engine.Launch{Files: files, Links: []string{"nsgo://open/large"}}
	if raw := engine.MarshalLaunchJSON(want, ""); len(raw) <= 64<<10 || len(raw) > engine.MaxLaunchPayload {
		t.Fatalf("payload size = %d, want in (64 KiB, %d]", len(raw), engine.MaxLaunchPayload)
	}
	second, already := Claim("dev.nsgo.instance-large-test", "", want)
	if !already || second != nil {
		t.Fatalf("second claim = (%v, %v), want handoff", second, already)
	}

	select {
	case l := <-got:
		if !slices.Equal(l.Files, want.Files) || !slices.Equal(l.Links, want.Links) {
			t.Fatalf("handoff mismatch: got %d files, want %d", len(l.Files), len(want.Files))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for large handoff")
	}
}

func TestRejectsOversizedPayload(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", privateTempDir(t))
	first, already := Claim("dev.nsgo.instance-oversized-test", "", engine.Launch{})
	if already || first == nil {
		t.Fatalf("first claim = (%v, %v), want owner", first, already)
	}
	defer first.Close()

	huge := engine.Launch{Files: []string{strings.Repeat("x", engine.MaxLaunchPayload)}}
	if err := sendInstance(first.Path(), huge); err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("sendInstance(oversized) = %v, want limit error", err)
	}

	// Verify receiver also rejects and logs an oversized raw payload sent directly to the socket.
	var logged lockedBuffer
	prevLog := log.Writer()
	log.SetOutput(&logged)
	defer log.SetOutput(prevLog)

	fd, err := openUnixSocket()
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Connect(fd, &syscall.SockaddrUnix{Name: first.Path()}); err != nil {
		_ = syscall.Close(fd)
		t.Fatal(err)
	}
	_ = writeAllFD(fd, bytes.Repeat([]byte("a"), engine.MaxLaunchPayload+64))
	_ = syscall.Close(fd)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(logged.String(), "exceeds limit") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("receiver log = %q, want oversized rejection message", logged.String())
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func privateTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "nsgo")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}
