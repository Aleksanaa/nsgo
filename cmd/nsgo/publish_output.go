package main

// Store publish exit codes and JSON output contract follow GPC
// (https://github.com/yasserstudio/gpc, Copyright (c) 2026 GPC Contributors,
// MIT License, see NOTICE) and App Store Connect CLI
// (https://github.com/rorkai/App-Store-Connect-CLI, Copyright (c) 2026
// Rudrank Riyam, MIT License, see NOTICE).

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"golang.org/x/oauth2"
)

const publishJSONSchemaVersion = 1

// Documented exit codes shared by store publish commands.
const (
	publishExitOK         = 0
	publishExitGeneral    = 1
	publishExitUsage      = 2
	publishExitAuth       = 3
	publishExitAPI        = 4
	publishExitNetwork    = 5
	publishExitValidation = 6
	publishExitThreshold  = 7
)

// Stable error codes reported in publish -json error payloads.
const (
	publishErrCodeGeneral    = "GENERAL_ERROR"
	publishErrCodeUsage      = "USAGE_ERROR"
	publishErrCodeAuth       = "AUTH_ERROR"
	publishErrCodeAPI        = "API_ERROR"
	publishErrCodeNetwork    = "NETWORK_ERROR"
	publishErrCodeValidation = "VALIDATION_ERROR"
	publishErrCodeThreshold  = "THRESHOLD_BREACHED"
)

// publishError tags an error with its semantic exit code and machine-readable metadata.
type publishError struct {
	ExitCode   int
	Code       string
	Store      string
	HTTPStatus int
	Reason     string
	Details    []string
	Err        error
}

func (e *publishError) Error() string {
	if e.Err == nil {
		return e.Code
	}
	return e.Err.Error()
}

func (e *publishError) Unwrap() error { return e.Err }

func usageError(err error) error {
	if err == nil {
		return nil
	}
	return &publishError{ExitCode: publishExitUsage, Code: publishErrCodeUsage, Err: err}
}

func authError(store string, err error) error {
	if err == nil {
		return nil
	}
	return &publishError{ExitCode: publishExitAuth, Code: publishErrCodeAuth, Store: store, Err: err}
}

func apiError(store string, status int, reason string, err error) error {
	if err == nil {
		return nil
	}
	if reason == "" && status > 0 {
		reason = http.StatusText(status)
	}
	return &publishError{
		ExitCode:   publishExitAPI,
		Code:       publishErrCodeAPI,
		Store:      store,
		HTTPStatus: status,
		Reason:     reason,
		Err:        err,
	}
}

func networkError(store string, err error) error {
	if err == nil {
		return nil
	}
	return &publishError{ExitCode: publishExitNetwork, Code: publishErrCodeNetwork, Store: store, Err: err}
}

func validationError(err error, details ...string) error {
	if err == nil {
		return nil
	}
	return &publishError{ExitCode: publishExitValidation, Code: publishErrCodeValidation, Details: details, Err: err}
}

func thresholdError(reason string, err error) error {
	if err == nil {
		return nil
	}
	return &publishError{ExitCode: publishExitThreshold, Code: publishErrCodeThreshold, Reason: reason, Err: err}
}

// publishOutput is the single JSON document written to stdout when -json is set.
type publishOutput struct {
	SchemaVersion int                 `json:"schema_version"`
	OK            bool                `json:"ok"`
	Command       string              `json:"command"`
	Action        string              `json:"action,omitempty"`
	DryRun        bool                `json:"dry_run,omitempty"`
	GooglePlay    *playPublishResult  `json:"google_play,omitempty"`
	AppStore      *applePublishResult `json:"app_store,omitempty"`
	Listings      *listingsResult     `json:"listings,omitempty"`
	Warnings      []string            `json:"warnings"`
	Error         *publishErrorOutput `json:"error,omitempty"`
}

// playPublishResult reports identifiers and release state from Google Play bundle or rollout commands.
type playPublishResult struct {
	Package                 string   `json:"package"`
	Track                   string   `json:"track"`
	VersionCode             int64    `json:"version_code,omitempty"`
	VersionCodes            []string `json:"version_codes,omitempty"`
	EditID                  string   `json:"edit_id"`
	Committed               bool     `json:"committed"`
	Status                  string   `json:"status,omitempty"`
	RolloutFraction         *float64 `json:"rollout_fraction,omitempty"`
	ReleaseName             string   `json:"release_name,omitempty"`
	InAppUpdatePriority     *int     `json:"in_app_update_priority,omitempty"`
	ReleaseNotesLocales     []string `json:"release_notes_locales,omitempty"`
	ChangesNotSentForReview bool     `json:"changes_not_sent_for_review,omitempty"`
}

// applePublishResult reports identifiers and processing state from App Store Connect build uploads.
type applePublishResult struct {
	AppID           string `json:"app_id,omitempty"`
	BundleID        string `json:"bundle_id"`
	Platform        string `json:"platform"`
	Version         string `json:"version"`
	BuildNumber     string `json:"build_number"`
	BuildID         string `json:"build_id,omitempty"`
	ProcessingState string `json:"processing_state,omitempty"`
}

// listingsResult reports validated, planned (-dry-run), or uploaded store listings.
type listingsResult struct {
	Dir        string                    `json:"dir"`
	Stores     []string                  `json:"stores"`
	Locales    []string                  `json:"locales"`
	AppStore   *appStoreListingsResult   `json:"app_store,omitempty"`
	GooglePlay *googlePlayListingsResult `json:"google_play,omitempty"`
}

type appStoreListingsResult struct {
	AppID     string                 `json:"app_id,omitempty"`
	BundleID  string                 `json:"bundle_id,omitempty"`
	Platform  string                 `json:"platform"`
	Version   string                 `json:"version"`
	AppInfoID string                 `json:"app_info_id,omitempty"`
	VersionID string                 `json:"version_id,omitempty"`
	Locales   []string               `json:"locales"`
	Planned   []plannedListingChange `json:"planned,omitempty"`
}

type googlePlayListingsResult struct {
	Package                 string                 `json:"package"`
	EditID                  string                 `json:"edit_id,omitempty"`
	Committed               bool                   `json:"committed"`
	Track                   string                 `json:"track,omitempty"`
	VersionCodes            []string               `json:"version_codes,omitempty"`
	ChangesNotSentForReview bool                   `json:"changes_not_sent_for_review,omitempty"`
	Locales                 []string               `json:"locales"`
	Planned                 []plannedListingChange `json:"planned,omitempty"`
}

type plannedListingChange struct {
	Locale            string   `json:"locale"`
	Fields            []string `json:"fields,omitempty"`
	Screenshots       int      `json:"screenshots,omitempty"`
	Previews          int      `json:"previews,omitempty"`
	HasFeatureGraphic bool     `json:"has_feature_graphic,omitempty"`
	HasIcon           bool     `json:"has_icon,omitempty"`
	HasReleaseNotes   bool     `json:"has_release_notes,omitempty"`
}

// publishErrorOutput describes a command failure in -json mode.
type publishErrorOutput struct {
	ExitCode   int      `json:"exit_code"`
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	Store      string   `json:"store,omitempty"`
	HTTPStatus int      `json:"http_status,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Details    []string `json:"details,omitempty"`
}

// isGooglePlayAuthStatus reports whether a Google Play HTTP 403 error status indicates
// authentication or permission refusal rather than a business-logic rejection (e.g. versionCodeAlreadyUsed).
func isGooglePlayAuthStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "permission_denied", "unauthenticated", "forbidden", "insufficientpermissions", "autherror":
		return true
	default:
		return false
	}
}

// isNetworkError reports whether err represents a transport, DNS, connection, or timeout failure.
func isNetworkError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		return !errors.Is(urlErr.Err, context.Canceled)
	}
	if _, ok := errors.AsType[net.Error](err); ok {
		return true
	}
	return errors.Is(err, io.ErrUnexpectedEOF)
}

// classifyPublishError maps a publish error to its documented exit code and structured JSON error payload
// using typed errors rather than string matching.
func classifyPublishError(err error) (int, *publishErrorOutput) {
	if err == nil {
		return publishExitOK, nil
	}
	msg := redactPublishText(err.Error())

	if playErr, ok := errors.AsType[*googlePlayError](err); ok {
		code := publishExitAPI
		errCode := publishErrCodeAPI
		if playErr.StatusCode == http.StatusUnauthorized ||
			(playErr.StatusCode == http.StatusForbidden && isGooglePlayAuthStatus(playErr.Status)) {
			code = publishExitAuth
			errCode = publishErrCodeAuth
		}
		reason := firstNonEmpty(playErr.Status, http.StatusText(playErr.StatusCode))
		return code, &publishErrorOutput{
			ExitCode:   code,
			Code:       errCode,
			Message:    msg,
			Store:      storeTargetPlay,
			HTTPStatus: playErr.StatusCode,
			Reason:     reason,
		}
	}

	if diagErr, ok := errors.AsType[*appleWebDiagnosticError](err); ok {
		code := publishExitAPI
		errCode := publishErrCodeAPI
		switch diagErr.Kind {
		case appleWebDiagnosticDisabled, appleWebDiagnosticSessionExpired, appleWebDiagnosticTwoFactorDrift:
			code = publishExitAuth
			errCode = publishErrCodeAuth
		}
		return code, &publishErrorOutput{
			ExitCode:   code,
			Code:       errCode,
			Message:    msg,
			Store:      storeTargetAppStore,
			HTTPStatus: diagErr.HTTPStatus,
			Reason:     string(diagErr.Kind),
		}
	}

	if ascErr, ok := errors.AsType[*appStoreError](err); ok {
		code := publishExitAPI
		errCode := publishErrCodeAPI
		if ascErr.StatusCode == http.StatusUnauthorized || ascErr.StatusCode == http.StatusForbidden {
			code = publishExitAuth
			errCode = publishErrCodeAuth
		}
		reason := firstNonEmpty(ascErr.Code, ascErr.Title, http.StatusText(ascErr.StatusCode))
		return code, &publishErrorOutput{
			ExitCode:   code,
			Code:       errCode,
			Message:    msg,
			Store:      storeTargetAppStore,
			HTTPStatus: ascErr.StatusCode,
			Reason:     reason,
			Details:    redactPublishLines(ascErr.Parts),
		}
	}

	if tokErr, ok := errors.AsType[*oauthTokenError](err); ok {
		code := publishExitAuth
		errCode := publishErrCodeAuth
		if tokErr.StatusCode >= 500 {
			code = publishExitAPI
			errCode = publishErrCodeAPI
		}
		reason := firstNonEmpty(tokErr.Code, http.StatusText(tokErr.StatusCode))
		return code, &publishErrorOutput{
			ExitCode:   code,
			Code:       errCode,
			Message:    msg,
			Store:      storeTargetPlay,
			HTTPStatus: tokErr.StatusCode,
			Reason:     reason,
		}
	}

	if retrieveErr, ok := errors.AsType[*oauth2.RetrieveError](err); ok {
		status := 0
		if retrieveErr.Response != nil {
			status = retrieveErr.Response.StatusCode
		}
		code := publishExitAuth
		errCode := publishErrCodeAuth
		if status >= 500 {
			code = publishExitAPI
			errCode = publishErrCodeAPI
		}
		reason := firstNonEmpty(retrieveErr.ErrorCode, http.StatusText(status))
		return code, &publishErrorOutput{
			ExitCode:   code,
			Code:       errCode,
			Message:    msg,
			Store:      storeTargetPlay,
			HTTPStatus: status,
			Reason:     reason,
		}
	}

	if pubErr, ok := errors.AsType[*publishError](err); ok {
		code := pubErr.ExitCode
		if code == 0 {
			code = publishExitGeneral
		}
		errCode := pubErr.Code
		if errCode == "" {
			errCode = publishExitCodeName(code)
		}
		return code, &publishErrorOutput{
			ExitCode:   code,
			Code:       errCode,
			Message:    msg,
			Store:      pubErr.Store,
			HTTPStatus: pubErr.HTTPStatus,
			Reason:     pubErr.Reason,
			Details:    redactPublishLines(pubErr.Details),
		}
	}

	if isNetworkError(err) {
		return publishExitNetwork, &publishErrorOutput{
			ExitCode: publishExitNetwork,
			Code:     publishErrCodeNetwork,
			Message:  msg,
		}
	}

	return publishExitGeneral, &publishErrorOutput{
		ExitCode: publishExitGeneral,
		Code:     publishErrCodeGeneral,
		Message:  msg,
	}
}

func publishExitCodeName(code int) string {
	switch code {
	case publishExitUsage:
		return publishErrCodeUsage
	case publishExitAuth:
		return publishErrCodeAuth
	case publishExitAPI:
		return publishErrCodeAPI
	case publishExitNetwork:
		return publishErrCodeNetwork
	case publishExitValidation:
		return publishErrCodeValidation
	case publishExitThreshold:
		return publishErrCodeThreshold
	default:
		return publishErrCodeGeneral
	}
}

func redactPublishText(s string) string {
	return pemBlock.ReplaceAllString(s, "[redacted key]")
}

func redactPublishLines(lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = redactPublishText(l)
	}
	return out
}

func writePublishJSON(w io.Writer, out publishOutput) error {
	if out.SchemaVersion == 0 {
		out.SchemaVersion = publishJSONSchemaVersion
	}
	if out.Warnings == nil {
		out.Warnings = []string{}
	} else {
		out.Warnings = redactPublishLines(out.Warnings)
	}
	if out.Error != nil {
		out.Error.Message = redactPublishText(out.Error.Message)
		out.Error.Details = redactPublishLines(out.Error.Details)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

// hasJSONFlag scans raw arguments before "--" for -json so usage errors during flag parsing still emit JSON.
func hasJSONFlag(args []string) bool {
	enabled := false
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		trimmed := strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-")
		if trimmed == "json" {
			enabled = true
			continue
		}
		if val, ok := strings.CutPrefix(trimmed, "json="); ok {
			if b, err := strconv.ParseBool(val); err == nil {
				enabled = b
			}
		}
	}
	return enabled
}

// parseStoreFlagSet parses flags with ContinueOnError so usage errors map cleanly to exit code 2
// and -json still outputs a structured error object.
func parseStoreFlagSet(fs *flag.FlagSet, args []string, paths int) (help bool, err error) {
	fs.SetOutput(io.Discard)
	err = parseCommand(fs, args, paths)
	if errors.Is(err, flag.ErrHelp) {
		fs.SetOutput(os.Stderr)
		fs.Usage()
		return true, nil
	}
	if err != nil {
		return false, usageError(err)
	}
	return false, nil
}

// runStorePublish dispatches nsgo publish's store subcommands (ios, macos, -target android, -store),
// writes one JSON object to stdout when -json is set, and returns the documented exit code.
func runStorePublish(ctx context.Context, args []string, stdout io.Writer) (int, error) {
	if len(args) > 0 && (args[0] == "ios" || args[0] == "macos") {
		target := args[0]
		subArgs := args[1:]
		jsonOutput := hasJSONFlag(subArgs)
		out, usedJSON, help, err := publishAppleResult(ctx, target, subArgs)
		if help {
			return publishExitOK, nil
		}
		jsonOutput = jsonOutput || usedJSON
		return finishStorePublish(stdout, jsonOutput, "publish "+target, out, err)
	}

	jsonOutput := hasJSONFlag(args)
	fs := flag.NewFlagSet("publish", flag.ContinueOnError)
	var o publishOptions
	target := fs.String("target", "", "publish an Android App Bundle to Google Play with `android`, or comma-separated desktop targets with -store steam")
	fs.StringVar(&o.store, "store", "", "publish to comma-separated `stores`: appstore, play, microsoft or all; appgallery, xiaomi, oppo, vivo or taptap for Android channel APKs; steam for Steam depots")
	fs.StringVar(&o.listings, "listings", "", "the store listings `directory` holding listing.yaml, products.yaml and locale subdirectories (default: nsgo.yaml's store.dir, else store)")
	fs.StringVar(&o.products, "products", "", "the in-app purchases and subscriptions catalog YAML `file` (default: products.yaml in the listings directory when present)")
	fs.StringVar(&o.storeKit, "storekit", "", "write an Xcode StoreKit configuration `file` (.storekit) from products.yaml for simulator testing")
	fs.StringVar(&o.dataSafety, "data-safety", "", "Google Play Data safety CSV `file` exported from Play Console (default: store.data_safety, listing.yaml's google_play.data_safety, or data_safety.csv in the store listings directory)")
	fs.BoolVar(&o.appPrivacy, "app-privacy", false, "opt-in: plan, apply and publish App Store App Privacy details from app_privacy.yaml (or app_privacy_details.json) using a cached Apple web session (private App Store Connect web endpoints)")
	fs.BoolVar(&o.checkRole, "check-role", false, "verify the configured App Store Connect API key's role via a cached Apple web session before uploading")
	fs.StringVar(&o.appleID, "apple-id", "", "Apple ID `email` whose cached web session -app-privacy or -check-role uses (default: NSGO_APPLE_ID or last signed-in session)")
	fs.StringVar(&o.appleProvider, "apple-provider", "", "App Store Connect `provider` ID or public provider ID to select for -app-privacy or -check-role (default: NSGO_APPLE_PROVIDER)")
	fs.BoolVar(&o.dryRun, "dry-run", false, "validate listings, Google Play publish inputs, Data safety CSV, channel APKs, Microsoft Store diff, or SteamPipe VDFs without uploading or committing (with -app-privacy, also prints the planned App Privacy diff)")
	fs.StringVar(&o.androidChannel, "android-channel", "", "the android.channels `name` whose APK to upload (default: the store name)")
	fs.StringVar(&o.releaseNotes, "release-notes", "", "a text or Markdown `file` of release notes for Android channel store uploads")
	fs.StringVar(&o.platform, "platform", "", "the App Store Connect `platform`: ios, macos, tvos or visionos (default: listing.yaml's app_store.platform, else ios)")
	fs.StringVar(&o.version, "version", "", "the app `version` string for App Store Connect or Steam depots (default: listing.yaml's app_store.version, else nsgo.yaml's version)")
	fs.BoolFunc("phased-release", "enable (or disable with -phased-release=false) App Store phased release for the version", func(s string) error {
		b, err := strconv.ParseBool(s)
		if err == nil {
			o.phasedRelease = &b
		}
		return err
	})
	fs.StringVar(&o.flight, "flight", "", "the Microsoft Store package `flight` friendly name or ID (with -store microsoft)")
	fs.StringVar(&o.steam.branch, "branch", "", "Steam `branch` to set live with -store steam -live (non-default branches only, such as beta)")
	fs.BoolVar(&o.steam.live, "live", false, "set the uploaded Steam build live on -branch (requires -store steam and a non-default -branch)")
	fs.BoolVar(&o.steam.preview, "preview", false, "run SteamPipe in preview mode (Preview 1) to validate without uploading (requires -store steam)")
	fs.StringVar(&o.steam.output, "output", "", "the build's output `directory` for Steam depots (default: nsgo.yaml's build.output)")
	fs.StringVar(&o.steam.desc, "desc", "", "Steam build `description` (default: \"<name> <version>\")")
	var play playPublishOptions
	var rollout *float64
	fs.StringVar(&o.track, "track", "", "the Google Play `track`: with -target android, the track to publish to or manage; with -store, the track to update release notes on (default: listing.yaml's google_play.track)")
	fs.BoolVar(&play.internalSharing, "internal-sharing", false, "upload an Android App Bundle to Google Play Internal App Sharing without assigning a track")
	fs.Func("rollout", "staged rollout `fraction`, strictly between 0 and 1 (e.g. 0.1 for 10%); for -target android or -store microsoft", func(s string) error {
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			rollout = &f
		}
		return err
	})
	fs.StringVar(&play.action, "rollout-action", "", "change the track's staged release: `increase|halt|resume|complete` (no bundle upload)")
	fs.StringVar(&play.name, "release-name", "", "Google Play release `name` for a new bundle")
	fs.StringVar(&play.symbols, "symbols", "", "Google Play native debug symbols `.zip` or ABI directory for a new bundle (default: sibling -symbols.zip or the bundle's .so files)")
	fs.Func("in-app-update-priority", "Google Play in-app update `priority` for a new bundle, 0–5", func(s string) error {
		n, err := strconv.Atoi(s)
		if err == nil {
			play.priority = &n
		}
		return err
	})
	fs.Func("version-code", "Google Play release `version code` to update notes on with -store play; required when the track has multiple releases", func(s string) error {
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil || n <= 0 {
			return errors.New("version code must be a positive integer")
		}
		o.playRelease.versionCode = strconv.FormatInt(n, 10)
		return nil
	})
	fs.BoolVar(&o.playRelease.changesNotSentForReview, "changes-not-sent-for-review", false, "commit Google Play changes without submitting them for review")
	flagJSON := fs.Bool("json", false, "write a machine-readable JSON result object to stdout; progress stays on stderr")

	help, err := parseStoreFlagSet(fs, args, 1)
	if help {
		return publishExitOK, nil
	}
	if err != nil {
		cmdName := "publish"
		if *target == "android" {
			cmdName = "publish android"
		}
		return finishStorePublish(stdout, jsonOutput, cmdName, nil, err)
	}
	jsonOutput = *flagJSON

	if strings.EqualFold(strings.TrimSpace(o.store), storeTargetSteam) {
		if play != (playPublishOptions{}) || rollout != nil {
			return finishStorePublish(stdout, jsonOutput, "publish", nil,
				usageError(errors.New("publish: -store steam takes -target, -output, -version, -desc, -branch, -live, -preview and -dry-run")))
		}
		o.target = *target
		out, err := publishWithContextResult(ctx, o, fs.Arg(0))
		return finishStorePublish(stdout, jsonOutput, "publish", out, err)
	}

	switch *target {
	case "android":
		rest := o
		rest.track, rest.listings, rest.dataSafety = "", "", ""
		rest.dryRun = false
		rest.playRelease.changesNotSentForReview = false
		if rest != (publishOptions{}) {
			return finishStorePublish(stdout, jsonOutput, "publish android", nil,
				usageError(errors.New("publish: -target android takes -track or -internal-sharing, Google Play release flags and an App Bundle or project directory")))
		}
		play.fraction = rollout
		play.track, play.listings, play.dataSafety = o.track, o.listings, o.dataSafety
		play.dryRun = o.dryRun
		play.changesNotSentForReview = o.playRelease.changesNotSentForReview
		if play.internalSharing {
			play.jsonOut = jsonOutput
			play.stdout = stdout
			if err := play.validate(); err != nil {
				return finishStorePublish(stdout, jsonOutput, "publish android", nil, err)
			}
			if err := publishPlayInternalSharing(ctx, play, fs.Arg(0)); err != nil {
				return finishStorePublish(stdout, jsonOutput, "publish android", nil, err)
			}
			return publishExitOK, nil
		}
		out, err := publishPlayResult(ctx, play, fs.Arg(0))
		return finishStorePublish(stdout, jsonOutput, "publish android", out, err)
	case "":
		if play != (playPublishOptions{}) {
			return finishStorePublish(stdout, jsonOutput, "publish listings", nil,
				usageError(errors.New("publish: -rollout-action, -release-name, -in-app-update-priority and -internal-sharing require -target android")))
		}
		o.rollout = rollout
		out, err := publishWithContextResult(ctx, o, fs.Arg(0))
		return finishStorePublish(stdout, jsonOutput, "publish listings", out, err)
	default:
		return finishStorePublish(stdout, jsonOutput, "publish", nil,
			usageError(fmt.Errorf("publish: unknown target %q", *target)))
	}
}

func finishStorePublish(stdout io.Writer, jsonOutput bool, command string, out *publishOutput, err error) (int, error) {
	if err == nil {
		if jsonOutput {
			payload := publishOutput{
				SchemaVersion: publishJSONSchemaVersion,
				OK:            true,
				Command:       command,
			}
			if out != nil {
				payload = *out
				if payload.SchemaVersion == 0 {
					payload.SchemaVersion = publishJSONSchemaVersion
				}
				if payload.Command == "" {
					payload.Command = command
				}
				payload.OK = true
			}
			if werr := writePublishJSON(stdout, payload); werr != nil {
				return publishExitGeneral, werr
			}
		}
		return publishExitOK, nil
	}

	code, errOut := classifyPublishError(err)
	if jsonOutput {
		payload := publishOutput{
			SchemaVersion: publishJSONSchemaVersion,
			OK:            false,
			Command:       command,
			Error:         errOut,
		}
		if out != nil {
			payload = *out
			payload.SchemaVersion = publishJSONSchemaVersion
			if payload.Command == "" {
				payload.Command = command
			}
			payload.OK = false
			payload.Error = errOut
		}
		_ = writePublishJSON(stdout, payload)
	}
	return code, err
}

func planAppStoreListings(listings *storeListings) []plannedListingChange {
	planned := make([]plannedListingChange, 0, len(listings.Locales))
	for _, loc := range listings.Locales {
		a := loc.AppStore
		var fields []string
		if a.Title != "" {
			fields = append(fields, "title")
		}
		if a.Subtitle != "" {
			fields = append(fields, "subtitle")
		}
		if a.Description != "" {
			fields = append(fields, "description")
		}
		if a.Keywords != "" {
			fields = append(fields, "keywords")
		}
		if a.ReleaseNotes != "" {
			fields = append(fields, "release_notes")
		}
		if a.PromotionalText != "" {
			fields = append(fields, "promotional_text")
		}
		if a.SupportURL != "" {
			fields = append(fields, "support_url")
		}
		if a.MarketingURL != "" {
			fields = append(fields, "marketing_url")
		}
		if a.PrivacyPolicyURL != "" {
			fields = append(fields, "privacy_policy_url")
		}
		screenshots := 0
		for _, files := range a.Screenshots {
			screenshots += len(files)
		}
		previews := 0
		for _, files := range a.Previews {
			previews += len(files)
		}
		planned = append(planned, plannedListingChange{
			Locale:          a.Locale,
			Fields:          fields,
			Screenshots:     screenshots,
			Previews:        previews,
			HasReleaseNotes: a.ReleaseNotes != "",
		})
	}
	return planned
}

func planGooglePlayListings(listings *storeListings) []plannedListingChange {
	planned := make([]plannedListingChange, 0, len(listings.Locales))
	for _, loc := range listings.Locales {
		g := loc.GooglePlay
		var fields []string
		if g.Title != "" {
			fields = append(fields, "title")
		}
		if g.ShortDescription != "" {
			fields = append(fields, "short_description")
		}
		if g.Description != "" {
			fields = append(fields, "description")
		}
		if g.VideoURL != "" {
			fields = append(fields, "video_url")
		}
		if g.ReleaseNotes != "" {
			fields = append(fields, "release_notes")
		}
		screenshots := 0
		for _, files := range g.Screenshots {
			screenshots += len(files)
		}
		planned = append(planned, plannedListingChange{
			Locale:            g.Locale,
			Fields:            fields,
			Screenshots:       screenshots,
			HasFeatureGraphic: g.FeatureGraphic != "",
			HasIcon:           g.Icon != "",
			HasReleaseNotes:   g.ReleaseNotes != "",
		})
	}
	return planned
}
