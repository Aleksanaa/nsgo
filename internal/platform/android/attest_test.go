package android

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestAttestCapabilityAndProtocol(t *testing.T) {
	for _, tc := range []struct {
		third, fifth byte
		want         bool
	}{
		{capExtendedMessages, 0, false},
		{capExtendedMessages, capWebSnapshot | capWebSubresources | capNowPlaying, false},
		{0, capAttest, false},
		{capExtendedMessages, capAttest, true},
		{capExtendedMessages, capWebSnapshot | capNowPlaying | capAttest, true},
	} {
		if got := attestSupported(tc.third, tc.fifth); got != tc.want {
			t.Errorf("third=%d fifth=%d: attestSupported = %v, want %v", tc.third, tc.fifth, got, tc.want)
		}
	}
	if capAttest&(capWebSnapshot|capWebSubresources|capNowPlaying|capAgeSignals) != 0 {
		t.Errorf("capAttest %d shares a bit of the fifth capability byte", capAttest)
	}

	testhost.RequireSource(t)
	protocol, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`static final int CAP_ATTEST = (\d+);`).FindSubmatch(protocol); m == nil || string(m[1]) != strconv.Itoa(capAttest) {
		t.Errorf("Protocol.java CAP_ATTEST mismatch (want %d)", capAttest)
	}
	view, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(view)
	for _, want := range []string{
		"case Protocol.EXT_ATTEST:",
		"Attestation.handle(getContext(),",
		"Protocol.ATTEST_REPORT",
		"(Attestation.isAvailable(getContext()) ? Protocol.CAP_ATTEST : 0)",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("NsgoView.java missing expected Attestation wiring %q", want)
		}
	}
}

func TestAttestationJava(t *testing.T) {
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

	// Compile Attestation.java against minimal Android + org.json stubs only (no Play Integrity SDK).
	jsonStubs := collect(filepath.Join("testdata", "gameservices", "base", "org"))
	baseSources := collect(
		filepath.Join("testdata", "attest", "base"),
		append(jsonStubs, filepath.Join("java", "dev", "oneo", "nsgo", "Attestation.java"))...,
	)
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-d", baseDir}, baseSources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac base: %v\n%s", err, out)
	}

	type report struct {
		Type   string `json:"type"`
		ID     uint64 `json:"id"`
		Token  string `json:"token"`
		Error  string `json:"error"`
		Detail string `json:"detail"`
	}
	parseReports := func(raw []byte) []report {
		t.Helper()
		var list []report
		for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var r report
			if err := json.Unmarshal([]byte(line), &r); err != nil {
				t.Fatalf("unmarshal report %q: %v", line, err)
			}
			list = append(list, r)
		}
		return list
	}

	// 1. Run without Play Integrity on the classpath.
	out, err := exec.CommandContext(t.Context(), java, "-cp", baseDir, "dev.oneo.nsgo.AttestationUnavailableCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("AttestationUnavailableCheck: %v\n%s", err, out)
	}
	unavail := parseReports(out)
	if len(unavail) != 2 {
		t.Fatalf("unavailable reports = %d (%+v), want 2", len(unavail), unavail)
	}
	if unavail[0].ID != 1 || unavail[0].Error != "unavailable" {
		t.Fatalf("unavailable integrityToken = %+v, want id=1 error=unavailable", unavail[0])
	}
	if unavail[1].ID != 2 || unavail[1].Error != "unsupported" {
		t.Fatalf("unknown op = %+v, want id=2 error=unsupported", unavail[1])
	}

	// 2. Compile fake Play Integrity Standard API classes separately and exercise full flow.
	playSources := collect(filepath.Join("testdata", "attest", "play"))
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-cp", baseDir, "-d", playDir}, playSources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac play: %v\n%s", err, out)
	}
	cp := baseDir + string(os.PathListSeparator) + playDir
	out, err = exec.CommandContext(t.Context(), java, "-cp", cp, "dev.oneo.nsgo.AttestationCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("AttestationCheck: %v\n%s", err, out)
	}
	byID := map[uint64]report{}
	for _, r := range parseReports(out) {
		byID[r.ID] = r
	}
	// ID 1: missing project number -> unavailable.
	if r := byID[1]; r.Error != "unavailable" {
		t.Fatalf("missing project number = %+v, want unavailable", r)
	}
	// ID 2 & 3: coalesced concurrent requests share one prepareIntegrityToken.
	if r := byID[2]; r.Error != "" || r.Token != "tok:123456789012:p1:hash-a" {
		t.Fatalf("coalesced req 2 = %+v", r)
	}
	if r := byID[3]; r.Error != "" || r.Token != "tok:123456789012:p1:hash-b" {
		t.Fatalf("coalesced req 3 = %+v", r)
	}
	// ID 4: cached provider reused without re-preparing.
	if r := byID[4]; r.Error != "" || r.Token != "tok:123456789012:p1:hash-c" {
		t.Fatalf("cached req 4 = %+v", r)
	}
	// ID 5: REQUEST_HASH_TOO_LONG (-17) -> invalid_input.
	if r := byID[5]; r.Error != "invalid_input" {
		t.Fatalf("hash too long = %+v, want invalid_input", r)
	}
	// ID 6: INTEGRITY_TOKEN_PROVIDER_INVALID (-19) triggers one re-prepare (p2) and succeeds.
	if r := byID[6]; r.Error != "" || r.Token != "tok:123456789012:p2:hash-after-expire" {
		t.Fatalf("provider invalid retry = %+v", r)
	}
}
