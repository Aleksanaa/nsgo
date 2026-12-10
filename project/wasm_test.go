package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadWasmSplitConfig(t *testing.T) {
	dir := t.TempDir()
	yaml := `name: Demo
id: com.example.demo
wasm:
  split: always
  mode: memregs
  max_chunk_bytes: 1500000
  externalize_data: true
  chunks:
    - name: editor
      packages:
        - github.com/nsgo-dev/nsgo/ui/editor
      symbols:
        - main.editorPage
      subpackage: edit_assets
`
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Wasm.Split != "always" || cfg.Wasm.Mode != "memregs" || cfg.Wasm.MaxChunkBytes != 1500000 || !cfg.Wasm.ExternalizeData {
		t.Fatalf("Wasm = %+v", cfg.Wasm)
	}
	if len(cfg.Wasm.Chunks) != 1 || cfg.Wasm.Chunks[0].Name != "editor" || cfg.Wasm.Chunks[0].Subpackage != "edit_assets" {
		t.Fatalf("Wasm.Chunks = %+v", cfg.Wasm.Chunks)
	}
}

func TestLoadWasmSplitConfigRefused(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "bad_split",
			yaml: "name: Demo\nid: com.example.demo\nwasm:\n  split: maybe\n",
			want: "wasm.split",
		},
		{
			name: "bad_mode",
			yaml: "name: Demo\nid: com.example.demo\nwasm:\n  mode: invalid\n",
			want: "wasm.mode",
		},
		{
			name: "tiny_chunk_size",
			yaml: "name: Demo\nid: com.example.demo\nwasm:\n  max_chunk_bytes: 1024\n",
			want: "wasm.max_chunk_bytes",
		},
		{
			name: "empty_chunk_targets",
			yaml: "name: Demo\nid: com.example.demo\nwasm:\n  chunks:\n    - name: editor\n",
			want: "list at least one",
		},
		{
			name: "duplicate_chunk_case_insensitive",
			yaml: "name: Demo\nid: com.example.demo\nwasm:\n  chunks:\n    - name: Editor\n      packages: [a]\n    - name: editor\n      packages: [b]\n",
			want: "same chunk",
		},
		{
			name: "bad_chunk_name",
			yaml: "name: Demo\nid: com.example.demo\nwasm:\n  chunks:\n    - name: ../evil\n      packages: [a]\n",
			want: "letters, digits",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(tc.yaml), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load err = %v, want substring %q", err, tc.want)
			}
		})
	}
}
