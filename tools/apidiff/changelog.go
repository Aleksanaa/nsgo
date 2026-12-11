package main

import (
	"slices"
	"strings"
)

const changelogDir = "changelog.d"

// breakingBulletsFromBytes extracts all bullets under "### Breaking" headings
// from a changelog.d fragment, following the format rules in tools/changelog.
func breakingBulletsFromBytes(data []byte) []string {
	var bullets []string
	inBreaking := false
	open := false
	blanks := 0
	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			blanks++
			continue
		}
		gap := blanks
		blanks = 0
		switch {
		case strings.HasPrefix(line, "  ") && open:
			bullets[len(bullets)-1] += strings.Repeat("\n", gap+1) + line
		case strings.HasPrefix(line, "### "):
			title := strings.TrimSpace(strings.TrimPrefix(line, "### "))
			inBreaking = strings.EqualFold(title, "Breaking")
			open = false
		case strings.HasPrefix(line, "#"):
			inBreaking = false
			open = false
		case strings.HasPrefix(line, "- ") && strings.TrimSpace(line[2:]) != "":
			if inBreaking {
				bullets = append(bullets, line)
				open = true
			} else {
				open = false
			}
		default:
			open = false
		}
	}
	return bullets
}

// newBreakingBullets returns all "### Breaking" bullets present in headFiles
// that were not already present in baseFiles (multiset difference).
func newBreakingBullets(baseFiles, headFiles map[string][]byte) []string {
	baseCounts := map[string]int{}
	for name, data := range baseFiles {
		if !isFragmentFile(name) {
			continue
		}
		for _, b := range breakingBulletsFromBytes(data) {
			baseCounts[normalizeBullet(b)]++
		}
	}
	var added []string
	for _, name := range sortedKeys(headFiles) {
		if !isFragmentFile(name) {
			continue
		}
		for _, b := range breakingBulletsFromBytes(headFiles[name]) {
			key := normalizeBullet(b)
			if baseCounts[key] > 0 {
				baseCounts[key]--
				continue
			}
			added = append(added, name+": "+strings.SplitN(b, "\n", 2)[0])
		}
	}
	slices.Sort(added)
	return added
}

func isFragmentFile(name string) bool {
	return strings.HasSuffix(name, ".md") && !strings.EqualFold(name, "README.md")
}

func normalizeBullet(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
}
