// App Store Connect app-record creation via App Store Connect's private Iris
// web endpoints, using the shared Apple web session in apple_web_session.go.
//
// The Iris app-creation request contract, userAppPermissions endpoint,
// duplicate-name auto-rename, 409 already-exists conflict resolution, and
// limited-access user grants follow App Store Connect CLI
// (https://github.com/rorkai/App-Store-Connect-CLI), Copyright (c) 2026 Rudrank Riyam,
// licensed under the MIT License (see NOTICE).

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

const (
	appStoreCreateDefaultLocale   = "en-US"
	appStoreCreateDefaultPlatform = "IOS"
	appStoreCreateDefaultVersion  = "1.0"
	appStoreCreateMaxSKULen       = 100
	appStoreAutoRenameAttempts    = 5

	appCreateAccessFull    = "full"
	appCreateAccessLimited = "limited"
)

// appleWebAppCreateAttrs holds the normalized attributes sent to POST /iris/v1/apps.
type appleWebAppCreateAttrs struct {
	Name          string
	SKU           string
	PrimaryLocale string
	BundleID      string
	CompanyName   string
	Platform      string
	VersionString string
}

// appleWebAppRecord is an app resource returned by App Store Connect's Iris v1 /apps endpoints.
type appleWebAppRecord struct {
	ID            string
	Name          string
	BundleID      string
	SKU           string
	PrimaryLocale string
}

type irisRelationshipRef struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type irisAppCreateRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			SKU           string `json:"sku"`
			PrimaryLocale string `json:"primaryLocale"`
			BundleID      string `json:"bundleId"`
			CompanyName   string `json:"companyName,omitempty"`
		} `json:"attributes"`
		Relationships struct {
			AppStoreVersions struct {
				Data []irisRelationshipRef `json:"data"`
			} `json:"appStoreVersions"`
			AppInfos struct {
				Data []irisRelationshipRef `json:"data"`
			} `json:"appInfos"`
		} `json:"relationships"`
	} `json:"data"`
	Included []any `json:"included"`
}

func normalizeAppCreateAttrs(attrs appleWebAppCreateAttrs) (appleWebAppCreateAttrs, error) {
	attrs.Name = strings.TrimSpace(attrs.Name)
	attrs.SKU = strings.TrimSpace(attrs.SKU)
	attrs.PrimaryLocale = strings.TrimSpace(attrs.PrimaryLocale)
	attrs.BundleID = strings.TrimSpace(attrs.BundleID)
	attrs.CompanyName = strings.TrimSpace(attrs.CompanyName)
	attrs.Platform = strings.ToUpper(strings.TrimSpace(attrs.Platform))
	attrs.VersionString = strings.TrimSpace(attrs.VersionString)

	if attrs.Name == "" {
		return attrs, errors.New("app name is required (set name in nsgo.yaml, title in store listings, or -name)")
	}
	if n := utf8.RuneCountInString(attrs.Name); n > appStoreTitleMax {
		return attrs, fmt.Errorf("app name %q is %d characters (App Store max %d)", attrs.Name, n, appStoreTitleMax)
	}
	if attrs.BundleID == "" {
		return attrs, errors.New("bundle ID is required (set id in nsgo.yaml, app_store.bundle_id in store/listing.yaml, or -bundle-id)")
	}
	if attrs.SKU == "" {
		return attrs, errors.New("SKU is required (set app_store.sku in store/listing.yaml or -sku)")
	}
	if n := utf8.RuneCountInString(attrs.SKU); n > appStoreCreateMaxSKULen {
		return attrs, fmt.Errorf("SKU %q is %d characters (max %d)", attrs.SKU, n, appStoreCreateMaxSKULen)
	}
	if attrs.PrimaryLocale == "" {
		attrs.PrimaryLocale = appStoreCreateDefaultLocale
	}
	if !validAppStoreLocales[attrs.PrimaryLocale] {
		return attrs, fmt.Errorf("unsupported App Store primary locale %q", attrs.PrimaryLocale)
	}
	if attrs.Platform == "" {
		attrs.Platform = appStoreCreateDefaultPlatform
	}
	if attrs.VersionString == "" {
		attrs.VersionString = appStoreCreateDefaultVersion
	}

	switch attrs.Platform {
	case "IOS", "MAC_OS", "TV_OS", "UNIVERSAL":
	default:
		return attrs, fmt.Errorf("platform %q is unsupported for App Store Connect app creation; use ios, macos, tvos or universal", attrs.Platform)
	}
	return attrs, nil
}

// buildAppCreateRequest builds the exact JSON:API payload expected by POST /iris/v1/apps.
// Apple's New App form access-level fields are applied separately after creation;
// do not add undocumented fields to this payload.
func buildAppCreateRequest(attrs appleWebAppCreateAttrs) *irisAppCreateRequest {
	req := &irisAppCreateRequest{}
	req.Data.Type = "apps"
	req.Data.Attributes.SKU = attrs.SKU
	req.Data.Attributes.PrimaryLocale = attrs.PrimaryLocale
	req.Data.Attributes.BundleID = attrs.BundleID
	req.Data.Attributes.CompanyName = attrs.CompanyName

	const (
		storeVersionID             = "${new-appStoreVersion}"
		storeVersionLocalizationID = "${new-appStoreVersionLocalization}"
		appInfoID                  = "${new-appInfo}"
		appInfoLocalizationID      = "${new-appInfoLocalization}"
	)

	req.Data.Relationships.AppStoreVersions.Data = []irisRelationshipRef{
		{Type: "appStoreVersions", ID: storeVersionID},
	}
	req.Data.Relationships.AppInfos.Data = []irisRelationshipRef{
		{Type: "appInfos", ID: appInfoID},
	}

	type appStoreVersionData struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			VersionString string `json:"versionString"`
			Platform      string `json:"platform"`
		} `json:"attributes"`
		Relationships struct {
			AppStoreVersionLocalizations struct {
				Data []irisRelationshipRef `json:"data"`
			} `json:"appStoreVersionLocalizations"`
		} `json:"relationships"`
	}
	version := appStoreVersionData{Type: "appStoreVersions", ID: storeVersionID}
	version.Attributes.VersionString = attrs.VersionString
	version.Attributes.Platform = attrs.Platform
	version.Relationships.AppStoreVersionLocalizations.Data = []irisRelationshipRef{
		{Type: "appStoreVersionLocalizations", ID: storeVersionLocalizationID},
	}

	type appStoreVersionLocalizationData struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Locale string `json:"locale"`
		} `json:"attributes"`
	}
	versionLoc := appStoreVersionLocalizationData{
		Type: "appStoreVersionLocalizations",
		ID:   storeVersionLocalizationID,
	}
	versionLoc.Attributes.Locale = attrs.PrimaryLocale

	type appInfoData struct {
		Type          string `json:"type"`
		ID            string `json:"id"`
		Relationships struct {
			AppInfoLocalizations struct {
				Data []irisRelationshipRef `json:"data"`
			} `json:"appInfoLocalizations"`
		} `json:"relationships"`
	}
	info := appInfoData{Type: "appInfos", ID: appInfoID}
	info.Relationships.AppInfoLocalizations.Data = []irisRelationshipRef{
		{Type: "appInfoLocalizations", ID: appInfoLocalizationID},
	}

	type appInfoLocalizationData struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Locale string `json:"locale"`
			Name   string `json:"name"`
		} `json:"attributes"`
	}
	infoLoc := appInfoLocalizationData{
		Type: "appInfoLocalizations",
		ID:   appInfoLocalizationID,
	}
	infoLoc.Attributes.Locale = attrs.PrimaryLocale
	infoLoc.Attributes.Name = attrs.Name

	req.Included = []any{
		version,
		versionLoc,
		info,
		infoLoc,
	}
	return req
}

func decodeIrisAppRecord(r irisResource) appleWebAppRecord {
	rec := appleWebAppRecord{ID: strings.TrimSpace(r.ID)}
	if v, ok := r.Attributes["name"].(string); ok {
		rec.Name = strings.TrimSpace(v)
	}
	if v, ok := r.Attributes["bundleId"].(string); ok {
		rec.BundleID = strings.TrimSpace(v)
	}
	if v, ok := r.Attributes["sku"].(string); ok {
		rec.SKU = strings.TrimSpace(v)
	}
	if v, ok := r.Attributes["primaryLocale"].(string); ok {
		rec.PrimaryLocale = strings.TrimSpace(v)
	}
	return rec
}

// --- Iris v1 app creation & permission methods on appleWebClient ---

func (c *appleWebClient) findAppByBundleID(ctx context.Context, bundleID string) (*appleWebAppRecord, error) {
	bundleID = strings.TrimSpace(bundleID)
	if bundleID == "" {
		return nil, errors.New("bundle ID is required")
	}
	q := url.Values{}
	q.Set("filter[bundleId]", bundleID)
	resources, err := c.listIrisResources(ctx, "/apps?"+q.Encode())
	if err != nil {
		return nil, err
	}
	for _, r := range resources {
		rec := decodeIrisAppRecord(r)
		if rec.ID == "" {
			continue
		}
		if rec.BundleID == "" || strings.EqualFold(rec.BundleID, bundleID) {
			if rec.BundleID == "" {
				rec.BundleID = bundleID
			}
			return &rec, nil
		}
	}
	return nil, nil
}

func (c *appleWebClient) findAppBySKU(ctx context.Context, sku string) (*appleWebAppRecord, error) {
	sku = strings.TrimSpace(sku)
	if sku == "" {
		return nil, errors.New("SKU is required")
	}
	q := url.Values{}
	q.Set("filter[sku]", sku)
	resources, err := c.listIrisResources(ctx, "/apps?"+q.Encode())
	if err != nil {
		return nil, err
	}
	for _, r := range resources {
		rec := decodeIrisAppRecord(r)
		if rec.ID == "" {
			continue
		}
		if rec.SKU == "" || rec.SKU == sku {
			if rec.SKU == "" {
				rec.SKU = sku
			}
			return &rec, nil
		}
	}
	return nil, nil
}

func (c *appleWebClient) createApp(ctx context.Context, attrs appleWebAppCreateAttrs) (*appleWebAppRecord, error) {
	normalized, err := normalizeAppCreateAttrs(attrs)
	if err != nil {
		return nil, err
	}
	req := buildAppCreateRequest(normalized)
	raw, err := c.doIrisRequest(ctx, http.MethodPost, "/apps", req)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Data irisResource `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("decode App Store Connect create app response: %w", err)
	}
	rec := decodeIrisAppRecord(payload.Data)
	if rec.ID == "" {
		return nil, errors.New("App Store Connect create app returned an empty app ID")
	}
	if rec.Name == "" {
		rec.Name = normalized.Name
	}
	if rec.BundleID == "" {
		rec.BundleID = normalized.BundleID
	}
	if rec.SKU == "" {
		rec.SKU = normalized.SKU
	}
	if rec.PrimaryLocale == "" {
		rec.PrimaryLocale = normalized.PrimaryLocale
	}
	return &rec, nil
}

// setUserAppPermission grants or revokes access for all siloable users on appID.
func (c *appleWebClient) setUserAppPermission(ctx context.Context, appID, access string) error {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return errors.New("app ID is required")
	}
	mode := strings.ToLower(strings.TrimSpace(access))
	var operation string
	switch mode {
	case appCreateAccessFull:
		operation = "GRANT"
	case appCreateAccessLimited:
		operation = "REVOKE"
	default:
		return errors.New("access must be full or limited")
	}
	req := map[string]any{
		"data": map[string]any{
			"type": "userAppPermissions",
			"attributes": map[string]any{
				"appAdamId":         appID,
				"operationType":     operation,
				"userOperationType": "ALL_SILOABLE_USERS",
			},
		},
	}
	_, err := c.doIrisRequest(ctx, http.MethodPost, "/userAppPermissions", req)
	return err
}

// --- Error classifiers for Iris app creation responses ---

var appleWebAppCreateExistsCodes = []string{
	"ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE",
	"ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE.SAME_ACCOUNT",
}

func isAppleWebAppCreateExistsConflict(err error) bool {
	apiErr, ok := errors.AsType[*appleWebAPIError](err)
	if !ok || apiErr == nil || apiErr.Status != http.StatusConflict {
		return false
	}
	for _, code := range apiErr.Codes {
		for _, candidate := range appleWebAppCreateExistsCodes {
			if strings.EqualFold(code, candidate) {
				return true
			}
		}
	}
	return false
}

func isAppleWebDuplicateAppNameError(err error) bool {
	apiErr, ok := errors.AsType[*appleWebAPIError](err)
	if !ok || apiErr == nil || len(apiErr.rawBody) == 0 {
		return false
	}
	var payload struct {
		Errors []struct {
			Code   string `json:"code"`
			Detail string `json:"detail"`
			Title  string `json:"title"`
		} `json:"errors"`
	}
	if json.Unmarshal(apiErr.rawBody, &payload) != nil {
		body := strings.ToLower(string(apiErr.rawBody))
		return strings.Contains(body, "app name") && strings.Contains(body, "already")
	}
	for _, e := range payload.Errors {
		code := strings.ToUpper(strings.TrimSpace(e.Code))
		detail := strings.ToLower(strings.TrimSpace(e.Detail))
		title := strings.ToLower(strings.TrimSpace(e.Title))
		if strings.Contains(code, "DUPLICATE") && (strings.Contains(detail, "app name") || strings.Contains(title, "app name")) {
			return true
		}
		if strings.Contains(detail, "app name you entered is already being used") {
			return true
		}
	}
	return false
}

func isAppleWebMissingCompanyNameError(err error) bool {
	apiErr, ok := errors.AsType[*appleWebAPIError](err)
	if !ok || apiErr == nil || len(apiErr.rawBody) == 0 {
		return false
	}
	var payload struct {
		Errors []struct {
			AttributeName string `json:"attributeName"`
			Detail        string `json:"detail"`
			Title         string `json:"title"`
		} `json:"errors"`
	}
	if json.Unmarshal(apiErr.rawBody, &payload) != nil {
		return false
	}
	for _, e := range payload.Errors {
		attr := strings.ToLower(strings.TrimSpace(e.AttributeName))
		text := strings.ToLower(strings.TrimSpace(e.Title + " " + e.Detail))
		if attr == "companyname" && (strings.Contains(text, "is required") ||
			strings.Contains(text, "required attribute") ||
			strings.Contains(text, "missing") ||
			strings.Contains(text, "must provide")) {
			return true
		}
		if strings.Contains(text, "missing a required attribute") && strings.Contains(text, "attribute 'companyname'") {
			return true
		}
	}
	return false
}

func explainAppStoreCreateError(err error, autoRename bool) error {
	if isAppleWebMissingCompanyNameError(err) {
		return fmt.Errorf("create App Store Connect app: Apple requires a company name for this account; retry with -company-name or app_store.company_name: %w", err)
	}
	if !autoRename && isAppleWebDuplicateAppNameError(err) {
		return fmt.Errorf("create App Store Connect app: app name is already in use; choose a different -name or omit -auto-rename=false: %w", err)
	}
	return fmt.Errorf("create App Store Connect app: %w", err)
}

// --- Auto-rename helpers ---

func bundleIDNameSuffix(bundleID string) string {
	bundleID = strings.TrimSpace(bundleID)
	if bundleID == "" {
		return ""
	}
	parts := strings.Split(bundleID, ".")
	for _, part := range slices.Backward(parts) {
		if part := sanitizeAppNameSuffix(strings.TrimSpace(part)); part != "" {
			return part
		}
	}
	return ""
}

func sanitizeAppNameSuffix(value string) string {
	var b strings.Builder
	b.Grow(len(value))
	lastDash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func autoRenameCandidate(baseName, suffix string, attempt int) string {
	trySuffix := suffix
	if attempt > 0 {
		trySuffix = fmt.Sprintf("%s-%d", suffix, attempt+1)
	}
	return formatAppNameWithSuffix(baseName, trySuffix)
}

func formatAppNameWithSuffix(baseName, suffix string) string {
	baseName = strings.TrimSpace(baseName)
	suffix = strings.TrimSpace(suffix)
	if baseName == "" || suffix == "" {
		return ""
	}
	const sep = " - "
	suffixRunes := []rune(suffix)
	maxBase := appStoreTitleMax - len([]rune(sep)) - len(suffixRunes)
	if maxBase <= 0 {
		if len(suffixRunes) > appStoreTitleMax {
			return string(suffixRunes[:appStoreTitleMax])
		}
		return suffix
	}
	baseRunes := []rune(baseName)
	if len(baseRunes) > maxBase {
		baseName = strings.TrimSpace(string(baseRunes[:maxBase]))
		baseName = strings.TrimSpace(strings.TrimRight(baseName, "-"))
	}
	if baseName == "" {
		return suffix
	}
	return baseName + sep + suffix
}

func acceptedExistingAppNames(name, bundleID string, autoRename bool) []string {
	names := []string{name}
	if !autoRename {
		return names
	}
	suffix := bundleIDNameSuffix(bundleID)
	if suffix == "" {
		return names
	}
	for attempt := range appStoreAutoRenameAttempts {
		if candidate := autoRenameCandidate(name, suffix, attempt); candidate != "" {
			names = append(names, candidate)
		}
	}
	return names
}

// --- Public App Store Connect API user access helpers (for -access limited -user) ---

func normalizeAppCreateAccess(access string, userIDs []string) (string, []string, error) {
	access = strings.ToLower(strings.TrimSpace(access))
	seen := make(map[string]bool, len(userIDs))
	deduped := make([]string, 0, len(userIDs))
	for _, raw := range userIDs {
		id := strings.TrimSpace(raw)
		if id == "" {
			return "", nil, errors.New("publish apple create: -user must not be empty")
		}
		if !seen[id] {
			seen[id] = true
			deduped = append(deduped, id)
		}
	}

	switch access {
	case "":
		if len(deduped) > 0 {
			return "", nil, errors.New("publish apple create: -user requires -access limited")
		}
		return "", nil, nil
	case appCreateAccessFull:
		if len(deduped) > 0 {
			return "", nil, errors.New("publish apple create: -user requires -access limited")
		}
		return appCreateAccessFull, nil, nil
	case appCreateAccessLimited:
		return appCreateAccessLimited, deduped, nil
	default:
		return "", nil, fmt.Errorf("publish apple create: -access must be full or limited (got %q)", access)
	}
}

func (c *appStoreClient) getAppStoreUser(ctx context.Context, userID string) (allAppsVisible bool, err error) {
	var resp ascSingleResponse
	if err := c.doJSON(ctx, http.MethodGet, "/v1/users/"+url.PathEscape(userID), nil, &resp); err != nil {
		return false, err
	}
	visible, _ := resp.Data.Attributes["allAppsVisible"].(bool)
	return visible, nil
}

func (c *appStoreClient) addUserVisibleApps(ctx context.Context, userID, appID string) error {
	body := map[string]any{
		"data": []map[string]string{
			{"type": "apps", "id": appID},
		},
	}
	return c.doJSON(ctx, http.MethodPost, "/v1/users/"+url.PathEscape(userID)+"/relationships/visibleApps", body, nil)
}

func (c *appStoreClient) removeUserVisibleApps(ctx context.Context, userID, appID string) error {
	body := map[string]any{
		"data": []map[string]string{
			{"type": "apps", "id": appID},
		},
	}
	return c.doJSON(ctx, http.MethodDelete, "/v1/users/"+url.PathEscape(userID)+"/relationships/visibleApps", body, nil)
}

func ensureAppCreateUsersExist(ctx context.Context, client *appStoreClient, userIDs []string) error {
	for _, userID := range userIDs {
		allAppsVisible, err := client.getAppStoreUser(ctx, userID)
		if err != nil {
			if apiErr, ok := errors.AsType[*appStoreError](err); ok && apiErr.StatusCode == http.StatusNotFound {
				return fmt.Errorf("publish apple create: unknown App Store Connect user ID %q", userID)
			}
			return fmt.Errorf("publish apple create: look up user %q: %w", userID, err)
		}
		if allAppsVisible {
			return fmt.Errorf("publish apple create: user ID %q already has access to all apps; -access limited requires users with limited app visibility", userID)
		}
	}
	return nil
}

func grantAppCreateUserAccess(ctx context.Context, client *appStoreClient, appID string, userIDs []string) error {
	granted := make([]string, 0, len(userIDs))
	for _, userID := range userIDs {
		if err := client.addUserVisibleApps(ctx, userID, appID); err != nil {
			grantErr := fmt.Errorf("grant app access to user %q: %w", userID, err)
			rollbackUsers := append(append([]string(nil), granted...), userID)
			if rollbackErr := rollbackAppCreateVisibleApps(ctx, client, appID, rollbackUsers); rollbackErr != nil {
				return errors.Join(grantErr, rollbackErr)
			}
			return grantErr
		}
		granted = append(granted, userID)
	}
	return nil
}

func rollbackAppCreateVisibleApps(ctx context.Context, client *appStoreClient, appID string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	rollbackCtx := context.WithoutCancel(ctx)
	var errs []error
	for _, userID := range userIDs {
		if err := client.removeUserVisibleApps(rollbackCtx, userID, appID); err != nil {
			errs = append(errs, fmt.Errorf("remove app access from user %q: %w", userID, err))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("limited access grant partially applied; manual access repair may be required: %w", errors.Join(errs...))
}

// --- Project + listing configuration resolution ---

type appStoreCreateOptions struct {
	listingsDir   string
	name          string
	bundleID      string
	sku           string
	primaryLocale string
	platform      string
	version       string
	companyName   string
	access        string
	users         []string
	autoRename    bool
	dryRun        bool
	appleID       string
	appleProvider string

	// Injectable clients / options for testing.
	webClient      *appleWebClient
	webOptions     appleWebClientOptions
	appStoreClient *appStoreClient
}

type resolvedAppStoreCreateConfig struct {
	Attrs      appleWebAppCreateAttrs
	Access     string
	Users      []string
	AutoRename bool
}

type appStoreCreateResult struct {
	App           appleWebAppRecord
	AlreadyExists bool
	DryRun        bool
	Access        string
	Users         []string
}

func normalizeAppStoreCreatePlatformToken(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ios":
		return "IOS", true
	case "macos", "mac_os", "osx":
		return "MAC_OS", true
	case "tvos", "tv_os":
		return "TV_OS", true
	case "universal":
		return "UNIVERSAL", true
	default:
		return "", false
	}
}

func resolveAppCreatePlatformsList(tokens []string) (string, error) {
	var hasIOS, hasMacOS, hasTVOS, hasUniversal bool
	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		norm, ok := normalizeAppStoreCreatePlatformToken(tok)
		if !ok {
			return "", fmt.Errorf("platform %q is unsupported for App Store Connect app creation; use ios, macos, tvos or universal", tok)
		}
		switch norm {
		case "IOS":
			hasIOS = true
		case "MAC_OS":
			hasMacOS = true
		case "TV_OS":
			hasTVOS = true
		case "UNIVERSAL":
			hasUniversal = true
		}
	}
	count := 0
	for _, b := range []bool{hasIOS, hasMacOS, hasTVOS} {
		if b {
			count++
		}
	}
	if hasUniversal || count > 1 {
		return "UNIVERSAL", nil
	}
	if hasIOS {
		return "IOS", nil
	}
	if hasMacOS {
		return "MAC_OS", nil
	}
	if hasTVOS {
		return "TV_OS", nil
	}
	return "", nil
}

func inferAppCreatePlatformFromProject(p *project) string {
	if p == nil {
		return ""
	}
	// project.Load populates Build.Targets with macos_<arch> when nsgo.yaml omits
	// build.targets. Only infer from build.targets when nsgo.yaml declared them.
	if p.Dir != "" {
		raw, err := os.ReadFile(filepath.Join(p.Dir, "nsgo.yaml"))
		if err == nil {
			var probe struct {
				Build struct {
					Targets []string `yaml:"targets"`
				} `yaml:"build"`
			}
			if yaml.Unmarshal(raw, &probe) == nil && len(probe.Build.Targets) == 0 {
				return ""
			}
		}
	}
	return inferAppCreatePlatformFromTargets(p.Build.Targets)
}

func inferAppCreatePlatformFromTargets(targets []string) string {
	var hasIOS, hasMacOS, hasTVOS bool
	for _, t := range targets {
		t = strings.ToLower(strings.TrimSpace(t))
		switch {
		case t == "ios" || strings.HasPrefix(t, "ios_"):
			hasIOS = true
		case t == "macos" || strings.HasPrefix(t, "macos_"):
			hasMacOS = true
		case t == "tvos" || strings.HasPrefix(t, "tvos_"):
			hasTVOS = true
		}
	}
	if hasIOS && hasMacOS {
		return "UNIVERSAL"
	}
	if hasIOS {
		return "IOS"
	}
	if hasMacOS {
		return "MAC_OS"
	}
	if hasTVOS {
		return "TV_OS"
	}
	return ""
}

// mapToAppStoreCreateLocale maps BCP-47 or bare source language tags to App Store Connect primary locales.
func mapToAppStoreCreateLocale(locale string) string {
	locale = strings.TrimSpace(locale)
	if locale == "" {
		return ""
	}
	mapped := mapToAppStoreLocale(locale)
	if validAppStoreLocales[mapped] {
		return mapped
	}
	switch strings.ToLower(mapped) {
	case "en":
		return "en-US"
	case "fr":
		return "fr-FR"
	case "de":
		return "de-DE"
	case "es":
		return "es-ES"
	case "nl":
		return "nl-NL"
	case "pt":
		return "pt-BR"
	case "zh":
		return "zh-Hans"
	case "ar":
		return "ar-SA"
	default:
		return mapped
	}
}

func readPrimaryLocaleListing(listingsDir, defaultLocale, primaryLocale string) (title, ascLocale string, err error) {
	tryDir := func(dirName string) (string, string, bool, error) {
		if dirName == "" {
			return "", "", false, nil
		}
		path := filepath.Join(listingsDir, dirName, "listing.yaml")
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			if errors.Is(readErr, os.ErrNotExist) {
				return "", "", false, nil
			}
			return "", "", false, fmt.Errorf("%s: %w", rel(path), readErr)
		}
		var lf localeListingFile
		if decErr := decodeStrictYAML(raw, &lf); decErr != nil {
			return "", "", false, fmt.Errorf("%s: %w", rel(path), decErr)
		}
		if lf.Version != storeListingSchemaVersion {
			return "", "", false, fmt.Errorf("%s: version must be %d (got %d)", rel(path), storeListingSchemaVersion, lf.Version)
		}
		loc := strings.TrimSpace(firstNonEmpty(lf.AppStore.Locale, mapToAppStoreCreateLocale(dirName)))
		t := normalizeListingText(firstNonEmpty(lf.AppStore.Title, lf.Title))
		return t, loc, true, nil
	}

	if defaultLocale != "" {
		if t, loc, ok, err := tryDir(defaultLocale); err != nil || ok {
			return t, loc, err
		}
	}
	if primaryLocale != "" && primaryLocale != defaultLocale {
		if t, loc, ok, err := tryDir(primaryLocale); err != nil || ok {
			return t, loc, err
		}
	}
	entries, readDirErr := os.ReadDir(listingsDir)
	if readDirErr != nil {
		return "", "", nil
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if primaryLocale != "" && mapToAppStoreCreateLocale(entry.Name()) != primaryLocale {
			continue
		}
		t, loc, ok, err := tryDir(entry.Name())
		if err != nil {
			return "", "", err
		}
		if ok {
			return t, loc, nil
		}
	}
	return "", "", nil
}

func resolveAppStoreCreateConfig(opts appStoreCreateOptions, path string) (*resolvedAppStoreCreateConfig, error) {
	baseDir := path
	if baseDir == "" {
		baseDir = "."
	}
	var p *project
	if loaded, err := load(baseDir); err == nil {
		p = loaded
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	listingsDir := resolveStoreListingsDir(opts.listingsDir, baseDir, p)
	var manifest storeManifest
	hasManifest := false
	manifestPath := filepath.Join(listingsDir, "listing.yaml")
	if data, err := os.ReadFile(manifestPath); err == nil {
		if err := decodeStrictYAML(data, &manifest); err != nil {
			return nil, fmt.Errorf("%s: %w", rel(manifestPath), err)
		}
		if manifest.Version != storeListingSchemaVersion {
			return nil, fmt.Errorf("%s: version must be %d (got %d)", rel(manifestPath), storeListingSchemaVersion, manifest.Version)
		}
		hasManifest = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%s: %w", rel(manifestPath), err)
	}

	// Resolve primary locale first so we can look up the primary locale's listing title.
	var primaryLocale string
	if v := strings.TrimSpace(opts.primaryLocale); v != "" {
		primaryLocale = mapToAppStoreCreateLocale(v)
	}
	var listingTitle, listingLocale string
	if hasManifest {
		var err error
		listingTitle, listingLocale, err = readPrimaryLocaleListing(listingsDir, strings.TrimSpace(manifest.DefaultLocale), primaryLocale)
		if err != nil {
			return nil, err
		}
	}
	if primaryLocale == "" {
		switch {
		case listingLocale != "":
			primaryLocale = listingLocale
		case strings.TrimSpace(manifest.DefaultLocale) != "":
			primaryLocale = mapToAppStoreCreateLocale(manifest.DefaultLocale)
		case p != nil && strings.TrimSpace(p.I18n.Source) != "":
			primaryLocale = mapToAppStoreCreateLocale(p.I18n.Source)
		default:
			primaryLocale = appStoreCreateDefaultLocale
		}
	}

	var projName, projID, projVersion string
	if p != nil {
		projName = p.Name
		projID = p.ID
		projVersion = p.Version
	}

	name := strings.TrimSpace(firstNonEmpty(opts.name, listingTitle, projName))
	bundleID := strings.TrimSpace(firstNonEmpty(opts.bundleID, manifest.AppStore.BundleID, projID))
	sku := strings.TrimSpace(firstNonEmpty(opts.sku, manifest.AppStore.SKU, bundleID))
	version := strings.TrimSpace(firstNonEmpty(opts.version, manifest.AppStore.Version, projVersion, appStoreCreateDefaultVersion))
	companyName := strings.TrimSpace(firstNonEmpty(opts.companyName, manifest.AppStore.CompanyName))

	var platform string
	switch {
	case strings.TrimSpace(opts.platform) != "":
		var err error
		platform, err = resolveAppCreatePlatformsList(splitList(opts.platform))
		if err != nil {
			return nil, err
		}
	case len(manifest.AppStore.Platforms) > 0:
		var err error
		platform, err = resolveAppCreatePlatformsList(manifest.AppStore.Platforms)
		if err != nil {
			return nil, err
		}
	case strings.TrimSpace(manifest.AppStore.Platform) != "":
		var err error
		platform, err = resolveAppCreatePlatformsList(splitList(manifest.AppStore.Platform))
		if err != nil {
			return nil, err
		}
	default:
		platform = firstNonEmpty(inferAppCreatePlatformFromProject(p), appStoreCreateDefaultPlatform)
	}

	accessRaw := firstNonEmpty(opts.access, manifest.AppStore.UserAccess)
	usersRaw := opts.users
	if len(usersRaw) == 0 && (strings.TrimSpace(opts.access) == "" || strings.EqualFold(strings.TrimSpace(opts.access), appCreateAccessLimited)) {
		usersRaw = manifest.AppStore.Users
	}
	access, users, err := normalizeAppCreateAccess(accessRaw, usersRaw)
	if err != nil {
		return nil, err
	}

	attrs, err := normalizeAppCreateAttrs(appleWebAppCreateAttrs{
		Name:          name,
		SKU:           sku,
		PrimaryLocale: primaryLocale,
		BundleID:      bundleID,
		CompanyName:   companyName,
		Platform:      platform,
		VersionString: version,
	})
	if err != nil {
		return nil, err
	}

	return &resolvedAppStoreCreateConfig{
		Attrs:      attrs,
		Access:     access,
		Users:      users,
		AutoRename: opts.autoRename,
	}, nil
}

// --- Workflow: nsgo publish apple create ---

func publishAppStoreCreateCommand(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("publish apple create", flag.ExitOnError)
	opts := appStoreCreateOptions{autoRename: true}
	fs.StringVar(&opts.listingsDir, "listings", "", "the store listings `directory` holding listing.yaml and locale subdirectories (default: nsgo.yaml's store.dir, else store)")
	fs.StringVar(&opts.name, "name", "", "app display `name` (default: primary locale listing title, else nsgo.yaml's name)")
	fs.StringVar(&opts.bundleID, "bundle-id", "", "registered Apple bundle `ID` (default: listing.yaml's app_store.bundle_id, else nsgo.yaml's id)")
	fs.StringVar(&opts.sku, "sku", "", "unique App Store Connect `SKU` (default: listing.yaml's app_store.sku, else the bundle ID)")
	fs.StringVar(&opts.primaryLocale, "primary-locale", "", "primary App Store `locale`, e.g. en-US (default: listing.yaml's default_locale, else nsgo.yaml's i18n.source, else en-US)")
	fs.StringVar(&opts.platform, "platform", "", "App Store `platform`(s): ios, macos, tvos, universal or comma-separated (default: listing.yaml, else nsgo.yaml's build.targets, else ios)")
	fs.StringVar(&opts.version, "version", "", "initial App Store `version` string (default: listing.yaml's app_store.version, else nsgo.yaml's version, else 1.0)")
	fs.StringVar(&opts.companyName, "company-name", "", "optional `company` name required by some accounts on first app creation")
	fs.StringVar(&opts.access, "access", "", "optional user `access` after creation: full or limited")
	fs.Func("user", "App Store Connect user `ID` granted limited access (repeatable; requires -access limited)", func(s string) error {
		s = strings.TrimSpace(s)
		if s == "" {
			return errors.New("user ID must not be empty")
		}
		opts.users = append(opts.users, s)
		return nil
	})
	fs.BoolVar(&opts.autoRename, "auto-rename", true, "retry with a bundle-ID suffix if the app name is already taken on the App Store")
	fs.BoolVar(&opts.dryRun, "dry-run", false, "check whether the app record exists and print the planned creation payload without modifying anything")
	fs.StringVar(&opts.appleID, "apple-id", "", "Apple ID `email` whose cached web session to use (default: NSGO_APPLE_ID or last signed-in session)")
	fs.StringVar(&opts.appleProvider, "provider", "", "App Store Connect `provider` ID or public provider ID to select (default: NSGO_APPLE_PROVIDER)")
	if err := parseCommand(fs, args, 1); err != nil {
		return err
	}
	_, err := publishAppStoreCreate(ctx, opts, fs.Arg(0))
	return err
}

func publishAppStoreCreate(ctx context.Context, opts appStoreCreateOptions, path string) (*appStoreCreateResult, error) {
	cfg, err := resolveAppStoreCreateConfig(opts, path)
	if err != nil {
		return nil, err
	}

	client := opts.webClient
	var loadedSession *appleWebAuthSession
	if client == nil {
		session, err := loadAppleWebSession(ctx, opts.appleID, opts.webOptions)
		if err != nil {
			return nil, formatAppleWebSessionRequiredError(err)
		}
		loadedSession = session

		provRaw := strings.TrimSpace(opts.appleProvider)
		if provRaw == "" {
			provRaw = strings.TrimSpace(os.Getenv(appleWebProviderEnv))
		}
		if sel := parseAppleProviderSelection(provRaw); !sel.empty() {
			if opts.dryRun {
				sel.RefuseSwitchUnder = "-dry-run"
			}
			if err := appleWebSelectProvider(ctx, session, sel); err != nil {
				return nil, err
			}
		}
		client = newAppleWebClient(session, opts.webOptions.minRequestInterval)
	}

	existing, err := client.findAppByBundleID(ctx, cfg.Attrs.BundleID)
	if err != nil {
		return nil, fmt.Errorf("check existing App Store Connect app for %s: %w", cfg.Attrs.BundleID, err)
	}
	if existing != nil {
		if existing.Name != "" {
			done("App Store Connect app already exists: %q (id=%s, bundle_id=%s); no changes made", existing.Name, existing.ID, existing.BundleID)
		} else {
			done("App Store Connect app already exists (id=%s, bundle_id=%s); no changes made", existing.ID, existing.BundleID)
		}
		return &appStoreCreateResult{
			App:           *existing,
			AlreadyExists: true,
			DryRun:        opts.dryRun,
		}, nil
	}

	if opts.dryRun {
		printAppStoreCreatePlan(cfg)
		return &appStoreCreateResult{
			App: appleWebAppRecord{
				Name:          cfg.Attrs.Name,
				BundleID:      cfg.Attrs.BundleID,
				SKU:           cfg.Attrs.SKU,
				PrimaryLocale: cfg.Attrs.PrimaryLocale,
			},
			DryRun: true,
			Access: cfg.Access,
			Users:  append([]string(nil), cfg.Users...),
		}, nil
	}

	var ascClient *appStoreClient
	if len(cfg.Users) > 0 {
		ascClient = opts.appStoreClient
		if ascClient == nil {
			ascClient, err = newAppStoreClientFromEnv()
			if err != nil {
				return nil, fmt.Errorf("publish apple create: -user requires App Store Connect API credentials: %w", err)
			}
		}
		if err := ensureAppCreateUsersExist(ctx, ascClient, cfg.Users); err != nil {
			return nil, err
		}
	}

	attrs := cfg.Attrs
	created, createErr := client.createApp(ctx, attrs)

	// Conflict resolution for an app already owned by this account runs before
	// auto-rename so a 409 for our own bundle ID or SKU is never retried under a new name.
	conflictHandled := false
	if createErr != nil && isAppleWebAppCreateExistsConflict(createErr) {
		resolved, handled, resolveErr := resolveAppCreateExistsConflict(ctx, client, cfg, createErr)
		if handled {
			conflictHandled = true
			if resolveErr == nil {
				if resolved.Name != "" {
					done("App Store Connect app already exists: %q (id=%s, bundle_id=%s); no changes made", resolved.Name, resolved.ID, resolved.BundleID)
				} else {
					done("App Store Connect app already exists (id=%s, bundle_id=%s); no changes made", resolved.ID, resolved.BundleID)
				}
				return &appStoreCreateResult{
					App:           *resolved,
					AlreadyExists: true,
				}, nil
			}
			createErr = resolveErr
		}
	}

	if createErr != nil && !conflictHandled && cfg.AutoRename && isAppleWebDuplicateAppNameError(createErr) {
		suffix := bundleIDNameSuffix(attrs.BundleID)
		if suffix != "" {
			for attempt := range appStoreAutoRenameAttempts {
				tryName := autoRenameCandidate(cfg.Attrs.Name, suffix, attempt)
				if tryName == "" || tryName == attrs.Name {
					continue
				}
				event("App Store name %q is in use; retrying as %q", attrs.Name, tryName)
				attrs.Name = tryName
				created, createErr = client.createApp(ctx, attrs)
				if createErr == nil || !isAppleWebDuplicateAppNameError(createErr) {
					break
				}
			}
		}
	}

	if createErr != nil {
		return nil, explainAppStoreCreateError(createErr, cfg.AutoRename)
	}

	if cfg.Access != "" {
		if err := client.setUserAppPermission(ctx, created.ID, cfg.Access); err != nil {
			return nil, fmt.Errorf("created App Store Connect app %s, but failed to set user access to %s: %w", created.ID, cfg.Access, err)
		}
		if cfg.Access == appCreateAccessLimited && len(cfg.Users) > 0 {
			if err := grantAppCreateUserAccess(ctx, ascClient, created.ID, cfg.Users); err != nil {
				return nil, fmt.Errorf("created App Store Connect app %s, but failed to apply limited user access: %w", created.ID, err)
			}
		}
	}

	if loadedSession != nil {
		_ = saveAppleWebAuthSession(ctx, loadedSession)
	}

	if cfg.Access != "" {
		done("created App Store Connect app %q (id=%s, bundle_id=%s, sku=%s, platform=%s, access=%s)",
			created.Name, created.ID, created.BundleID, created.SKU, attrs.Platform, cfg.Access)
	} else {
		done("created App Store Connect app %q (id=%s, bundle_id=%s, sku=%s, platform=%s)",
			created.Name, created.ID, created.BundleID, created.SKU, attrs.Platform)
	}

	return &appStoreCreateResult{
		App:    *created,
		Access: cfg.Access,
		Users:  append([]string(nil), cfg.Users...),
	}, nil
}

func resolveAppCreateExistsConflict(ctx context.Context, client *appleWebClient, cfg *resolvedAppStoreCreateConfig, createErr error) (*appleWebAppRecord, bool, error) {
	byBundle, err := client.findAppByBundleID(ctx, cfg.Attrs.BundleID)
	if err != nil {
		return nil, true, fmt.Errorf("%w (read-back after conflict failed: %w)", createErr, err)
	}
	if byBundle != nil {
		skuMatches := byBundle.SKU == "" || byBundle.SKU == cfg.Attrs.SKU
		nameMatches := byBundle.Name == "" || slices.Contains(acceptedExistingAppNames(cfg.Attrs.Name, cfg.Attrs.BundleID, cfg.AutoRename), byBundle.Name)
		if skuMatches && nameMatches {
			return byBundle, true, nil
		}
		return nil, true, fmt.Errorf(
			"%w (bundle ID %q already belongs to app %s with name %q and SKU %q, which does not match requested name %q and SKU %q)",
			createErr, cfg.Attrs.BundleID, byBundle.ID, byBundle.Name, byBundle.SKU, cfg.Attrs.Name, cfg.Attrs.SKU,
		)
	}

	bySKU, err := client.findAppBySKU(ctx, cfg.Attrs.SKU)
	if err != nil {
		return nil, true, fmt.Errorf("%w (read-back after conflict failed: %w)", createErr, err)
	}
	if bySKU != nil {
		return nil, true, fmt.Errorf(
			"%w (SKU %q is already used by app %s with bundle ID %q)",
			createErr, cfg.Attrs.SKU, bySKU.ID, bySKU.BundleID,
		)
	}
	return nil, false, nil
}

func printAppStoreCreatePlan(cfg *resolvedAppStoreCreateConfig) {
	event("App Store Connect app creation plan (dry run):")
	detail("name: %s", cfg.Attrs.Name)
	detail("bundle_id: %s", cfg.Attrs.BundleID)
	detail("sku: %s", cfg.Attrs.SKU)
	detail("primary_locale: %s", cfg.Attrs.PrimaryLocale)
	detail("platform: %s", cfg.Attrs.Platform)
	detail("version: %s", cfg.Attrs.VersionString)
	if cfg.Attrs.CompanyName != "" {
		detail("company_name: %s", cfg.Attrs.CompanyName)
	}
	if cfg.Access != "" {
		if len(cfg.Users) > 0 {
			detail("access: %s (users: %s)", cfg.Access, strings.Join(cfg.Users, ", "))
		} else {
			detail("access: %s", cfg.Access)
		}
	}
	done("planned App Store Connect app creation for %s (dry run, no changes sent)", cfg.Attrs.BundleID)
}
