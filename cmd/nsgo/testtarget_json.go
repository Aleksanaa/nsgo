package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// targetJSON writes go test's -json event stream for a run on a target (nsgo test -json): each test process's verbose output goes through go tool test2json, the converter go test uses itself, and, as go test starts and ends a package's events once, only the first process's start is kept and the result each process's output ends with is left out, finish writing the package's.
type targetJSON struct {
	pkg     string
	w       io.Writer
	start   time.Time
	started bool
}

func newTargetJSON(pkg string, w io.Writer) *targetJSON {
	return &targetJSON{pkg: pkg, w: w, start: time.Now()}
}

// convert writes the events of one test process's output, which ran with -test.v or -test.v=test2json.
func (j *targetJSON) convert(ctx context.Context, output string) error {
	var events bytes.Buffer
	if _, err := execute(ctx, processCommand{
		name: "go", args: []string{"tool", "test2json", "-t", "-p", j.pkg},
		stdin: strings.NewReader(output), stdout: &events, stderr: os.Stderr, output: streamOutput,
	}); err != nil {
		return fmt.Errorf("go tool test2json: %w", err)
	}
	sc := bufio.NewScanner(&events)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		var ev testEvent
		if err := json.Unmarshal(line, &ev); err == nil && ev.Test == "" {
			switch ev.Action {
			case "start":
				if j.started {
					continue
				}
				j.started = true
			case "pass", "fail", "skip":
				continue
			}
		}
		if _, err := fmt.Fprintf(j.w, "%s\n", line); err != nil {
			return err
		}
	}
	return sc.Err()
}

// finish writes the package's result, a failure when any of its tests failed.
func (j *targetJSON) finish(failed bool) error {
	action := "pass"
	if failed {
		action = "fail"
	}
	line, err := json.Marshal(struct {
		Time    time.Time
		Action  string
		Package string
		Elapsed float64
	}{time.Now(), action, j.pkg, float64(time.Since(j.start).Milliseconds()) / 1000})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(j.w, "%s\n", line)
	return err
}
