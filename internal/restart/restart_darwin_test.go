//go:build darwin && !ios

package restart

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const helperReportPrefix = "nsgo-restart-bundle-report="

func TestRestartBundleHelper(t *testing.T) {
	var reportPath string
	for _, arg := range os.Args[1:] {
		if path, ok := strings.CutPrefix(arg, helperReportPrefix); ok {
			reportPath = path
			break
		}
	}
	if reportPath == "" {
		return
	}
	envVal := os.Getenv(guardEnv)
	Await()
	looping := Looping()
	_, stillSet := os.LookupEnv(guardEnv)
	content := fmt.Sprintf("env=%s\nlooping=%t\nstill_set=%t\n", envVal, looping, stillSet)
	tmp := reportPath + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		t.Fatalf("write helper report: %v", err)
	}
	if err := os.Rename(tmp, reportPath); err != nil {
		t.Fatalf("rename helper report: %v", err)
	}
}

func TestRestartAppBundlePreservesGuard(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dir, "RestartGuardTest.app")
	contents := filepath.Join(bundle, "Contents")
	macosDir := filepath.Join(contents, "MacOS")
	if err := os.MkdirAll(macosDir, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key>
	<string>RestartGuardTest</string>
	<key>CFBundleIdentifier</key>
	<string>dev.nsgo.test.restart-guard.%d</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>LSBackgroundOnly</key>
	<true/>
</dict>
</plist>
`, time.Now().UnixNano())
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	bundleExe := filepath.Join(macosDir, "RestartGuardTest")
	if err := copyExecutable(self, bundleExe); err != nil {
		t.Fatal(err)
	}

	app := exec.Command("/bin/sleep", "0.05")
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	appDone := make(chan struct{})
	go func() {
		_ = app.Wait()
		close(appDone)
	}()
	t.Cleanup(func() { <-appDone })

	reportPath := filepath.Join(dir, "report.txt")
	args := []string{"-test.run=^TestRestartBundleHelper$", "--", helperReportPrefix + reportPath}
	cmd := restartCommand(app.Process.Pid, restartProgram(bundleExe, args))
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "LSOpenURLsWithRole() failed") ||
			strings.Contains(msg, "Code=-10810") ||
			strings.Contains(msg, "Code=-600") ||
			strings.Contains(msg, "Unable to find") {
			t.Skipf("Launch Services cannot open a temporary bundle in this session: %v (%s)", err, msg)
		}
		t.Fatalf("restart bundle failed: %v (%s)", err, msg)
	}

	deadline := time.Now().Add(10 * time.Second)
	var data []byte
	for {
		data, err = os.ReadFile(reportPath)
		if err == nil {
			break
		}
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("relaunched bundle did not write %s within 10s", reportPath)
		}
		time.Sleep(50 * time.Millisecond)
	}

	want := "env=1\nlooping=true\nstill_set=false\n"
	if string(data) != want {
		t.Errorf("relaunched bundle reported:\n%s\nwant:\n%s", string(data), want)
	}
}

func copyExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
