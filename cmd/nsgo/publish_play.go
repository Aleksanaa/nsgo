package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
)

type playPublishOptions struct {
	track, listings, name, action, dataSafety string
	fraction                                  *float64
	priority                                  *int
	changesNotSentForReview                   bool
	internalSharing                           bool
	jsonOut                                   bool
	dryRun                                    bool
	client                                    *googlePlayClient
	stdout                                    io.Writer
}

func validPlayFraction(f float64) bool { return f > 0 && f < 1 }

func (o playPublishOptions) validate() error {
	if o.internalSharing {
		if o.track != "" || o.action != "" || o.fraction != nil || o.priority != nil || o.name != "" || o.listings != "" || o.changesNotSentForReview {
			return errors.New("publish: -internal-sharing cannot be combined with -track, rollout, release, -listings or -changes-not-sent-for-review flags")
		}
		return nil
	}
	if o.jsonOut {
		return errors.New("publish: -json requires -internal-sharing")
	}
	if o.fraction != nil && !validPlayFraction(*o.fraction) {
		return usageError(errors.New("publish: -rollout must be strictly between 0 and 1 (e.g. 0.1 for 10%); use complete for 100%"))
	}
	if o.priority != nil && (*o.priority < 0 || *o.priority > 5) {
		return usageError(errors.New("publish: -in-app-update-priority must be between 0 and 5"))
	}
	switch o.action {
	case "":
		return nil
	case "increase":
		if o.fraction == nil {
			return usageError(errors.New("publish: rollout increase requires -rollout"))
		}
	case "halt", "resume", "complete":
		if o.fraction != nil {
			return usageError(errors.New("publish: only rollout increase takes -rollout"))
		}
	default:
		return usageError(fmt.Errorf("publish: unknown -rollout-action %q; use increase, halt, resume or complete", o.action))
	}
	if o.listings != "" || o.name != "" || o.priority != nil || o.dataSafety != "" {
		return usageError(errors.New("publish: -listings, -release-name, -in-app-update-priority and -data-safety apply only to bundle uploads"))
	}
	return nil
}

func publishPlay(ctx context.Context, o playPublishOptions, path string) error {
	_, err := publishPlayResult(ctx, o, path)
	return err
}

func publishPlayResult(ctx context.Context, o playPublishOptions, path string) (*publishOutput, error) {
	o.track = strings.TrimSpace(o.track)
	if o.internalSharing {
		if err := o.validate(); err != nil {
			return nil, err
		}
		return nil, publishPlayInternalSharing(ctx, o, path)
	}
	if o.track == "" {
		return nil, usageError(errors.New("publish: -target android requires -track or -internal-sharing"))
	}
	if err := o.validate(); err != nil {
		return nil, err
	}
	if o.action != "" {
		p, err := load(path)
		if err != nil {
			return nil, validationError(err)
		}
		if o.dryRun {
			reportPlayRolloutDryRun(p.ID, o)
			return &publishOutput{
				SchemaVersion: publishJSONSchemaVersion,
				OK:            true,
				Command:       "publish android",
				Action:        "rollout_" + o.action,
				DryRun:        true,
			}, nil
		}
		client, err := playPublishClient(ctx, o.client)
		if err != nil {
			return nil, err
		}
		res, err := updateGooglePlayRolloutResult(ctx, client, p.ID, o)
		if err != nil {
			return nil, err
		}
		done("committed Google Play rollout %s on track %s for %s", o.action, o.track, p.ID)
		reportPlayReview(o.changesNotSentForReview)
		return &publishOutput{
			SchemaVersion: publishJSONSchemaVersion,
			OK:            true,
			Command:       "publish android",
			Action:        "rollout_" + o.action,
			GooglePlay:    &res,
		}, nil
	}
	path, project, identity, bundle, size, err := openPlayBundle(path)
	if err != nil {
		return nil, validationError(err)
	}
	defer bundle.Close()
	if err := runPlayUploadPreflight(bundle, size, rel(path), project); err != nil {
		return nil, validationError(err)
	}
	cfg, err := loadPlayBundleConfig(o.listings, project, identity.Package, o.track)
	if err != nil {
		return nil, validationError(err)
	}
	dataSafety, err := resolveAndLoadPlayDataSafety(o.dataSafety, cfg.dataSafety, cfg.listingsDir, "", project)
	if err != nil {
		return nil, validationError(err)
	}
	if o.dryRun {
		reportPlayBundleDryRun(identity, path, o, cfg)
		return &publishOutput{
			SchemaVersion: publishJSONSchemaVersion,
			OK:            true,
			Command:       "publish android",
			Action:        "upload",
			DryRun:        true,
		}, nil
	}
	client, err := playPublishClient(ctx, o.client)
	if err != nil {
		return nil, err
	}
	res, uploadResult, err := uploadGooglePlayBundleResultWithTesters(ctx, client, identity, bundle, size, o, cfg.notes, cfg.testers)
	if err != nil {
		return nil, err
	}
	result := ""
	switch {
	case o.fraction != nil:
		result = fmt.Sprintf(" (staged rollout at %g)", *o.fraction)
	case isProductionTrack(o.track):
		result = " (full rollout, 100%)"
	}
	done("committed %s version code %d to Google Play track %s%s", identity.Package, identity.VersionCode, o.track, result)
	if dataSafety != nil {
		if _, err := syncGooglePlayDataSafety(ctx, client, identity.Package, dataSafety, project); err != nil {
			return nil, err
		}
	}
	reportPlayTestingChanges(uploadResult)
	reportPlayReview(o.changesNotSentForReview)
	return &publishOutput{
		SchemaVersion: publishJSONSchemaVersion,
		OK:            true,
		Command:       "publish android",
		Action:        "upload",
		GooglePlay:    &res,
	}, nil
}

func playPublishClient(ctx context.Context, client *googlePlayClient) (*googlePlayClient, error) {
	if client != nil {
		return client, nil
	}
	// An App Bundle can take minutes to upload, longer than store listings' 60-second requests.
	client, err := googlePlayClientFromEnv(ctx, &http.Client{
		Timeout: 5 * time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	})
	if err != nil {
		return nil, err
	}
	if cred := client.credentialSummary(); cred != "" {
		note("Google Play auth: %s", cred)
	}
	return client, nil
}

func reportPlayReview(changesNotSentForReview bool) {
	if changesNotSentForReview {
		note("send these changes for review from Google Play Console > Publishing overview")
	}
}

func playBundlePath(path string) (string, *project, error) {
	if strings.EqualFold(filepath.Ext(path), ".aab") {
		return path, nil, nil
	}
	if strings.EqualFold(filepath.Ext(path), ".apk") {
		return "", nil, validationError(errors.New("Google Play publishing takes an Android App Bundle (.aab)"))
	}
	p, err := load(path)
	if err != nil {
		return "", nil, validationError(err)
	}
	var found string
	for _, target := range []string{"android_arm64", "android_x64", "android_universal"} {
		candidate := filepath.Join(p.releaseDir(), p.releaseName(target, ".aab"))
		info, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		if found != "" {
			return "", nil, validationError(fmt.Errorf("multiple App Bundles in %s. Pass the .aab file to publish", rel(p.releaseDir())))
		}
		found = candidate
	}
	if found == "" {
		return "", nil, validationError(fmt.Errorf("no App Bundle in %s for %s %s. Run nsgo build -target android -channel store", rel(p.releaseDir()), p.Name, p.Version))
	}
	return found, p, nil
}

type playTrack struct {
	ID       string        `json:"track"`
	Releases []playRelease `json:"releases"`
}

type playRelease struct {
	VersionCodes        []string          `json:"versionCodes,omitempty"`
	Status              string            `json:"status"`
	Name                string            `json:"name,omitempty"`
	UserFraction        *float64          `json:"userFraction,omitempty"`
	ReleaseNotes        []playReleaseNote `json:"releaseNotes,omitempty"`
	InAppUpdatePriority *int              `json:"inAppUpdatePriority,omitempty"`
	CountryTargeting    json.RawMessage   `json:"countryTargeting,omitempty"`
}

type playReleaseNote struct {
	Language string `json:"language"`
	Text     string `json:"text"`
}

func (r playRelease) staged() bool {
	// An already completed release can also be halted, but has no fraction.
	return r.Status == "inProgress" || (r.Status == "halted" && r.UserFraction != nil)
}

// uploadGooglePlayBundle checks the track before uploading, then commits the
// bundle and its release notes in the same edit.
func uploadGooglePlayBundle(ctx context.Context, c *googlePlayClient, app apk.BundleIdentity, bundle io.ReaderAt, size int64, o playPublishOptions, notes []playReleaseNote) error {
	_, _, err := uploadGooglePlayBundleResultWithTesters(ctx, c, app, bundle, size, o, notes, playTrackTesters{})
	return err
}

func uploadGooglePlayBundleWithTesters(ctx context.Context, c *googlePlayClient, app apk.BundleIdentity, bundle io.ReaderAt, size int64, o playPublishOptions, notes []playReleaseNote, testers playTrackTesters) (playBundleUploadResult, error) {
	_, uploadRes, err := uploadGooglePlayBundleResultWithTesters(ctx, c, app, bundle, size, o, notes, testers)
	return uploadRes, err
}

// uploadGooglePlayBundleResultWithTesters checks or creates the track before uploading,
// commits the bundle and its release notes, and applies any declared track testers
// idempotently in the same edit.
func uploadGooglePlayBundleResultWithTesters(ctx context.Context, c *googlePlayClient, app apk.BundleIdentity, bundle io.ReaderAt, size int64, o playPublishOptions, notes []playReleaseNote, testers playTrackTesters) (res playPublishResult, uploadRes playBundleUploadResult, err error) {
	if err := o.validate(); err != nil {
		return playPublishResult{}, playBundleUploadResult{}, err
	}
	editID, editPath, err := c.openEdit(ctx, app.Package)
	if err != nil {
		return playPublishResult{}, playBundleUploadResult{}, err
	}
	defer c.discardFailedEdit(ctx, editPath, &err)
	current, created, err := ensureGooglePlayTrack(ctx, c, editPath, o.track, testers.declared)
	if err != nil {
		return playPublishResult{}, playBundleUploadResult{}, err
	}
	var highest int64
	for _, release := range current.Releases {
		if o.fraction != nil && release.staged() {
			return playPublishResult{}, playBundleUploadResult{}, validationError(fmt.Errorf("Google Play track %q already has a staged release; finish it before starting another", o.track))
		}
		for _, code := range release.VersionCodes {
			n, err := strconv.ParseInt(code, 10, 64)
			if err != nil || n <= 0 {
				return playPublishResult{}, playBundleUploadResult{}, fmt.Errorf("Google Play track %q returned an invalid version code %q", o.track, code)
			}
			highest = max(highest, n)
		}
	}
	if app.VersionCode <= highest {
		return playPublishResult{}, playBundleUploadResult{}, validationError(fmt.Errorf("bundle version code %d must exceed Google Play track %q's highest version code %d", app.VersionCode, o.track, highest))
	}
	uploaded, err := c.uploadBundle(ctx, app.Package, editID, bundle, size)
	if err != nil {
		return playPublishResult{}, playBundleUploadResult{}, fmt.Errorf("upload App Bundle to Google Play: %w", err)
	}
	if uploaded != app.VersionCode {
		return playPublishResult{}, playBundleUploadResult{}, fmt.Errorf("Google Play returned version code %d for bundle version code %d", uploaded, app.VersionCode)
	}
	release := playRelease{
		VersionCodes:        []string{strconv.FormatInt(uploaded, 10)},
		Status:              "completed",
		Name:                o.name,
		ReleaseNotes:        notes,
		InAppUpdatePriority: o.priority,
	}
	if o.fraction != nil {
		release.Status = "inProgress"
		release.UserFraction = o.fraction
		// Keep only the completed release that serves everyone else; drafts and
		// halted releases would otherwise be sent back with the new one.
		current.Releases = slices.DeleteFunc(current.Releases, func(r playRelease) bool { return r.Status != "completed" })
	} else {
		current.Releases = current.Releases[:0]
	}
	current.Releases = append(current.Releases, release)
	if err := c.writeTrack(ctx, editPath, current); err != nil {
		return playPublishResult{}, playBundleUploadResult{}, err
	}
	var testersUpdated bool
	if testers.declared {
		testersUpdated, err = syncGooglePlayTesters(ctx, c, editPath, current.ID, testers.groups)
		if err != nil {
			return playPublishResult{}, playBundleUploadResult{}, err
		}
	}
	if err := c.commitEdit(ctx, editPath, o.changesNotSentForReview); err != nil {
		return playPublishResult{}, playBundleUploadResult{}, err
	}
	var noteLocales []string
	for _, n := range notes {
		noteLocales = append(noteLocales, n.Language)
	}
	return playPublishResult{
			Package:                 app.Package,
			Track:                   current.ID,
			VersionCode:             uploaded,
			EditID:                  editID,
			Committed:               true,
			Status:                  release.Status,
			RolloutFraction:         release.UserFraction,
			ReleaseName:             o.name,
			InAppUpdatePriority:     o.priority,
			ReleaseNotesLocales:     noteLocales,
			ChangesNotSentForReview: o.changesNotSentForReview,
		}, playBundleUploadResult{
			trackID:        current.ID,
			trackCreated:   created,
			testersApplied: testers.declared,
			testersUpdated: testersUpdated,
			testerCount:    len(testers.groups),
		}, nil
}

// updateGooglePlayRollout changes the only staged release in place. Increase,
// halt and resume leave the other releases on the track, including the serving
// fallback, untouched; complete leaves the completed release alone on it.
func updateGooglePlayRollout(ctx context.Context, c *googlePlayClient, pkg string, o playPublishOptions) error {
	_, err := updateGooglePlayRolloutResult(ctx, c, pkg, o)
	return err
}

func updateGooglePlayRolloutResult(ctx context.Context, c *googlePlayClient, pkg string, o playPublishOptions) (res playPublishResult, err error) {
	if err := o.validate(); err != nil {
		return playPublishResult{}, err
	}
	editID, editPath, err := c.openEdit(ctx, pkg)
	if err != nil {
		return playPublishResult{}, err
	}
	defer c.discardFailedEdit(ctx, editPath, &err)
	current, err := readGooglePlayTrack(ctx, c, editPath, o.track)
	if err != nil {
		return playPublishResult{}, err
	}
	var staged *playRelease
	for i := range current.Releases {
		if !current.Releases[i].staged() {
			continue
		}
		if staged != nil {
			return playPublishResult{}, validationError(fmt.Errorf("Google Play track %q has multiple staged releases", o.track))
		}
		staged = &current.Releases[i]
	}
	if staged == nil {
		return playPublishResult{}, validationError(fmt.Errorf("Google Play track %q has no staged release", o.track))
	}
	if staged.UserFraction == nil || !validPlayFraction(*staged.UserFraction) {
		return playPublishResult{}, fmt.Errorf("Google Play track %q returned a staged release without a valid user fraction", o.track)
	}
	if o.action == "resume" {
		if staged.Status != "halted" {
			return playPublishResult{}, validationError(errors.New("only a halted staged rollout can be resumed"))
		}
		staged.Status = "inProgress"
	} else {
		if staged.Status != "inProgress" {
			return playPublishResult{}, validationError(fmt.Errorf("cannot %s a halted rollout; resume it first", o.action))
		}
		switch o.action {
		case "increase":
			if *o.fraction <= *staged.UserFraction {
				return playPublishResult{}, validationError(fmt.Errorf("rollout fraction %g must exceed the current fraction %g", *o.fraction, *staged.UserFraction))
			}
			staged.UserFraction = o.fraction
		case "halt":
			staged.Status = "halted"
		case "complete":
			staged.Status = "completed"
			staged.UserFraction = nil
			staged.CountryTargeting = nil
			// The completed release now serves everyone, replacing the previous one.
			current.Releases = []playRelease{*staged}
		}
	}
	if err := c.writeTrack(ctx, editPath, current); err != nil {
		return playPublishResult{}, err
	}
	if err := c.commitEdit(ctx, editPath, o.changesNotSentForReview); err != nil {
		return playPublishResult{}, err
	}
	return playPublishResult{
		Package:                 pkg,
		Track:                   current.ID,
		VersionCodes:            slices.Clone(staged.VersionCodes),
		EditID:                  editID,
		Committed:               true,
		Status:                  staged.Status,
		RolloutFraction:         staged.UserFraction,
		ReleaseName:             staged.Name,
		ChangesNotSentForReview: o.changesNotSentForReview,
	}, nil
}

func (c *googlePlayClient) openEdit(ctx context.Context, pkg string) (id, path string, err error) {
	appPath := "/androidpublisher/v3/applications/" + url.PathEscape(pkg) + "/edits"
	var edit struct {
		ID string `json:"id"`
	}
	if err := c.doJSON(ctx, http.MethodPost, appPath, struct{}{}, &edit); err != nil {
		return "", "", fmt.Errorf("open Google Play edit: %w", err)
	}
	if edit.ID == "" {
		return "", "", errors.New("Google Play returned an edit without an ID")
	}
	return edit.ID, appPath + "/" + url.PathEscape(edit.ID), nil
}

func (c *googlePlayClient) discardFailedEdit(ctx context.Context, editPath string, err *error) {
	if *err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = c.doJSON(cleanup, http.MethodDelete, editPath, nil, nil)
	}
}

func (c *googlePlayClient) commitEdit(ctx context.Context, editPath string, changesNotSentForReview bool) error {
	path := editPath + ":commit"
	if changesNotSentForReview {
		path += "?changesNotSentForReview=true"
	}
	if err := c.doJSON(ctx, http.MethodPost, path, nil, nil); err != nil {
		return fmt.Errorf("commit Google Play edit: %w", err)
	}
	return nil
}

func (c *googlePlayClient) writeTrack(ctx context.Context, editPath string, track playTrack) error {
	if err := c.doJSON(ctx, http.MethodPut, editPath+"/tracks/"+url.PathEscape(track.ID), track, nil); err != nil {
		return fmt.Errorf("update Google Play track %q: %w", track.ID, err)
	}
	return nil
}

func readGooglePlayTrack(ctx context.Context, c *googlePlayClient, editPath, track string) (playTrack, error) {
	var current playTrack
	path := editPath + "/tracks/"
	trackID := track
	err := c.doJSON(ctx, http.MethodGet, path+url.PathEscape(trackID), nil, &current)
	var response *googlePlayError
	if track == "internal" && errors.As(err, &response) && response.StatusCode == http.StatusNotFound {
		// Google also uses "qa" for internal testing in its track API.
		trackID = "qa"
		err = c.doJSON(ctx, http.MethodGet, path+trackID, nil, &current)
	}
	if err != nil {
		return playTrack{}, fmt.Errorf("read Google Play track %q: %w", track, err)
	}
	if current.ID == "" {
		current.ID = trackID
	}
	if current.ID != track && (track != "internal" || current.ID != "qa") {
		return playTrack{}, fmt.Errorf("Google Play returned a different track %q", current.ID)
	}
	return current, nil
}
