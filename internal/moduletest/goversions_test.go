package moduletest

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	goVersionLine = regexp.MustCompile(`(?m)^go ([0-9]+\.[0-9]+\.[0-9]+)$`)
	goToolchain   = regexp.MustCompile(`(?m)^toolchain\s`)
	supportedGo   = regexp.MustCompile(`(?m)^\| Supported \| ([0-9]+\.[0-9]+\.[0-9]+) \|`)
	minimumGo     = regexp.MustCompile(`const minGo = "go([0-9]+\.[0-9]+\.[0-9]+)"`)
)

// TestGoVersions keeps the Go floor one number: the modules' go lines, the
// tool's minimum, which nsgo init and the Windows installer write, the supported row of docs/go-versions.md, and every page
// that states the requirement. A move that leaves a page or a module behind
// fails here, where a reader of the page and a build of the module agree.
func TestGoVersions(t *testing.T) {
	t.Chdir(moduleRoot)
	floor := goVersionMatch(t, goVersionLine, "go.mod")
	fixtures, err := filepath.Glob("internal/testhost/testdata/*/go.mod")
	if err != nil {
		t.Fatal(err)
	}
	mods := append([]string{"go.mod", "benchmark/go.mod"}, fixtures...)
	for _, mod := range mods[1:] {
		if got := goVersionMatch(t, goVersionLine, mod); compareGoVersions(got, floor) < 0 {
			t.Errorf("%s declares Go %s, below the floor %s", mod, got, floor)
		}
	}
	for _, mod := range mods {
		if goToolchain.MatchString(goVersionFile(t, mod)) {
			t.Errorf("%s sets a toolchain line, which raises every consumer to one toolchain", mod)
		}
	}
	if got := goVersionMatch(t, minimumGo, "cmd/nsgo/doctor.go"); got != floor {
		t.Errorf("cmd/nsgo/doctor.go builds apps with Go %s, not the floor %s", got, floor)
	}
	if got := goVersionMatch(t, supportedGo, "docs/go-versions.md"); got != floor {
		t.Errorf("docs/go-versions.md supports Go %s, not the floor %s", got, floor)
	}

	pages := []string{"README.md", "skills/nsgo/SKILL.md", "docs/architecture/tool.md"}
	for _, pattern := range []string{"docs/readme/README.*.md", "docs/public/*/getting-started.md", "docs/public/*/contributing.md"} {
		found, err := filepath.Glob(pattern)
		if err != nil || len(found) == 0 {
			t.Fatalf("no %s: %v", pattern, err)
		}
		pages = append(pages, found...)
	}
	for _, page := range pages {
		if !strings.Contains(goVersionFile(t, page), floor) {
			t.Errorf("%s does not state Go %s", page, floor)
		}
	}
}

func goVersionFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func goVersionMatch(t *testing.T, re *regexp.Regexp, name string) string {
	t.Helper()
	m := re.FindStringSubmatch(goVersionFile(t, name))
	if m == nil {
		t.Fatalf("%s does not match %s", name, re)
	}
	return m[1]
}

// compareGoVersions compares x.y.z versions whose parts are numeric.
func compareGoVersions(a, b string) int {
	ap, bp := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(ap) && i < len(bp); i++ {
		x, _ := strconv.Atoi(ap[i])
		y, _ := strconv.Atoi(bp[i])
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
	}
	return len(ap) - len(bp)
}
