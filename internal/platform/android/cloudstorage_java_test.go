package android

import (
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCloudStorageJava(t *testing.T) {
	javac, java := androidJDK(t)
	baseDir := t.TempDir()
	gmsDir := t.TempDir()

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

	// Compile CloudStorage.java against minimal Android + org.json stubs only (no Play Games SDK).
	jsonStubs := collect(filepath.Join("testdata", "gameservices", "base", "org"))
	androidStubs := collect(filepath.Join("testdata", "gameservices", "base", "android"))
	baseSources := collect(
		filepath.Join("testdata", "cloudstorage", "base"),
		append(append(jsonStubs, androidStubs...), filepath.Join("java", "dev", "oneo", "nsgo", "CloudStorage.java"))...,
	)
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-d", baseDir}, baseSources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac base: %v\n%s", err, out)
	}

	type report struct {
		Type       string   `json:"type"`
		ID         uint64   `json:"id"`
		Available  bool     `json:"available"`
		Data       string   `json:"data"`
		Keys       []string `json:"keys"`
		Files      []string `json:"files"`
		Error      string   `json:"error"`
		Detail     string   `json:"detail"`
		ConflictID string   `json:"conflictId"`
		Name       string   `json:"name"`
		Local      string   `json:"local"`
		Remote     string   `json:"remote"`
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
	decodeB64 := func(s string) string {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatalf("base64 decode %q: %v", s, err)
		}
		return string(b)
	}

	// 1. Run without Play Games SDK on the classpath.
	out, err := exec.CommandContext(t.Context(), java, "-cp", baseDir, "dev.oneo.nsgo.CloudStorageUnavailableCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("CloudStorageUnavailableCheck: %v\n%s", err, out)
	}
	unavail := parseReports(out)
	if len(unavail) != 4 {
		t.Fatalf("unavailable reports = %d (%+v), want 4", len(unavail), unavail)
	}
	if unavail[0].Type != "state" || unavail[0].Available {
		t.Fatalf("unavailable probeState = %+v, want state available=false", unavail[0])
	}
	for i := 1; i <= 3; i++ {
		if r := unavail[i]; r.Type != "reply" || r.ID != uint64(i) || r.Error != "unavailable" {
			t.Fatalf("unavailable reply %d = %+v, want error=unavailable", i, r)
		}
	}

	// 2. Compile fake Play Games SnapshotsClient + Tasks classes and exercise KV serialization, errors, conflicts, and snapshot closing.
	gmsExtras := []string{
		filepath.Join("testdata", "gameservices", "gms", "com", "google", "android", "gms", "tasks", "OnCompleteListener.java"),
		filepath.Join("testdata", "gameservices", "gms", "com", "google", "android", "gms", "common", "api", "ApiException.java"),
	}
	gmsSources := collect(filepath.Join("testdata", "cloudstorage", "gms"), gmsExtras...)
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-cp", baseDir, "-d", gmsDir}, gmsSources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac gms: %v\n%s", err, out)
	}
	cp := baseDir + string(os.PathListSeparator) + gmsDir
	out, err = exec.CommandContext(t.Context(), java, "-cp", cp, "dev.oneo.nsgo.CloudStorageCheck").CombinedOutput()
	if err != nil {
		t.Fatalf("CloudStorageCheck: %v\n%s", err, out)
	}

	reports := parseReports(out)
	repliesByID := map[uint64][]report{}
	var conflicts []report
	var states []bool
	for _, r := range reports {
		switch r.Type {
		case "state":
			states = append(states, r.Available)
		case "conflict":
			conflicts = append(conflicts, r)
		case "reply":
			repliesByID[r.ID] = append(repliesByID[r.ID], r)
		}
	}

	// Every request id must receive EXACTLY ONE reply.
	reply := func(id uint64) report {
		t.Helper()
		list := repliesByID[id]
		if len(list) != 1 {
			t.Fatalf("id %d received %d replies (%+v), want exactly 1", id, len(list), list)
		}
		return list[0]
	}

	if !slices.Equal(states, []bool{true}) {
		t.Fatalf("states = %v, want [true]", states)
	}

	// 1. Concurrent KV sets both succeeded and persisted.
	if r := reply(1); r.Error != "" {
		t.Fatalf("set level = %+v", r)
	}
	if r := reply(2); r.Error != "" {
		t.Fatalf("set coins = %+v", r)
	}
	if r := reply(3); r.Error != "" || decodeB64(r.Data) != "5" {
		t.Fatalf("get level = %+v, want 5", r)
	}
	if r := reply(4); r.Error != "" || decodeB64(r.Data) != "99" {
		t.Fatalf("get coins = %+v, want 99", r)
	}
	keys5 := slices.Clone(reply(5).Keys)
	slices.Sort(keys5)
	if !slices.Equal(keys5, []string{"coins", "level"}) {
		t.Fatalf("keys(5) = %v, want [coins level]", keys5)
	}

	// 2. Failed opens on KV set/get/keys/delete report unavailable with status detail and do not wipe keys.
	for _, id := range []uint64{6, 7, 8} {
		r := reply(id)
		if r.Error != "unavailable" || !strings.Contains(r.Detail, "status 7") {
			t.Fatalf("id %d failed open = %+v, want unavailable with status 7", id, r)
		}
	}
	if r := reply(9); r.Error != "unavailable" || !strings.Contains(r.Detail, "status 4") {
		t.Fatalf("id 9 failed delete = %+v, want unavailable with status 4", r)
	}
	keys10 := slices.Clone(reply(10).Keys)
	slices.Sort(keys10)
	if !slices.Equal(keys10, []string{"coins", "level"}) {
		t.Fatalf("keys(10) after failed opens = %v, want [coins level]", keys10)
	}

	// 3. KV conflicts on get (11), keys (12), set (13): 3 conflict events + 1 conflict reply each, then resolve (14).
	if len(conflicts) != 3 {
		t.Fatalf("conflict events = %d (%+v), want 3", len(conflicts), conflicts)
	}
	for i, id := range []uint64{11, 12, 13} {
		r := reply(id)
		if r.Error != "conflict" || r.Name != "__nsgo_cloud_kv__" {
			t.Fatalf("id %d conflict reply = %+v", id, r)
		}
		if conflicts[i].Name != "__nsgo_cloud_kv__" || conflicts[i].ConflictID == "" {
			t.Fatalf("conflict event %d = %+v", i, conflicts[i])
		}
	}
	if r := reply(14); r.Error != "" {
		t.Fatalf("resolve kv-c3 = %+v, want ok", r)
	}

	// 4. KV deletes (existing 15, missing 16).
	if r := reply(15); r.Error != "" {
		t.Fatalf("delete coins = %+v", r)
	}
	if r := reply(16); r.Error != "" {
		t.Fatalf("delete nonexistent = %+v", r)
	}

	// 5. ReadFile error mapping: missing -> not_found; network -> unavailable; internal -> failed.
	if r := reply(20); r.Error != "not_found" {
		t.Fatalf("read absent = %+v, want not_found", r)
	}
	if r := reply(21); r.Error != "unavailable" || !strings.Contains(r.Detail, "status 7") {
		t.Fatalf("read offline = %+v, want unavailable with status 7", r)
	}
	if r := reply(22); r.Error != "failed" || !strings.Contains(r.Detail, "status 8") {
		t.Fatalf("read internal error = %+v, want failed with status 8", r)
	}
	if r := reply(23); r.Error != "" {
		t.Fatalf("write slot1 = %+v", r)
	}
	if r := reply(24); r.Error != "" || decodeB64(r.Data) != "hello-save" {
		t.Fatalf("read slot1 = %+v, want hello-save", r)
	}
	if r := reply(25); r.Error != "failed" {
		t.Fatalf("writeBytes failure = %+v, want failed", r)
	}

	// 6. DeleteFile error mapping.
	if r := reply(30); r.Error != "" {
		t.Fatalf("delete absent = %+v, want ok", r)
	}
	if r := reply(31); r.Error != "unavailable" || !strings.Contains(r.Detail, "status 7") {
		t.Fatalf("delete open failure = %+v, want unavailable with status 7", r)
	}
	if r := reply(32); r.Error != "unavailable" || !strings.Contains(r.Detail, "status 7") {
		t.Fatalf("delete task offline = %+v, want unavailable with status 7", r)
	}
	if r := reply(33); r.Error != "failed" || !strings.Contains(r.Detail, "status 8") {
		t.Fatalf("delete task internal = %+v, want failed with status 8", r)
	}
	if r := reply(34); r.Error != "" {
		t.Fatalf("delete slot1 = %+v, want ok", r)
	}
	if r := reply(35); r.Error != "not_found" {
		t.Fatalf("read deleted slot1 = %+v, want not_found", r)
	}
}
