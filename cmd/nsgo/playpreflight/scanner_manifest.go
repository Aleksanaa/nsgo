package playpreflight

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func scanManifest(b *Bundle, cfg Config) []Finding {
	m := b.Manifest
	minTargetSDK := cfg.TargetSDKMinimum
	if minTargetSDK <= 0 {
		minTargetSDK = DefaultTargetSDKMinimum
	}
	var findings []Finding

	// targetSdkVersion check
	if m.TargetSDK < minTargetSDK {
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "targetSdk-below-minimum",
			Severity:   SeverityCritical,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("targetSdkVersion %d is below the required %d", m.TargetSDK, minTargetSDK),
			Message:    fmt.Sprintf("Google Play requires targetSdkVersion >= %d for new apps and updates. This bundle targets API %d.", minTargetSDK, m.TargetSDK),
			Suggestion: fmt.Sprintf("Set android.target_sdk to %d or higher in nsgo.yaml, or omit it to use NSGo's default.", minTargetSDK),
			PolicyURL:  "https://developer.android.com/google/play/requirements/target-sdk",
		})
	}

	// debuggable check
	if m.Debuggable {
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "debuggable-true",
			Severity:   SeverityCritical,
			File:       aabManifestPath,
			Title:      "App is marked as debuggable",
			Message:    `android:debuggable="true" is set in the manifest. Google Play rejects debuggable release builds.`,
			Suggestion: "Build the store bundle with `nsgo build -target android -channel store` without debug or automation flags.",
		})
	}

	// testOnly check
	if m.TestOnly {
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "testOnly-true",
			Severity:   SeverityCritical,
			File:       aabManifestPath,
			Title:      "App is marked as testOnly",
			Message:    `android:testOnly="true" is set in the manifest. Google Play rejects testOnly builds.`,
			Suggestion: "Remove android:testOnly from the manifest before publishing to Google Play.",
		})
	}

	// versionCode check
	if m.VersionCode <= 0 {
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "versionCode-invalid",
			Severity:   SeverityError,
			File:       aabManifestPath,
			Title:      "Invalid versionCode",
			Message:    fmt.Sprintf("versionCode is %d. It must be a positive integer.", m.VersionCode),
			Suggestion: "Set a positive build_number or version in nsgo.yaml.",
		})
	}

	// cleartext traffic check
	if m.UsesCleartextTraffic && m.TargetSDK >= 28 {
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "cleartext-traffic",
			Severity:   SeverityWarning,
			File:       aabManifestPath,
			Title:      "Cleartext HTTP traffic is allowed",
			Message:    `android:usesCleartextTraffic="true" allows unencrypted HTTP connections to any host.`,
			Suggestion: "Remove android.uses_cleartext_traffic in nsgo.yaml and use HTTPS (or android.loopback_cleartext for loopback only).",
			PolicyURL:  "https://developer.android.com/privacy-and-security/security-config",
		})
	}

	allComponents := m.AllComponents()

	// missing android:exported on components with intent filters (required API 31+)
	if m.TargetSDK >= 31 {
		for _, comp := range allComponents {
			if comp.HasIntentFilter && comp.Exported == nil {
				findings = append(findings, Finding{
					Scanner:    "manifest",
					RuleID:     "missing-exported",
					Severity:   SeverityError,
					File:       aabManifestPath,
					Title:      fmt.Sprintf("Missing android:exported on %s", comp.Name),
					Message:    fmt.Sprintf("Component %q has an intent-filter but no android:exported attribute. This is required for apps targeting API 31+.", comp.Name),
					Suggestion: fmt.Sprintf(`Add android:exported="true" or android:exported="false" to the <%s> declaration for %q.`, comp.Kind, comp.Name),
					PolicyURL:  "https://developer.android.com/about/versions/12/behavior-changes-12#exported",
				})
			}
		}
	}

	// foreground service type required (API 34+)
	if m.TargetSDK >= 34 {
		hasFGSPerm := slices.Contains(m.Permissions, "android.permission.FOREGROUND_SERVICE")
		anyTyped := slices.ContainsFunc(m.Services, func(s Component) bool { return s.ForegroundServiceType != "" })
		if hasFGSPerm && !anyTyped && len(m.Services) > 0 {
			var typedPerms []string
			for _, p := range m.Permissions {
				if short, ok := strings.CutPrefix(p, "android.permission.FOREGROUND_SERVICE_"); ok {
					typedPerms = append(typedPerms, "FOREGROUND_SERVICE_"+short)
				}
			}
			extra := ""
			if len(typedPerms) > 0 {
				extra = fmt.Sprintf(" (and %s)", strings.Join(typedPerms, ", "))
			}
			findings = append(findings, Finding{
				Scanner:    "manifest",
				RuleID:     "foreground-service-type-missing",
				Severity:   SeverityWarning,
				File:       aabManifestPath,
				Title:      "No service declares a foregroundServiceType",
				Message:    fmt.Sprintf("The app requests FOREGROUND_SERVICE%s but none of its %d service(s) declares android:foregroundServiceType. On API 34+, any service calling startForeground() must declare a type or it crashes at runtime.", extra, len(m.Services)),
				Suggestion: "Declare android:foregroundServiceType on each foreground service, or remove FOREGROUND_SERVICE if none run in the foreground.",
				PolicyURL:  "https://developer.android.com/about/versions/14/changes/fgs-types-required",
			})
		}
	}

	// Geofencing foreground service policy
	if slices.Contains(m.Permissions, "android.permission.ACCESS_BACKGROUND_LOCATION") {
		for _, svc := range m.Services {
			if hasLocationForegroundServiceType(svc.ForegroundServiceType) {
				findings = append(findings, Finding{
					Scanner:    "manifest",
					RuleID:     "geofencing-foreground-service",
					Severity:   SeverityWarning,
					File:       aabManifestPath,
					Title:      fmt.Sprintf("Possible geofencing via foreground service %q", svc.Name),
					Message:    fmt.Sprintf(`Service %q uses foregroundServiceType "location" and the app declares ACCESS_BACKGROUND_LOCATION. Google Play no longer approves geofencing as a foreground service use case.`, svc.Name),
					Suggestion: "If this service performs geofencing, migrate to the Geofencing API or WorkManager/AlarmManager. If it is continuous navigation or fitness tracking, acknowledge this rule in nsgo.yaml.",
					PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/16926792",
				})
			}
		}
	}

	// Exported components without permission protection
	for _, comp := range allComponents {
		if comp.Exported == nil || !*comp.Exported || comp.Permission != "" {
			continue
		}
		isLauncher := slices.Contains(comp.IntentActions, "android.intent.action.MAIN") &&
			slices.Contains(comp.IntentCategories, "android.intent.category.LAUNCHER")
		if isLauncher {
			continue
		}
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "exported-no-permission",
			Severity:   SeverityWarning,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("Exported component %q has no permission", comp.Name),
			Message:    fmt.Sprintf("%q is exported without an android:permission attribute. Any app on the device can access this component.", comp.Name),
			Suggestion: `Add android:permission to restrict access, or set android:exported="false" if external access is not needed.`,
			PolicyURL:  "https://developer.android.com/privacy-and-security/security-tips#components",
		})
	}

	// minSdkVersion advisory
	if m.MinSDK > 0 && m.MinSDK < 21 {
		findings = append(findings, Finding{
			Scanner:    "manifest",
			RuleID:     "minSdk-below-21",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("minSdkVersion %d is very low", m.MinSDK),
			Message:    fmt.Sprintf("minSdkVersion %d targets pre-Lollipop devices, which limits split APK support and modern Android features.", m.MinSDK),
			Suggestion: "Consider raising minSdkVersion to 21 or higher.",
		})
	}

	return findings
}

func hasLocationForegroundServiceType(fst string) bool {
	if fst == "" {
		return false
	}
	for part := range strings.SplitSeq(fst, "|") {
		if strings.TrimSpace(part) == "location" {
			return true
		}
	}
	if n, err := strconv.ParseUint(strings.TrimSpace(fst), 0, 64); err == nil && n&0x8 != 0 {
		return true
	}
	return false
}
