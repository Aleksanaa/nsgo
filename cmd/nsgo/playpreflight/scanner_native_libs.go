package playpreflight

import (
	"fmt"
	"slices"
	"strings"
)

var knownABIs = []string{"arm64-v8a", "armeabi-v7a", "x86", "x86_64"}

const largeNativeLibsBytes = 150 * 1024 * 1024

func scanNativeLibs(b *Bundle, _ Config) []Finding {
	abisFound := map[string]bool{}
	var totalNativeSize uint64
	for _, entry := range b.Entries {
		if abi := NativeLibABI(entry.Path); abi != "" {
			abisFound[abi] = true
			totalNativeSize += entry.UncompressedSize
		}
	}
	if len(abisFound) == 0 {
		return nil
	}

	var findings []Finding

	// 64-bit requirement: if 32-bit ABIs exist, 64-bit counterparts must also exist.
	if (abisFound["armeabi-v7a"] || abisFound["armeabi"]) && !abisFound["arm64-v8a"] {
		findings = append(findings, Finding{
			Scanner:    "native-libs",
			RuleID:     "missing-arm64",
			Severity:   SeverityCritical,
			Title:      "Missing arm64-v8a native libraries",
			Message:    "Bundle includes 32-bit ARM native libraries but is missing arm64-v8a (64-bit ARM). Google Play requires 64-bit support for all apps with native code.",
			Suggestion: "Include arm64-v8a native libraries (for NSGo, build with `-target android_arm64` or `-target android`).",
			PolicyURL:  "https://developer.android.com/google/play/requirements/64-bit",
		})
	}
	if abisFound["x86"] && !abisFound["x86_64"] {
		findings = append(findings, Finding{
			Scanner:    "native-libs",
			RuleID:     "missing-x86_64",
			Severity:   SeverityWarning,
			Title:      "Missing x86_64 native libraries",
			Message:    "Bundle includes x86 (32-bit) native libraries but is missing x86_64 (64-bit). x86_64 is required for 64-bit x86 devices, emulators, and Chromebooks.",
			Suggestion: "Add x86_64 alongside x86, or drop 32-bit x86 libraries.",
			PolicyURL:  "https://developer.android.com/google/play/requirements/64-bit",
		})
	}

	// 16 KB page size alignment check (required by Google Play since November 2025).
	severity := SeverityCritical
	compatNote := ""
	if b.Manifest.PageSizeCompat {
		severity = SeverityWarning
		compatNote = " android:pageSizeCompat is set, so 16 KB devices will run in compatibility mode with a warning dialog."
	}
	for _, lib := range b.NativeLibs {
		// 16 KB page alignment only applies to 64-bit native libraries (arm64-v8a / x86_64).
		if !lib.ValidELF || !lib.ELF.Is64 {
			continue
		}
		if lib.ELF.MinAlign < page16KB {
			findings = append(findings, Finding{
				Scanner:    "native-libs",
				RuleID:     "native-libs-16kb-alignment",
				Severity:   severity,
				File:       lib.Path,
				Title:      fmt.Sprintf("Native library %s is not 16KB aligned", lib.Path),
				Message:    fmt.Sprintf("Google Play requires 16KB page size alignment for native libraries (enforced since Nov 2025). %s is aligned to %s, requires 16KB (2^14).%s", lib.Path, AlignmentLabel(lib.ELF.MinAlign), compatNote),
				Suggestion: "Relink the library with `-Wl,-z,max-page-size=16384` (or upgrade to NDK r28+, which aligns to 16KB by default).",
				PolicyURL:  "https://developer.android.com/guide/practices/page-sizes",
			})
		}
	}

	// Report if native library inspection hit the safety cap.
	if unchecked := b.NativeLibCount - len(b.NativeLibs); unchecked > 0 {
		findings = append(findings, Finding{
			Scanner:    "native-libs",
			RuleID:     "native-libs-16kb-unchecked",
			Severity:   SeverityWarning,
			Title:      fmt.Sprintf("%d of %d native libraries not checked for 16KB alignment", unchecked, b.NativeLibCount),
			Message:    fmt.Sprintf("Preflight checked the first %d native libraries in this bundle; the remaining %d were not inspected.", len(b.NativeLibs), unchecked),
			Suggestion: "Verify alignment of the full bundle with Android Studio's APK Analyzer or `zipalign -c -P 16`.",
		})
	}

	// Summary of detected ABIs.
	var detected []string
	for _, abi := range knownABIs {
		if abisFound[abi] {
			detected = append(detected, abi)
		}
	}
	var unknown []string
	for abi := range abisFound {
		if !slices.Contains(knownABIs, abi) {
			unknown = append(unknown, abi)
		}
	}
	slices.Sort(unknown)
	abiList := strings.Join(append(detected, unknown...), ", ")
	totalMB := float64(totalNativeSize) / (1024 * 1024)
	findings = append(findings, Finding{
		Scanner:  "native-libs",
		RuleID:   "native-libs-summary",
		Severity: SeverityInfo,
		Title:    fmt.Sprintf("Native libraries: %s", abiList),
		Message:  fmt.Sprintf("Found native libraries for %d architecture(s): %s. Total uncompressed size: %.1f MB.", len(abisFound), abiList, totalMB),
	})

	// Warn on large per-device first-install native libraries.
	firstInstall := FirstInstallEntries(b.Entries, b.DeferredModules)
	if abi, bytes := LargestABI(firstInstall); bytes > largeNativeLibsBytes {
		perDeviceMB := float64(bytes) / (1024 * 1024)
		findings = append(findings, Finding{
			Scanner:    "native-libs",
			RuleID:     "native-libs-large",
			Severity:   SeverityWarning,
			Title:      "Large native libraries",
			Message:    fmt.Sprintf("Native libraries for %s total %.1f MB (uncompressed). Each device on that ABI downloads all of them.", abi, perDeviceMB),
			Suggestion: "Review whether all native libraries are necessary, and move optional native code into on-demand modules.",
		})
	}

	return findings
}
