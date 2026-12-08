package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadKeyboardDefaults(t *testing.T) {
	dir := t.TempDir()
	yaml := `name: PinyinIME
id: dev.example.pinyin
keyboard:
  main: ./cmd/keyboard
sign:
  keyboard_profile: certs/Keyboard.mobileprovision
`
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Keyboard == nil {
		t.Fatal("Keyboard is nil")
	}
	if cfg.Keyboard.Main != "./cmd/keyboard" {
		t.Errorf("Main = %q, want ./cmd/keyboard", cfg.Keyboard.Main)
	}
	if cfg.Keyboard.ID != "dev.example.pinyin.keyboard" {
		t.Errorf("ID = %q, want dev.example.pinyin.keyboard", cfg.Keyboard.ID)
	}
	if cfg.Keyboard.Name != "PinyinIME" {
		t.Errorf("Name = %q, want PinyinIME", cfg.Keyboard.Name)
	}
	if cfg.Keyboard.Language != "mul" {
		t.Errorf("Language = %q, want mul", cfg.Keyboard.Language)
	}
	if cfg.Keyboard.Layout != "default" {
		t.Errorf("Layout = %q, want default", cfg.Keyboard.Layout)
	}
	if !cfg.Keyboard.IsASCIICapable() {
		t.Error("IsASCIICapable = false, want true by default")
	}
	if cfg.Keyboard.OpenAccess {
		t.Error("OpenAccess = true, want false by default")
	}
	wantProfile := filepath.Join(dir, "certs/Keyboard.mobileprovision")
	if cfg.Sign.KeyboardProfile != wantProfile {
		t.Errorf("Sign.KeyboardProfile = %q, want %q", cfg.Sign.KeyboardProfile, wantProfile)
	}
}

func TestLoadKeyboardExplicit(t *testing.T) {
	dir := t.TempDir()
	yaml := `name: MyIME
id: dev.example.ime
keyboard:
  main: ./cmd/ime
  id: dev.example.ime.zh
  name: Chinese Input
  language: zh-Hans
  open_access: true
  ascii_capable: false
  layout: us
  symbol: 拼
  description: Pinyin input method
`
	if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	kb := cfg.Keyboard
	if kb.ID != "dev.example.ime.zh" || kb.Name != "Chinese Input" || kb.Language != "zh-Hans" {
		t.Fatalf("Keyboard = %+v", kb)
	}
	if !kb.OpenAccess || kb.IsASCIICapable() {
		t.Fatalf("OpenAccess=%v IsASCIICapable=%v", kb.OpenAccess, kb.IsASCIICapable())
	}
	if kb.Layout != "us" || kb.Symbol != "拼" || kb.Description != "Pinyin input method" {
		t.Fatalf("IBus metadata = %+v", kb)
	}
}

func TestLoadKeyboardValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "missing main",
			yaml: "name: App\nid: dev.example.app\nkeyboard:\n  language: en\n",
			want: "keyboard.main",
		},
		{
			name: "wildcard main",
			yaml: "name: App\nid: dev.example.app\nkeyboard:\n  main: ./...\n",
			want: "keyboard.main",
		},
		{
			name: "id outside app id",
			yaml: "name: App\nid: dev.example.app\nkeyboard:\n  main: ./kb\n  id: com.other.kb\n",
			want: "not under the app's ID",
		},
		{
			name: "collides with widgets",
			yaml: "name: App\nid: dev.example.app\nwidgets:\n  - kind: Counter\n    name: Counter\nkeyboard:\n  main: ./kb\n  id: dev.example.app.widgets\n",
			want: "collides with the widget extension",
		},
		{
			name: "collides with share",
			yaml: "name: App\nid: dev.example.app\napple:\n  share_types: [public.plain-text]\nkeyboard:\n  main: ./kb\n  id: dev.example.app.share\n",
			want: "collides with the share extension",
		},
		{
			name: "invalid language",
			yaml: "name: App\nid: dev.example.app\nkeyboard:\n  main: ./kb\n  language: \"en us\"\n",
			want: "keyboard.language",
		},
		{
			name: "invalid layout",
			yaml: "name: App\nid: dev.example.app\nkeyboard:\n  main: ./kb\n  layout: \"us bad\"\n",
			want: "keyboard.layout",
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
