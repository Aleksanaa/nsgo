package parse

import "testing"

func TestYAML(t *testing.T) {
	t.Run("block_and_flow", func(t *testing.T) {
		doc := `---
# leading comment
radius: 12.5 # inline comment
sans: "Inter, 'Helvetica Neue'"
mono: 'JetBrains Mono' # single quoted
light:
  accent: "#112233"
  inset: '#445566'
  tag: foo#bar # trailing comment
  empty: ""
  nullVal: # comment means null
dark: { text: white, muted: 'rgb(0 0 0 / 0.5)', }
list:
  - 1
  - 2.5
  - [true, false, null]
...
`
		got, err := YAML([]byte(doc))
		if err != nil {
			t.Fatalf("YAML: %v", err)
		}
		m, ok := got.(map[string]any)
		if !ok {
			t.Fatalf("root = %T, want map[string]any", got)
		}
		if m["radius"] != 12.5 {
			t.Errorf("radius = %#v, want 12.5", m["radius"])
		}
		if m["sans"] != "Inter, 'Helvetica Neue'" {
			t.Errorf("sans = %#v", m["sans"])
		}
		if m["mono"] != "JetBrains Mono" {
			t.Errorf("mono = %#v", m["mono"])
		}
		light := m["light"].(map[string]any)
		if light["accent"] != "#112233" || light["inset"] != "#445566" || light["tag"] != "foo#bar" || light["empty"] != "" || light["nullVal"] != nil {
			t.Errorf("light = %#v", light)
		}
		dark := m["dark"].(map[string]any)
		if dark["text"] != "white" || dark["muted"] != "rgb(0 0 0 / 0.5)" {
			t.Errorf("dark = %#v", dark)
		}
		list := m["list"].([]any)
		if len(list) != 3 || list[0] != 1 || list[1] != 2.5 {
			t.Errorf("list = %#v", list)
		}
		inner := list[2].([]any)
		if len(inner) != 3 || inner[0] != true || inner[1] != false || inner[2] != nil {
			t.Errorf("inner = %#v", inner)
		}
	})

	t.Run("json_escapes", func(t *testing.T) {
		got, err := YAML([]byte(`{"a": "hi\n\"there\"\u0021\uD83D\uDE00", "": "empty-key"}`))
		if err != nil {
			t.Fatalf("YAML: %v", err)
		}
		m := got.(map[string]any)
		if m["a"] != "hi\n\"there\"!😀" || m[""] != "empty-key" {
			t.Errorf("m = %#v", m)
		}
	})

	t.Run("empty_and_bom", func(t *testing.T) {
		got, err := YAML([]byte("\uFEFF# comment only\n"))
		if err != nil || got != nil {
			t.Fatalf("YAML empty = %#v, %v; want nil, nil", got, err)
		}
		got, err = YAML([]byte("---\n...\n"))
		if err != nil || got != nil {
			t.Fatalf("YAML empty doc = %#v, %v; want nil, nil", got, err)
		}
	})

	t.Run("errors", func(t *testing.T) {
		for _, bad := range []string{
			"\xff\xfe",
			`{"a": `,
			`{"a": [1, 2}`,
			`"unterminated`,
			`'unterminated`,
			"a: 1\n  b: 2\n",
			"a: \"ok\" trailing",
		} {
			if _, err := YAML([]byte(bad)); err == nil {
				t.Errorf("YAML(%q): expected error", bad)
			}
		}
	})
}

func TestStringMap(t *testing.T) {
	got, err := StringMap(map[string]any{
		"color": "#fff",
		"size":  14,
		"ratio": 1.5,
		"flag":  true,
		"empty": nil,
	}, "tokens")
	if err != nil {
		t.Fatalf("StringMap: %v", err)
	}
	if got["color"] != "#fff" || got["size"] != "14" || got["ratio"] != "1.5" || got["flag"] != "true" || got["empty"] != "" {
		t.Fatalf("StringMap = %#v", got)
	}
	if got, err := StringMap(nil, "nil"); err != nil || got != nil {
		t.Fatalf("StringMap(nil) = %#v, %v", got, err)
	}
	if _, err := StringMap([]any{1}, "bad"); err == nil {
		t.Fatal("StringMap(slice): expected error")
	}
	if _, err := StringMap(map[string]any{"nested": map[string]any{}}, "bad"); err == nil {
		t.Fatal("StringMap(nested map): expected error")
	}
}
