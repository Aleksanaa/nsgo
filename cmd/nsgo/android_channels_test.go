package main

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
)

func TestResolveAndroidChannels(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": `name: StarGame
id: dev.example.stargame
version: 1.0.0
android:
  channels:
    taptap: {}
    appgallery: {}
    xiaomi:
      min_sdk: 29
`,
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}

	p.androidChannel = "all"
	got, err := p.resolveAndroidChannels()
	if err != nil {
		t.Fatalf("resolve all: %v", err)
	}
	if want := []string{"appgallery", "taptap", "xiaomi"}; !slices.Equal(got, want) {
		t.Fatalf("resolve all = %v, want %v", got, want)
	}

	p.androidChannel = "xiaomi,appgallery,xiaomi"
	got, err = p.resolveAndroidChannels()
	if err != nil {
		t.Fatalf("resolve list: %v", err)
	}
	if want := []string{"xiaomi", "appgallery"}; !slices.Equal(got, want) {
		t.Fatalf("resolve list = %v, want %v", got, want)
	}

	p.androidChannel = "unknown"
	if _, err := p.resolveAndroidChannels(); err == nil || !strings.Contains(err.Error(), "unknown channel") {
		t.Fatalf("expected unknown channel error, got %v", err)
	}
}

func TestCheckAndroidChannelTargets(t *testing.T) {
	if err := checkAndroidChannelTargets([]string{"android_arm64"}); err != nil {
		t.Fatalf("android_arm64: %v", err)
	}
	if err := checkAndroidChannelTargets([]string{"android_x64"}); err != nil {
		t.Fatalf("android_x64: %v", err)
	}
	if err := checkAndroidChannelTargets([]string{"android_universal"}); err == nil {
		t.Fatal("expected error for android_universal")
	}
	if err := checkAndroidChannelTargets([]string{"ios"}); err == nil {
		t.Fatal("expected error for ios only")
	}
}

func TestWriteAndroidChannelAPKs(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": `name: StarGame
id: dev.example.stargame
version: 1.5.0
build_number: 10500
android:
  channels:
    appgallery: {}
    xiaomi:
      min_sdk: 29
      exclude_resources:
        - play-only/
    oppo: {}
    vivo: {}
    taptap: {}
`,
		"resources/shared.txt":       "hello",
		"resources/play-only/ad.txt": "play-only-content",
	})
	p, err := load(dir)
	if err != nil {
		t.Fatal(err)
	}
	p.Release = true
	p.androidChannel = "all"

	channels, err := p.resolveAndroidChannels()
	if err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	baseFiles := []apk.File{
		{Name: "classes.dex", Data: []byte("dex")},
		{Name: "lib/arm64-v8a/libnsgo.so", Data: []byte("elf")},
	}
	built, err := writeAndroidChannelAPKs(context.Background(), p, outDir, baseFiles, nil, channels)
	if err != nil {
		t.Fatalf("writeAndroidChannelAPKs: %v", err)
	}
	if len(built) != 5 {
		t.Fatalf("built %d APKs, want 5", len(built))
	}

	for _, name := range channels {
		apkPath := built[name]
		f, err := os.Open(apkPath)
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			t.Fatal(err)
		}
		id, err := apk.ReadAPKIdentity(f, info.Size())
		if err != nil {
			f.Close()
			t.Fatalf("ReadAPKIdentity(%s): %v", name, err)
		}
		if id.Package != "dev.example.stargame" || id.VersionCode != 10500 || id.VersionName != "1.5.0" || id.Channel != name {
			f.Close()
			t.Fatalf("channel %s identity = %+v", name, id)
		}
		wantMinSDK := 28
		if name == "xiaomi" {
			wantMinSDK = 29
		}
		if id.MinSDK != wantMinSDK {
			f.Close()
			t.Fatalf("channel %s minSdkVersion = %d, want %d", name, id.MinSDK, wantMinSDK)
		}

		zr, err := zip.NewReader(f, info.Size())
		if err != nil {
			f.Close()
			t.Fatalf("zip(%s): %v", name, err)
		}
		hasShared, hasPlayOnly := false, false
		for _, entry := range zr.File {
			if entry.Name == "assets/shared.txt" {
				hasShared = true
			}
			if entry.Name == "assets/play-only/ad.txt" {
				hasPlayOnly = true
			}
		}
		f.Close()
		if !hasShared {
			t.Errorf("channel %s missing assets/shared.txt", name)
		}
		if name == "xiaomi" && hasPlayOnly {
			t.Errorf("xiaomi should exclude assets/play-only/ad.txt")
		}
		if name != "xiaomi" && !hasPlayOnly {
			t.Errorf("channel %s should include assets/play-only/ad.txt", name)
		}
	}
}
