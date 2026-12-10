//go:build darwin && !ios

package macos

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

type instanceTestResult struct {
	Started bool       `json:"started"`
	Files   [][]string `json:"files"`
	Reopens int        `json:"reopens"`
}

// TestRunSingleInstanceDirectLaunch verifies that starting a macOS app executable directly delivers command-line files on cold launch, hands a second direct launch's files to the running instance without starting a second engine, separates instances with InstanceKey, and skips claiming when SkipSingleInstance is set (#3691).
func TestRunSingleInstanceDirectLaunch(t *testing.T) {
	if role := os.Getenv("NSGO_TEST_INSTANCE_ROLE"); role != "" {
		runInstanceTestChild(t, role)
		return
	}

	dir, err := os.MkdirTemp("", "nsgomac")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	file1 := filepath.Join(dir, "first.txt")
	file2 := filepath.Join(dir, "second.txt")
	fileOther := filepath.Join(dir, "other.txt")
	fileDev := filepath.Join(dir, "dev.txt")
	for _, p := range []string{file1, file2, fileOther, fileDev} {
		if err := os.WriteFile(p, []byte("ok"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	const appID = "dev.nsgo.macos.instance-test"
	readyFile := filepath.Join(dir, "ready")
	primaryOut := filepath.Join(dir, "primary.json")
	secondOut := filepath.Join(dir, "second.json")
	otherOut := filepath.Join(dir, "other.json")
	devOut := filepath.Join(dir, "dev.json")

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	spawn := func(role, outPath, key string, skip bool, fileArg string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		env := append(os.Environ(),
			"XDG_RUNTIME_DIR="+dir,
			"NSGO_TEST_INSTANCE_ROLE="+role,
			"NSGO_TEST_INSTANCE_ID="+appID,
			"NSGO_TEST_INSTANCE_KEY="+key,
			"NSGO_TEST_INSTANCE_OUT="+outPath,
			"NSGO_TEST_INSTANCE_READY="+readyFile,
			"NSGO_TEST_INSTANCE_FILE="+fileArg,
		)
		if skip {
			env = append(env, "NSGO_TEST_INSTANCE_SKIP=1")
		}
		cmd.Env = env
		return cmd
	}

	// 1. Start the primary instance with file1 on its command line.
	primary := spawn("primary", primaryOut, "", false, file1)
	primaryDone := make(chan error, 1)
	var primaryLog []byte
	go func() {
		var err error
		primaryLog, err = primary.CombinedOutput()
		primaryDone <- err
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(readyFile); err == nil {
			break
		}
		select {
		case err := <-primaryDone:
			t.Fatalf("primary exited before ready: %v\n%s", err, primaryLog)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("primary did not become ready")
		}
		time.Sleep(25 * time.Millisecond)
	}

	// 2. A distinct InstanceKey starts its own engine while primary runs.
	other := spawn("oneshot", otherOut, "profile-b", false, fileOther)
	if out, err := other.CombinedOutput(); err != nil {
		t.Fatalf("distinct InstanceKey child failed: %v\n%s", err, out)
	}
	otherRes := readInstanceResult(t, otherOut)
	if !otherRes.Started || len(otherRes.Files) != 1 || !slices.Equal(otherRes.Files[0], []string{fileOther}) {
		t.Fatalf("distinct InstanceKey result = %+v, want started with %q", otherRes, fileOther)
	}

	// 3. SkipSingleInstance (nsgo dev) runs independently even with the same ID and empty key.
	devChild := spawn("oneshot", devOut, "", true, fileDev)
	if out, err := devChild.CombinedOutput(); err != nil {
		t.Fatalf("SkipSingleInstance child failed: %v\n%s", err, out)
	}
	devRes := readInstanceResult(t, devOut)
	if !devRes.Started || len(devRes.Files) != 1 || !slices.Equal(devRes.Files[0], []string{fileDev}) {
		t.Fatalf("SkipSingleInstance result = %+v, want started with %q", devRes, fileDev)
	}

	// 4. A second direct launch with the same ID hands file2 to primary and exits without starting a second engine.
	second := spawn("second", secondOut, "", false, file2)
	if out, err := second.CombinedOutput(); err != nil {
		t.Fatalf("second direct launch failed: %v\n%s", err, out)
	}
	secondRes := readInstanceResult(t, secondOut)
	if secondRes.Started {
		t.Fatalf("second launch unexpectedly started its own engine: %+v", secondRes)
	}

	// 5. Wait for primary to receive file2 and quit cleanly.
	if err := <-primaryDone; err != nil {
		t.Fatalf("primary exited with error: %v\n%s", err, primaryLog)
	}
	primaryRes := readInstanceResult(t, primaryOut)
	if !primaryRes.Started {
		t.Fatalf("primary did not start engine: %+v", primaryRes)
	}
	if len(primaryRes.Files) != 2 || !slices.Equal(primaryRes.Files[0], []string{file1}) || !slices.Equal(primaryRes.Files[1], []string{file2}) {
		t.Fatalf("primary OnOpenFiles = %q, want [[%q] [%q]]", primaryRes.Files, file1, file2)
	}
	if primaryRes.Reopens < 1 {
		t.Fatalf("primary Reopens = %d, want >= 1 after handoff", primaryRes.Reopens)
	}
}

func runInstanceTestChild(t *testing.T, role string) {
	t.Helper()
	savedArgs := os.Args
	defer func() { os.Args = savedArgs }()
	fileArg := os.Getenv("NSGO_TEST_INSTANCE_FILE")
	os.Args = []string{"TestApp", fileArg}

	outPath := os.Getenv("NSGO_TEST_INSTANCE_OUT")
	readyPath := os.Getenv("NSGO_TEST_INSTANCE_READY")
	opts := Options{
		Title:              "Instance Test",
		ID:                 os.Getenv("NSGO_TEST_INSTANCE_ID"),
		InstanceKey:        os.Getenv("NSGO_TEST_INSTANCE_KEY"),
		SkipSingleInstance: os.Getenv("NSGO_TEST_INSTANCE_SKIP") == "1",
		HideDock:           true,
		Hidden:             true,
	}

	var res instanceTestResult
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) {
			res.Started = true
			cx.SetShutdownMode(core.ShutdownOnExplicit)
			cx.OnReopen(func() {
				res.Reopens++
			})
			cx.OnOpenFiles(func(paths []string) {
				res.Files = append(res.Files, paths)
				switch role {
				case "primary":
					if len(res.Files) == 1 {
						_ = os.WriteFile(readyPath, []byte("ready"), 0o600)
					} else if len(res.Files) >= 2 {
						cx.Quit()
					}
				case "oneshot":
					cx.Quit()
				}
			})
		}), opts)
	})

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal result: %v", err)
	}
	if err := os.WriteFile(outPath, data, 0o600); err != nil {
		t.Fatalf("write result: %v", err)
	}
}

func readInstanceResult(t *testing.T, path string) instanceTestResult {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var res instanceTestResult
	if err := json.Unmarshal(data, &res); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	return res
}
