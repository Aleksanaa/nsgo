//go:build darwin || linux || windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

const browserOwnerReady = "NSGO_TEST_BROWSER_OWNER_READY"

type browserOwnerSnapshot struct {
	Profile string
	URL     string
	PIDs    []int
}

func TestBrowserStopsWhenOwnerIsKilled(t *testing.T) {
	if ready := os.Getenv(browserOwnerReady); ready != "" {
		b, err := startBrowser(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer b.close()
		raw, err := b.call("", "SystemInfo.getProcessInfo", nil)
		if err != nil {
			t.Fatal(err)
		}
		var processes struct {
			ProcessInfo []struct {
				ID   int
				Type string
			}
		}
		if err := json.Unmarshal(raw, &processes); err != nil {
			t.Fatal(err)
		}
		snapshot := browserOwnerSnapshot{Profile: b.profile, URL: b.ws.Config().Location.String()}
		browser := false
		for _, p := range processes.ProcessInfo {
			browser = browser || p.Type == "browser"
			snapshot.PIDs = append(snapshot.PIDs, p.ID)
		}
		if !browser || len(snapshot.PIDs) < 2 {
			t.Fatalf("expected a browser with helpers, got %s", raw)
		}
		data, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ready, data, 0o600); err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, os.Stdin)
		return
	}

	if _, err := findBrowser(); err != nil {
		t.Skip(err)
	}
	ready := filepath.Join(t.TempDir(), "ready.json")
	owner := startBrowserOwner(t, ready)
	var snapshot browserOwnerSnapshot
	waitForBrowserOwner(t, owner, func() bool {
		data, err := os.ReadFile(ready)
		return err == nil && json.Unmarshal(data, &snapshot) == nil
	})
	t.Cleanup(func() {
		if err := os.RemoveAll(snapshot.Profile); err != nil {
			t.Errorf("removing %s: %v", snapshot.Profile, err)
		}
	})
	if runtime.GOOS == "darwin" {
		// Crashpad self-detaches and is not reported by CDP. It inherits
		// stderr, so include holders of this browser's private log.
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "/usr/sbin/lsof", "-t", "--", filepath.Join(snapshot.Profile, "browser.log")).Output()
		if err != nil {
			t.Fatalf("finding processes using this browser's log: %v", err)
		}
		for word := range strings.FieldsSeq(string(out)) {
			pid, err := strconv.Atoi(word)
			if err != nil || pid <= 0 {
				t.Fatalf("invalid PID in log owners: %q", word)
			}
			if !slices.Contains(snapshot.PIDs, pid) {
				snapshot.PIDs = append(snapshot.PIDs, pid)
			}
		}
	}
	owner.kill(t)
	if alive := waitForBrowserExit(t.Context(), snapshot.PIDs); len(alive) != 0 {
		// Even against the old code, close only this test's browser. Its
		// endpoint came from the private profile opened by the child.
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		if config, err := websocket.NewConfig(snapshot.URL, cdpOrigin); err == nil {
			if ws, err := config.DialContext(ctx); err == nil {
				(&cdp{ws: ws}).requestClose()
				ws.Close()
			}
		}
		t.Fatalf("processes %v survived their owner for %s", alive, snapshot.Profile)
	}
}

func TestBrowserStartupStopsWhenOwnerIsKilled(t *testing.T) {
	// This stand-in starts a child but never publishes a DevTools port.
	// Kill the owner while it is still waiting, before CDP can help.
	fakeBrowser(t, `sleep 12 &
printf '%s %s\n' "$$" "$!" > "$NSGO_TEST_BROWSER_OWNER_READY"
wait
`)
	ready := filepath.Join(t.TempDir(), "ready")
	owner := startBrowserOwner(t, ready)
	pids := make([]int, 2)
	waitForBrowserOwner(t, owner, func() bool {
		data, err := os.ReadFile(ready)
		if err != nil || !strings.HasSuffix(string(data), "\n") {
			return false
		}
		_, err = fmt.Sscan(string(data), &pids[0], &pids[1])
		return err == nil
	})
	for _, pid := range pids {
		if pid <= 0 || !browserProcessRunning(pid) {
			t.Fatalf("startup process %d is not running", pid)
		}
	}
	profile, err := os.ReadFile(os.Getenv("NSGO_TEST_BROWSER_PROFILE"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(string(profile)) })
	owner.kill(t)
	if alive := waitForBrowserExit(t.Context(), pids); len(alive) != 0 {
		t.Fatalf("startup processes %v survived their owner for %s", alive, profile)
	}
}

type browserTestOwner struct {
	cmd     *exec.Cmd
	done    chan struct{}
	waitErr error
}

func startBrowserOwner(t *testing.T, ready string) *browserTestOwner {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, self, "-test.run=^TestBrowserStopsWhenOwnerIsKilled$")
	cmd.Env = append(os.Environ(), browserOwnerReady+"="+ready)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	owner := &browserTestOwner{cmd: cmd, done: make(chan struct{})}
	go func() {
		owner.waitErr = cmd.Wait()
		close(owner.done)
	}()
	t.Cleanup(func() {
		input.Close()
		<-owner.done
	})
	return owner
}

func waitForBrowserOwner(t *testing.T, owner *browserTestOwner, ready func() bool) {
	t.Helper()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for !ready() {
		select {
		case <-owner.done:
			t.Fatalf("browser owner exited before readiness: %v", owner.waitErr)
		case <-tick.C:
		}
	}
}

func (owner *browserTestOwner) kill(t *testing.T) {
	t.Helper()
	if err := owner.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-owner.done
	if _, ok := errors.AsType[*exec.ExitError](owner.waitErr); !ok {
		t.Fatalf("killed browser owner exited with %v, want a process failure", owner.waitErr)
	}
}

func waitForBrowserExit(ctx context.Context, pids []int) []int {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		var alive []int
		for _, pid := range pids {
			if browserProcessRunning(pid) {
				alive = append(alive, pid)
			}
		}
		if len(alive) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return alive
		case <-tick.C:
		}
	}
}

func browserProcessRunning(pid int) bool {
	if runtime.GOOS == "linux" {
		// A container's PID 1 may not promptly reap orphaned workers.
		stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
		if err == nil {
			_, status, _ := strings.Cut(string(stat[strings.LastIndexByte(string(stat), ')')+1:]), " ")
			return !strings.HasPrefix(status, "Z ")
		}
	}
	return processAlive(pid)
}
