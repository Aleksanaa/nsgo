package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// Apple's Declared Age Range framework (core.RequestAgeRange on iOS 26+) has a Swift-only interface (AgeRangeService). When nsgo.yaml sets ios.declared_age_range, the tool compiles agerange/DeclaredAgeRange.swift with Xcode's swiftc into a framework among the iOS bundle's frameworks, which internal/platform/apple loads through purego, and writes the com.apple.developer.declared-age-range entitlement. Apps that do not set it link none of it.

//go:embed agerange/DeclaredAgeRange.swift
var ageRangeSource []byte

const (
	ageRangeLib = "NSGoDeclaredAgeRange"
	// declaredAgeRangeEntitlement is the boolean entitlement Apple's Declared Age Range capability needs.
	declaredAgeRangeEntitlement = "com.apple.developer.declared-age-range"
)

// compileAgeRange compiles the Declared Age Range helper library for sdk and triple, with installName its install name, cached by the source, target and toolchain.
func compileAgeRange(ctx context.Context, sdkName, triple, installName string) (string, error) {
	version, err := output(ctx, "xcrun", "--sdk", sdkName, "swiftc", "--version")
	if err != nil {
		return "", fmt.Errorf("ios.declared_age_range needs Xcode's swiftc: %w", err)
	}
	sdk, err := output(ctx, "xcrun", "--sdk", sdkName, "--show-sdk-path")
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	for _, part := range []string{version, sdk, triple, installName, string(ageRangeSource)} {
		fmt.Fprintf(sum, "%d:%s", len(part), part)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "nsgo", "agerange", hex.EncodeToString(sum.Sum(nil)[:16]))
	lib := filepath.Join(dir, ageRangeLib)
	if _, err := os.Stat(lib); err == nil {
		return lib, nil
	}
	stage(ctx, "compiling Declared Age Range library")
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), "tmp-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	src := filepath.Join(tmp, "DeclaredAgeRange.swift")
	if err := os.WriteFile(src, ageRangeSource, 0o644); err != nil {
		return "", err
	}
	if err := os.Mkdir(filepath.Join(tmp, "out"), 0o755); err != nil {
		return "", err
	}
	if err := run(ctx, "xcrun", "--sdk", sdkName, "swiftc", "-target", triple, "-sdk", sdk, "-O", "-swift-version", "5",
		"-parse-as-library", "-module-name", ageRangeLib, "-emit-library", "-Xlinker", "-install_name", "-Xlinker", installName,
		"-o", filepath.Join(tmp, "out", ageRangeLib), src); err != nil {
		return "", fmt.Errorf("compiling Declared Age Range library: %w", err)
	}
	if err := os.Rename(filepath.Join(tmp, "out"), dir); err != nil {
		if _, statErr := os.Stat(lib); statErr != nil {
			return "", err
		}
	}
	return lib, nil
}

// addIOSAgeRange puts the Declared Age Range helper framework into an iOS bundle when nsgo.yaml sets ios.declared_age_range: signed ad hoc for the simulator, left for the app's signing on devices, as the bundle's other frameworks (signFrameworks). tvOS and App Clips take none.
func addIOSAgeRange(ctx context.Context, p *project, sys *appleOS, app string, simulator bool) error {
	if sys != iOS || !p.IOS.DeclaredAgeRange {
		return nil
	}
	lib, err := compileAgeRange(ctx, sys.sdkName(simulator), sys.triple(simulator), "@rpath/"+ageRangeLib+".framework/"+ageRangeLib)
	if err != nil {
		return err
	}
	fw := filepath.Join(app, "Frameworks", ageRangeLib+".framework")
	if err := copyLibrary(lib, filepath.Join(fw, ageRangeLib)); err != nil {
		return err
	}
	err = os.WriteFile(filepath.Join(fw, "Info.plist"), encodePlist(map[string]any{
		"CFBundleIdentifier":            p.ID + ".agerange",
		"CFBundleExecutable":            ageRangeLib,
		"CFBundleName":                  ageRangeLib,
		"CFBundlePackageType":           "FMWK",
		"CFBundleVersion":               p.BundleVersion(),
		"CFBundleShortVersionString":    p.Version,
		"CFBundleInfoDictionaryVersion": "6.0",
		"CFBundleSupportedPlatforms":    []any{sys.platformName(simulator)},
		"DTPlatformName":                sys.sdkName(simulator),
		"MinimumOSVersion":              sys.minimum,
	}), 0o644)
	if err != nil || !simulator {
		return err
	}
	return run(ctx, "codesign", "--force", "--sign", "-", fw)
}

// claimDeclaredAgeRange puts com.apple.developer.declared-age-range into ents when ios.declared_age_range asks for it and granted (a provisioning profile's entitlements) allows it, and removes it otherwise so a profile granting it claims it only for an app that asks.
func (p *project) claimDeclaredAgeRange(ents, granted map[string]any) error {
	if !p.IOS.DeclaredAgeRange {
		delete(ents, declaredAgeRangeEntitlement)
		return nil
	}
	if v, ok := granted[declaredAgeRangeEntitlement].(bool); !ok || !v {
		return fmt.Errorf("the provisioning profile does not grant Declared Age Range (%s), which ios.declared_age_range needs: add the capability to the App ID %s and download the profile again", declaredAgeRangeEntitlement, p.ID)
	}
	ents[declaredAgeRangeEntitlement] = true
	return nil
}
