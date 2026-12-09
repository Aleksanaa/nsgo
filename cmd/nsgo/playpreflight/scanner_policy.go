package playpreflight

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	playBillingPermission = "com.android.vending.BILLING"
	playBillingVersionKey = "com.google.android.play.billingclient.version"
	billingDeprecationFAQ = "https://developer.android.com/google/play/billing/deprecation-faq"
	billingReleaseNotes   = "https://developer.android.com/google/play/billing/release-notes"
)

type billingDeadline struct {
	major             int
	updateDeadline    string
	extensionDeadline string
	infoFrom          time.Time
	updatePastFrom    time.Time
	extensionPastFrom time.Time
}

var billingDeadlines = func() []billingDeadline {
	raw := []struct {
		major             int
		updateDeadline    string
		extensionDeadline string
	}{
		{5, "2024-08-31", "2024-11-01"},
		{6, "2025-08-31", "2025-11-01"},
		{7, "2026-08-31", "2026-11-01"},
		{8, "2027-08-31", "2027-11-01"},
		{9, "2028-08-31", "2028-11-01"},
	}
	out := make([]billingDeadline, 0, len(raw))
	for _, r := range raw {
		u, err := time.Parse("2006-01-02", r.updateDeadline)
		if err != nil {
			panic(err)
		}
		e, err := time.Parse("2006-01-02", r.extensionDeadline)
		if err != nil {
			panic(err)
		}
		out = append(out, billingDeadline{
			major:             r.major,
			updateDeadline:    r.updateDeadline,
			extensionDeadline: r.extensionDeadline,
			infoFrom:          u.AddDate(-1, 0, 0),
			updatePastFrom:    u.AddDate(0, 0, 1),
			extensionPastFrom: e.AddDate(0, 0, 1),
		})
	}
	return out
}()

var billingMigrationGuides = map[int]string{
	8: "https://developer.android.com/google/play/billing/migrate-gpblv8",
	9: "https://developer.android.com/google/play/billing/migrate-gpblv9",
}

type nonPlayBillingSDK struct {
	ruleID     string
	name       string
	prefixes   []string
	entryHints []string
	message    string
	suggestion string
}

var nonPlayBillingSDKs = []nonPlayBillingSDK{
	{
		ruleID:     "billing-stripe-sdk",
		name:       "Stripe SDK",
		prefixes:   []string{"com.stripe."},
		entryHints: []string{"com.stripe", "stripe-android", "com/stripe/"},
		message:    "Stripe SDK detected. Google Play requires Play Billing for in-app purchases of digital goods.",
		suggestion: "Use Google Play Billing Library for digital goods. Stripe is only allowed for physical goods, services, or out-of-app purchases.",
	},
	{
		ruleID:     "billing-braintree-sdk",
		name:       "Braintree SDK",
		prefixes:   []string{"com.braintreepayments."},
		entryHints: []string{"com.braintreepayments", "braintree-android", "com/braintreepayments/"},
		message:    "Braintree SDK detected. Google Play requires Play Billing for digital in-app purchases.",
		suggestion: "Use Google Play Billing Library for digital goods. Braintree is only allowed for physical goods and services.",
	},
	{
		ruleID:     "billing-paypal-sdk",
		name:       "PayPal SDK",
		prefixes:   []string{"com.paypal."},
		entryHints: []string{"com.paypal", "paypal-android", "com/paypal/"},
		message:    "PayPal SDK detected. Google Play requires Play Billing for digital in-app purchases.",
		suggestion: "Use Google Play Billing Library for digital goods. PayPal is allowed for physical goods only.",
	},
	{
		ruleID:     "billing-razorpay-sdk",
		name:       "Razorpay SDK",
		prefixes:   []string{"com.razorpay."},
		entryHints: []string{"com.razorpay", "com/razorpay/"},
		message:    "Razorpay SDK detected. If used for digital goods, this may violate Google Play billing policy.",
		suggestion: "Ensure Razorpay is only used for physical goods or services. Digital goods require Play Billing.",
	},
	{
		ruleID:     "billing-checkout-sdk",
		name:       "Alternative checkout SDK",
		prefixes:   []string{"com.adyen.", "com.checkout.", "com.square.sdk."},
		entryHints: []string{"com.adyen", "com.checkout", "com.square.sdk", "com/adyen/", "com/checkout/"},
		message:    "Alternative payment SDK detected. Google Play requires Play Billing for digital goods.",
		suggestion: "Verify this payment SDK is only used for physical goods or services, not digital content.",
	},
}

func scanPolicy(b *Bundle, cfg Config) []Finding {
	m := b.Manifest
	perms := make(map[string]bool, len(m.Permissions))
	for _, p := range m.Permissions {
		perms[p] = true
	}
	now := cfg.Now
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	var findings []Finding

	// Families / COPPA indicators
	if m.TargetSDK >= 28 {
		hasSensitive := perms["android.permission.READ_CONTACTS"] ||
			perms["android.permission.ACCESS_FINE_LOCATION"] ||
			perms["android.permission.RECORD_AUDIO"]
		hasChildFeature := slices.ContainsFunc(m.Features, func(f Feature) bool {
			name := strings.ToLower(f.Name)
			return strings.Contains(name, "kids") || strings.Contains(name, "children") || strings.Contains(name, "education")
		})
		if hasChildFeature && hasSensitive {
			findings = append(findings, Finding{
				Scanner:    "policy",
				RuleID:     "policy-families-data-collection",
				Severity:   SeverityWarning,
				File:       aabManifestPath,
				Title:      "Potential Families Policy concern",
				Message:    "App appears to target children (based on declared features) while requesting sensitive permissions (location, contacts, or audio). Apps in the Families program have strict data collection limits.",
				Suggestion: "Review the Families Policy requirements and minimize data collection.",
				PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/9893335",
			})
		}
	}

	// Financial app indicators
	financialCount := 0
	for _, p := range []string{
		"android.permission.READ_SMS",
		"android.permission.RECEIVE_SMS",
		"android.permission.BIND_AUTOFILL_SERVICE",
	} {
		if perms[p] {
			financialCount++
		}
	}
	if financialCount >= 2 {
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     "policy-financial-app",
			Severity:   SeverityWarning,
			File:       aabManifestPath,
			Title:      "Potential financial app detected",
			Message:    "App requests SMS and autofill permissions common in financial apps. Financial apps must comply with additional disclosure and security requirements.",
			Suggestion: "Ensure your app meets Google Play's financial services policy and declares the appropriate category in Play Console.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/9876821",
		})
	}

	// Health app indicators
	if perms["android.permission.BODY_SENSORS"] || perms["android.permission.ACTIVITY_RECOGNITION"] {
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     "policy-health-app",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      "Health/fitness app detected",
			Message:    "App requests body sensor or activity recognition permissions. Health apps must comply with Google Play health data policies.",
			Suggestion: "Review Google Play's health app policy and ensure accurate disclosures.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/10787469",
		})
	}

	// UGC indicators
	ugcCount := 0
	for _, p := range []string{
		"android.permission.CAMERA",
		"android.permission.RECORD_AUDIO",
		"android.permission.READ_MEDIA_IMAGES",
	} {
		if perms[p] {
			ugcCount++
		}
	}
	if ugcCount >= 2 {
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     "policy-ugc-content",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      "User-generated content indicators",
			Message:    "App requests camera and audio/media permissions suggesting user-generated content. Apps with UGC must provide content moderation.",
			Suggestion: "Implement content moderation, reporting mechanisms, and content policies if your app allows user-generated content.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/9876937",
		})
	}

	// Foreground service App content declaration advisory
	var fgsPerms []string
	for _, p := range m.Permissions {
		if strings.HasPrefix(p, "android.permission.FOREGROUND_SERVICE") {
			fgsPerms = append(fgsPerms, strings.TrimPrefix(p, "android.permission."))
		}
	}
	if len(fgsPerms) > 0 {
		slices.Sort(fgsPerms)
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     "policy-app-content-declaration",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      "Foreground service permissions require an App content declaration",
			Message:    fmt.Sprintf("This app requests %s. Google Play requires a completed Foreground service permissions declaration under App content before accepting a release.", strings.Join(fgsPerms, ", ")),
			Suggestion: "Complete Play Console > Policy > App content > Foreground service permissions before releasing.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/13392821",
		})
	}

	// Android 17 local network declaration advisory
	if perms["android.permission.ACCESS_LOCAL_NETWORK"] && m.TargetSDK >= 37 {
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     "policy-local-network-declaration",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      "ACCESS_LOCAL_NETWORK requires a Play Console declaration",
			Message:    fmt.Sprintf("This app targets API %d and requests ACCESS_LOCAL_NETWORK. Google Play requires a declaration for this permission on Android 17 (API 37+).", m.TargetSDK),
			Suggestion: "Use a system device picker where possible, or submit the local network declaration in Play Console.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/16935362#local_network_permission",
		})
	}

	// Google Play Billing Library version check
	findings = append(findings, scanPlayBillingLibrary(m, now)...)

	// Non-Play billing SDK detection from manifest components, metadata, and bundle entries
	findings = append(findings, scanNonPlayBillingSDKs(b)...)

	// System alert window / overlay permission
	if perms["android.permission.SYSTEM_ALERT_WINDOW"] {
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     "policy-overlay",
			Severity:   SeverityWarning,
			File:       aabManifestPath,
			Title:      "SYSTEM_ALERT_WINDOW (overlay) permission",
			Message:    "App requests overlay permission. This is restricted and must be justified during Play review.",
			Suggestion: "Only use SYSTEM_ALERT_WINDOW if overlay display is core to your app's functionality.",
		})
	}

	return findings
}

func scanPlayBillingLibrary(m Manifest, now time.Time) []Finding {
	if !slices.Contains(m.Permissions, playBillingPermission) {
		return nil
	}
	version := strings.TrimSpace(m.MetaData[playBillingVersionKey])
	major, ok := leadingInt(version)
	if !ok {
		found := "is missing"
		if version != "" {
			found = fmt.Sprintf("has an unreadable value (%q)", version)
		}
		return []Finding{{
			Scanner:    "policy",
			RuleID:     "billing-library-version-unknown",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      "Google Play Billing Library version could not be determined",
			Message:    fmt.Sprintf("This bundle requests %s, but the %s manifest entry %s.", playBillingPermission, playBillingVersionKey, found),
			Suggestion: fmt.Sprintf("Check your Billing Library version against Google's support timeline: %s", billingDeprecationFAQ),
			PolicyURL:  billingDeprecationFAQ,
		}}
	}

	oldest := billingDeadlines[0]
	newest := billingDeadlines[len(billingDeadlines)-1]
	target := newest.major + 1
	for _, d := range billingDeadlines {
		if d.major > major && now.Before(d.updatePastFrom) {
			target = d.major
			break
		}
	}
	advice := billingMigrationAdvice(target)

	if major < oldest.major {
		return []Finding{{
			Scanner:    "policy",
			RuleID:     "billing-library-deprecated",
			Severity:   SeverityError,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("Google Play Billing Library %d is no longer supported", major),
			Message:    fmt.Sprintf("This bundle ships Google Play Billing Library %s. It is older than Billing Library %d, whose extension deadline passed on %s.", version, oldest.major, oldest.extensionDeadline),
			Suggestion: advice,
			PolicyURL:  billingDeprecationFAQ,
		}}
	}

	var matched *billingDeadline
	for i := range billingDeadlines {
		if billingDeadlines[i].major == major {
			matched = &billingDeadlines[i]
			break
		}
	}
	if matched == nil {
		return nil
	}

	switch {
	case !now.Before(matched.extensionPastFrom):
		return []Finding{{
			Scanner:    "policy",
			RuleID:     "billing-library-deprecated",
			Severity:   SeverityError,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("Google Play Billing Library %d is no longer supported", major),
			Message:    fmt.Sprintf("This bundle ships Google Play Billing Library %s. Its extension deadline passed on %s, so Google Play no longer accepts new apps or updates built on it.", version, matched.extensionDeadline),
			Suggestion: advice,
			PolicyURL:  billingDeprecationFAQ,
		}}
	case !now.Before(matched.updatePastFrom):
		return []Finding{{
			Scanner:    "policy",
			RuleID:     "billing-library-deprecated",
			Severity:   SeverityWarning,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("Google Play Billing Library %d is past its update deadline", major),
			Message:    fmt.Sprintf("This bundle ships Google Play Billing Library %s. Its update deadline passed on %s; until %s Google Play accepts releases only with a granted extension.", version, matched.updateDeadline, matched.extensionDeadline),
			Suggestion: "Request an extension in Play Console if needed while migrating. " + advice,
			PolicyURL:  billingDeprecationFAQ,
		}}
	case !now.Before(matched.infoFrom):
		return []Finding{{
			Scanner:    "policy",
			RuleID:     "billing-library-deprecated",
			Severity:   SeverityInfo,
			File:       aabManifestPath,
			Title:      fmt.Sprintf("Google Play Billing Library %d update deadline is %s", major, matched.updateDeadline),
			Message:    fmt.Sprintf("This bundle ships Google Play Billing Library %s. After %s updates require an extension, and after %s none are accepted.", version, matched.updateDeadline, matched.extensionDeadline),
			Suggestion: advice,
			PolicyURL:  billingDeprecationFAQ,
		}}
	default:
		return nil
	}
}

func billingMigrationAdvice(target int) string {
	ref := fmt.Sprintf("Release notes: %s", billingReleaseNotes)
	if guide, ok := billingMigrationGuides[target]; ok {
		ref = fmt.Sprintf("Migration guide: %s", guide)
	}
	return fmt.Sprintf("Move to Billing Library %d or later. %s", target, ref)
}

func leadingInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(s[:end])
	return n, err == nil
}

func scanNonPlayBillingSDKs(b *Bundle) []Finding {
	detected := map[string]bool{}
	var findings []Finding

	report := func(sdk nonPlayBillingSDK, file, where string) {
		if detected[sdk.ruleID] {
			return
		}
		detected[sdk.ruleID] = true
		findings = append(findings, Finding{
			Scanner:    "policy",
			RuleID:     sdk.ruleID,
			Severity:   SeverityWarning,
			File:       file,
			Title:      fmt.Sprintf("%s detected", sdk.name),
			Message:    fmt.Sprintf("%s Found in %s.", sdk.message, where),
			Suggestion: sdk.suggestion,
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/10281818",
		})
	}

	for _, comp := range b.Manifest.AllComponents() {
		for _, sdk := range nonPlayBillingSDKs {
			for _, prefix := range sdk.prefixes {
				if strings.HasPrefix(comp.Name, prefix) {
					report(sdk, aabManifestPath, fmt.Sprintf("manifest %s %q", comp.Kind, comp.Name))
				}
			}
		}
	}

	metaKeys := make([]string, 0, len(b.Manifest.MetaData))
	for key := range b.Manifest.MetaData {
		metaKeys = append(metaKeys, key)
	}
	slices.Sort(metaKeys)
	for _, key := range metaKeys {
		for _, sdk := range nonPlayBillingSDKs {
			for _, prefix := range sdk.prefixes {
				if strings.HasPrefix(key, prefix) {
					report(sdk, aabManifestPath, fmt.Sprintf("manifest meta-data %q", key))
				}
			}
		}
	}

	for _, entry := range b.Entries {
		for _, sdk := range nonPlayBillingSDKs {
			for _, hint := range sdk.entryHints {
				if strings.Contains(entry.Path, hint) {
					report(sdk, entry.Path, entry.Path)
				}
			}
		}
	}

	return findings
}
