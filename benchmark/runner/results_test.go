package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestCommittedResults checks results/ against the format README.md describes, which the website reads.
func TestCommittedResults(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "results", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no results to check")
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkResults(filepath.Base(file), b); err != nil {
				t.Error(err)
			}
		})
	}
}

func TestCheckResults(t *testing.T) {
	b, err := encode(&Results{
		Schema:   schema,
		Date:     "2026-12-10",
		Machine:  Machine{OS: "linux", Arch: "amd64", CPU: "A CPU", Memory: 1 << 34},
		Runs:     3,
		Seconds:  10,
		Versions: map[string]string{"nsgo": "abcdef0", "nsh": "0.4.0"},
		Size:     map[string]int64{"nsgo": 1000, "nsh": 2000},
		Cases: map[string]map[string]*Measure{
			"counter": {"nsgo": {Startup: 100.5, Memory: 3000}},
			"list":    {"nsgo": {Startup: 200.5, Memory: 4000, CPU: 5.5, FPS: 60}, "nsh": {Error: "the program exited"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	valid := string(b)
	if err := checkResults("linux.json", b); err != nil {
		t.Fatalf("valid results: %v", err)
	}
	if err := checkResults("darwin.json", b); err == nil {
		t.Error("results named after another system passed")
	}

	for _, tt := range []struct {
		name, old, new string
		want           string // in the error
	}{
		{"no schema", `  "schema": 1,` + "\n", "", "schema"},
		{"unknown schema", `"schema": 1`, `"schema": 2`, "schema"},
		{"no date", `  "date": "2026-12-10",` + "\n", "", "date"},
		{"date of another form", `"2026-12-10"`, `"12/10/2026"`, "date"},
		{"no machine.arch", `    "arch": "amd64",` + "\n", "", "machine.arch"},
		{"no machine.cpu", `    "cpu": "A CPU",` + "\n", "", "machine.cpu"},
		{"no runs", `  "runs": 3,` + "\n", "", "runs"},
		{"runs of another type", `"runs": 3`, `"runs": "3"`, "runs"},
		{"no seconds", `  "seconds": 10,` + "\n", "", "seconds"},
		{"versions renamed", `"versions"`, `"version"`, "version"},
		{"versions null", `"versions": {` + "\n" + `    "nsgo": "abcdef0",` + "\n" + `    "nsh": "0.4.0"` + "\n  }", `"versions": null`, "versions"},
		{"no size of a framework", `    "nsgo": 1000,` + "\n", "", "size.nsgo"},
		{"size of another type", `"nsgo": 1000`, `"nsgo": "1 kB"`, "size"},
		{"unknown case", `"counter"`, `"counters"`, "counters"},
		{"no startup", `        "startup": 100.5,` + "\n", "", "cases.counter.nsgo.startup"},
		{"no memory", `        "memory": 3000,` + "\n", "", "cases.counter.nsgo.memory"},
		{"no cpu", `        "memory": 3000,` + "\n" + `        "cpu": 0`, `        "memory": 3000`, "line"},
		{"no fps", `        "cpu": 5.5,` + "\n" + `        "fps": 60`, `        "cpu": 5.5`, "cases.list.nsgo.fps"},
		{"unknown field", `"fps": 60`, `"frames": 60`, "frames"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if strings.Count(valid, tt.old) != 1 {
				t.Fatalf("%q is not in the valid results once:\n%s", tt.old, valid)
			}
			err := checkResults("linux.json", []byte(strings.Replace(valid, tt.old, tt.new, 1)))
			if err == nil {
				t.Fatal("passed")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not name %q", err, tt.want)
			}
		})
	}
}

// checkResults returns how the results in b, of the file named, depart from the format.
func checkResults(name string, b []byte) error {
	var r Results
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&r); err != nil {
		return err
	}

	var errs []error
	check := func(ok bool, format string, args ...any) {
		if !ok {
			errs = append(errs, fmt.Errorf(format, args...))
		}
	}
	check(r.Schema == schema, "schema is %d, want %d", r.Schema, schema)
	_, err := time.Parse(time.DateOnly, r.Date)
	check(err == nil, "date is %q, want YYYY-MM-DD", r.Date)
	check(slices.Contains([]string{"darwin", "windows", "linux"}, r.Machine.OS), "machine.os is %q, want a desktop's GOOS", r.Machine.OS)
	check(name == r.Machine.OS+".json", "the file is %s, but machine.os is %q", name, r.Machine.OS)
	check(r.Machine.Arch != "", "machine.arch is missing")
	check(r.Machine.CPU != "", "machine.cpu is missing")
	check(r.Machine.Memory > 0, "machine.memory is %d", r.Machine.Memory)
	check(r.Runs > 0, "runs is %d", r.Runs)
	check(r.Seconds > 0, "seconds is %d", r.Seconds)

	check(len(r.Versions) > 0, "versions is empty")
	for fw, v := range r.Versions {
		check(slices.Contains(frameworks, fw), "versions.%s is no framework", fw)
		check(v != "", "versions.%s is empty", fw)
	}
	check(len(r.Size) > 0, "size is empty")
	for fw, n := range r.Size {
		check(slices.Contains(frameworks, fw), "size.%s is no framework", fw)
		check(n > 0, "size.%s is %d", fw, n)
	}

	isCase := func(c string) bool { return slices.Contains(cases, c) || slices.Contains(stress, c) }
	check(len(r.Cases) > 0, "cases is empty")
	for c, measures := range r.Cases {
		check(isCase(c), "cases.%s is no case", c)
		check(len(measures) > 0, "cases.%s is empty", c)
		for fw, m := range measures {
			at := "cases." + c + "." + fw
			check(slices.Contains(frameworks, fw), "%s is no framework", at)
			check(r.Versions[fw] != "", "versions.%s is missing, but %s is measured", fw, at)
			check(r.Size[fw] != 0, "size.%s is missing, but %s is measured", fw, at)
			if m == nil {
				check(false, "%s is null", at)
				continue
			}
			if m.Error != "" {
				continue
			}
			check(m.Startup > 0, "%s.startup is %v", at, m.Startup)
			check(m.Memory > 0, "%s.memory is %d", at, m.Memory)
			check(m.CPU >= 0, "%s.cpu is %v", at, m.CPU)
			check(m.Compositor >= 0, "%s.compositor is %v", at, m.Compositor)
			check(c == "counter" || m.FPS > 0, "%s.fps is %v", at, m.FPS)
		}
	}
	for c, v := range r.CompositorAtRest {
		check(isCase(c), "compositorAtRest.%s is no case", c)
		check(v >= 0, "compositorAtRest.%s is %v", c, v)
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	// Writing the results again gives the same file, unless one misses a field whose zero is a value, such as cpu, or was edited by hand.
	want, err := encode(&r)
	if err != nil {
		return err
	}
	got := strings.Split(string(b), "\n")
	for i, line := range strings.Split(string(want), "\n") {
		if i >= len(got) {
			return fmt.Errorf("the file ends before line %d, where the runner writes %q", i+1, line)
		}
		if got[i] != line {
			return fmt.Errorf("line %d is %q, where the runner writes %q", i+1, got[i], line)
		}
	}
	if n := strings.Count(string(want), "\n") + 1; len(got) > n {
		return fmt.Errorf("the file goes on after line %d, where the runner ends it", n)
	}
	return nil
}
