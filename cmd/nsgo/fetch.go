package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

func listPackagingPins(w io.Writer, targetFlag string) error {
	requested := splitList(targetFlag)
	if len(requested) == 0 {
		return errors.New("fetch: set -target to the build targets whose pins to list")
	}
	targets, err := expandTargets(requested)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, target := range targets {
		system, arch, _ := strings.Cut(target, "_")
		var release pinned
		switch system {
		case "linux":
			release = appImageRuntimes[goArch(arch)]
		case "macos":
			release = sparkleRelease
		case "windows":
			release = winSparkleRelease
		default:
			continue
		}
		if release.name == "" || seen[release.name] {
			continue
		}
		seen[release.name] = true
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\n", release.name, release.url, release.sha256); err != nil {
			return err
		}
	}
	return nil
}

// splitList splits a comma-separated flag.
func splitList(s string) []string {
	var out []string
	for f := range strings.SplitSeq(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}
