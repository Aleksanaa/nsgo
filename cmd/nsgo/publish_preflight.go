// Google Play App Bundle preflight command and online signing consistency check.
// Ported from GPC (https://github.com/yasserstudio/gpc),
// Copyright (c) 2026 GPC Contributors, MIT License (see cmd/nsgo/playpreflight/LICENSE).
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/playpreflight"
)

type playPreflightOptions struct {
	subcommand string
	jsonOutput bool
	scanners   []string
	failOn     playpreflight.Severity
	previous   string
	targetSDK  int
	client     *googlePlayClient
	stdout     io.Writer
}

func publishPreflight(ctx context.Context, args []string) error {
	return runPublishPreflightCommand(ctx, args, os.Stdout, nil)
}

func runPublishPreflightCommand(ctx context.Context, args []string, stdout io.Writer, client *googlePlayClient) error {
	var sub string
	if len(args) > 0 {
		switch args[0] {
		case "manifest", "permissions", "signing":
			sub = args[0]
			args = args[1:]
		}
	}

	name := "publish preflight"
	if sub != "" {
		name += " " + sub
	}
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	var o playPreflightOptions
	o.subcommand = sub
	o.client = client
	o.stdout = stdout
	o.failOn = playpreflight.SeverityError
	o.targetSDK = androidPlayTargetSDK

	fs.BoolVar(&o.jsonOutput, "json", false, "write findings as JSON to standard output")
	var scannersFlag string
	var failOnFlag string
	switch sub {
	case "":
		fs.StringVar(&scannersFlag, "scanners", "", "comma-separated scanners to run: "+strings.Join(playpreflight.ScannerNames(), ","))
		fs.StringVar(&failOnFlag, "fail-on", string(playpreflight.SeverityError), "minimum unacknowledged severity that fails preflight: critical, error, warning or info")
		fs.StringVar(&o.previous, "previous", "", "previous App Bundle (.aab) whose upload signing certificate to compare against offline")
		fs.IntVar(&o.targetSDK, "target-sdk", androidPlayTargetSDK, "minimum required Android targetSdkVersion")
	case "manifest":
		fs.StringVar(&failOnFlag, "fail-on", string(playpreflight.SeverityError), "minimum unacknowledged severity that fails preflight: critical, error, warning or info")
		fs.IntVar(&o.targetSDK, "target-sdk", androidPlayTargetSDK, "minimum required Android targetSdkVersion")
		o.scanners = []string{"manifest"}
	case "permissions":
		fs.StringVar(&failOnFlag, "fail-on", string(playpreflight.SeverityError), "minimum unacknowledged severity that fails preflight: critical, error, warning or info")
		o.scanners = []string{"permissions"}
	case "signing":
		fs.StringVar(&o.previous, "previous", "", "previous App Bundle (.aab) whose upload signing certificate to compare against offline (omit to compare the two latest releases on Google Play)")
	}

	if err := parseCommand(fs, args, 1); err != nil {
		return err
	}
	if failOnFlag != "" {
		sev := playpreflight.Severity(strings.TrimSpace(failOnFlag))
		if !sev.Valid() {
			return fmt.Errorf("%s: invalid -fail-on %q; use critical, error, warning or info", name, failOnFlag)
		}
		o.failOn = sev
	}
	if scannersFlag != "" {
		for part := range strings.SplitSeq(scannersFlag, ",") {
			s := strings.TrimSpace(part)
			if s != "" {
				o.scanners = append(o.scanners, s)
			}
		}
		if err := playpreflight.ValidateScanners(o.scanners); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	if o.targetSDK <= 0 {
		return fmt.Errorf("%s: -target-sdk must be positive", name)
	}

	if sub == "signing" {
		return runPlayPreflightSigning(ctx, o, fs.Arg(0))
	}
	return runPlayPreflightOffline(o, fs.Arg(0))
}

func runPlayPreflightOffline(o playPreflightOptions, arg string) error {
	bundlePath, project, err := playBundlePath(arg)
	if err != nil {
		return err
	}
	cfg := playpreflight.Config{
		File:             rel(bundlePath),
		Scanners:         o.scanners,
		FailOn:           o.failOn,
		TargetSDKMinimum: o.targetSDK,
	}
	if project != nil && len(project.Compliance.GooglePlay.Acknowledged) > 0 {
		cfg.Acknowledged = project.Compliance.GooglePlay.Acknowledged
	}
	if o.previous != "" {
		prevCert, err := readBundleCertFingerprint(o.previous)
		if err != nil {
			return fmt.Errorf("read previous App Bundle %s: %w", rel(o.previous), err)
		}
		cfg.PreviousCertFingerprint = prevCert
	}

	res, _, err := playpreflight.RunFile(bundlePath, cfg)
	if err != nil {
		return fmt.Errorf("read App Bundle %s: %w", rel(bundlePath), err)
	}

	if o.jsonOutput {
		if err := writePreflightJSON(o.stdout, res); err != nil {
			return err
		}
	} else {
		printPreflightResult(res)
	}
	if !res.Passed {
		return playpreflight.FormatFailure(res)
	}
	return nil
}

func runPlayPreflightSigning(ctx context.Context, o playPreflightOptions, arg string) error {
	if o.previous != "" {
		bundlePath, _, err := playBundlePath(arg)
		if err != nil {
			return err
		}
		curr, err := playpreflight.ReadBundleFile(bundlePath)
		if err != nil {
			return fmt.Errorf("read App Bundle %s: %w", rel(bundlePath), err)
		}
		if curr.SigningCert == nil {
			return fmt.Errorf("signing-missing: App Bundle %s has no signing certificate", rel(bundlePath))
		}
		prev, err := playpreflight.ReadBundleFile(o.previous)
		if err != nil {
			return fmt.Errorf("read previous App Bundle %s: %w", rel(o.previous), err)
		}
		if prev.SigningCert == nil {
			return fmt.Errorf("signing-missing: previous App Bundle %s has no signing certificate", rel(o.previous))
		}
		consistent := playpreflight.NormalizeFingerprint(curr.SigningCert.Fingerprint) ==
			playpreflight.NormalizeFingerprint(prev.SigningCert.Fingerprint)
		res := playpreflight.SigningConsistencyResult{
			Package:             curr.Manifest.Package,
			CurrentVersionCode:  curr.Manifest.VersionCode,
			CurrentFingerprint:  curr.SigningCert.Fingerprint,
			PreviousVersionCode: prev.Manifest.VersionCode,
			PreviousFingerprint: prev.SigningCert.Fingerprint,
			Consistent:          consistent,
		}
		if o.jsonOutput {
			if err := writePreflightJSON(o.stdout, res); err != nil {
				return err
			}
		} else {
			printSigningConsistency(res)
		}
		if !res.Consistent {
			return fmt.Errorf("signing-certificate-mismatch (%s): bundle certificate %s differs from %s (%s)",
				rel(bundlePath), res.CurrentFingerprint, rel(o.previous), res.PreviousFingerprint)
		}
		return nil
	}

	pkg, err := resolvePlayPackageName(arg)
	if err != nil {
		return err
	}
	client, err := playPublishClient(ctx, o.client)
	if err != nil {
		return err
	}
	res, err := checkGooglePlaySigningConsistency(ctx, client, pkg)
	if err != nil {
		return err
	}
	if o.jsonOutput {
		if err := writePreflightJSON(o.stdout, res); err != nil {
			return err
		}
	} else {
		printSigningConsistency(res)
	}
	if !res.Consistent {
		return fmt.Errorf("signing-certificate-mismatch (%s): signing key changed between version code %d (%s) and %d (%s)",
			res.Package, res.PreviousVersionCode, res.PreviousFingerprint, res.CurrentVersionCode, res.CurrentFingerprint)
	}
	return nil
}

func resolvePlayPackageName(arg string) (string, error) {
	if strings.EqualFold(filepath.Ext(arg), ".aab") {
		f, err := os.Open(arg)
		if err != nil {
			return "", err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return "", err
		}
		id, err := apk.ReadBundleIdentity(f, info.Size())
		if err != nil {
			return "", fmt.Errorf("read App Bundle %s: %w", rel(arg), err)
		}
		return id.Package, nil
	}
	p, err := load(arg)
	if err != nil {
		return "", err
	}
	return p.ID, nil
}

func readBundleCertFingerprint(bundlePath string) (string, error) {
	b, err := playpreflight.ReadBundleFile(bundlePath)
	if err != nil {
		return "", err
	}
	if b.SigningCert == nil {
		return "", errors.New("App Bundle has no signing certificate")
	}
	return b.SigningCert.Fingerprint, nil
}

// runPlayUploadPreflight runs the offline preflight on an already-open bundle before
// any Google Play upload request is made. Warnings print; errors refuse the upload.
func runPlayUploadPreflight(bundle io.ReaderAt, size int64, displayPath string, p *project) error {
	cfg := playpreflight.Config{
		File:             displayPath,
		FailOn:           playpreflight.SeverityError,
		TargetSDKMinimum: androidPlayTargetSDK,
	}
	if p != nil && len(p.Compliance.GooglePlay.Acknowledged) > 0 {
		cfg.Acknowledged = p.Compliance.GooglePlay.Acknowledged
	}
	res, _, err := playpreflight.RunReader(bundle, size, cfg)
	if err != nil {
		return fmt.Errorf("preflight App Bundle %s: %w", displayPath, err)
	}
	for _, f := range res.Findings {
		if f.Acknowledged {
			note("preflight acknowledged %s: %s", f.RuleID, f.AcknowledgedReason)
			continue
		}
		if f.Severity == playpreflight.SeverityWarning {
			if f.File != "" {
				warn("preflight %s (%s): %s", f.RuleID, f.File, f.Title)
			} else {
				warn("preflight %s: %s", f.RuleID, f.Title)
			}
			if f.Suggestion != "" {
				detail("%s", f.Suggestion)
			}
		}
	}
	if !res.Passed {
		return playpreflight.FormatFailure(res)
	}
	return nil
}

// checkGooglePlaySigningConsistency compares certificateSha256Fingerprint across the
// two latest uploaded bundles for pkg on Google Play.
func checkGooglePlaySigningConsistency(ctx context.Context, c *googlePlayClient, pkg string) (res playpreflight.SigningConsistencyResult, err error) {
	_, editPath, err := c.openEdit(ctx, pkg)
	if err != nil {
		return playpreflight.SigningConsistencyResult{}, err
	}
	// Always delete the read-only edit when done.
	deleteErr := errors.New("cleanup")
	defer c.discardFailedEdit(ctx, editPath, &deleteErr)

	var listed struct {
		Bundles []struct {
			VersionCode int64 `json:"versionCode"`
		} `json:"bundles"`
	}
	if err := c.doJSON(ctx, http.MethodGet, editPath+"/bundles", nil, &listed); err != nil {
		return playpreflight.SigningConsistencyResult{}, fmt.Errorf("list Google Play bundles for %s: %w", pkg, err)
	}
	if len(listed.Bundles) == 0 {
		return playpreflight.SigningConsistencyResult{}, fmt.Errorf("no bundles found on Google Play for %s", pkg)
	}
	slices.SortFunc(listed.Bundles, func(a, b struct {
		VersionCode int64 `json:"versionCode"`
	}) int {
		return cmp.Compare(b.VersionCode, a.VersionCode)
	})

	currentVC := listed.Bundles[0].VersionCode
	currentFP, err := c.generatedAPKCertFingerprint(ctx, pkg, currentVC)
	if err != nil {
		return playpreflight.SigningConsistencyResult{}, err
	}
	if len(listed.Bundles) == 1 {
		return playpreflight.SigningConsistencyResult{
			Package:            pkg,
			CurrentVersionCode: currentVC,
			CurrentFingerprint: currentFP,
			Consistent:         true,
			FirstRelease:       true,
		}, nil
	}

	prevVC := listed.Bundles[1].VersionCode
	prevFP, err := c.generatedAPKCertFingerprint(ctx, pkg, prevVC)
	if err != nil {
		return playpreflight.SigningConsistencyResult{}, err
	}
	consistent := playpreflight.NormalizeFingerprint(currentFP) == playpreflight.NormalizeFingerprint(prevFP)
	return playpreflight.SigningConsistencyResult{
		Package:             pkg,
		CurrentVersionCode:  currentVC,
		CurrentFingerprint:  currentFP,
		PreviousVersionCode: prevVC,
		PreviousFingerprint: prevFP,
		Consistent:          consistent,
	}, nil
}

func (c *googlePlayClient) generatedAPKCertFingerprint(ctx context.Context, pkg string, versionCode int64) (string, error) {
	path := "/androidpublisher/v3/applications/" + url.PathEscape(pkg) + "/generatedApks/" + strconv.FormatInt(versionCode, 10)
	var resp struct {
		GeneratedAPKs []struct {
			CertificateSHA256Fingerprint string `json:"certificateSha256Fingerprint"`
		} `json:"generatedApks"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return "", fmt.Errorf("read Google Play generated APKs for version code %d: %w", versionCode, err)
	}
	for _, apkInfo := range resp.GeneratedAPKs {
		if fp := strings.TrimSpace(apkInfo.CertificateSHA256Fingerprint); fp != "" {
			return strings.ToUpper(fp), nil
		}
	}
	return "", fmt.Errorf("no signing certificate found on Google Play for version code %d", versionCode)
}

func writePreflightJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func printPreflightResult(res playpreflight.Result) {
	for _, f := range res.Findings {
		loc := ""
		if f.File != "" {
			loc = " (" + f.File + ")"
		}
		if f.Acknowledged {
			note("acknowledged %s%s: %s (%s)", f.RuleID, loc, f.Title, f.AcknowledgedReason)
			continue
		}
		switch f.Severity {
		case playpreflight.SeverityCritical, playpreflight.SeverityError:
			fail("[%s] %s%s: %s", f.Severity, f.RuleID, loc, f.Title)
			detail("%s", f.Message)
			if f.Suggestion != "" {
				detail("fix: %s", f.Suggestion)
			}
		case playpreflight.SeverityWarning:
			warn("%s%s: %s", f.RuleID, loc, f.Title)
			detail("%s", f.Message)
			if f.Suggestion != "" {
				detail("fix: %s", f.Suggestion)
			}
		case playpreflight.SeverityInfo:
			note("%s: %s", f.RuleID, f.Title)
			detail("%s", f.Message)
		}
	}
	var parts []string
	if res.Summary.Critical > 0 {
		parts = append(parts, fmt.Sprintf("%d critical", res.Summary.Critical))
	}
	if res.Summary.Error > 0 {
		parts = append(parts, fmt.Sprintf("%d error", res.Summary.Error))
	}
	if res.Summary.Warning > 0 {
		parts = append(parts, fmt.Sprintf("%d warning", res.Summary.Warning))
	}
	if res.Summary.Info > 0 {
		parts = append(parts, fmt.Sprintf("%d info", res.Summary.Info))
	}
	if res.Summary.Acknowledged > 0 {
		parts = append(parts, fmt.Sprintf("%d acknowledged", res.Summary.Acknowledged))
	}
	summary := "0 issues"
	if len(parts) > 0 {
		summary = strings.Join(parts, ", ")
	}
	if res.Passed {
		done("Google Play preflight passed for %s (%s)", res.File, summary)
	}
}

func printSigningConsistency(res playpreflight.SigningConsistencyResult) {
	switch {
	case res.FirstRelease:
		note("first release (version code %d): %s", res.CurrentVersionCode, res.CurrentFingerprint)
		done("Google Play signing check passed (no earlier release to compare)")
	case res.Consistent:
		done("signing certificate consistent: version code %d -> %d (%s)", res.PreviousVersionCode, res.CurrentVersionCode, res.CurrentFingerprint)
	default:
		fail("signing certificate changed between version code %d and %d", res.PreviousVersionCode, res.CurrentVersionCode)
		detail("previous: %s", res.PreviousFingerprint)
		detail("current:  %s", res.CurrentFingerprint)
	}
}
