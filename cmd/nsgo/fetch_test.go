package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFetchPackagingPins(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		target string
		pins   []pinned
	}{
		{"linux_x64", []pinned{appImageRuntimes["amd64"]}},
		{"linux", []pinned{appImageRuntimes["arm64"], appImageRuntimes["amd64"]}},
		{"macos_universal,macos_arm64", []pinned{sparkleRelease}},
		{"windows", []pinned{winSparkleRelease}},
		{"web,ios,tui_linux_x64", nil},
	} {
		t.Run(tc.target, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestCLIProcess$", "--", "fetch", "-target", tc.target)
			cmd.Dir = t.TempDir()
			cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", "NSGO_DELEGATED=1")
			out, err := cmd.CombinedOutput()
			var want strings.Builder
			for _, pin := range tc.pins {
				want.WriteString(pin.name + "\t" + pin.url + "\t" + pin.sha256 + "\n")
			}
			if err != nil || string(out) != want.String() {
				t.Fatalf("fetch output = %q, %v; want %q", out, err, want.String())
			}
		})
	}
}
