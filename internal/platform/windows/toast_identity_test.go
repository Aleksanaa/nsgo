package windows

import (
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestToastActivationPreservesCompleteIDs(t *testing.T) {
	for _, id := range []string{"chat:42", " chat:42 \t\n", "\u3000", "a;b&n=2;id=c", "日本語 🦊 ", strings.Repeat("long-id:", 40)} {
		for _, launch := range []string{toastLaunch(id), "id=" + id} {
			got, action, press := parseToastActivationArgs(launch)
			if got != id || action != "" || press != launch {
				t.Errorf("parse %q = (%q, %q, %q), want (%q, \"\", %q)", launch, got, action, press, id, launch)
			}
		}
	}
}

func TestToastActionLaunchCarriesTheActionAndTheID(t *testing.T) {
	for _, id := range []string{"chat:42", "a;b&n=2;id=c", "日本語 🦊 "} {
		launch := toastLaunch(id)
		for _, action := range []string{"allow", "a;id=x", "100% ✓", " "} {
			args := toastActionLaunch(launch, action)
			got, gotAction, press := parseToastActivationArgs(args)
			if got != id || gotAction != action || press != args || press == launch {
				t.Errorf("parse %q = (%q, %q, %q), want (%q, %q, %q)", args, got, gotAction, press, id, action, args)
			}
		}
	}
	if id, action, _ := parseToastActivationArgs("n=1;a=%zz;id=x"); id != "" || action != "" {
		t.Errorf("a malformed action parsed as (%q, %q)", id, action)
	}
}

func TestToastIdentityBoundsTagsWithoutCollidingWithShortIDs(t *testing.T) {
	ids := []string{"chat:42", strings.Repeat("x", 17), strings.Repeat("x", 64), strings.Repeat("x", 1000), strings.Repeat("🦊", 9)}
	seen := map[[2]string]string{}
	for _, id := range ids {
		tag, group := toastIdentity(id)
		if n := len(utf16.Encode([]rune(tag))); n == 0 || n > 16 {
			t.Fatalf("%q has a %d-unit tag", id, n)
		}
		if old, ok := seen[[2]string{tag, group}]; ok {
			t.Fatalf("%q and %q share an identity", id, old)
		}
		seen[[2]string{tag, group}] = id
		if tag2, group2 := toastIdentity(id); tag2 != tag || group2 != group {
			t.Fatal("identity changed across calls")
		}
		if !toastMatches(id, tag, group) || !toastMatches(id, id, toastGroup) {
			t.Fatal("close does not match current and legacy identities")
		}
		if group == toastLongGroup {
			shortTag, shortGroup := toastIdentity(tag)
			if shortTag != tag || shortGroup == group || toastMatches(tag, tag, group) {
				t.Fatal("a short app ID collided with a generated tag")
			}
		}
		if toastMatches(id, tag, "another-framework") {
			t.Fatal("close matched another framework's group")
		}
	}
	if !toastMatches("", "any", toastGroup) || !toastMatches("", "any", toastLongGroup) || toastMatches("", "any", "other") {
		t.Fatal("close-all must match both owned groups only")
	}
}

func TestToastAppID(t *testing.T) {
	if got := toastAppID(""); got != "dev.nsgo.app" {
		t.Fatalf("toastAppID(empty) = %q, want dev.nsgo.app", got)
	}
	if got := toastAppID("moe.aleksana.crychic"); got != "moe.aleksana.crychic" {
		t.Fatalf("toastAppID(explicit) = %q, want moe.aleksana.crychic", got)
	}
}

func TestNotificationPermissionFromSetting(t *testing.T) {
	tests := []struct {
		name    string
		hr      uintptr
		setting int32
		want    int
	}{
		{"enabled", 0, 0, driver.NotificationsGranted},
		{"disabled for app", 0, 1, driver.NotificationsDenied},
		{"disabled for user", 0, 2, driver.NotificationsDenied},
		{"disabled by policy", 0, 3, driver.NotificationsDenied},
		{"first run missing settings entry", uintptr(hrToastSettingNotFound), 0, driver.NotificationsGranted},
		{"other failure", 0x80004005, 0, driver.NotificationsUnavailable},
	}
	for _, tt := range tests {
		if got := notificationPermissionFromSetting(tt.hr, tt.setting); got != tt.want {
			t.Errorf("%s: notificationPermissionFromSetting(%#x, %d) = %d, want %d", tt.name, tt.hr, tt.setting, got, tt.want)
		}
	}
}
