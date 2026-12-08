package main

// App Clip default and advanced experience publishing for App Store Connect.
// The API workflows and resource shapes follow rorkai/App-Store-Connect-CLI
// (https://github.com/rorkai/App-Store-Connect-CLI, MIT License, Copyright (c)
// 2026 Rudrank Riyam; see NOTICE).

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	// Official App Store Connect App Clip card limits.
	appClipSubtitleMax       = 56
	appClipAdvancedTitleMax  = 30
	appClipHeaderImageWidth  = 1800
	appClipHeaderImageHeight = 1200
)

// appStoreAppClipConfig is store/listing.yaml's app_store.app_clip section.
type appStoreAppClipConfig struct {
	BundleID            string `yaml:"bundle_id"`
	Action              string `yaml:"action"`
	AdvancedExperiences string `yaml:"advanced_experiences"`
}

// appStoreAppClipLocaleOverride is store/<locale>/listing.yaml's app_store.app_clip section.
type appStoreAppClipLocaleOverride struct {
	Subtitle    string `yaml:"subtitle"`
	HeaderImage string `yaml:"header_image"`
}

// appStoreAppClipLocaleData holds a locale's resolved App Clip default experience content.
type appStoreAppClipLocaleData struct {
	Subtitle    string
	HeaderImage string // absolute path
}

func (d appStoreAppClipLocaleData) configured() bool {
	return d.Subtitle != "" || d.HeaderImage != ""
}

// appClipAdvancedExperiencesFile is the optional YAML file referenced by
// app_store.app_clip.advanced_experiences.
type appClipAdvancedExperiencesFile struct {
	Version     int                              `yaml:"version"`
	Experiences []appClipAdvancedExperienceEntry `yaml:"experiences"`
}

type appClipAdvancedExperienceEntry struct {
	Link             string                                  `yaml:"link"`
	Action           string                                  `yaml:"action"`
	DefaultLanguage  string                                  `yaml:"default_language"`
	IsPoweredBy      bool                                    `yaml:"is_powered_by"`
	BusinessCategory string                                  `yaml:"business_category"`
	HeaderImage      string                                  `yaml:"header_image"`
	Place            map[string]any                          `yaml:"place"`
	Localizations    []appClipAdvancedExperienceLocalization `yaml:"localizations"`
}

type appClipAdvancedExperienceLocalization struct {
	Language string `yaml:"language"`
	Title    string `yaml:"title"`
	Subtitle string `yaml:"subtitle"`
}

type resolvedAppClipAdvancedExperience struct {
	Link             string
	Action           string
	DefaultLanguage  string
	IsPoweredBy      bool
	BusinessCategory string
	HeaderImage      string // absolute path
	Place            json.RawMessage
	Localizations    []appClipAdvancedExperienceLocalization
}

func (l *storeListings) hasAppClipDefaultExperience() bool {
	if strings.TrimSpace(l.Manifest.AppStore.AppClip.Action) != "" {
		return true
	}
	for _, loc := range l.Locales {
		if loc.AppStore.AppClip.configured() {
			return true
		}
	}
	return false
}

func (l *storeListings) hasAppClip() bool {
	return l.hasAppClipDefaultExperience() || len(l.AppClipAdvanced) > 0
}

// appClipNonLocaleDirs returns the top-level subdirectories under rootDir
// referenced by advanced_experiences or their header images, so loadStoreListings
// does not mistake a shared App Clip asset folder for a locale missing listing.yaml.
func appClipNonLocaleDirs(rootDir, advRelPath string, exps []resolvedAppClipAdvancedExperience) map[string]bool {
	out := map[string]bool{}
	add := func(absPath string) {
		relPath, err := filepath.Rel(rootDir, absPath)
		if err != nil || relPath == "." || strings.HasPrefix(relPath, "..") {
			return
		}
		first, _, hasSep := strings.Cut(filepath.ToSlash(relPath), "/")
		if hasSep && first != "" {
			out[first] = true
		}
	}
	if advRelPath != "" {
		if abs, err := resolveSafeMediaPath(rootDir, rootDir, advRelPath); err == nil {
			add(abs)
		}
	}
	for _, exp := range exps {
		if exp.HeaderImage != "" {
			add(exp.HeaderImage)
		}
	}
	return out
}

func loadAppClipAdvancedExperiences(rootDir, relPath string) ([]resolvedAppClipAdvancedExperience, error) {
	absPath, err := resolveSafeMediaPath(rootDir, rootDir, relPath)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", rel(absPath), err)
	}
	var file appClipAdvancedExperiencesFile
	if err := decodeStrictYAML(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", rel(absPath), err)
	}
	if file.Version != storeListingSchemaVersion {
		return nil, fmt.Errorf("%s: version must be %d (got %d)", rel(absPath), storeListingSchemaVersion, file.Version)
	}
	fileDir := filepath.Dir(absPath)
	out := make([]resolvedAppClipAdvancedExperience, 0, len(file.Experiences))
	for i, e := range file.Experiences {
		imgPath, err := resolveOptionalMediaPath(rootDir, fileDir, e.HeaderImage)
		if err != nil {
			return nil, fmt.Errorf("%s: experiences[%d].header_image: %w", rel(absPath), i, err)
		}
		var placeJSON json.RawMessage
		if len(e.Place) > 0 {
			b, err := json.Marshal(e.Place)
			if err != nil {
				return nil, fmt.Errorf("%s: experiences[%d].place: %w", rel(absPath), i, err)
			}
			placeJSON = b
		}
		locs := make([]appClipAdvancedExperienceLocalization, 0, len(e.Localizations))
		for _, loc := range e.Localizations {
			locs = append(locs, appClipAdvancedExperienceLocalization{
				Language: strings.ToUpper(strings.TrimSpace(loc.Language)),
				Title:    normalizeListingText(loc.Title),
				Subtitle: normalizeListingText(loc.Subtitle),
			})
		}
		out = append(out, resolvedAppClipAdvancedExperience{
			Link:             strings.TrimSpace(e.Link),
			Action:           strings.ToUpper(strings.TrimSpace(e.Action)),
			DefaultLanguage:  strings.ToUpper(strings.TrimSpace(e.DefaultLanguage)),
			IsPoweredBy:      e.IsPoweredBy,
			BusinessCategory: strings.ToUpper(strings.TrimSpace(e.BusinessCategory)),
			HeaderImage:      imgPath,
			Place:            placeJSON,
			Localizations:    locs,
		})
	}
	return out, nil
}

func (l *storeListings) validateAppClip(errs *[]string) {
	addErr := func(format string, args ...any) {
		*errs = append(*errs, fmt.Sprintf(format, args...))
	}

	cfg := l.Manifest.AppStore.AppClip
	if cfg.Action != "" && !validAppClipActions[cfg.Action] {
		addErr("listing.yaml: app_store.app_clip.action %q is invalid; use OPEN, VIEW or PLAY", cfg.Action)
	}

	for _, loc := range l.Locales {
		clip := loc.AppStore.AppClip
		if !clip.configured() {
			continue
		}
		prefix := loc.Locale + "/listing.yaml"
		validateOptionalLen(errs, prefix, "app_store app_clip.subtitle", clip.Subtitle, appClipSubtitleMax)
		if clip.HeaderImage != "" {
			if err := validateAppClipHeaderImage(clip.HeaderImage); err != nil {
				addErr("%s: app_store app_clip.header_image: %v", prefix, err)
			}
		}
	}

	if cfg.AdvancedExperiences != "" && len(l.AppClipAdvanced) == 0 {
		addErr("listing.yaml: app_store.app_clip.advanced_experiences %q must define at least one experience", cfg.AdvancedExperiences)
	}
	seenLinks := map[string]int{}
	for i, exp := range l.AppClipAdvanced {
		prefix := fmt.Sprintf("%s: experiences[%d]", cfg.AdvancedExperiences, i)
		if exp.Link == "" {
			addErr("%s: link is required", prefix)
		} else if err := validateHTTPURL(exp.Link); err != nil {
			addErr("%s: link: %v", prefix, err)
		} else if prev, dup := seenLinks[exp.Link]; dup {
			addErr("%s: link %q duplicates experiences[%d]", prefix, exp.Link, prev)
		} else {
			seenLinks[exp.Link] = i
		}

		if exp.Action != "" && !validAppClipActions[exp.Action] {
			addErr("%s: action %q is invalid; use OPEN, VIEW or PLAY", prefix, exp.Action)
		}
		if exp.DefaultLanguage == "" {
			addErr("%s: default_language is required", prefix)
		} else if !validAppClipLanguages[exp.DefaultLanguage] {
			addErr("%s: unsupported default_language %q", prefix, exp.DefaultLanguage)
		}
		if exp.BusinessCategory != "" && !validAppClipBusinessCategories[exp.BusinessCategory] {
			addErr("%s: unsupported business_category %q", prefix, exp.BusinessCategory)
		}
		if exp.HeaderImage == "" {
			addErr("%s: header_image is required", prefix)
		} else if err := validateAppClipHeaderImage(exp.HeaderImage); err != nil {
			addErr("%s: header_image: %v", prefix, err)
		}

		if len(exp.Localizations) == 0 {
			addErr("%s: at least one localization is required", prefix)
		}
		seenLangs := map[string]bool{}
		for j, loc := range exp.Localizations {
			locPrefix := fmt.Sprintf("%s.localizations[%d]", prefix, j)
			if loc.Language == "" {
				addErr("%s: language is required", locPrefix)
			} else if !validAppClipLanguages[loc.Language] {
				addErr("%s: unsupported language %q", locPrefix, loc.Language)
			} else if seenLangs[loc.Language] {
				addErr("%s: duplicate language %q", locPrefix, loc.Language)
			} else {
				seenLangs[loc.Language] = true
			}
			validateRequiredLen(errs, locPrefix, "title", loc.Title, appClipAdvancedTitleMax)
			validateOptionalLen(errs, locPrefix, "subtitle", loc.Subtitle, appClipSubtitleMax)
		}
		if exp.DefaultLanguage != "" && validAppClipLanguages[exp.DefaultLanguage] && len(exp.Localizations) > 0 && !seenLangs[exp.DefaultLanguage] {
			addErr("%s: default_language %q must appear in localizations", prefix, exp.DefaultLanguage)
		}
	}
}

// validateAppClipHeaderImage checks that an App Clip card header image is a
// 1800x1200 PNG or JPEG with no transparency or alpha channel.
func validateAppClipHeaderImage(absPath string) error {
	if err := validateMediaFile(absPath, []string{".png", ".jpg", ".jpeg"}); err != nil {
		return err
	}
	f, err := os.Open(absPath)
	if err != nil {
		return fmt.Errorf("%s: %w", rel(absPath), err)
	}
	defer f.Close()

	cfg, format, err := image.DecodeConfig(f)
	if err != nil {
		return fmt.Errorf("%s: decode image: %w", rel(absPath), err)
	}
	if format != "png" && format != "jpeg" {
		return fmt.Errorf("%s has unsupported image format %q (must be png or jpeg)", rel(absPath), format)
	}
	if cfg.Width != appClipHeaderImageWidth || cfg.Height != appClipHeaderImageHeight {
		return fmt.Errorf("%s is %dx%d pixels (must be %dx%d)", rel(absPath), cfg.Width, cfg.Height, appClipHeaderImageWidth, appClipHeaderImageHeight)
	}
	if format == "png" {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return fmt.Errorf("%s: %w", rel(absPath), err)
		}
		hasAlpha, err := pngHasAlphaChannel(f)
		if err != nil {
			return fmt.Errorf("%s: inspect png: %w", rel(absPath), err)
		}
		if hasAlpha {
			return fmt.Errorf("%s must not contain transparency or an alpha channel", rel(absPath))
		}
	}
	return nil
}

// pngHasAlphaChannel inspects the PNG header and chunks before IDAT without
// decoding pixels, reporting true when the image has an alpha color type
// (4 = grayscale+alpha, 6 = RGBA) or a tRNS transparency chunk.
func pngHasAlphaChannel(r io.Reader) (bool, error) {
	var sig [8]byte
	if _, err := io.ReadFull(r, sig[:]); err != nil {
		return false, err
	}
	if string(sig[:]) != "\x89PNG\r\n\x1a\n" {
		return false, errors.New("invalid PNG signature")
	}
	var hdr [8]byte
	for {
		if _, err := io.ReadFull(r, hdr[:]); err != nil {
			if errors.Is(err, io.EOF) {
				return false, nil
			}
			return false, err
		}
		chunkLen := int64(binary.BigEndian.Uint32(hdr[:4]))
		chunkType := string(hdr[4:8])
		switch chunkType {
		case "IHDR":
			if chunkLen < 13 {
				return false, errors.New("truncated PNG IHDR chunk")
			}
			var ihdr [13]byte
			if _, err := io.ReadFull(r, ihdr[:]); err != nil {
				return false, err
			}
			colorType := ihdr[9]
			if colorType == 4 || colorType == 6 {
				return true, nil
			}
			if _, err := io.CopyN(io.Discard, r, (chunkLen-13)+4); err != nil {
				return false, err
			}
		case "tRNS":
			return true, nil
		case "IDAT", "IEND":
			return false, nil
		default:
			if _, err := io.CopyN(io.Discard, r, chunkLen+4); err != nil {
				return false, err
			}
		}
	}
}

type ascLinks struct {
	Next string `json:"next"`
}

type ascAppClipDefaultExperience struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Action string `json:"action"`
	} `json:"attributes"`
}

type ascAppClipDefaultExperienceResponse struct {
	Data *ascAppClipDefaultExperience `json:"data"`
}

type ascAppClipDefaultExperienceLocalization struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Locale   string `json:"locale"`
		Subtitle string `json:"subtitle"`
	} `json:"attributes"`
}

type ascAppClipDefaultExperienceLocalizationsResponse struct {
	Data  []ascAppClipDefaultExperienceLocalization `json:"data"`
	Links ascLinks                                  `json:"links"`
}

type ascAppClipHeaderImage struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		FileName           string `json:"fileName"`
		FileSize           int64  `json:"fileSize"`
		SourceFileChecksum string `json:"sourceFileChecksum"`
		AssetDeliveryState *struct {
			State string `json:"state"`
		} `json:"assetDeliveryState"`
	} `json:"attributes"`
}

type ascAppClipHeaderImageResponse struct {
	Data *ascAppClipHeaderImage `json:"data"`
}

type ascAppClipAdvancedExperienceResource struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Link             string          `json:"link"`
		Status           string          `json:"status"`
		Action           string          `json:"action"`
		IsPoweredBy      bool            `json:"isPoweredBy"`
		BusinessCategory string          `json:"businessCategory"`
		DefaultLanguage  string          `json:"defaultLanguage"`
		Place            json.RawMessage `json:"place"`
	} `json:"attributes"`
	Relationships struct {
		HeaderImage struct {
			Data *struct {
				Type string `json:"type"`
				ID   string `json:"id"`
			} `json:"data"`
		} `json:"headerImage"`
		Localizations struct {
			Data []struct {
				Type string `json:"type"`
				ID   string `json:"id"`
			} `json:"data"`
		} `json:"localizations"`
	} `json:"relationships"`
}

type ascAppClipAdvancedExperiencesResponse struct {
	Data     []ascAppClipAdvancedExperienceResource `json:"data"`
	Included []ascResource                          `json:"included"`
	Links    ascLinks                               `json:"links"`
}

// syncAppClip applies the listings' App Clip default experience (and optional
// advanced experiences) to App Store Connect idempotently.
func (c *appStoreClient) syncAppClip(ctx context.Context, appID, versionID string, listings *storeListings) error {
	appClipID, err := c.resolveAppClipID(ctx, appID, listings.Manifest.AppStore.AppClip.BundleID)
	if err != nil {
		return err
	}
	if listings.hasAppClipDefaultExperience() {
		if err := c.syncAppClipDefaultExperience(ctx, appClipID, versionID, listings); err != nil {
			return err
		}
	}
	if len(listings.AppClipAdvanced) > 0 {
		if err := c.syncAppClipAdvancedExperiences(ctx, appClipID, listings.AppClipAdvanced); err != nil {
			return err
		}
	}
	return nil
}

func (c *appStoreClient) nextAppStorePath(nextURL string) (string, error) {
	nextURL = strings.TrimSpace(nextURL)
	if nextURL == "" {
		return "", nil
	}
	if strings.HasPrefix(nextURL, "/") {
		return nextURL, nil
	}
	parsedNext, err := url.Parse(nextURL)
	if err != nil {
		return "", fmt.Errorf("App Store Connect pagination URL %q: %w", nextURL, err)
	}
	parsedBase, err := url.Parse(c.base())
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(parsedNext.Scheme, parsedBase.Scheme) || !strings.EqualFold(parsedNext.Host, parsedBase.Host) {
		return "", fmt.Errorf("App Store Connect pagination URL %q points outside %s", nextURL, c.base())
	}
	return parsedNext.RequestURI(), nil
}

func (c *appStoreClient) resolveAppClipID(ctx context.Context, appID, clipBundleID string) (string, error) {
	clipBundleID = strings.TrimSpace(clipBundleID)
	path := fmt.Sprintf("/v1/apps/%s/appClips", url.PathEscape(appID))
	if clipBundleID != "" {
		path += "?filter[bundleId]=" + url.QueryEscape(clipBundleID)
	}
	var all []ascResource
	seen := map[string]bool{}
	for path != "" {
		if seen[path] {
			return "", fmt.Errorf("App Store Connect pagination loop detected at %s", path)
		}
		seen[path] = true
		var resp struct {
			Data  []ascResource `json:"data"`
			Links ascLinks      `json:"links"`
		}
		if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return "", err
		}
		all = append(all, resp.Data...)
		nextPath, err := c.nextAppStorePath(resp.Links.Next)
		if err != nil {
			return "", err
		}
		path = nextPath
	}
	if len(all) == 0 {
		if clipBundleID != "" {
			return "", fmt.Errorf("App Store Connect: no App Clip found for bundle ID %q (upload an iOS build containing the App Clip first)", clipBundleID)
		}
		return "", fmt.Errorf("App Store Connect: app %s has no App Clips (upload an iOS build containing the App Clip first)", appID)
	}
	if clipBundleID != "" {
		for _, item := range all {
			if bid, _ := item.Attributes["bundleId"].(string); bid == clipBundleID {
				return item.ID, nil
			}
		}
		return "", fmt.Errorf("App Store Connect: no App Clip found for bundle ID %q (upload an iOS build containing the App Clip first)", clipBundleID)
	}
	if len(all) > 1 {
		return "", fmt.Errorf("App Store Connect: app %s has %d App Clips; set app_store.app_clip.bundle_id in listing.yaml", appID, len(all))
	}
	return all[0].ID, nil
}

func (c *appStoreClient) syncAppClipDefaultExperience(ctx context.Context, appClipID, versionID string, listings *storeListings) error {
	desiredAction := strings.TrimSpace(listings.Manifest.AppStore.AppClip.Action)

	// 1. Check whether the version already has a default experience attached.
	var existingResp ascAppClipDefaultExperienceResponse
	err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/v1/appStoreVersions/%s/appClipDefaultExperience", url.PathEscape(versionID)), nil, &existingResp)
	if err != nil && !isAppStoreNotFound(err) {
		return err
	}

	var expID string
	if err == nil && existingResp.Data != nil && existingResp.Data.ID != "" {
		expID = existingResp.Data.ID
		if desiredAction != "" && existingResp.Data.Attributes.Action != desiredAction {
			body := map[string]any{
				"data": map[string]any{
					"type": "appClipDefaultExperiences",
					"id":   expID,
					"attributes": map[string]any{
						"action": desiredAction,
					},
				},
			}
			if err := c.doJSON(ctx, http.MethodPatch, "/v1/appClipDefaultExperiences/"+url.PathEscape(expID), body, nil); err != nil {
				return err
			}
		}
	} else {
		data := map[string]any{
			"type": "appClipDefaultExperiences",
			"relationships": map[string]any{
				"appClip": map[string]any{
					"data": map[string]string{"type": "appClips", "id": appClipID},
				},
				"releaseWithAppStoreVersion": map[string]any{
					"data": map[string]string{"type": "appStoreVersions", "id": versionID},
				},
			},
		}
		if desiredAction != "" {
			data["attributes"] = map[string]any{"action": desiredAction}
		}
		var created ascAppClipDefaultExperienceResponse
		if err := c.doJSON(ctx, http.MethodPost, "/v1/appClipDefaultExperiences", map[string]any{"data": data}, &created); err != nil {
			return err
		}
		if created.Data == nil || created.Data.ID == "" {
			return errors.New("App Store Connect: created appClipDefaultExperience returned no ID")
		}
		expID = created.Data.ID
	}

	// 2. List existing default experience localizations.
	existingLocs, err := c.listAppClipDefaultExperienceLocalizations(ctx, expID)
	if err != nil {
		return err
	}

	// 3. Reconcile each locale's subtitle and header image idempotently.
	for _, loc := range listings.Locales {
		clip := loc.AppStore.AppClip
		if !clip.configured() {
			continue
		}
		ascLocale := loc.AppStore.Locale

		var locID string
		if existing, ok := existingLocs[ascLocale]; ok {
			locID = existing.ID
			if clip.Subtitle != "" && existing.Attributes.Subtitle != clip.Subtitle {
				body := map[string]any{
					"data": map[string]any{
						"type": "appClipDefaultExperienceLocalizations",
						"id":   locID,
						"attributes": map[string]any{
							"subtitle": clip.Subtitle,
						},
					},
				}
				if err := c.doJSON(ctx, http.MethodPatch, "/v1/appClipDefaultExperienceLocalizations/"+url.PathEscape(locID), body, nil); err != nil {
					return fmt.Errorf("%s app_clip localization: %w", ascLocale, err)
				}
			}
		} else {
			attrs := map[string]any{
				"locale": ascLocale,
			}
			if clip.Subtitle != "" {
				attrs["subtitle"] = clip.Subtitle
			}
			body := map[string]any{
				"data": map[string]any{
					"type":       "appClipDefaultExperienceLocalizations",
					"attributes": attrs,
					"relationships": map[string]any{
						"appClipDefaultExperience": map[string]any{
							"data": map[string]string{"type": "appClipDefaultExperiences", "id": expID},
						},
					},
				},
			}
			var created ascSingleResponse
			if err := c.doJSON(ctx, http.MethodPost, "/v1/appClipDefaultExperienceLocalizations", body, &created); err != nil {
				return fmt.Errorf("%s app_clip localization: %w", ascLocale, err)
			}
			locID = created.Data.ID
		}

		if clip.HeaderImage != "" {
			if err := c.syncAppClipHeaderImage(ctx, locID, clip.HeaderImage); err != nil {
				return fmt.Errorf("%s app_clip header_image: %w", ascLocale, err)
			}
		}
	}
	return nil
}

func (c *appStoreClient) listAppClipDefaultExperienceLocalizations(ctx context.Context, expID string) (map[string]ascAppClipDefaultExperienceLocalization, error) {
	out := map[string]ascAppClipDefaultExperienceLocalization{}
	path := fmt.Sprintf("/v1/appClipDefaultExperiences/%s/appClipDefaultExperienceLocalizations", url.PathEscape(expID))
	seen := map[string]bool{}
	for path != "" {
		if seen[path] {
			return nil, fmt.Errorf("App Store Connect pagination loop detected at %s", path)
		}
		seen[path] = true
		var resp ascAppClipDefaultExperienceLocalizationsResponse
		if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return nil, err
		}
		for _, item := range resp.Data {
			if item.Attributes.Locale != "" {
				out[item.Attributes.Locale] = item
			}
		}
		nextPath, err := c.nextAppStorePath(resp.Links.Next)
		if err != nil {
			return nil, err
		}
		path = nextPath
	}
	return out, nil
}

func (c *appStoreClient) syncAppClipHeaderImage(ctx context.Context, locID, filePath string) error {
	wantMD5, err := fileMD5Hex(filePath)
	if err != nil {
		return err
	}
	var existingResp ascAppClipHeaderImageResponse
	err = c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/v1/appClipDefaultExperienceLocalizations/%s/appClipHeaderImage", url.PathEscape(locID)), nil, &existingResp)
	if err != nil && !isAppStoreNotFound(err) {
		return err
	}
	if err == nil && existingResp.Data != nil && existingResp.Data.ID != "" {
		state := ""
		if existingResp.Data.Attributes.AssetDeliveryState != nil {
			state = existingResp.Data.Attributes.AssetDeliveryState.State
		}
		if strings.EqualFold(existingResp.Data.Attributes.SourceFileChecksum, wantMD5) && state != "FAILED" {
			return nil
		}
		if err := c.doJSON(ctx, http.MethodDelete, "/v1/appClipHeaderImages/"+url.PathEscape(existingResp.Data.ID), nil, nil); err != nil {
			return err
		}
	}
	_, err = c.uploadMediaAsset(ctx,
		"appClipHeaderImages",
		"/v1/appClipHeaderImages",
		"appClipDefaultExperienceLocalization",
		"appClipDefaultExperienceLocalizations",
		locID,
		filePath,
		"",
	)
	return err
}

func (c *appStoreClient) syncAppClipAdvancedExperiences(ctx context.Context, appClipID string, desired []resolvedAppClipAdvancedExperience) error {
	existingByLink, headerImages, existingLocs, err := c.listAppClipAdvancedExperiences(ctx, appClipID)
	if err != nil {
		return err
	}

	for _, exp := range desired {
		wantMD5, err := fileMD5Hex(exp.HeaderImage)
		if err != nil {
			return err
		}
		existing, found := existingByLink[exp.Link]
		if !found {
			imgID, err := c.uploadMediaAsset(ctx, "appClipAdvancedExperienceImages", "/v1/appClipAdvancedExperienceImages", "", "", "", exp.HeaderImage, "")
			if err != nil {
				return fmt.Errorf("advanced experience %s header_image: %w", exp.Link, err)
			}
			relLocs, included := buildAdvancedExperienceInlineLocalizations(exp.Localizations)
			attrs := map[string]any{
				"link":            exp.Link,
				"defaultLanguage": exp.DefaultLanguage,
				"isPoweredBy":     exp.IsPoweredBy,
			}
			if exp.Action != "" {
				attrs["action"] = exp.Action
			}
			if exp.BusinessCategory != "" {
				attrs["businessCategory"] = exp.BusinessCategory
			}
			if len(exp.Place) > 0 {
				attrs["place"] = exp.Place
			}
			body := map[string]any{
				"data": map[string]any{
					"type":       "appClipAdvancedExperiences",
					"attributes": attrs,
					"relationships": map[string]any{
						"appClip": map[string]any{
							"data": map[string]string{"type": "appClips", "id": appClipID},
						},
						"headerImage": map[string]any{
							"data": map[string]string{"type": "appClipAdvancedExperienceImages", "id": imgID},
						},
						"localizations": map[string]any{
							"data": relLocs,
						},
					},
				},
				"included": included,
			}
			if err := c.doJSON(ctx, http.MethodPost, "/v1/appClipAdvancedExperiences", body, nil); err != nil {
				return fmt.Errorf("advanced experience %s: %w", exp.Link, err)
			}
			continue
		}

		// Compare existing advanced experience against desired state.
		imgChanged := true
		if existing.Relationships.HeaderImage.Data != nil {
			if img, ok := headerImages[existing.Relationships.HeaderImage.Data.ID]; ok {
				if strings.EqualFold(img.checksum, wantMD5) && img.state != "FAILED" {
					imgChanged = false
				}
			}
		}
		locsChanged := !advancedExperienceLocalizationsEqual(existing, existingLocs, exp.Localizations)
		attrsChanged := (exp.Action != "" && existing.Attributes.Action != exp.Action) ||
			existing.Attributes.DefaultLanguage != exp.DefaultLanguage ||
			existing.Attributes.IsPoweredBy != exp.IsPoweredBy ||
			(exp.BusinessCategory != "" && existing.Attributes.BusinessCategory != exp.BusinessCategory) ||
			(len(exp.Place) > 0 && !canonicalJSONEqual(existing.Attributes.Place, exp.Place))

		if !imgChanged && !locsChanged && !attrsChanged {
			continue
		}

		attrs := map[string]any{
			"defaultLanguage": exp.DefaultLanguage,
			"isPoweredBy":     exp.IsPoweredBy,
		}
		if exp.Action != "" {
			attrs["action"] = exp.Action
		}
		if exp.BusinessCategory != "" {
			attrs["businessCategory"] = exp.BusinessCategory
		}
		if len(exp.Place) > 0 {
			attrs["place"] = exp.Place
		}

		data := map[string]any{
			"type":       "appClipAdvancedExperiences",
			"id":         existing.ID,
			"attributes": attrs,
		}
		rels := map[string]any{}
		var included []map[string]any
		if imgChanged {
			imgID, err := c.uploadMediaAsset(ctx, "appClipAdvancedExperienceImages", "/v1/appClipAdvancedExperienceImages", "", "", "", exp.HeaderImage, "")
			if err != nil {
				return fmt.Errorf("advanced experience %s header_image: %w", exp.Link, err)
			}
			rels["headerImage"] = map[string]any{
				"data": map[string]string{"type": "appClipAdvancedExperienceImages", "id": imgID},
			}
		}
		if locsChanged {
			relLocs, inc := buildAdvancedExperienceInlineLocalizations(exp.Localizations)
			rels["localizations"] = map[string]any{"data": relLocs}
			included = inc
		}
		if len(rels) > 0 {
			data["relationships"] = rels
		}
		body := map[string]any{"data": data}
		if len(included) > 0 {
			body["included"] = included
		}
		if err := c.doJSON(ctx, http.MethodPatch, "/v1/appClipAdvancedExperiences/"+url.PathEscape(existing.ID), body, nil); err != nil {
			return fmt.Errorf("advanced experience %s: %w", exp.Link, err)
		}
	}
	return nil
}

type advancedImageMeta struct {
	checksum string
	state    string
}

func (c *appStoreClient) listAppClipAdvancedExperiences(ctx context.Context, appClipID string) (map[string]ascAppClipAdvancedExperienceResource, map[string]advancedImageMeta, map[string]appClipAdvancedExperienceLocalization, error) {
	byLink := map[string]ascAppClipAdvancedExperienceResource{}
	images := map[string]advancedImageMeta{}
	locs := map[string]appClipAdvancedExperienceLocalization{}
	path := fmt.Sprintf("/v1/appClips/%s/appClipAdvancedExperiences?include=headerImage,localizations", url.PathEscape(appClipID))
	seen := map[string]bool{}
	for path != "" {
		if seen[path] {
			return nil, nil, nil, fmt.Errorf("App Store Connect pagination loop detected at %s", path)
		}
		seen[path] = true
		var resp ascAppClipAdvancedExperiencesResponse
		if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
			return nil, nil, nil, err
		}
		for _, item := range resp.Data {
			if item.Attributes.Status == "DEACTIVATED" || item.Attributes.Link == "" {
				continue
			}
			byLink[item.Attributes.Link] = item
		}
		for _, inc := range resp.Included {
			switch inc.Type {
			case "appClipAdvancedExperienceImages":
				meta := advancedImageMeta{}
				meta.checksum, _ = inc.Attributes["sourceFileChecksum"].(string)
				if ds, ok := inc.Attributes["assetDeliveryState"].(map[string]any); ok {
					meta.state, _ = ds["state"].(string)
				}
				images[inc.ID] = meta
			case "appClipAdvancedExperienceLocalizations":
				lang, _ := inc.Attributes["language"].(string)
				title, _ := inc.Attributes["title"].(string)
				subtitle, _ := inc.Attributes["subtitle"].(string)
				locs[inc.ID] = appClipAdvancedExperienceLocalization{
					Language: lang,
					Title:    title,
					Subtitle: subtitle,
				}
			}
		}
		nextPath, err := c.nextAppStorePath(resp.Links.Next)
		if err != nil {
			return nil, nil, nil, err
		}
		path = nextPath
	}
	return byLink, images, locs, nil
}

func buildAdvancedExperienceInlineLocalizations(locs []appClipAdvancedExperienceLocalization) ([]map[string]string, []map[string]any) {
	rels := make([]map[string]string, 0, len(locs))
	included := make([]map[string]any, 0, len(locs))
	for i, loc := range locs {
		localID := fmt.Sprintf("${localization-%d}", i+1)
		rels = append(rels, map[string]string{
			"type": "appClipAdvancedExperienceLocalizations",
			"id":   localID,
		})
		attrs := map[string]any{
			"language": loc.Language,
			"title":    loc.Title,
		}
		if loc.Subtitle != "" {
			attrs["subtitle"] = loc.Subtitle
		}
		included = append(included, map[string]any{
			"type":       "appClipAdvancedExperienceLocalizations",
			"id":         localID,
			"attributes": attrs,
		})
	}
	return rels, included
}

func advancedExperienceLocalizationsEqual(existing ascAppClipAdvancedExperienceResource, byID map[string]appClipAdvancedExperienceLocalization, desired []appClipAdvancedExperienceLocalization) bool {
	if len(existing.Relationships.Localizations.Data) != len(desired) {
		return false
	}
	have := make(map[string]appClipAdvancedExperienceLocalization, len(existing.Relationships.Localizations.Data))
	for _, ref := range existing.Relationships.Localizations.Data {
		loc, ok := byID[ref.ID]
		if !ok {
			return false
		}
		have[loc.Language] = loc
	}
	if len(have) != len(desired) {
		return false
	}
	for _, want := range desired {
		got, ok := have[want.Language]
		if !ok || got.Title != want.Title || got.Subtitle != want.Subtitle {
			return false
		}
	}
	return true
}

func canonicalJSONEqual(a, b json.RawMessage) bool {
	ta := bytes.TrimSpace(a)
	tb := bytes.TrimSpace(b)
	if len(ta) == 0 || string(ta) == "null" {
		ta = nil
	}
	if len(tb) == 0 || string(tb) == "null" {
		tb = nil
	}
	if len(ta) == 0 && len(tb) == 0 {
		return true
	}
	if len(ta) == 0 || len(tb) == 0 {
		return false
	}
	var va, vb any
	if err := json.Unmarshal(ta, &va); err != nil {
		return false
	}
	if err := json.Unmarshal(tb, &vb); err != nil {
		return false
	}
	ca, err := json.Marshal(va)
	if err != nil {
		return false
	}
	cb, err := json.Marshal(vb)
	if err != nil {
		return false
	}
	return bytes.Equal(ca, cb)
}

func fileMD5Hex(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

var validAppClipActions = map[string]bool{
	"OPEN": true,
	"VIEW": true,
	"PLAY": true,
}

var validAppClipLanguages = map[string]bool{
	"AR": true, "CA": true, "CS": true, "DA": true, "DE": true,
	"EL": true, "EN": true, "ES": true, "FI": true, "FR": true,
	"HE": true, "HI": true, "HR": true, "HU": true, "ID": true,
	"IT": true, "JA": true, "KO": true, "MS": true, "NL": true,
	"NO": true, "PL": true, "PT": true, "RO": true, "RU": true,
	"SK": true, "SV": true, "TH": true, "TR": true, "UK": true,
	"VI": true, "ZH": true,
}

var validAppClipBusinessCategories = map[string]bool{
	"AUTOMOTIVE":            true,
	"BEAUTY":                true,
	"BIKES":                 true,
	"BOOKS":                 true,
	"CASINO":                true,
	"EDUCATION":             true,
	"EDUCATION_JAPAN":       true,
	"ENTERTAINMENT":         true,
	"EV_CHARGER":            true,
	"FINANCIAL_USD":         true,
	"FINANCIAL_CNY":         true,
	"FINANCIAL_GBP":         true,
	"FINANCIAL_JPY":         true,
	"FINANCIAL_EUR":         true,
	"FITNESS":               true,
	"FOOD_AND_DRINK":        true,
	"GAS":                   true,
	"GROCERY":               true,
	"HEALTH_AND_MEDICAL":    true,
	"HOTEL_AND_TRAVEL":      true,
	"MUSIC":                 true,
	"PARKING":               true,
	"PET_SERVICES":          true,
	"PROFESSIONAL_SERVICES": true,
	"SHOPPING":              true,
	"TICKETING":             true,
	"TRANSIT":               true,
}
