package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	neturl "net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestDevServiceHelper is the process the dev.services tests start as a service, by what follows -- in its arguments:
//
//	listen PORT [WANT_PORT] [STARTS_FILE] [CHILD_PID_FILE]
//	exit
//	exists FILE
//	sleep
//
// listen serves 200 on PORT, after checking that WANT_PORT (0 for none) accepts connections, appending a line to STARTS_FILE, and starting a sleep child that writes its pid to CHILD_PID_FILE (each "-" for none).
func TestDevServiceHelper(t *testing.T) {
	if os.Getenv("NSGO_DEV_SERVICE_HELPER") != "1" {
		t.Skip("run as a dev service by the tests below")
	}
	args := flag.Args()
	switch args[0] {
	case "exit":
		os.Exit(3)
	case "exists":
		// A ready command: exits 0 once the file named after it exists.
		if _, err := os.Stat(args[1]); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	case "sleep":
		time.Sleep(time.Hour)
		os.Exit(0)
	case "listen":
		if args[2] != "0" {
			conn, err := net.DialTimeout("tcp", "127.0.0.1:"+args[2], time.Second)
			if err != nil {
				fmt.Fprintln(os.Stderr, "the service before is not ready:", err)
				os.Exit(1)
			}
			conn.Close()
		}
		if args[3] != "-" {
			f, err := os.OpenFile(args[3], os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err != nil {
				os.Exit(1)
			}
			f.WriteString("started\n")
			f.Close()
		}
		if args[4] != "-" {
			child := exec.Command(os.Args[0], "-test.run=^TestDevServiceHelper$", "--", "sleep")
			if err := child.Start(); err != nil {
				os.Exit(1)
			}
			os.WriteFile(args[4], []byte(strconv.Itoa(child.Process.Pid)), 0o644)
		}
		http.ListenAndServe("127.0.0.1:"+args[1], http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		os.Exit(1)
	}
	os.Exit(2)
}

// helperRun is the run line that starts TestDevServiceHelper with args.
func helperRun(args ...string) string {
	bin := "'" + os.Args[0] + "'"
	if runtime.GOOS == "windows" {
		bin = `"` + os.Args[0] + `"`
	}
	return bin + " -test.run=^TestDevServiceHelper$ -- " + strings.Join(args, " ")
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

func servicesProject(dir string, services ...devServiceConfig) *project {
	p := &project{}
	p.Dir = dir
	p.Dev.Services = services
	return p
}

func listening(port string) bool {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 200*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func TestDevServicesStartInOrderAndStop(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	dir := t.TempDir()
	dbPort, serverPort := freePort(t), freePort(t)
	childPID := filepath.Join(dir, "child.pid")
	p := servicesProject(dir,
		devServiceConfig{Name: "db", Run: helperRun("listen", dbPort, "0", "-", childPID), Ready: "127.0.0.1:" + dbPort},
		// The server exits unless db answers as it starts.
		devServiceConfig{Name: "server", Run: helperRun("listen", serverPort, dbPort, "-", "-"), Ready: "http://127.0.0.1:" + serverPort + "/healthz"},
	)
	ds, err := startDevServices(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	if !listening(dbPort) || !listening(serverPort) {
		ds.stop()
		t.Fatal("startDevServices returned before both services listened")
	}
	ds.stop()
	if listening(dbPort) || listening(serverPort) {
		t.Fatal("a service still listens after stop")
	}
	if runtime.GOOS == "windows" {
		return
	}
	// What the service's shell started stops with it.
	data, err := os.ReadFile(childPID)
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(string(data))
	deadline := time.Now().Add(5 * time.Second)
	for processAlive(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("the service's child %d outlived stop", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func TestDevServiceExitsBeforeReady(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	dir := t.TempDir()
	dbPort := freePort(t)
	p := servicesProject(dir,
		devServiceConfig{Name: "db", Run: helperRun("listen", dbPort, "0", "-", "-"), Ready: "127.0.0.1:" + dbPort},
		devServiceConfig{Name: "broken", Run: helperRun("exit"), Ready: "127.0.0.1:" + freePort(t)},
	)
	ds, err := startDevServices(t.Context(), p)
	if err == nil {
		ds.stop()
		t.Fatal("startDevServices succeeded with a service that exits")
	}
	for _, want := range []string{"broken", "exited before", "-services=false"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if listening(dbPort) {
		t.Error("the service started before the failing one still listens")
	}
}

func TestDevServicesStopWhileStarting(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	// Nothing listens on ready, so only ctx ends the wait.
	p := servicesProject(t.TempDir(), devServiceConfig{Name: "slow", Run: helperRun("sleep"), Ready: "127.0.0.1:" + freePort(t)})
	start := time.Now()
	if _, err := startDevServices(ctx, p); err == nil {
		t.Fatal("startDevServices succeeded with a service never ready")
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("startDevServices took %v to give up after ctx ended", took)
	}
}

func TestDevServiceRestartsOnWatchedChange(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	dir := t.TempDir()
	src := filepath.Join(dir, "server", "store")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(src, "store.go")
	if err := os.WriteFile(file, []byte("package store\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	port, starts := freePort(t), filepath.Join(dir, "starts")
	p := servicesProject(dir, devServiceConfig{Name: "server", Run: helperRun("listen", port, "0", starts, "-"), Ready: "127.0.0.1:" + port, Watch: []string{filepath.Join(dir, "server")}})
	ds, err := startDevServices(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer ds.stop()
	// A change in a directory under the watched one.
	if err := os.WriteFile(file, []byte("package store\n\nconst changed = true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		data, _ := os.ReadFile(starts)
		if strings.Count(string(data), "started") >= 2 && listening(port) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the service did not restart after a watched change; starts: %q", data)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestDevServiceReadyCommand(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	dir := t.TempDir()
	port, starts := freePort(t), filepath.Join(dir, "starts")
	// The command answers only once the service has written starts, whatever else listens.
	p := servicesProject(dir, devServiceConfig{Name: "db", Run: helperRun("listen", port, "0", starts, "-"), Ready: helperRun("exists", starts)})
	ds, err := startDevServices(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	defer ds.stop()
	if _, err := os.Stat(starts); err != nil {
		t.Fatalf("startDevServices returned before the ready command could answer: %v", err)
	}
}

func TestDevServiceReadyCommandFails(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	missing := filepath.Join(t.TempDir(), "never")
	if devServiceReady(ctx, helperRun("exists", missing), t.TempDir()) {
		t.Fatal("a ready command that exits 1 answered")
	}
	if err := os.WriteFile(missing, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !devServiceReady(ctx, helperRun("exists", missing), t.TempDir()) {
		t.Fatal("a ready command that exits 0 did not answer")
	}
}

func TestReloadDevServices(t *testing.T) {
	t.Setenv("NSGO_DEV_SERVICE_HELPER", "1")
	dir := t.TempDir()
	oldPort, newPort := freePort(t), freePort(t)
	cur := servicesProject(dir, devServiceConfig{Name: "db", Run: helperRun("listen", oldPort, "0", "-", "-"), Ready: "127.0.0.1:" + oldPort})
	ds, err := startDevServices(t.Context(), cur)
	if err != nil {
		t.Fatal(err)
	}
	same := servicesProject(dir, cur.Dev.Services...)
	if got := reloadDevServices(t.Context(), ds, cur, same); got != ds || !listening(oldPort) {
		ds.stop()
		t.Fatal("reloading the same dev.services restarted them")
	}
	next := servicesProject(dir, devServiceConfig{Name: "db", Run: helperRun("listen", newPort, "0", "-", "-"), Ready: "127.0.0.1:" + newPort})
	got := reloadDevServices(t.Context(), ds, cur, next)
	defer got.stop()
	if got == ds || listening(oldPort) || !listening(newPort) {
		t.Fatalf("after changing dev.services, the old one listens %v and the new one %v", listening(oldPort), listening(newPort))
	}
}

func TestDevServiceEnv(t *testing.T) {
	got := devServiceEnv(map[string]string{"SERVER_URL": "http://localhost:8080", "A": "1"})
	if want := []string{"A=1", "SERVER_URL=http://localhost:8080"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("devServiceEnv = %v, want %v", got, want)
	}
	srv := &devServer{addr: &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8081}, token: "t"}
	srv.setAppEnv(got)
	opts := devOptions{server: srv}
	env := strings.Join(devEnv(opts), "\n")
	if !strings.Contains(env, "SERVER_URL=http://localhost:8080") {
		t.Errorf("devEnv lacks dev.env: %s", env)
	}
}

func TestDevEnvQuery(t *testing.T) {
	env := []string{"SERVER_URL=http://localhost:8080/api", "DB=postgres://127.0.0.1:5432/app", "PLAIN=localhost", "OTHER=https://example.com"}
	got, err := neturl.ParseQuery(devEnvQuery(env, "192.168.1.42"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"SERVER_URL": "http://192.168.1.42:8080/api",
		"DB":         "postgres://192.168.1.42:5432/app",
		"PLAIN":      "localhost",
		"OTHER":      "https://example.com",
	} {
		if got.Get(name) != want {
			t.Errorf("%s = %q, want %q", name, got.Get(name), want)
		}
	}
	// Without a host, as for the web and Android, the values stay as they are.
	if same, _ := neturl.ParseQuery(devEnvQuery(env, "")); same.Get("SERVER_URL") != "http://localhost:8080/api" {
		t.Errorf("SERVER_URL = %q without a host", same.Get("SERVER_URL"))
	}
}

func TestDevEnvLoopbackPorts(t *testing.T) {
	got := devEnvLoopbackPorts([]string{"A=http://localhost:8080", "B=http://127.0.0.1:8080/x", "C=postgres://[::1]:5432/db", "D=http://localhost", "E=https://example.com:9000", "F=plain"})
	if want := []int{8080, 5432, 80}; !slices.Equal(got, want) {
		t.Errorf("devEnvLoopbackPorts = %v, want %v", got, want)
	}
}

func TestDevEnvLdflag(t *testing.T) {
	p := &project{devClient: true, devEnv: devEnvQuery([]string{"SERVER_URL=http://localhost:8080"}, "")}
	p.Name, p.ID, p.Version = "App", "com.example.app", "1.0.0"
	if want := " -X 'github.com/nsgo-dev/nsgo/internal/dev.devEnv=SERVER_URL=http%3A%2F%2Flocalhost%3A8080'"; !strings.Contains(p.ldflags(), want) {
		t.Errorf("ldflags = %s\nwant %s", p.ldflags(), want)
	}
}
