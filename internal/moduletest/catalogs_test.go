package moduletest

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// shippedCatalogLanguages are the non-source languages every built-in NSGo
// package catalog must ship in full alongside en.yaml (#4073).
var shippedCatalogLanguages = []string{"ja", "zh-Hans"}

// TestCatalogsShippedLanguages verifies that every built-in NSGo package
// catalog under the module ships every required language, defines every key
// present in en.yaml (with no extra or empty entries), and preserves every
// placeholder argument name.
func TestCatalogsShippedLanguages(t *testing.T) {
	var dirs []string
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "examples", "testdata", "vendor", "website", "node_modules":
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() == "en.yaml" && filepath.Base(filepath.Dir(path)) == "locales" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(dirs)

	wantDirs := []string{
		"base/locales",
		"base/terminal/locales",
		"base/textview/locales",
		"desktop/locales",
		"internal/dev/locales",
		"mobile/locales",
		"ui/chat/locales",
		"updater/locales",
	}
	var gotRel []string
	for _, dir := range dirs {
		rel, err := filepath.Rel(moduleRoot, dir)
		if err != nil {
			t.Fatal(err)
		}
		gotRel = append(gotRel, filepath.ToSlash(rel))
	}
	for _, want := range wantDirs {
		if !slices.Contains(gotRel, want) {
			t.Fatalf("expected built-in catalog %s not found; found %v", want, gotRel)
		}
	}

	for _, dir := range dirs {
		rel, _ := filepath.Rel(moduleRoot, dir)
		rel = filepath.ToSlash(rel)
		t.Run(rel, func(t *testing.T) {
			enMsgs := readCatalogMessages(t, filepath.Join(dir, "en.yaml"))
			if len(enMsgs) == 0 {
				t.Fatalf("%s/en.yaml has no messages", rel)
			}
			for _, lang := range shippedCatalogLanguages {
				path := filepath.Join(dir, lang+".yaml")
				if _, err := os.Stat(path); err != nil {
					t.Errorf("%s is missing shipped catalog %s.yaml: %v", rel, lang, err)
					continue
				}
				msgs := readCatalogMessages(t, path)
				for _, key := range slices.Sorted(maps.Keys(enMsgs)) {
					enText := enMsgs[key]
					gotText, ok := msgs[key]
					if !ok {
						t.Errorf("%s/%s.yaml is missing key %q", rel, lang, key)
						continue
					}
					if strings.TrimSpace(gotText) == "" {
						t.Errorf("%s/%s.yaml has empty message for key %q", rel, lang, key)
						continue
					}
					enArgs := extractICUArgs(enText)
					gotArgs := extractICUArgs(gotText)
					if !slices.Equal(enArgs, gotArgs) {
						t.Errorf("%s/%s.yaml key %q placeholders = %v, want %v (en=%q, %s=%q)",
							rel, lang, key, gotArgs, enArgs, enText, lang, gotText)
					}
				}
				for _, key := range slices.Sorted(maps.Keys(msgs)) {
					if _, ok := enMsgs[key]; !ok {
						t.Errorf("%s/%s.yaml has extra key %q not in en.yaml", rel, lang, key)
					}
				}
			}
		})
	}
}

func readCatalogMessages(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	msgs := map[string]string{}
	if len(doc.Content) == 0 {
		return msgs
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		t.Fatalf("%s: expected YAML mapping", path)
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		k, v := root.Content[i].Value, root.Content[i+1]
		if strings.ContainsAny(k, "/.") {
			continue
		}
		switch v.Kind {
		case yaml.ScalarNode:
			msgs[k] = v.Value
		case yaml.MappingNode:
			for j := 0; j+1 < len(v.Content); j += 2 {
				if v.Content[j].Value == "message" {
					msgs[k] = v.Content[j+1].Value
					break
				}
			}
		}
	}
	return msgs
}

// extractICUArgs returns the sorted unique ICU MessageFormat argument names
// referenced by msg, handling single-quoted escapes and nested choice bodies.
func extractICUArgs(msg string) []string {
	seen := map[string]bool{}
	collectICUArgs(msg, 0, len(msg), seen)
	return slices.Sorted(maps.Keys(seen))
}

func collectICUArgs(s string, i, end int, seen map[string]bool) int {
	for i < end {
		switch s[i] {
		case '\'':
			if i+1 < end && s[i+1] == '\'' {
				i += 2
				continue
			}
			if i+1 < end && (s[i+1] == '{' || s[i+1] == '}' || s[i+1] == '#') {
				i += 2
				for i < end {
					if s[i] == '\'' {
						if i+1 < end && s[i+1] == '\'' {
							i += 2
							continue
						}
						i++
						break
					}
					i++
				}
				continue
			}
			i++
		case '}':
			return i + 1
		case '{':
			i++
			start := i
			for i < end && s[i] != ',' && s[i] != '}' {
				i++
			}
			if name := strings.TrimSpace(s[start:i]); name != "" {
				seen[name] = true
			}
			if i >= end {
				return i
			}
			if s[i] == '}' {
				i++
				continue
			}
			// Read argument kind after comma.
			i++
			kindStart := i
			for i < end && s[i] != ',' && s[i] != '}' {
				i++
			}
			kind := strings.TrimSpace(s[kindStart:i])
			if i >= end {
				return i
			}
			if s[i] == '}' {
				i++
				continue
			}
			// Advance past comma into style or choice cases.
			i++
			if kind == "plural" || kind == "selectordinal" || kind == "select" {
				for i < end {
					for i < end && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
						i++
					}
					if i >= end {
						break
					}
					if s[i] == '}' {
						i++
						break
					}
					// Skip case selector (e.g. "=0", "one", "other", "offset:1").
					for i < end && s[i] != '{' && s[i] != '}' && s[i] != ' ' && s[i] != '\t' && s[i] != '\n' && s[i] != '\r' {
						i++
					}
					for i < end && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
						i++
					}
					if i < end && s[i] == '{' {
						i = collectICUArgs(s, i+1, end, seen)
					}
				}
			} else {
				for i < end && s[i] != '}' {
					i++
				}
				if i < end && s[i] == '}' {
					i++
				}
			}
		default:
			i++
		}
	}
	return i
}
