package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A fail-fast run ends the test processes still running when one fails; without
// the flag, every package runs.
func TestFailFastStopsTheRun(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test fixture")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module failfastfixture\n\ngo 1.26\n",
		"fail/fail_test.go": `package fail

import (
	"testing"
	"time"
)

func TestFail(t *testing.T) {
	time.Sleep(200 * time.Millisecond)
	t.Fatal("stop here")
}
`,
		"slow/slow_test.go": `package slow

import (
	"os"
	"testing"
	"time"
)

func TestSlow(t *testing.T) {
	time.Sleep(5 * time.Second)
	if err := os.WriteFile(os.Getenv("NSGO_FAILFAST_MARK"), []byte("slow"), 0o600); err != nil {
		t.Fatal(err)
	}
}
`,
	})
	p, err := loadForTest(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	mark := filepath.Join(t.TempDir(), "mark")
	// The run's work directory goes under GOTMPDIR, which nsgo test sets for
	// this test too, so point it at the directory this test inspects.
	fresh := t.TempDir()
	t.Setenv("GOTMPDIR", fresh)
	t.Setenv("TMPDIR", fresh)
	t.Setenv("TMP", fresh)
	t.Setenv("TEMP", fresh)
	assertEmpty := func(when string) {
		t.Helper()
		entries, err := os.ReadDir(fresh)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			names := make([]string, 0, len(entries))
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			t.Fatalf("%s left %v in TMPDIR", when, names)
		}
	}
	env := []string{"GOWORK=off", "GOFLAGS=", "NSGO_FAILFAST_MARK=" + mark}

	err = runTests(t.Context(), p, testOptions{failfast: true, patterns: []string{"./..."}, env: env, args: []string{"-count=1"}})
	if err == nil || !strings.Contains(err.Error(), "test failed") {
		t.Fatalf("fail-fast run = %v, want the failing test", err)
	}
	if _, statErr := os.Stat(mark); statErr == nil {
		t.Fatal("a test still running after the failure wrote its mark")
	}
	assertEmpty("fail-fast run")

	err = runTests(t.Context(), p, testOptions{patterns: []string{"./..."}, env: env, args: []string{"-count=1"}})
	if err == nil || !strings.Contains(err.Error(), "test failed") {
		t.Fatalf("plain run = %v, want the failing test", err)
	}
	if _, statErr := os.Stat(mark); statErr != nil {
		t.Fatal("the slow test did not run without -failfast")
	}
	assertEmpty("plain run")
}

// A fail-fast run that stops on a failing subtest counts that subtest as the
// failure instead of falling back to the kill signal, and reports no failure
// from killed sibling packages.
func TestFailFastStopsOnFailingSubtest(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test fixture")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod": "module failfastsubfixture\n\ngo 1.26\n",
		"fail/fail_test.go": `package fail

import (
	"testing"
	"time"
)

func TestParent(t *testing.T) {
	t.Run("sub", func(t *testing.T) {
		time.Sleep(200 * time.Millisecond)
		t.Fatal("stop in subtest")
	})
	t.Run("after", func(t *testing.T) {
		t.Fatal("should not run after subtest failure")
	})
}
`,
		"slow/slow_test.go": `package slow

import (
	"os"
	"testing"
	"time"
)

func TestSlow(t *testing.T) {
	time.Sleep(5 * time.Second)
	if err := os.WriteFile(os.Getenv("NSGO_FAILFAST_MARK"), []byte("slow"), 0o600); err != nil {
		t.Fatal(err)
	}
}
`,
	})
	p, err := loadForTest(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	mark := filepath.Join(outDir, "mark")
	report := filepath.Join(outDir, "report.xml")
	env := []string{"GOWORK=off", "GOFLAGS=", "NSGO_FAILFAST_MARK=" + mark}

	err = runTests(t.Context(), p, testOptions{failfast: true, patterns: []string{"./..."}, junit: report, env: env, args: []string{"-count=1"}})
	if err == nil || err.Error() != "1 test failed" {
		t.Fatalf("fail-fast subtest run = %v, want %q", err, "1 test failed")
	}
	if _, statErr := os.Stat(mark); statErr == nil {
		t.Fatal("a sibling package still running after the subtest failure wrote its mark")
	}
	data, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	var suite junitSuites
	if err := xml.Unmarshal(data, &suite); err != nil {
		t.Fatal(err)
	}
	if suite.Tests != 1 || suite.Failures != 1 || len(suite.Suites) != 1 || suite.Suites[0].Cases[0].Name != "TestParent/sub" {
		t.Fatalf("junit report = %+v, want 1 failing TestParent/sub and no killed sibling failure", suite)
	}
}

// Once -failfast triggers on a failing test, testRun.read drains and ignores
// trailing output from killed sibling packages or truncated JSON lines, and
// counts a stopping subtest as the run's failure.
func TestFailFastReadIgnoresEventsAfterStop(t *testing.T) {
	var out, raw bytes.Buffer
	stops := 0
	r := &testRun{
		running:  map[string]*testResult{},
		packages: map[string]*testResult{},
		out:      &out,
		raw:      &raw,
		stop:     func() { stops++ },
	}
	stream := strings.NewReader(`{"Action":"run","Package":"a","Test":"TestParent"}
{"Action":"run","Package":"b","Test":"TestSibling"}
{"ImportPath":"c [c.test]","Action":"build-output","Output":"killed compiler\n"}
{"ImportPath":"c [c.test]","Action":"build-fail"}
{"Action":"run","Package":"a","Test":"TestParent/sub"}
{"Action":"output","Package":"a","Test":"TestParent/sub","Output":"    sub_test.go:10: boom\n"}
{"Action":"fail","Package":"a","Test":"TestParent/sub","Elapsed":0.01}
{"Action":"fail","Package":"b","Elapsed":0.02}
{"ImportPath":"d [d.test]","Action":"build-output","Output":"d killed\n"}
{"ImportPath":"d [d.test]","Action":"build-fail"}
{"Action":"output","Package":"b",`)

	r.read(stream)

	if stops != 1 || !r.stopped {
		t.Fatalf("stops=%d stopped=%v, want 1 and true", stops, r.stopped)
	}
	if stream.Len() != 0 {
		t.Fatalf("remaining unread bytes = %d, want 0 (pipe must be drained)", stream.Len())
	}
	if len(r.results) != 1 || r.results[0].Name != "TestParent/sub" || !r.results[0].whole {
		t.Fatalf("results = %+v, want single whole TestParent/sub", r.results)
	}
	if r.builds != nil {
		t.Fatalf("r.builds = %+v, want nil", r.builds)
	}
	err := r.finish(testOptions{}, errors.New("signal: killed"))
	if err == nil || err.Error() != "1 test failed" {
		t.Fatalf("finish = %v, want %q", err, "1 test failed")
	}
	if !strings.Contains(out.String(), "0 passed, 1 failed, 0 skipped") {
		t.Fatalf("console tally missing 1 failed:\n%s", out.String())
	}
	for _, unwanted := range []string{"TestSibling", "killed compiler", "d killed", `{"Action":"output","Package":"b",`} {
		if strings.Contains(out.String(), unwanted) {
			t.Errorf("console unexpectedly contains %q:\n%s", unwanted, out.String())
		}
	}
	for _, unwanted := range []string{`"Elapsed":0.02`, "d killed", `{"Action":"output","Package":"b",`} {
		if strings.Contains(raw.String(), unwanted) {
			t.Errorf("raw json unexpectedly contains post-stop line %q:\n%s", unwanted, raw.String())
		}
	}
}

// TestFailFastHelperProcess emits synthetic go test -json output for reportTests tests.
func TestFailFastHelperProcess(t *testing.T) {
	mode := os.Getenv("NSGO_FAILFAST_HELPER")
	if mode == "" {
		return
	}
	switch mode {
	case "fail-hang":
		fmt.Println(`{"Action":"run","Package":"example.com/a","Test":"TestFail"}`)
		fmt.Println(`{"Action":"fail","Package":"example.com/a","Test":"TestFail","Elapsed":0.01}`)
		time.Sleep(10 * time.Second)
		os.Exit(1)
	case "fail-exit":
		fmt.Println(`{"Action":"run","Package":"example.com/a","Test":"TestFail"}`)
		fmt.Println(`{"Action":"fail","Package":"example.com/a","Test":"TestFail","Elapsed":0.01}`)
		fmt.Println(`{"Action":"fail","Package":"example.com/a","Elapsed":0.01}`)
		os.Exit(1)
	case "second":
		if mark := os.Getenv("NSGO_FAILFAST_MARK"); mark != "" {
			if err := os.WriteFile(mark, []byte("ran"), 0o600); err != nil {
				os.Exit(2)
			}
		}
		fmt.Println(`{"Action":"run","Package":"example.com/dev","Test":"TestDev"}`)
		fmt.Println(`{"Action":"pass","Package":"example.com/dev","Test":"TestDev","Elapsed":0.01}`)
		fmt.Println(`{"Action":"pass","Package":"example.com/dev","Elapsed":0.01}`)
		os.Exit(0)
	}
}

// reportTests skips the second command (such as the dev client's nsgodev run)
// when the first stops on -failfast, and still runs it without -failfast.
func TestFailFastSkipsSecondCommand(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	helper := func(mode, mark string, failfast bool) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestFailFastHelperProcess$")
		cmd.Env = append(os.Environ(), "NSGO_FAILFAST_HELPER="+mode, "NSGO_FAILFAST_MARK="+mark)
		if failfast {
			prepareTestProcess(cmd)
		}
		return cmd
	}

	mark := filepath.Join(t.TempDir(), "second-failfast")
	err = reportTests(testOptions{failfast: true},
		testCommand{cmd: helper("fail-hang", "", true)},
		testCommand{cmd: helper("second", mark, true), label: devClientLabel},
	)
	if err == nil || err.Error() != "1 test failed" {
		t.Fatalf("fail-fast reportTests = %v, want %q", err, "1 test failed")
	}
	if _, statErr := os.Stat(mark); statErr == nil {
		t.Fatal("the second command ran after -failfast stopped the first")
	}

	mark = filepath.Join(t.TempDir(), "second-plain")
	err = reportTests(testOptions{},
		testCommand{cmd: helper("fail-exit", "", false)},
		testCommand{cmd: helper("second", mark, false), label: devClientLabel},
	)
	if err == nil || err.Error() != "1 test failed" {
		t.Fatalf("plain reportTests = %v, want %q", err, "1 test failed")
	}
	if _, statErr := os.Stat(mark); statErr != nil {
		t.Fatal("the second command did not run without -failfast")
	}
}
