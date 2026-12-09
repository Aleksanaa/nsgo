package android

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestAgeSignalsCapabilityAndProtocol(t *testing.T) {
	if capAgeSignals == 0 || capAgeSignals&(capAgeSignals-1) != 0 {
		t.Fatalf("capAgeSignals %d is not a single bit", capAgeSignals)
	}
	if capAgeSignals&(capWebSnapshot|capWebSubresources|capNowPlaying) != 0 {
		t.Fatalf("capAgeSignals %d collides with existing fifth capability bits", capAgeSignals)
	}
	for _, tc := range []struct {
		third, fifth byte
		want         bool
	}{
		{0, 0, false},
		{0, capAgeSignals, false},
		{capExtendedMessages, 0, false},
		{capExtendedMessages, capAgeSignals, true},
	} {
		if got := ageSignalsSupported(tc.third, tc.fifth); got != tc.want {
			t.Errorf("third=%d fifth=%d: ageSignalsSupported = %v, want %v", tc.third, tc.fifth, got, tc.want)
		}
	}

	testhost.RequireSource(t)
	protocol, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"CAP_AGE_SIGNALS":   capAgeSignals,
		"EXT_AGE_SIGNALS":   17,
		"AGE_SIGNALS_REPLY": 45,
	} {
		m := regexp.MustCompile(`static final int ` + name + ` = (\d+);`).FindSubmatch(protocol)
		if m == nil || string(m[1]) != strconv.Itoa(want) {
			t.Errorf("Protocol.java %s = %q, want %d", name, m, want)
		}
	}
	view, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(view)
	for _, want := range []string{
		"AgeSignals.isSdkPresent() ? Protocol.CAP_AGE_SIGNALS : 0",
		"case Protocol.EXT_AGE_SIGNALS:",
		"AgeSignals.handle(",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("NsgoView.java missing expected AgeSignals wiring %q", want)
		}
	}
}

func TestAgeSignalsJava(t *testing.T) {
	javac, java := androidJDK(t)
	baseDir := t.TempDir()
	playDir := t.TempDir()

	collect := func(root string, extra ...string) []string {
		t.Helper()
		files := append([]string(nil), extra...)
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && filepath.Ext(path) == ".java" {
				files = append(files, path)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return files
	}

	// 1. Compile AgeSignals.java against Android + org.json stubs only (no Play Age Signals SDK on classpath).
	baseSources := collect(
		filepath.Join("testdata", "agesignals", "base"),
		filepath.Join("java", "dev", "oneo", "nsgo", "AgeSignals.java"),
		filepath.Join("testdata", "gameservices", "base", "android", "content", "Context.java"),
		filepath.Join("testdata", "gameservices", "base", "android", "content", "pm", "ApplicationInfo.java"),
		filepath.Join("testdata", "gameservices", "base", "android", "content", "pm", "PackageManager.java"),
		filepath.Join("testdata", "gameservices", "base", "android", "os", "Bundle.java"),
		filepath.Join("testdata", "gameservices", "base", "org", "json", "JSONArray.java"),
		filepath.Join("testdata", "gameservices", "base", "org", "json", "JSONException.java"),
		filepath.Join("testdata", "gameservices", "base", "org", "json", "JSONObject.java"),
	)
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-d", baseDir}, baseSources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac base: %v\n%s", err, out)
	}

	// Run without Play Age Signals on classpath: must reply unsupported cleanly.
	out, err := exec.CommandContext(t.Context(), java, "-cp", baseDir, "dev.oneo.nsgo.AgeSignalsUnavailableCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("AgeSignalsUnavailableCheck: %v\n%s", err, out)
	}
	lines := nonEmptyLines(string(out))
	if len(lines) != 1 {
		t.Fatalf("unavailable output lines = %d (%q), want 1", len(lines), out)
	}
	surfaceID, ev, ok := decodeAgeSignalsReply([]byte(lines[0]))
	if !ok {
		t.Fatalf("failed to decode unavailable reply %q", lines[0])
	}
	ans, _ := ev.Data.(*driver.AgeRangeAnswer)
	if surfaceID != 3 || ev.Kind != driver.EventAgeRange || ev.Count != 9 || ans == nil || ans.Error != driver.AgeRangeUnsupported {
		t.Fatalf("unavailable reply = surface:%d ev:%+v ans:%+v", surfaceID, ev, ans)
	}

	// 2. Compile fake Play Age Signals + FakeAgeSignalsManager + GMS Tasks separately and run on JVM.
	playSources := collect(
		filepath.Join("testdata", "agesignals", "play"),
		filepath.Join("testdata", "gameservices", "gms", "com", "google", "android", "gms", "tasks", "OnCompleteListener.java"),
		filepath.Join("testdata", "gameservices", "gms", "com", "google", "android", "gms", "tasks", "Task.java"),
	)
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-cp", baseDir, "-d", playDir}, playSources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac play: %v\n%s", err, out)
	}
	cp := baseDir + string(os.PathListSeparator) + playDir
	out, err = exec.CommandContext(t.Context(), java, "-cp", cp, "dev.oneo.nsgo.AgeSignalsCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("AgeSignalsCheck: %v\n%s", err, out)
	}
	lines = nonEmptyLines(string(out))
	type decoded struct {
		surface uint32
		ans     driver.AgeRangeAnswer
	}
	byCount := map[uint32]decoded{}
	for _, line := range lines {
		surf, ev, ok := decodeAgeSignalsReply([]byte(line))
		if !ok {
			t.Fatalf("decodeAgeSignalsReply(%q) failed", line)
		}
		if ev.Kind != driver.EventAgeRange {
			t.Fatalf("event kind = %v, want EventAgeRange", ev.Kind)
		}
		a, _ := ev.Data.(*driver.AgeRangeAnswer)
		if a == nil {
			t.Fatalf("nil AgeRangeAnswer for %q", line)
		}
		byCount[ev.Count] = decoded{surface: surf, ans: *a}
	}

	want := map[uint32]decoded{
		1:  {surface: 1, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 18, Upper: 0, Declared: driver.AgeVerified, Supervision: driver.AgeSupervisionNone}}},
		2:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 13, Upper: 15, Declared: driver.AgeGuardianDeclared, Supervision: driver.AgeSupervisionActive, InstallID: "inst-42"}}},
		3:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 10, Upper: 12, Declared: driver.AgeGuardianDeclared, Supervision: driver.AgeSupervisionApprovalPending}}},
		4:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 13, Upper: 17, Declared: driver.AgeGuardianDeclared, Supervision: driver.AgeSupervisionApprovalDenied}}},
		5:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Declared: driver.AgeUnknown, Supervision: driver.AgeSupervisionNone}}},
		6:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 16, Upper: 17, Declared: driver.AgeSelfDeclared, Supervision: driver.AgeSupervisionNone}}},
		7:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 18, Upper: 0, Declared: driver.AgeVerified, Supervision: driver.AgeSupervisionNone}}},
		8:  {surface: 2, ans: driver.AgeRangeAnswer{Range: driver.AgeRange{Lower: 13, Upper: 15, Declared: driver.AgeGuardianDeclared, Supervision: driver.AgeSupervisionApprovalPending}}},
		9:  {surface: 2, ans: driver.AgeRangeAnswer{Error: driver.AgeRangeUnsupported, Message: "api not available"}},
		10: {surface: 2, ans: driver.AgeRangeAnswer{Error: driver.AgeRangeUnsupported, Message: "play store missing"}},
		11: {surface: 2, ans: driver.AgeRangeAnswer{Error: driver.AgeRangeFailed, Message: "offline"}},
		12: {surface: 2, ans: driver.AgeRangeAnswer{Error: driver.AgeRangeFailed, Message: "age signals request was canceled"}},
	}
	if len(byCount) != len(want) {
		t.Fatalf("got %d replies, want %d: %+v", len(byCount), len(want), byCount)
	}
	for count, w := range want {
		if got := byCount[count]; got != w {
			t.Errorf("reply count=%d:\n got: %+v\nwant: %+v", count, got, w)
		}
	}
}

func nonEmptyLines(s string) []string {
	var out []string
	for line := range strings.SplitSeq(strings.TrimSpace(s), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
