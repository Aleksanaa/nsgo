package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// playPromoteOptions configures promoting an existing Google Play release from
// one track to another in a single edit without uploading a new bundle.
//
// Follows GPC's `releases promote` workflow (https://github.com/yasserstudio/gpc, MIT).
type playPromoteOptions struct {
	from, to, listings      string
	fraction                *float64
	replaceStaged           bool
	dryRun                  bool
	changesNotSentForReview bool
	client                  *googlePlayClient
}

type playPromoteResult struct {
	FromTrack    string
	ToTrack      string
	VersionCodes []string
	Status       string
	UserFraction *float64
	NotesCount   int
}

func (o *playPromoteOptions) normalize() {
	o.from = strings.TrimSpace(o.from)
	o.to = strings.TrimSpace(o.to)
	o.listings = strings.TrimSpace(o.listings)
}

func (o playPromoteOptions) validate() error {
	if o.from == "" {
		return errors.New("publish promote: -from is required")
	}
	if o.to == "" {
		return errors.New("publish promote: -to is required")
	}
	if o.from == o.to {
		return fmt.Errorf("publish promote: -from and -to must be different tracks (both are %q)", o.from)
	}
	if o.fraction != nil && !validPlayFraction(*o.fraction) {
		return errors.New("publish promote: -rollout must be strictly between 0 and 1 (e.g. 0.1 for 10%); omit -rollout for 100%")
	}
	return nil
}

func publishPlayPromoteCmd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("publish promote", flag.ExitOnError)
	var o playPromoteOptions
	fs.StringVar(&o.from, "from", "", "source Google Play `track` (e.g. internal, alpha, beta)")
	fs.StringVar(&o.to, "to", "", "target Google Play `track` (e.g. beta, production)")
	fs.Func("rollout", "staged rollout `fraction`, strictly between 0 and 1 (e.g. 0.1); omit for a full 100% rollout", func(s string) error {
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			o.fraction = &f
		}
		return err
	})
	fs.BoolVar(&o.replaceStaged, "replace-staged", false, "replace an existing staged release on the target track")
	fs.StringVar(&o.listings, "listings", "", "store listings `directory` whose localized Google Play release notes replace the source release's notes")
	fs.BoolVar(&o.dryRun, "dry-run", false, "validate options and listings and print the promotion plan without contacting Google Play")
	fs.BoolVar(&o.changesNotSentForReview, "changes-not-sent-for-review", false, "commit Google Play changes without submitting them for review")
	if err := parseCommand(fs, args, 1); err != nil {
		return err
	}
	return publishPlayPromote(ctx, o, fs.Arg(0))
}

func publishPlayPromote(ctx context.Context, o playPromoteOptions, path string) error {
	o.normalize()
	if err := o.validate(); err != nil {
		return err
	}
	p, err := load(path)
	if err != nil {
		return err
	}
	var notes []playReleaseNote
	if o.listings != "" {
		notes, err = loadPlayPromoteNotes(o.listings, p)
		if err != nil {
			return err
		}
	}
	if o.dryRun {
		done("dry run: would promote %s from Google Play track %s to %s%s", p.ID, o.from, o.to, playPromoteRolloutSummary(o.to, o.fraction))
		if len(notes) > 0 {
			note("release notes from %s (%d locales)", rel(resolveStoreListingsDir(o.listings, ".", p)), len(notes))
		} else {
			note("release notes: keep source track's notes")
		}
		if o.replaceStaged {
			note("existing staged release on %s would be replaced", o.to)
		}
		if o.changesNotSentForReview {
			note("would commit with changesNotSentForReview=true")
		}
		return nil
	}
	client, err := playPublishClient(ctx, o.client)
	if err != nil {
		return err
	}
	res, err := promoteGooglePlayRelease(ctx, client, p.ID, o, notes)
	if err != nil {
		return err
	}
	label := "version code"
	if len(res.VersionCodes) > 1 {
		label = "version codes"
	}
	done("promoted %s %s %s from Google Play track %s to %s%s", p.ID, label, strings.Join(res.VersionCodes, ", "), res.FromTrack, res.ToTrack, playPromoteRolloutSummary(o.to, o.fraction))
	reportPlayReview(o.changesNotSentForReview)
	return nil
}

func playPromoteRolloutSummary(track string, fraction *float64) string {
	switch {
	case fraction != nil:
		return fmt.Sprintf(" (staged rollout at %g)", *fraction)
	case track == "production" || strings.HasSuffix(track, ":production"):
		return " (full rollout, 100%)"
	default:
		return ""
	}
}

func loadPlayPromoteNotes(dir string, p *project) ([]playReleaseNote, error) {
	resolved := resolveStoreListingsDir(dir, ".", p)
	listings, err := loadStoreListings(resolved, p)
	if err != nil {
		return nil, err
	}
	if id := listings.Manifest.GooglePlay.PackageName; id != "" && id != p.ID {
		return nil, fmt.Errorf("Google Play listings package %q differs from the project's ID %q", id, p.ID)
	}
	notes := listings.playReleaseNotes()
	seen := make(map[string]bool, len(notes))
	var errs []string
	for _, note := range notes {
		if !validGooglePlayLocales[note.Language] {
			return nil, fmt.Errorf("unsupported Google Play release notes locale %q", note.Language)
		}
		if seen[note.Language] {
			return nil, fmt.Errorf("duplicate Google Play release notes locale %q", note.Language)
		}
		seen[note.Language] = true
		validateOptionalLen(&errs, note.Language+"/listing.yaml", "google_play release_notes", note.Text, googlePlayReleaseNotesMax)
	}
	if len(errs) > 0 {
		return nil, errors.New(strings.Join(errs, "\n"))
	}
	if len(notes) == 0 {
		return nil, fmt.Errorf("publish promote: no Google Play release notes found in %s", rel(resolved))
	}
	return notes, nil
}

func selectPlayPromoteSource(track string, releases []playRelease) (playRelease, error) {
	var best playRelease
	var bestMax int64
	found := false
	for _, r := range releases {
		if (r.Status != "completed" && r.Status != "inProgress") || len(r.VersionCodes) == 0 {
			continue
		}
		var releaseMax int64
		for _, code := range r.VersionCodes {
			n, err := strconv.ParseInt(code, 10, 64)
			if err != nil || n <= 0 {
				return playRelease{}, fmt.Errorf("Google Play track %q returned an invalid version code %q", track, code)
			}
			releaseMax = max(releaseMax, n)
		}
		if !found || releaseMax > bestMax || (releaseMax == bestMax && r.Status == "inProgress" && best.Status != "inProgress") {
			best = r
			bestMax = releaseMax
			found = true
		}
	}
	if !found {
		return playRelease{}, fmt.Errorf("Google Play track %q has no active release to promote", track)
	}
	return best, nil
}

// promoteGooglePlayRelease copies the active release from o.from to o.to in a
// single Google Play edit without uploading a bundle. Any refusal or API error
// deletes the edit before returning.
func promoteGooglePlayRelease(ctx context.Context, c *googlePlayClient, pkg string, o playPromoteOptions, notes []playReleaseNote) (res playPromoteResult, err error) {
	o.normalize()
	if err := o.validate(); err != nil {
		return playPromoteResult{}, err
	}
	_, editPath, err := c.openEdit(ctx, pkg)
	if err != nil {
		return playPromoteResult{}, err
	}
	defer c.discardFailedEdit(ctx, editPath, &err)

	source, err := readGooglePlayTrack(ctx, c, editPath, o.from)
	if err != nil {
		return playPromoteResult{}, err
	}
	chosen, err := selectPlayPromoteSource(o.from, source.Releases)
	if err != nil {
		return playPromoteResult{}, err
	}

	target, err := readGooglePlayTrack(ctx, c, editPath, o.to)
	if err != nil {
		return playPromoteResult{}, err
	}
	if source.ID == target.ID {
		return playPromoteResult{}, fmt.Errorf("source track %q and target track %q resolve to the same Google Play track %q", o.from, o.to, source.ID)
	}

	existingCodes := make(map[string]bool)
	hasStaged := false
	for _, r := range target.Releases {
		if r.staged() {
			hasStaged = true
		}
		for _, code := range r.VersionCodes {
			existingCodes[code] = true
		}
	}
	for _, code := range chosen.VersionCodes {
		if existingCodes[code] {
			return playPromoteResult{}, fmt.Errorf("Google Play track %q already holds version code %s", o.to, code)
		}
	}
	if hasStaged && !o.replaceStaged {
		return playPromoteResult{}, fmt.Errorf("Google Play track %q already has a staged release; pass -replace-staged to replace it", o.to)
	}

	promotedNotes := slices.Clone(chosen.ReleaseNotes)
	if len(notes) > 0 {
		promotedNotes = slices.Clone(notes)
	}
	var priority *int
	if chosen.InAppUpdatePriority != nil {
		p := *chosen.InAppUpdatePriority
		priority = &p
	}
	promoted := playRelease{
		VersionCodes:        slices.Clone(chosen.VersionCodes),
		Status:              "completed",
		Name:                chosen.Name,
		ReleaseNotes:        promotedNotes,
		InAppUpdatePriority: priority,
	}
	if o.fraction != nil {
		f := *o.fraction
		promoted.Status = "inProgress"
		promoted.UserFraction = &f
		// Keep only the completed release that serves everyone else; drafts,
		// halted releases and a replaced staged release are dropped.
		target.Releases = slices.DeleteFunc(target.Releases, func(r playRelease) bool { return r.Status != "completed" })
	} else {
		target.Releases = target.Releases[:0]
	}
	target.Releases = append(target.Releases, promoted)

	if err := c.writeTrack(ctx, editPath, target); err != nil {
		return playPromoteResult{}, err
	}
	if err := c.commitEdit(ctx, editPath, o.changesNotSentForReview); err != nil {
		return playPromoteResult{}, err
	}
	return playPromoteResult{
		FromTrack:    source.ID,
		ToTrack:      target.ID,
		VersionCodes: promoted.VersionCodes,
		Status:       promoted.Status,
		UserFraction: promoted.UserFraction,
		NotesCount:   len(promoted.ReleaseNotes),
	}, nil
}
