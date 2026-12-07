package core

import "testing"

// A Go frame's site is its file's directory and name whether the build kept absolute paths or trimmed them to module paths (-trimpath), while a script's relative path stays whole.
func TestSitesNameTheFileTheSameWithAndWithoutTrimpath(t *testing.T) {
	for _, tc := range []struct {
		name, file, want string
		site             func(string, int) string
	}{
		{"absolute", "/home/dev/app/ui/view.go", "ui/view.go:12", fileSite},
		{"trimmed", "example.com/app/ui/view.go", "ui/view.go:12", fileSite},
		{"trimmed module root", "example.com/app/main.go", "app/main.go:12", fileSite},
		{"trimmed versioned module", "github.com/x/lib@v1.2.0/view.go", "lib@v1.2.0/view.go:12", fileSite},
		{"windows", "C:/Users/dev/app/ui/view.go", "ui/view.go:12", fileSite},
		{"bare name", "view.go", "view.go:12", fileSite},
		{"script relative", "src/app/main.js", "src/app/main.js:12", scriptFileSite},
		{"script absolute", "/home/dev/app/src/main.js", "src/main.js:12", scriptFileSite},
	} {
		if got := tc.site(tc.file, 12); got != tc.want {
			t.Errorf("%s: site of %q = %q, want %q", tc.name, tc.file, got, tc.want)
		}
	}
}
