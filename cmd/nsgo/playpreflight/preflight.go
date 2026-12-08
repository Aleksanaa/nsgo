package playpreflight

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

type scannerFunc func(*Bundle, Config) []Finding

var scanners = map[string]scannerFunc{
	"manifest":    scanManifest,
	"native-libs": scanNativeLibs,
	"permissions": scanPermissions,
	"policy":      scanPolicy,
	"signing":     scanSigning,
}

// ValidateScanners checks that every requested scanner name is known.
func ValidateScanners(names []string) error {
	var unknown []string
	for _, name := range names {
		if _, ok := scanners[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("unknown preflight scanner(s): %s (available: %s)", strings.Join(unknown, ", "), strings.Join(allScannerNames, ", "))
	}
	return nil
}

// Run executes the selected preflight scanners on b and summarizes the findings.
func Run(b *Bundle, cfg Config) Result {
	start := time.Now()

	selected := cfg.Scanners
	if len(selected) == 0 {
		selected = allScannerNames
	}
	failOn := cfg.FailOn
	if failOn == "" {
		failOn = SeverityError
	}

	res := Result{
		File:     cfg.File,
		Package:  b.Manifest.Package,
		Scanners: slices.Clone(selected),
		Findings: []Finding{},
		Passed:   true,
		failOn:   failOn,
	}

	for _, name := range selected {
		fn, ok := scanners[name]
		if !ok {
			continue
		}
		for _, f := range fn(b, cfg) {
			if reason, ack := cfg.Acknowledged[f.RuleID]; ack {
				f.Acknowledged = true
				f.AcknowledgedReason = reason
				res.Summary.Acknowledged++
			} else {
				switch f.Severity {
				case SeverityCritical:
					res.Summary.Critical++
				case SeverityError:
					res.Summary.Error++
				case SeverityWarning:
					res.Summary.Warning++
				case SeverityInfo:
					res.Summary.Info++
				}
				if f.Severity.Rank() >= failOn.Rank() {
					res.Passed = false
				}
			}
			res.Findings = append(res.Findings, f)
		}
	}

	res.DurationMs = time.Since(start).Milliseconds()
	return res
}

// RunReader reads an App Bundle from r and runs preflight checks on it.
func RunReader(r io.ReaderAt, size int64, cfg Config) (Result, *Bundle, error) {
	b, err := ReadBundle(r, size)
	if err != nil {
		return Result{}, nil, err
	}
	return Run(b, cfg), b, nil
}

// RunFile opens an App Bundle file and runs preflight checks on it.
func RunFile(filePath string, cfg Config) (Result, *Bundle, error) {
	b, err := ReadBundleFile(filePath)
	if err != nil {
		return Result{}, nil, err
	}
	if cfg.File == "" {
		cfg.File = filePath
	}
	return Run(b, cfg), b, nil
}

// FormatFailure builds a concise multi-line error describing why res failed,
// naming the bundle file, every blocking finding's rule ID, and any entry file.
func FormatFailure(res Result) error {
	if res.Passed {
		return nil
	}
	var b strings.Builder
	target := res.File
	if target == "" {
		target = "App Bundle"
	}
	failOn := res.failOn
	if !failOn.Valid() {
		failOn = SeverityError
	}
	fmt.Fprintf(&b, "Google Play preflight failed for %s:", target)
	for _, f := range res.Findings {
		if f.Acknowledged || f.Severity.Rank() < failOn.Rank() {
			continue
		}
		b.WriteString("\n[")
		b.WriteString(string(f.Severity))
		b.WriteString("] ")
		b.WriteString(f.RuleID)
		if f.File != "" {
			b.WriteString(" (")
			b.WriteString(f.File)
			b.WriteString(")")
		}
		b.WriteString(": ")
		b.WriteString(f.Title)
		if f.Message != "" {
			b.WriteString(" — ")
			b.WriteString(f.Message)
		}
	}
	return fmt.Errorf("%s", b.String())
}
