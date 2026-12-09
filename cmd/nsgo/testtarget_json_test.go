package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestTargetJSONWritesGoTestEvents(t *testing.T) {
	cases := []struct {
		name   string
		runs   []string
		failed bool
		want   []string
	}{
		{
			name: "pass",
			runs: []string{
				"=== RUN   TestA\n--- PASS: TestA (0.01s)\nPASS\n",
				"=== RUN   TestB\n    b_test.go:9: hello\n--- SKIP: TestB (0.00s)\nPASS\n",
			},
			want: []string{"start ", "run TestA", "pass TestA", "run TestB", "skip TestB", "pass "},
		},
		{
			name: "fail",
			runs: []string{
				"=== RUN   TestA\n--- FAIL: TestA (0.02s)\nFAIL\n",
				"=== RUN   TestB\n--- PASS: TestB (0.00s)\nPASS\n",
			},
			failed: true,
			want:   []string{"start ", "run TestA", "fail TestA", "run TestB", "pass TestB", "fail "},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out bytes.Buffer
			j := newTargetJSON("example.com/app", &out)
			for _, run := range c.runs {
				if err := j.convert(t.Context(), run); err != nil {
					t.Fatal(err)
				}
			}
			if err := j.finish(c.failed); err != nil {
				t.Fatal(err)
			}
			var got []string
			for line := range bytes.Lines(out.Bytes()) {
				var ev testEvent
				if err := json.Unmarshal(line, &ev); err != nil {
					t.Fatalf("line %q is not an event: %v", line, err)
				}
				if ev.Package != "example.com/app" {
					t.Fatalf("event %q names package %q", line, ev.Package)
				}
				switch ev.Action {
				case "start", "run", "pass", "fail", "skip":
					got = append(got, ev.Action+" "+ev.Test)
				}
			}
			if len(got) != len(c.want) {
				t.Fatalf("events = %q, want %q", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Fatalf("events = %q, want %q", got, c.want)
				}
			}
		})
	}
}
