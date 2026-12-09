package diff

import "testing"

// A binary patch has no ---/+++ lines, so its paths come from the
// diff --git line: spaces are unquoted there, and special characters are
// C-quoted.
func TestPatchPathsWithSpacesAndQuotes(t *testing.T) {
	patch := "diff --git a/my file.bin b/my file.bin\n" +
		"index 1111111..2222222 100644\n" +
		"Binary files a/my file.bin and b/my file.bin differ\n" +
		"diff --git \"a/\\346\\227\\245.txt\" \"b/\\346\\227\\245.txt\"\n" +
		"Binary files differ\n" +
		"diff --git \"a/tab\\tname\" \"b/tab\\tname\"\n" +
		"Binary files differ\n"
	files, err := parsePatch(patch)
	if err != nil || len(files) != 3 {
		t.Fatalf("files %d, err %v", len(files), err)
	}
	for i, want := range []string{"my file.bin", "日.txt", "tab\tname"} {
		if f := files[i]; f.oldPath != want || f.path != want {
			t.Errorf("file %d paths = %q, %q, want %q", i, f.oldPath, f.path, want)
		}
	}
}

func TestSplitGitHeader(t *testing.T) {
	for _, c := range []struct{ in, old, path string }{
		{`a/one b/one`, "a/one", "b/one"},
		{`a/my file b/my file`, "a/my file", "b/my file"},
		{`"a/pa th" "b/pa th"`, "a/pa th", "b/pa th"},
		{`a/old "b/new path"`, "a/old", "b/new path"},
		{`"a/x" b/y`, "a/x", "b/y"},
		{`"a/a\"b" "b/a\"b"`, `a/a"b`, `b/a"b`},
		{`"a/a\\b" "b/a\\b"`, `a/a\b`, `b/a\b`},
	} {
		old, path, ok := splitGitHeader(c.in)
		if !ok || old != c.old || path != c.path {
			t.Errorf("splitGitHeader(%q) = %q, %q, %v; want %q, %q", c.in, old, path, ok, c.old, c.path)
		}
	}
}
