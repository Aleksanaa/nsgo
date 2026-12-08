package playpreflight

import (
	"fmt"
	"slices"
	"strings"
)

type restrictedPermission struct {
	permission string
	severity   Severity
	title      string
	message    string
	suggestion string
	policyURL  string
}

var restrictedPermissions = []restrictedPermission{
	// SMS permissions — only for default SMS handler
	{
		permission: "android.permission.READ_SMS",
		severity:   SeverityCritical,
		title:      "READ_SMS requires declaration form",
		message:    "READ_SMS is restricted to default SMS/phone/assistant handler apps. Google Play requires a Permissions Declaration Form and may reject apps using this permission without approval.",
		suggestion: "Remove READ_SMS unless your app is a default SMS handler. Use the SMS Retriever API or one-tap SMS consent for OTP verification.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	{
		permission: "android.permission.SEND_SMS",
		severity:   SeverityCritical,
		title:      "SEND_SMS requires declaration form",
		message:    "SEND_SMS is restricted to default SMS handler apps.",
		suggestion: "Remove SEND_SMS unless your app is a default SMS handler.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	{
		permission: "android.permission.RECEIVE_SMS",
		severity:   SeverityCritical,
		title:      "RECEIVE_SMS requires declaration form",
		message:    "RECEIVE_SMS is restricted to default SMS handler apps.",
		suggestion: "Remove RECEIVE_SMS. Use the SMS Retriever API for OTP verification instead.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	{
		permission: "android.permission.RECEIVE_MMS",
		severity:   SeverityCritical,
		title:      "RECEIVE_MMS requires declaration form",
		message:    "RECEIVE_MMS is restricted to default SMS handler apps.",
		suggestion: "Remove RECEIVE_MMS unless your app is a default SMS handler.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	{
		permission: "android.permission.RECEIVE_WAP_PUSH",
		severity:   SeverityCritical,
		title:      "RECEIVE_WAP_PUSH requires declaration form",
		message:    "RECEIVE_WAP_PUSH is restricted to default SMS handler apps.",
		suggestion: "Remove RECEIVE_WAP_PUSH unless your app is a default SMS handler.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	// Call log permissions
	{
		permission: "android.permission.READ_CALL_LOG",
		severity:   SeverityCritical,
		title:      "READ_CALL_LOG requires declaration form",
		message:    "READ_CALL_LOG is restricted to default phone/assistant handler apps. Account verification via phone call is not an accepted use case for Call Log permissions.",
		suggestion: "Remove READ_CALL_LOG unless your app is a default phone or assistant handler.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	{
		permission: "android.permission.WRITE_CALL_LOG",
		severity:   SeverityCritical,
		title:      "WRITE_CALL_LOG requires declaration form",
		message:    "WRITE_CALL_LOG is restricted to default phone handler apps.",
		suggestion: "Remove WRITE_CALL_LOG unless your app is a default phone handler.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	{
		permission: "android.permission.PROCESS_OUTGOING_CALLS",
		severity:   SeverityCritical,
		title:      "PROCESS_OUTGOING_CALLS requires declaration form",
		message:    "PROCESS_OUTGOING_CALLS is restricted to default phone handler apps.",
		suggestion: "Remove PROCESS_OUTGOING_CALLS unless your app is a default phone handler.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10208820",
	},
	// Broad visibility
	{
		permission: "android.permission.QUERY_ALL_PACKAGES",
		severity:   SeverityError,
		title:      "QUERY_ALL_PACKAGES requires justification",
		message:    "QUERY_ALL_PACKAGES grants broad package visibility. Google Play requires justification and may reject apps using this without approval.",
		suggestion: "Replace with targeted <queries> elements in your manifest to declare specific packages you need to interact with.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10158779",
	},
	// All files access
	{
		permission: "android.permission.MANAGE_EXTERNAL_STORAGE",
		severity:   SeverityError,
		title:      "MANAGE_EXTERNAL_STORAGE (All Files Access) requires declaration form",
		message:    "All Files Access is restricted to file managers, backup apps, antivirus, and document management apps.",
		suggestion: "Use scoped storage APIs or the Storage Access Framework (SAF) instead.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10467955",
	},
	// Background location
	{
		permission: "android.permission.ACCESS_BACKGROUND_LOCATION",
		severity:   SeverityError,
		title:      "ACCESS_BACKGROUND_LOCATION requires declaration and review",
		message:    "Background location access requires a Permissions Declaration Form, privacy policy, and video demonstration. Extended review times apply.",
		suggestion: "Use foreground location with a foreground service instead unless background location is essential to your app's core functionality.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/9799150",
	},
	// Photo/video permissions
	{
		permission: "android.permission.READ_MEDIA_IMAGES",
		severity:   SeverityError,
		title:      "READ_MEDIA_IMAGES requires declaration or photo picker",
		message:    "Photo/Video Permissions policy requires either an approved declaration form or use of the Android photo picker for one-time image access.",
		suggestion: "Use the Android photo picker (ACTION_PICK_IMAGES) for one-time image selection, or acknowledge this rule in nsgo.yaml if broad gallery access is approved.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/14115180",
	},
	{
		permission: "android.permission.READ_MEDIA_VIDEO",
		severity:   SeverityError,
		title:      "READ_MEDIA_VIDEO requires declaration or photo picker",
		message:    "Photo/Video Permissions policy requires either an approved declaration form or use of the Android photo picker for one-time video access.",
		suggestion: "Use the Android photo picker for one-time video selection, or acknowledge this rule in nsgo.yaml if broad video access is approved.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/14115180",
	},
	// Install packages
	{
		permission: "android.permission.REQUEST_INSTALL_PACKAGES",
		severity:   SeverityError,
		title:      "REQUEST_INSTALL_PACKAGES requires justification",
		message:    "REQUEST_INSTALL_PACKAGES is restricted to apps whose core purpose is installing other packages.",
		suggestion: "Remove REQUEST_INSTALL_PACKAGES unless your app is an app store, package manager, or OTA updater.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/12085295",
	},
	// Exact alarm
	{
		permission: "android.permission.USE_EXACT_ALARM",
		severity:   SeverityWarning,
		title:      "USE_EXACT_ALARM is restricted",
		message:    "USE_EXACT_ALARM is only for alarm, timer, and calendar apps. Google Play may reject apps using this without justification.",
		suggestion: "Use SCHEDULE_EXACT_ALARM instead if possible, or remove exact alarm usage.",
		policyURL:  "https://developer.android.com/about/versions/14/changes/schedule-exact-alarms",
	},
	// Full-screen intent
	{
		permission: "android.permission.USE_FULL_SCREEN_INTENT",
		severity:   SeverityWarning,
		title:      "USE_FULL_SCREEN_INTENT requires declaration",
		message:    "Full-screen intents are restricted to alarm and calling apps on Android 14+. A declaration form is required.",
		suggestion: "Remove USE_FULL_SCREEN_INTENT unless your app is an alarm clock or calling app.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/13392821",
	},
	// Accessibility service
	{
		permission: "android.permission.BIND_ACCESSIBILITY_SERVICE",
		severity:   SeverityError,
		title:      "BIND_ACCESSIBILITY_SERVICE requires declaration and justification",
		message:    "Accessibility services must support users with disabilities. A declaration form and detailed justification are required.",
		suggestion: "Only use BIND_ACCESSIBILITY_SERVICE if your app genuinely assists users with disabilities.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/10964491",
	},
	// VPN
	{
		permission: "android.permission.BIND_VPN_SERVICE",
		severity:   SeverityError,
		title:      "BIND_VPN_SERVICE is restricted to VPN apps",
		message:    "BIND_VPN_SERVICE is only for apps whose core functionality is providing VPN services.",
		suggestion: "Remove BIND_VPN_SERVICE unless your app is a VPN provider.",
		policyURL:  "https://support.google.com/googleplay/android-developer/answer/9888170",
	},
}

var restrictedPermissionMap = func() map[string]restrictedPermission {
	m := make(map[string]restrictedPermission, len(restrictedPermissions))
	for _, r := range restrictedPermissions {
		m[r.permission] = r
	}
	return m
}()

var dataSafetyPermissions = []struct {
	perm string
	data string
}{
	{"android.permission.ACCESS_FINE_LOCATION", "precise location"},
	{"android.permission.ACCESS_COARSE_LOCATION", "approximate location"},
	{"android.permission.READ_CONTACTS", "contacts"},
	{"android.permission.CAMERA", "photos/videos via camera"},
	{"android.permission.RECORD_AUDIO", "audio recordings"},
	{"android.permission.READ_CALENDAR", "calendar events"},
	{"android.permission.BODY_SENSORS", "health/fitness data"},
	{"android.permission.ACTIVITY_RECOGNITION", "physical activity"},
}

func scanPermissions(b *Bundle, _ Config) []Finding {
	m := b.Manifest
	var findings []Finding

	for _, perm := range m.Permissions {
		r, ok := restrictedPermissionMap[perm]
		if !ok {
			continue
		}
		short := perm
		if i := strings.LastIndexByte(perm, '.'); i >= 0 {
			short = perm[i+1:]
		}
		findings = append(findings, Finding{
			Scanner:    "permissions",
			RuleID:     "restricted-" + strings.ToLower(short),
			Severity:   r.severity,
			File:       aabManifestPath,
			Title:      r.title,
			Message:    r.message,
			Suggestion: r.suggestion,
			PolicyURL:  r.policyURL,
		})
	}

	// Sensitive-permissions policy: broad contacts access.
	var contactsPerms []string
	for _, p := range []string{"android.permission.READ_CONTACTS", "android.permission.WRITE_CONTACTS"} {
		if slices.Contains(m.Permissions, p) {
			contactsPerms = append(contactsPerms, p[strings.LastIndexByte(p, '.')+1:])
		}
	}
	if len(contactsPerms) > 0 {
		enforced := ""
		if m.TargetSDK >= 37 {
			enforced = fmt.Sprintf(" This app targets API %d, so this applies to it.", m.TargetSDK)
		}
		findings = append(findings, Finding{
			Scanner:    "permissions",
			RuleID:     "contacts-permission-broad",
			Severity:   SeverityWarning,
			File:       aabManifestPath,
			Title:      "Broad contacts access requires migration to Contact Picker",
			Message:    fmt.Sprintf("This app declares %s. Google Play's Contacts Permissions policy requires the Android Contact Picker unless broad access is core to the app and declared in Play Console (mandatory for API 37+ on January 27, 2027).%s", strings.Join(contactsPerms, ", "), enforced),
			Suggestion: "Migrate to the Android Contact Picker (Intent.ACTION_PICK_CONTACTS) or submit the contacts declaration in Play Console.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/16935362",
		})
	}

	// Sensitive-permissions policy: precise location minimum scope.
	if slices.Contains(m.Permissions, "android.permission.ACCESS_FINE_LOCATION") {
		sev := SeverityInfo
		extra := ""
		if m.TargetSDK >= 37 {
			sev = SeverityWarning
			extra = fmt.Sprintf(" This app targets API %d.", m.TargetSDK)
		}
		findings = append(findings, Finding{
			Scanner:    "permissions",
			RuleID:     "location-minimal-scope",
			Severity:   sev,
			File:       aabManifestPath,
			Title:      "Precise location — consider the location button (minimum scope)",
			Message:    fmt.Sprintf("This app declares ACCESS_FINE_LOCATION. Google Play requires the Android location button for one-time precise location and a Play Console declaration explaining why coarse location is insufficient (mandatory for API 37+ on January 27, 2027).%s", extra),
			Suggestion: "Use coarse location or the system location button when continuous precise location is not core functionality.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/17033915",
		})
	}

	// Health Connect granular permissions (Android 16+).
	if slices.Contains(m.Permissions, "android.permission.health.READ_ALL_HEALTH_DATA") {
		sev := SeverityInfo
		detail := " This becomes required when targeting API 36+."
		if m.TargetSDK >= 36 {
			sev = SeverityWarning
			detail = " Targeting API 36+ makes this a policy requirement."
		}
		findings = append(findings, Finding{
			Scanner:    "permissions",
			RuleID:     "health-connect-granular",
			Severity:   sev,
			File:       aabManifestPath,
			Title:      "Broad Health Connect permission — use granular permissions",
			Message:    "This app declares READ_ALL_HEALTH_DATA. Android 16 requires granular Health Connect permissions for individual data types." + detail,
			Suggestion: "Replace READ_ALL_HEALTH_DATA with individual permissions such as health.READ_STEPS or health.READ_HEART_RATE.",
			PolicyURL:  "https://developer.android.com/health-and-fitness/guides/health-connect/plan/data-types",
		})
	}

	// Data safety reminders for permissions that imply data collection.
	var collected []string
	for _, dp := range dataSafetyPermissions {
		if slices.Contains(m.Permissions, dp.perm) {
			collected = append(collected, dp.data)
		}
	}
	if len(collected) > 0 {
		findings = append(findings, Finding{
			Scanner:    "permissions",
			RuleID:     "data-safety-reminder",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      "Data Safety declaration reminder",
			Message:    fmt.Sprintf("This app declares permissions that imply collecting: %s. Ensure the Data safety form in Play Console reflects this collection.", strings.Join(collected, ", ")),
			Suggestion: "Review Play Console > Policy > App content > Data safety.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/10787469",
		})
	}

	return findings
}
