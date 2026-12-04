package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParsePlugins(t *testing.T) {
	load := func(plugins string) (*Config, error) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte("name: App\nplugins:\n"+plugins), 0o644); err != nil {
			t.Fatal(err)
		}
		return Load(dir)
	}
	cfg, err := load("  github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx:\n    limits: default\n  example.com/lint/v2:\n")
	if err != nil {
		t.Fatal(err)
	}
	plugins, err := cfg.ParsePlugins()
	if err != nil || len(plugins) != 2 {
		t.Fatalf("plugins %+v, %v", plugins, err)
	}
	if p := plugins[0]; p.Name != "lint" || p.Tool != "example.com/lint/v2" || p.Settings != nil {
		t.Errorf("first %+v", p)
	}
	if p := plugins[1]; p.Name != "tsx" || p.Settings.(map[string]any)["limits"] != "default" {
		t.Errorf("second %+v", p)
	}
	for plugins, want := range map[string]string{
		"  not a path:\n": "is not a tool's package path",
		"  example.com/fmt:\n  example.com/x/nsgo-fmt:\n": "are both named fmt",
		"  example.com/nsgo-reload:\n":                    "is no plugin's name",
	} {
		if _, err := load(plugins); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", plugins, err, want)
		}
	}
}
