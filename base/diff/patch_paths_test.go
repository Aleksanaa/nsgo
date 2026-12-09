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

func TestPatchTextPathsWithQuotes(t *testing.T) {
	patch := "diff --git \"a/\\346\\227\\245.txt\" \"b/\\346\\227\\245.txt\"\n" +
		"--- \"a/\\346\\227\\245.txt\"\t2026-01-01\n" +
		"+++ \"b/\\346\\227\\245.txt\"\t2026-01-01\n" +
		"@@ -1 +1 @@\n" +
		"-old\n" +
		"+new\n" +
		"diff --git \"a/tab\\tname\" \"b/\\346\\226\\260\\tname\"\n" +
		"similarity index 100%\n" +
		"rename from \"tab\\tname\"\n" +
		"rename to \"\\346\\226\\260\\tname\"\n"
	files, err := parsePatch(patch)
	if err != nil || len(files) != 2 {
		t.Fatalf("files %d, err %v", len(files), err)
	}
	if files[0].oldPath != "日.txt" || files[0].path != "日.txt" {
		t.Errorf("text quoted paths = %q, %q; want 日.txt", files[0].oldPath, files[0].path)
	}
	if files[1].status != FileRenamed || files[1].oldPath != "tab\tname" || files[1].path != "新\tname" {
		t.Errorf("renamed quoted paths = %v %q -> %q", files[1].status, files[1].oldPath, files[1].path)
	}
}

func TestSplitGitHeader(t *testing.T) {
	for _, c := range []struct{ in, old, path string }{
		{`a/one b/one`, "a/one", "b/one"},
		{`a/my file b/my file`, "a/my file", "b/my file"},
		{`a/dir b/file.txt b/dir b/file.txt`, "a/dir b/file.txt", "b/dir b/file.txt"},
		{`one two`, "one", "two"},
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
	if _, _, ok := splitGitHeader(`"a/x"b/y`); ok {
		t.Error(`splitGitHeader("a/x"b/y) succeeded without a separating space`)
	}
}
