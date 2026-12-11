//go:build darwin || linux

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	serviceOwnerModeEnv  = "NSGO_TEST_SERVICE_OWNER_MODE"
	serviceOwnerReadyEnv = "NSGO_TEST_SERVICE_OWNER_READY"
	testProcOwnerModeEnv = "NSGO_TEST_PROC_OWNER_MODE"
	testProcOwnerReady   = "NSGO_TEST_PROC_OWNER_READY"
)

func TestDevServicesStopOnOwnerSIGHUP(t *testing.T) {
	if mode := os.Getenv(serviceOwnerModeEnv); mode == "sighup" {
		ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals...)
		defer stop()
		p := servicesProject(t.TempDir(), devServiceConfig{
			Name: "stubborn",
			Run:  `trap '' PIPE HUP; printf '%s\n' "$$" > "$NSGO_TEST_SERVICE_OWNER_READY"; sleep 600`,
		})
		ds, err := startDevServices(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		defer ds.stop()
		<-ctx.Done()
		return
	}

	ready := filepath.Join(t.TempDir(), "ready")
	owner := startUnixTestOwner(t, "^TestDevServicesStopOnOwnerSIGHUP$",
		serviceOwnerModeEnv+"=sighup",
		serviceOwnerReadyEnv+"="+ready,
	)
	var pgid int
	waitForBrowserOwner(t, owner, func() bool {
		data, err := os.ReadFile(ready)
		if err != nil || !strings.HasSuffix(string(data), "\n") {
			return false
		}
		_, err = fmt.Sscan(string(data), &pgid)
		return err == nil && pgid > 0
	})
	t.Cleanup(func() {
		if pgid > 0 {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		}
	})
	if err := syscall.Kill(-pgid, 0); err != nil {
		t.Fatalf("service process group %d is not running: %v", pgid, err)
	}
	if err := owner.cmd.Process.Signal(syscall.SIGHUP); err != nil {
		t.Fatal(err)
	}
	select {
	case <-owner.done:
	case <-time.After(10 * time.Second):
		t.Fatal("owner did not exit after SIGHUP")
	}
	if owner.waitErr != nil {
		t.Fatalf("owner exited with %v after SIGHUP, want clean exit", owner.waitErr)
	}
	if err := waitForProcessGroupGone(t.Context(), pgid); err != nil {
		t.Fatalf("service process group %d survived owner SIGHUP: %v", pgid, err)
	}
}

func TestDevServicesStopWhenOwnerIsKilled(t *testing.T) {
	if mode := os.Getenv(serviceOwnerModeEnv); mode == "sigkill" {
		p := servicesProject(t.TempDir(), devServiceConfig{
			Name: "stubborn",
			Run:  `trap '' PIPE HUP; sleep 600 & printf '%s %s\n' "$$" "$!" > "$NSGO_TEST_SERVICE_OWNER_READY"; wait`,
		})
		ds, err := startDevServices(t.Context(), p)
		if err != nil {
			t.Fatal(err)
		}
		defer ds.stop()
		io.Copy(io.Discard, os.Stdin)
		return
	}

	ready := filepath.Join(t.TempDir(), "ready")
	owner := startUnixTestOwner(t, "^TestDevServicesStopWhenOwnerIsKilled$",
		serviceOwnerModeEnv+"=sigkill",
		serviceOwnerReadyEnv+"="+ready,
	)
	pids := make([]int, 2)
	waitForBrowserOwner(t, owner, func() bool {
		data, err := os.ReadFile(ready)
		if err != nil || !strings.HasSuffix(string(data), "\n") {
			return false
		}
		_, err = fmt.Sscan(string(data), &pids[0], &pids[1])
		return err == nil && pids[0] > 0 && pids[1] > 0
	})
	pgid := pids[0]
	t.Cleanup(func() {
		if pgid > 0 {
			_ = syscall.Kill(-pgid, syscall.SIGKILL)
		}
	})
	if err := syscall.Kill(-pgid, 0); err != nil {
		t.Fatalf("service process group %d is not running: %v", pgid, err)
	}
	owner.kill(t)
	if err := waitForProcessGroupGone(t.Context(), pgid); err != nil {
		t.Fatalf("service process group %d survived owner SIGKILL: %v", pgid, err)
	}
	if alive := waitForBrowserExit(t.Context(), pids); len(alive) != 0 {
		t.Fatalf("service processes %v survived owner SIGKILL", alive)
	}
}

func TestTestProcessStopsWhenOwnerEnds(t *testing.T) {
	if mode := os.Getenv(testProcOwnerModeEnv); mode != "" {
		ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals...)
		defer stop()
		cmd := exec.Command("sh", "-c", `trap '' PIPE HUP; sleep 600 & printf '%s %s\n' "$$" "$!" > "$NSGO_TEST_PROC_OWNER_READY"; wait`)
		_ = reportTests(testOptions{}, testCommand{ctx: ctx, cmd: cmd})
		return
	}

	for _, tc := range []struct {
		name string
		sig  syscall.Signal
	}{
		{name: "sighup", sig: syscall.SIGHUP},
		{name: "sigkill", sig: syscall.SIGKILL},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ready := filepath.Join(t.TempDir(), "ready")
			owner := startUnixTestOwner(t, "^TestTestProcessStopsWhenOwnerEnds$",
				testProcOwnerModeEnv+"="+tc.name,
				testProcOwnerReady+"="+ready,
			)
			pids := make([]int, 2)
			waitForBrowserOwner(t, owner, func() bool {
				data, err := os.ReadFile(ready)
				if err != nil || !strings.HasSuffix(string(data), "\n") {
					return false
				}
				_, err = fmt.Sscan(string(data), &pids[0], &pids[1])
				return err == nil && pids[0] > 0 && pids[1] > 0
			})
			pgid := pids[0]
			t.Cleanup(func() {
				if pgid > 0 {
					_ = syscall.Kill(-pgid, syscall.SIGKILL)
				}
			})
			if err := syscall.Kill(-pgid, 0); err != nil {
				t.Fatalf("test process group %d is not running: %v", pgid, err)
			}
			if tc.sig == syscall.SIGKILL {
				owner.kill(t)
			} else {
				if err := owner.cmd.Process.Signal(tc.sig); err != nil {
					t.Fatal(err)
				}
				select {
				case <-owner.done:
				case <-time.After(10 * time.Second):
					t.Fatalf("owner did not exit after %v", tc.sig)
				}
			}
			if err := waitForProcessGroupGone(t.Context(), pgid); err != nil {
				t.Fatalf("test process group %d survived owner %v: %v", pgid, tc.sig, err)
			}
			if alive := waitForBrowserExit(t.Context(), pids); len(alive) != 0 {
				t.Fatalf("test processes %v survived owner %v", alive, tc.sig)
			}
		})
	}
}

func startUnixTestOwner(t *testing.T, testRun string, extraEnv ...string) *browserTestOwner {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, self, "-test.run="+testRun)
	cmd.Env = append(os.Environ(), extraEnv...)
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

func waitForProcessGroupGone(ctx context.Context, pgid int) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		err := syscall.Kill(-pgid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("kill(-%d, 0) = %v, want ESRCH", pgid, err)
		case <-tick.C:
		}
	}
}
