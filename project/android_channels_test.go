package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAndroidChannelsValidation(t *testing.T) {
	write := func(t *testing.T, yaml string) (*Config, error) {
		t.Helper()
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "nsgo.yaml"), []byte(yaml), 0o644); err != nil {
			t.Fatal(err)
		}
		return Load(dir)
	}

	t.Run("valid channels with empty and override entries", func(t *testing.T) {
		cfg, err := write(t, `name: Game
id: dev.example.game
version: 1.2.0
android:
  channels:
    appgallery:
      app_id: "100123456"
    xiaomi:
      min_sdk: 29
      target_sdk: 35
      exclude_resources:
        - play-only/
        - debug.bin
    oppo: {}
    vivo:
    taptap: {}
`)
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		if len(cfg.Android.Channels) != 5 {
			t.Fatalf("channels = %d, want 5", len(cfg.Android.Channels))
		}
		if got := cfg.Android.Channels["appgallery"].AppID; got != "100123456" {
			t.Fatalf("appgallery app_id = %q, want 100123456", got)
		}
		if got := cfg.Android.Channels["xiaomi"]; got.MinSDK != 29 || got.TargetSDK != 35 || len(got.ExcludeResources) != 2 {
			t.Fatalf("xiaomi = %+v", got)
		}
	})

	cases := []struct {
		name string
		yaml string
		want string
	}{
		{
			name: "reserved all",
			yaml: "name: App\nandroid:\n  channels:\n    all: {}\n",
			want: "reserved",
		},
		{
			name: "uppercase channel name",
			yaml: "name: App\nandroid:\n  channels:\n    AppGallery: {}\n",
			want: "lowercase",
		},
		{
			name: "min_sdk below runtime floor",
			yaml: "name: App\nandroid:\n  channels:\n    xiaomi:\n      min_sdk: 26\n",
			want: "floor 28",
		},
		{
			name: "min_sdk exceeds target_sdk",
			yaml: "name: App\nandroid:\n  channels:\n    xiaomi:\n      min_sdk: 35\n      target_sdk: 34\n",
			want: "exceeds target_sdk",
		},
		{
			name: "negative target_sdk",
			yaml: "name: App\nandroid:\n  channels:\n    xiaomi:\n      target_sdk: -1\n",
			want: "must be positive",
		},
		{
			name: "invalid exclude_resources path",
			yaml: "name: App\nandroid:\n  channels:\n    xiaomi:\n      exclude_resources: [../secret]\n",
			want: "relative path",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := write(t, tc.yaml)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load err = %v, want substring %q", err, tc.want)
			}
		})
	}
}
