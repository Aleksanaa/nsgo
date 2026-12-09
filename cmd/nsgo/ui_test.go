package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSizesAndTimesReadWell(t *testing.T) {
	for _, c := range []struct {
		size int64
		want string
	}{
		{500, "500 B"},
		{3255, "3.2 KB"},
		{3 << 20, "3.0 MB"},
	} {
		if got := formatSize(c.size); got != c.want {
			t.Errorf("formatSize(%d) = %q, want %q", c.size, got, c.want)
		}
	}
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{21 * time.Millisecond, "21ms"},
		{12_640 * time.Millisecond, "12.6s"},
		{63 * time.Second, "1m 3s"},
	} {
		if got := formatDuration(c.d); got != c.want {
			t.Errorf("formatDuration(%s) = %q, want %q", c.d, got, c.want)
		}
	}
}

func TestDirSizeAddsItsFiles(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, n int) {
		if err := os.WriteFile(filepath.Join(dir, name), make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a", 100)
	write("b", 200)
	if got := dirSize(dir); got != 300 {
		t.Fatalf("dirSize = %d, want 300", got)
	}
}

// captureStderr runs f and returns what it wrote to stderr.
func captureStderr(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	f()
	w.Close()
	os.Stderr = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The panel starts with the nsgo that builds it, the app's name and
// version, then the targets.
func TestHeaderNamesTheToolTheAppAndTheTargets(t *testing.T) {
	want := "NSGo v0.1.0 · Gallery 0.1.0 · macos_arm64, web"
	if got := headerLine("v0.1.0", "Gallery", "0.1.0", "macos_arm64, web"); got != want {
		t.Fatalf("headerLine = %q, want %q", got, want)
	}
	if got := headerLine("", "Gallery", "0.1.0", "web"); got != "NSGo · Gallery 0.1.0 · web" {
		t.Fatalf("headerLine without a version = %q", got)
	}
}

// A failed build prints its error, then the tool's output under it.
func TestReportPrintsTheToolOutputBelowTheError(t *testing.T) {
	got := captureStderr(t, func() {
		report(errors.New("macos_arm64: go build failed\n# gallery\napp.go:3: undefined: x"))
	})
	want := "  error macos_arm64: go build failed\n    # gallery\n    app.go:3: undefined: x\n"
	if got != want {
		t.Fatalf("report wrote %q, want %q", got, want)
	}
}

func TestReportPrintsOneLineErrors(t *testing.T) {
	got := captureStderr(t, func() { report(errors.New("nsgo.yaml: name is required")) })
	if want := "  error nsgo.yaml: name is required\n"; got != want {
		t.Fatalf("report wrote %q, want %q", got, want)
	}
}

// A step running beside others prints what it said under way above its
// own line once it ends, not between theirs.
func TestStepHoldsItsLinesUntilItEnds(t *testing.T) {
	s := begin("building ios")
	s.hold = true
	ctx := withStep(context.Background(), s)
	var during string
	got := captureStderr(t, func() {
		during = captureStderr(t, func() {
			detailIn(ctx, "no widgets on tvOS: they are left out")
			warnIn(ctx, "the App Clip is left out")
		})
		s.done("built ios", "")
	})
	if during != "" {
		t.Fatalf("the step printed %q while it ran", during)
	}
	want := "    no widgets on tvOS: they are left out\n  warn the App Clip is left out\n  ✓ built ios ("
	if !strings.HasPrefix(got, want) {
		t.Fatalf("the step ended with %q, want it to start %q", got, want)
	}
}

// A step that does not hold prints its lines as they are said.
func TestStepPrintsItsLinesAtOnce(t *testing.T) {
	s := begin("building web")
	ctx := withStep(context.Background(), s)
	got := captureStderr(t, func() { detailIn(ctx, "sign with -") })
	s.fail()
	if want := "    sign with -\n"; got != want {
		t.Fatalf("detailIn wrote %q, want %q", got, want)
	}
}

// Redirected, a step names itself as it begins, so a log shows what a slow, failed or interrupted run was doing (#653), including a step that holds its other lines beside others.
func TestStepPrintsItsStartWhenStderrIsRedirected(t *testing.T) {
	if terminalOf().tty {
		t.Skip("stderr is a terminal")
	}
	var s *Step
	started := captureStderr(t, func() { s = begin("vetting for android_arm64") })
	if want := "  vetting for android_arm64…\n"; started != want {
		t.Fatalf("begin wrote %q, want %q", started, want)
	}
	if got := captureStderr(t, s.fail); got != "" {
		t.Fatalf("a failed step wrote %q after its start", got)
	}

	held := captureStderr(t, func() {
		s = begin("[2/5] building ios")
		s.hold = true
		detailIn(withStep(context.Background(), s), "no widgets on tvOS")
	})
	if want := "  [2/5] building ios…\n"; held != want {
		t.Fatalf("a holding step began with %q, want %q", held, want)
	}
	ended := captureStderr(t, func() { s.done("built ios", "") })
	if want := "    no widgets on tvOS\n  ✓ built ios ("; !strings.HasPrefix(ended, want) {
		t.Fatalf("the step ended with %q, want it to start %q", ended, want)
	}
}

type recordingWriter struct {
	writes []string
}

func (w *recordingWriter) Write(p []byte) (int, error) {
	w.writes = append(w.writes, string(p))
	return len(p), nil
}

func TestScreenUpdatesInPlaceAtomically(t *testing.T) {
	var rec recordingWriter
	s := screen{w: &rec, width: func() int { return 80 }}
	a := &Step{label: "building windows", stage: "compiling Go", start: time.Now()}
	b := &Step{label: "building web", stage: "compressing wasm", start: time.Now()}
	s.steps = []*Step{a, b}

	// First draw writes both lines in one synchronized write without \x1b[2K blanking.
	s.draw()
	if len(rec.writes) != 1 {
		t.Fatalf("first draw performed %d writes, want 1", len(rec.writes))
	}
	w0 := rec.writes[0]
	if !strings.HasPrefix(w0, syncBegin) || !strings.HasSuffix(w0, syncEnd) {
		t.Fatalf("first draw missing synchronized update framing: %q", w0)
	}
	if strings.Contains(w0, "\x1b[2K") {
		t.Fatalf("first draw blanked lines with CSI 2K instead of in-place overwrite: %q", w0)
	}
	if !strings.Contains(w0, "building windows") || !strings.Contains(w0, "building web") || s.drawn != 2 {
		t.Fatalf("first draw = %q (drawn=%d), want both steps", w0, s.drawn)
	}

	// Subsequent spinner tick overwrites both lines in place in a single write:
	// moves back up 1 row (\r\x1b[1A), writes both lines with \x1b[K, no blank-then-redraw.
	s.frame++
	a.stage = "linking"
	s.draw()
	if len(rec.writes) != 2 {
		t.Fatalf("second draw performed %d total writes, want 2", len(rec.writes))
	}
	w1 := rec.writes[1]
	if !strings.HasPrefix(w1, syncBegin+"\r\x1b[1A") || !strings.HasSuffix(w1, syncEnd) {
		t.Fatalf("second draw = %q, want synchronized in-place move up 1 row", w1)
	}
	if strings.Contains(w1, "\x1b[2K") {
		t.Fatalf("second draw blanked lines with CSI 2K: %q", w1)
	}
	if !strings.Contains(w1, "linking\x1b[K") {
		t.Fatalf("second draw did not clear trailing chars with CSI K: %q", w1)
	}

	// Emitting a completed line while shrinking from 2 steps to 1 step runs in one write
	// and updates the remaining spinner without blanking first.
	s.steps = []*Step{b}
	s.emitLinesLocked([]string{"  ✓ built windows (1.2s)"})
	if len(rec.writes) != 3 {
		t.Fatalf("emit performed %d total writes, want 3", len(rec.writes))
	}
	w2 := rec.writes[2]
	if !strings.HasPrefix(w2, syncBegin+"\r\x1b[1A") || !strings.HasSuffix(w2, syncEnd) {
		t.Fatalf("emit = %q, want synchronized atomic update", w2)
	}
	if !strings.Contains(w2, "✓ built windows (1.2s)\x1b[K\n") || !strings.Contains(w2, "building web") || s.drawn != 1 {
		t.Fatalf("emit = %q (drawn=%d), want done line above remaining spinner", w2, s.drawn)
	}

	// Clearing the last remaining step removes it in one write with CSI J.
	s.steps = nil
	s.draw()
	if len(rec.writes) != 4 {
		t.Fatalf("final clear performed %d total writes, want 4", len(rec.writes))
	}
	if w3 := rec.writes[3]; w3 != syncBegin+"\r\x1b[J"+syncEnd || s.drawn != 0 {
		t.Fatalf("final clear = %q (drawn=%d), want synchronized CSI J clear", w3, s.drawn)
	}
}

func TestFormatStepLineFitsTerminalWidth(t *testing.T) {
	s := &Step{
		label: "building windows_x64",
		stage: "compiling a very long intermediate step name that would otherwise wrap",
		start: time.Now(),
	}
	line := formatStepLine("⠋", s, 39) // 40-col terminal leaves 1 col unused
	if w := runeWidth(line); w > 39 {
		t.Fatalf("formatted line width = %d (%q), want <= 39", w, line)
	}
	if !strings.HasSuffix(line, "…") {
		t.Fatalf("clipped line %q should end with ellipsis", line)
	}
}
