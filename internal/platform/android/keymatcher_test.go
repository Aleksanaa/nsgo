package android

import (
	"os/exec"
	"testing"
)

func TestKeyMatcherJava(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	if out, err := exec.CommandContext(t.Context(), javac, "-d", dir,
		"java/dev/oneo/nsgo/KeyMatcher.java", "testdata/KeyMatcherCheck.java").CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.KeyMatcherCheck").CombinedOutput(); err != nil {
		t.Fatalf("key matcher fixture: %v\n%s", err, out)
	}
}
