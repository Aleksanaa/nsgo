package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestAgeRangeCompile compiles the Declared Age Range helper library for the iOS simulator and checks its exported C symbols and weak linkage against DeclaredAgeRange.framework.
func TestAgeRangeCompile(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("needs Xcode")
	}
	if err := exec.Command("xcrun", "--find", "swiftc").Run(); err != nil {
		t.Skip("needs Xcode's swiftc")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	lib, err := compileAgeRange(t.Context(), iOS.sdkName(true), iOS.triple(true), "@rpath/"+ageRangeLib+".framework/"+ageRangeLib)
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("nm", "-gU", lib).Output()
	for _, sym := range []string{"_nsgo_agerange_start", "_nsgo_agerange_call"} {
		if err != nil || !strings.Contains(string(out), sym) {
			t.Errorf("the iOS library exports no %s: %v", sym, err)
		}
	}
	// DeclaredAgeRange is iOS 26+ while the app minimum is iOS 15, so it must be weak-linked if linked at all.
	otoolOut, err := exec.Command("otool", "-l", lib).Output()
	if err != nil {
		t.Fatalf("otool -l: %v", err)
	}
	if strings.Contains(string(otoolOut), "DeclaredAgeRange.framework") && !strings.Contains(string(otoolOut), "LC_LOAD_WEAK_DYLIB") {
		t.Errorf("DeclaredAgeRange.framework is not weak-linked in %s", lib)
	}
}

// TestAgeRangeOnlyWhereAsked checks that only iOS apps opting into ios.declared_age_range get the helper framework and entitlement; tvOS, App Clips and apps that do not opt in get neither.
func TestAgeRangeOnlyWhereAsked(t *testing.T) {
	app := t.TempDir()
	p := &project{ID: "dev.example.app"}
	if err := addIOSAgeRange(t.Context(), p, iOS, app, true); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(app); len(entries) != 0 {
		t.Errorf("an app without ios.declared_age_range got %v", entries)
	}
	if ents := p.xcodeEntitlements(false, false); ents[declaredAgeRangeEntitlement] != nil {
		t.Errorf("xcodeEntitlements without ios.declared_age_range = %v", ents)
	}
	granted := map[string]any{declaredAgeRangeEntitlement: true, "application-identifier": "TEAM.dev.example.app"}
	if err := p.claimDeclaredAgeRange(granted, granted); err != nil {
		t.Fatal(err)
	}
	if _, ok := granted[declaredAgeRangeEntitlement]; ok {
		t.Error("claimDeclaredAgeRange kept entitlement when ios.declared_age_range is false")
	}

	p.IOS.DeclaredAgeRange = true
	if err := addIOSAgeRange(t.Context(), p, tvOS, app, true); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(app); len(entries) != 0 {
		t.Errorf("tvOS got %v", entries)
	}
	if ents := p.xcodeEntitlements(false, false); ents[declaredAgeRangeEntitlement] != true {
		t.Errorf("xcodeEntitlements with ios.declared_age_range = %v, want %s=true", ents, declaredAgeRangeEntitlement)
	}
	if err := p.claimDeclaredAgeRange(map[string]any{}, map[string]any{"application-identifier": "TEAM.dev.example.app"}); err == nil || !strings.Contains(err.Error(), declaredAgeRangeEntitlement) {
		t.Errorf("claimDeclaredAgeRange without profile grant = %v, want entitlement error", err)
	}
	signed := map[string]any{"application-identifier": "TEAM.dev.example.app"}
	if err := p.claimDeclaredAgeRange(signed, map[string]any{declaredAgeRangeEntitlement: true}); err != nil {
		t.Fatal(err)
	}
	if signed[declaredAgeRangeEntitlement] != true {
		t.Errorf("signed entitlements = %v, want %s=true", signed, declaredAgeRangeEntitlement)
	}
	p.AppClip = &appClip{Name: "Clip", ID: "dev.example.app.Clip", Main: "./clip"}
	if p.clipProject().IOS.DeclaredAgeRange {
		t.Error("the App Clip claims ios.declared_age_range")
	}
	if _, err := os.Stat(filepath.Join(app, "Frameworks", ageRangeLib+".framework")); err == nil {
		t.Error("unexpected framework in app directory")
	}
}
