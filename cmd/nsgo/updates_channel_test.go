package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

func TestUpdateInterval(t *testing.T) {
	p, _ := updatingProject(t, ", interval: 6h")
	if flags := strings.Join(p.updateLdflags([]string{"GOOS=linux", "GOARCH=amd64"}), " "); !strings.Contains(flags, "internal/backend.updateInterval=21600") {
		t.Errorf("ldflags %s lack the interval", flags)
	}
	if plist := p.sparklePlist("macos_arm64"); !strings.Contains(plist, "<key>SUScheduledCheckInterval</key><integer>21600</integer>") {
		t.Errorf("Info.plist's %s lacks the interval", plist)
	}
	p, _ = updatingProject(t, "")
	if flags := strings.Join(p.updateLdflags([]string{"GOOS=linux", "GOARCH=amd64"}), " "); strings.Contains(flags, "updateInterval") {
		t.Errorf("the default interval sets %s", flags)
	}
	if plist := p.sparklePlist("macos_arm64"); strings.Contains(plist, "SUScheduledCheckInterval") {
		t.Errorf("the default interval sets %s", plist)
	}
	if got := p.UpdatesInterval(); got != 24*time.Hour {
		t.Errorf("default interval %v", got)
	}
}

func TestReleaseChannelAndPhasedRollout(t *testing.T) {
	p, key := updatingProject(t, "")
	t.Setenv("NSGO_UPDATES_KEY", updatekey.EncodeSecret(key))
	for _, bad := range []struct {
		channel string
		rollout time.Duration
	}{{"be ta", 0}, {"../beta", 0}, {"", -time.Hour}, {"", time.Millisecond}} {
		p.releaseChannel, p.phasedRollout = bad.channel, bad.rollout
		if err := p.checkUpdateFeed("linux_x64"); err == nil {
			t.Errorf("-release-channel %q -phased-rollout %v accepted", bad.channel, bad.rollout)
		}
	}
	// GitHub's latest release holds the default stream's appcasts, so a channel needs a feed of the author's.
	p.releaseChannel, p.phasedRollout = "beta", 24*time.Hour
	if err := p.checkUpdateFeed("linux_x64"); err == nil {
		t.Error("-release-channel accepted with the default GitHub feed")
	}
	p.Updates.Feed = "https://example.com/hello/"
	if err := p.checkUpdateFeed("linux_x64"); err != nil {
		t.Fatal(err)
	}
	if err := p.cleanReleaseDir(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"hello-1.2.0-linux-x64.deb": "deb", "hello-1.2.0-windows-x64-setup.exe": "setup"})
	if err := p.releaseInstaller("linux_x64", filepath.Join(dir, "hello-1.2.0-linux-x64.deb")); err != nil {
		t.Fatal(err)
	}
	if err := p.releaseInstaller("windows_x64", filepath.Join(dir, "hello-1.2.0-windows-x64-setup.exe")); err != nil {
		t.Fatal(err)
	}
	linux, err := os.ReadFile(filepath.Join(p.releaseDir(), "appcast-linux_x64.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<sparkle:channel>beta</sparkle:channel>", "<sparkle:phasedRolloutInterval>86400</sparkle:phasedRolloutInterval>"} {
		if !strings.Contains(string(linux), want) {
			t.Errorf("appcast lacks %s:\n%s", want, linux)
		}
	}
	// The backends' reader offers it to the beta channel alone, and to the last group only six intervals on.
	if items, err := updates.ParseAppcastItems(linux, driver.UpdateRequest{}, time.Now()); err != nil || len(items) != 0 {
		t.Errorf("the default stream was offered %+v, %v", items, err)
	}
	if items, err := updates.ParseAppcastItems(linux, driver.UpdateRequest{Channel: "beta", Phased: true, RolloutID: 6}, time.Now()); err != nil || len(items) != 0 {
		t.Errorf("the last group was offered %+v, %v on its first day", items, err)
	}
	if items, err := updates.ParseAppcastItems(linux, driver.UpdateRequest{Channel: "beta", Phased: true, RolloutID: 6}, time.Now().Add(6*24*time.Hour)); err != nil || len(items) == 0 {
		t.Errorf("the last group was not offered the release six days on: %v", err)
	}
	// WinSparkle reads no sparkle:channel, so Windows has the channel's own appcast, which updates.ChannelFeed names.
	if _, err := os.Stat(filepath.Join(p.releaseDir(), "appcast-windows_x64.xml")); err == nil {
		t.Error("a beta release wrote the default Windows appcast")
	}
	want := filepath.Base(updates.ChannelFeed(p.appcastURL("windows_x64"), "beta"))
	if _, err := os.Stat(filepath.Join(p.releaseDir(), want)); err != nil {
		t.Errorf("no %s: %v", want, err)
	}
}
