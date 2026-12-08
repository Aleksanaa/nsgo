package playpreflight

import (
	"fmt"
	"time"
)

func scanSigning(b *Bundle, cfg Config) []Finding {
	var findings []Finding
	if b.SigningCert == nil {
		msg := "No JAR signature block (META-INF/*.RSA, *.DSA, or *.EC) was found in the bundle. Google Play requires signed App Bundles."
		if b.SigningError != "" {
			msg = fmt.Sprintf("App Bundle signature could not be parsed (%s). Google Play requires a valid upload signature.", b.SigningError)
		}
		return []Finding{{
			Scanner:    "signing",
			RuleID:     "signing-missing",
			Severity:   SeverityError,
			Title:      "App Bundle is not signed",
			Message:    msg,
			Suggestion: "Sign the App Bundle with your upload keystore (set sign.keystore and sign.key_alias in nsgo.yaml).",
			PolicyURL:  "https://developer.android.com/studio/publish/app-signing",
		}}
	}

	now := cfg.Now
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	if !b.SigningCert.NotAfter.IsZero() && now.After(b.SigningCert.NotAfter) {
		findings = append(findings, Finding{
			Scanner:    "signing",
			RuleID:     "signing-certificate-expired",
			Severity:   SeverityError,
			File:       b.SigningCert.Entry,
			Title:      "Upload signing certificate has expired",
			Message:    fmt.Sprintf("Signing certificate %s expired on %s.", b.SigningCert.Fingerprint, b.SigningCert.NotAfter.Format("2006-01-02")),
			Suggestion: "Rotate the upload key in Play Console and sign the bundle with a valid certificate.",
			PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/9842756",
		})
	}

	if prev := NormalizeFingerprint(cfg.PreviousCertFingerprint); prev != "" {
		curr := NormalizeFingerprint(b.SigningCert.Fingerprint)
		if curr != prev {
			findings = append(findings, Finding{
				Scanner:    "signing",
				RuleID:     "signing-certificate-mismatch",
				Severity:   SeverityError,
				File:       b.SigningCert.Entry,
				Title:      "Upload signing certificate differs from previous release",
				Message:    fmt.Sprintf("Bundle certificate SHA-256 %s does not match the previous release's %s. Google Play rejects uploads signed with a different upload key.", b.SigningCert.Fingerprint, cfg.PreviousCertFingerprint),
				Suggestion: "Sign with the same upload keystore used for earlier releases, or request an upload key reset in Play Console.",
				PolicyURL:  "https://support.google.com/googleplay/android-developer/answer/9842756",
			})
		}
	}

	return findings
}
