package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	env := []string{"GOWORK=off", "GOFLAGS=", "NSGO_FAILFAST_MARK=" + mark}

	err = runTests(t.Context(), p, testOptions{failfast: true, patterns: []string{"./..."}, env: env, args: []string{"-count=1"}})
	if err == nil || !strings.Contains(err.Error(), "test failed") {
		t.Fatalf("fail-fast run = %v, want the failing test", err)
	}
	if _, statErr := os.Stat(mark); statErr == nil {
		t.Fatal("a test still running after the failure wrote its mark")
	}

	err = runTests(t.Context(), p, testOptions{patterns: []string{"./..."}, env: env, args: []string{"-count=1"}})
	if err == nil || !strings.Contains(err.Error(), "test failed") {
		t.Fatalf("plain run = %v, want the failing test", err)
	}
	if _, statErr := os.Stat(mark); statErr != nil {
		t.Fatal("the slow test did not run without -failfast")
	}
}
