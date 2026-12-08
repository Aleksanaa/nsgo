package main

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/apk"
)

func TestPlayPromoteStagedToProduction(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
	})
	const (
		sourceRelease = `{"versionCodes":["19"],"status":"completed","name":"1.2.3","releaseNotes":[{"language":"en-US","text":"Bug fixes."},{"language":"zh-CN","text":"修复问题。"}],"inAppUpdatePriority":3}`
		previousProd  = `{"versionCodes":["18"],"status":"completed","name":"1.2.2","releaseNotes":[{"language":"en-US","text":"Previous."}]}`
		wantProd      = `{"track":"production","releases":[` + previousProd + `,{"versionCodes":["19"],"status":"inProgress","name":"1.2.3","userFraction":0.1,"releaseNotes":[{"language":"en-US","text":"Bug fixes."},{"language":"zh-CN","text":"修复问题。"}],"inAppUpdatePriority":3}]}`
	)
	fraction := 0.1
	c := mockPlay(t, []playExchange{
		{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0},
		{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[` + sourceRelease + `]}`, 0},
		// A draft and a halted full release on production do not block or survive promotion.
		{http.MethodGet, testPlayProd, "", `{"track":"production","releases":[` + previousProd + `,{"status":"draft","releaseNotes":[{"language":"en-US","text":"Draft"}]},{"versionCodes":["17"],"status":"halted"}]}`, 0},
		{http.MethodPut, testPlayProd, wantProd, `{"track":"production"}`, 0},
		{http.MethodPost, testPlayEdit + ":commit", "", `{"id":"edit1"}`, 0},
	})
	var err error
	out := captureStderr(t, func() {
		err = publishPlayPromote(t.Context(), playPromoteOptions{
			from:     "internal",
			to:       "production",
			fraction: &fraction,
			client:   c,
		}, dir)
	})
	if err != nil {
		t.Fatalf("publishPlayPromote failed: %v", err)
	}
	for _, want := range []string{"promoted " + testPlayApp + " version code 19", "internal to production", "staged rollout at 0.1"} {
		if !strings.Contains(out, want) {
			t.Errorf("stderr = %q, want %q", out, want)
		}
	}
}

func TestPlayPromoteFullRolloutAndTrackFallback(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
	})
	const testPlayQA = testPlayEdit + "/tracks/qa"
	const testPlayBeta = testPlayEdit + "/tracks/beta"

	t.Run("internal falls back to qa and promotes full rollout to production", func(t *testing.T) {
		const src = `{"versionCodes":["19","20"],"status":"completed","name":"1.2.3","releaseNotes":[{"language":"en-US","text":"Hello"}]}`
		c := mockPlay(t, []playExchange{
			{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0},
			{http.MethodGet, testPlayTrack, "", `{"error":{"message":"track not found"}}`, http.StatusNotFound},
			{http.MethodGet, testPlayQA, "", `{"track":"qa","releases":[` + src + `]}`, 0},
			{http.MethodGet, testPlayProd, "", `{"track":"production","releases":[{"versionCodes":["18"],"status":"completed"}]}`, 0},
			{http.MethodPut, testPlayProd, `{"track":"production","releases":[` + src + `]}`, `{"track":"production"}`, 0},
			{http.MethodPost, testPlayEdit + ":commit?changesNotSentForReview=true", "", `{"id":"edit1"}`, 0},
		})
		var err error
		out := captureStderr(t, func() {
			err = publishPlayPromote(t.Context(), playPromoteOptions{
				from:                    "internal",
				to:                      "production",
				changesNotSentForReview: true,
				client:                  c,
			}, dir)
		})
		if err != nil {
			t.Fatalf("publishPlayPromote failed: %v", err)
		}
		for _, want := range []string{"version codes 19, 20", "qa to production", "full rollout, 100%", "Publishing overview"} {
			if !strings.Contains(out, want) {
				t.Errorf("stderr = %q, want %q", out, want)
			}
		}
	})

	t.Run("source track with completed fallback and active staged rollout picks newer active release", func(t *testing.T) {
		const (
			olderCompleted = `{"versionCodes":["18"],"status":"completed","name":"1.2.2"}`
			newerStaged    = `{"versionCodes":["19"],"status":"inProgress","name":"1.2.3","userFraction":0.5,"releaseNotes":[{"language":"en-US","text":"Beta notes"}],"inAppUpdatePriority":2}`
			wantBeta       = `{"track":"beta","releases":[{"versionCodes":["19"],"status":"completed","name":"1.2.3","releaseNotes":[{"language":"en-US","text":"Beta notes"}],"inAppUpdatePriority":2}]}`
		)
		c := mockPlay(t, []playExchange{
			{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0},
			{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[` + olderCompleted + `,` + newerStaged + `]}`, 0},
			{http.MethodGet, testPlayBeta, "", `{"track":"beta","releases":[{"versionCodes":["17"],"status":"completed"}]}`, 0},
			{http.MethodPut, testPlayBeta, wantBeta, `{"track":"beta"}`, 0},
			{http.MethodPost, testPlayEdit + ":commit", "", `{"id":"edit1"}`, 0},
		})
		res, err := promoteGooglePlayRelease(t.Context(), c, testPlayApp, playPromoteOptions{from: "internal", to: "beta"}, nil)
		if err != nil {
			t.Fatalf("promoteGooglePlayRelease failed: %v", err)
		}
		if len(res.VersionCodes) != 1 || res.VersionCodes[0] != "19" || res.Status != "completed" {
			t.Fatalf("result = %+v, want version code 19 completed", res)
		}
	})
}

func TestPlayPromoteOverridesNotesFromListings(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml":                   "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
		"listings/listing.yaml":       "version: 1\n",
		"listings/en-US/listing.yaml": "version: 1\nrelease_notes: New production notes.\n",
		"listings/zh-Hans/listing.yaml": `version: 1
google_play:
  release_notes: 新的正式版说明。
`,
	})
	fraction := 0.2
	const (
		sourceRelease = `{"versionCodes":["19"],"status":"completed","name":"1.2.3","releaseNotes":[{"language":"en-US","text":"Internal test notes."}]}`
		wantNotes     = `[{"language":"en-US","text":"New production notes."},{"language":"zh-CN","text":"新的正式版说明。"}]`
		wantProd      = `{"track":"production","releases":[{"versionCodes":["18"],"status":"completed"},{"versionCodes":["19"],"status":"inProgress","name":"1.2.3","userFraction":0.2,"releaseNotes":` + wantNotes + `}]}`
	)
	c := mockPlay(t, []playExchange{
		{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0},
		{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[` + sourceRelease + `]}`, 0},
		{http.MethodGet, testPlayProd, "", `{"track":"production","releases":[{"versionCodes":["18"],"status":"completed"}]}`, 0},
		{http.MethodPut, testPlayProd, wantProd, `{"track":"production"}`, 0},
		{http.MethodPost, testPlayEdit + ":commit", "", `{"id":"edit1"}`, 0},
	})
	err := publishPlayPromote(t.Context(), playPromoteOptions{
		from:     "internal",
		to:       "production",
		listings: "listings",
		fraction: &fraction,
		client:   c,
	}, dir)
	if err != nil {
		t.Fatalf("publishPlayPromote with listings failed: %v", err)
	}

	t.Run("invalid listings fail before any API request", func(t *testing.T) {
		for _, tc := range []struct {
			name, want string
			files      map[string]string
		}{
			{
				name: "package mismatch",
				want: "differs from the project's ID",
				files: map[string]string{
					"nsgo.yaml":                   "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
					"listings/listing.yaml":       "version: 1\ngoogle_play:\n  package_name: dev.example.other\n",
					"listings/en-US/listing.yaml": "version: 1\nrelease_notes: Hello.\n",
				},
			},
			{
				name: "no release notes",
				want: "no Google Play release notes found",
				files: map[string]string{
					"nsgo.yaml":                   "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
					"listings/listing.yaml":       "version: 1\n",
					"listings/en-US/listing.yaml": "version: 1\ntitle: Example\n",
				},
			},
			{
				name: "notes exceed limit",
				want: "google_play release_notes",
				files: map[string]string{
					"nsgo.yaml":                   "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
					"listings/listing.yaml":       "version: 1\n",
					"listings/en-US/listing.yaml": "version: 1\nrelease_notes: " + strings.Repeat("a", googlePlayReleaseNotesMax+1) + "\n",
				},
			},
			{
				name: "unsupported locale",
				want: "unsupported Google Play release notes locale",
				files: map[string]string{
					"nsgo.yaml":                   "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
					"listings/listing.yaml":       "version: 1\n",
					"listings/xx-YY/listing.yaml": "version: 1\nrelease_notes: Hello.\n",
				},
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				badDir := t.TempDir()
				writeFiles(t, badDir, tc.files)
				err := publishPlayPromote(t.Context(), playPromoteOptions{
					from:     "internal",
					to:       "production",
					listings: "listings",
					client:   mockPlay(t, nil),
				}, badDir)
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("err = %v, want %q", err, tc.want)
				}
			})
		}
	})
}

func TestPlayPromoteReplaceStaged(t *testing.T) {
	const (
		sourceRelease  = `{"versionCodes":["20"],"status":"completed","name":"1.2.4"}`
		completedPrev  = `{"versionCodes":["18"],"status":"completed","name":"1.2.2"}`
		stagedInProg   = `{"versionCodes":["19"],"status":"inProgress","userFraction":0.25}`
		stagedHalted   = `{"versionCodes":["19"],"status":"halted","userFraction":0.25}`
		prodWithInProg = `{"track":"production","releases":[` + completedPrev + `,` + stagedInProg + `]}`
		prodWithHalted = `{"track":"production","releases":[` + completedPrev + `,` + stagedHalted + `]}`
	)
	fraction := 0.1
	for _, tc := range []struct {
		name, before, wantPut string
		fraction              *float64
	}{
		{
			name:     "replace inProgress with new staged keeps completed fallback",
			before:   prodWithInProg,
			wantPut:  `{"track":"production","releases":[` + completedPrev + `,{"versionCodes":["20"],"status":"inProgress","name":"1.2.4","userFraction":0.1}]}`,
			fraction: &fraction,
		},
		{
			name:     "replace halted staged with new staged keeps completed fallback",
			before:   prodWithHalted,
			wantPut:  `{"track":"production","releases":[` + completedPrev + `,{"versionCodes":["20"],"status":"inProgress","name":"1.2.4","userFraction":0.1}]}`,
			fraction: &fraction,
		},
		{
			name:    "replace inProgress with full rollout leaves only promoted completed release",
			before:  prodWithInProg,
			wantPut: `{"track":"production","releases":[` + sourceRelease + `]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := mockPlay(t, []playExchange{
				{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0},
				{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[` + sourceRelease + `]}`, 0},
				{http.MethodGet, testPlayProd, "", tc.before, 0},
				{http.MethodPut, testPlayProd, tc.wantPut, `{"track":"production"}`, 0},
				{http.MethodPost, testPlayEdit + ":commit", "", `{"id":"edit1"}`, 0},
			})
			_, err := promoteGooglePlayRelease(t.Context(), c, testPlayApp, playPromoteOptions{
				from:          "internal",
				to:            "production",
				fraction:      tc.fraction,
				replaceStaged: true,
			}, nil)
			if err != nil {
				t.Fatalf("promoteGooglePlayRelease failed: %v", err)
			}
		})
	}
}

func TestPlayPromoteDiscardsFailedEdits(t *testing.T) {
	const (
		activeSrc   = `{"track":"internal","releases":[{"versionCodes":["19"],"status":"completed"}]}`
		multiABISrc = `{"track":"internal","releases":[{"versionCodes":["19","20"],"status":"completed"}]}`
		stagedProd  = `{"track":"production","releases":[{"versionCodes":["17"],"status":"completed"},{"versionCodes":["18"],"status":"inProgress","userFraction":0.1}]}`
		haltedProd  = `{"track":"production","releases":[{"versionCodes":["17"],"status":"completed"},{"versionCodes":["18"],"status":"halted","userFraction":0.1}]}`
	)
	fraction := 0.2
	for _, tc := range []struct {
		name, from, to, want string
		fraction             *float64
		steps                []playExchange
	}{
		{
			name: "source track empty",
			from: "internal", to: "production",
			want:  "no active release to promote",
			steps: []playExchange{{http.MethodGet, testPlayTrack, "", `{"track":"internal"}`, 0}},
		},
		{
			name: "source track only draft",
			from: "internal", to: "production",
			want:  "no active release to promote",
			steps: []playExchange{{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[{"versionCodes":["19"],"status":"draft"}]}`, 0}},
		},
		{
			name: "source track only halted",
			from: "internal", to: "production",
			want:  "no active release to promote",
			steps: []playExchange{{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[{"versionCodes":["19"],"status":"halted","userFraction":0.2}]}`, 0}},
		},
		{
			name: "source active release has no version codes",
			from: "internal", to: "production",
			want:  "no active release to promote",
			steps: []playExchange{{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[{"status":"completed"}]}`, 0}},
		},
		{
			name: "source track invalid version code",
			from: "internal", to: "production",
			want:  "invalid version code",
			steps: []playExchange{{http.MethodGet, testPlayTrack, "", `{"track":"internal","releases":[{"versionCodes":["abc"],"status":"completed"}]}`, 0}},
		},
		{
			name: "internal and qa resolve to same track",
			from: "internal", to: "qa",
			want: "resolve to the same Google Play track",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", `{"error":{"message":"not found"}}`, http.StatusNotFound},
				{http.MethodGet, testPlayEdit + "/tracks/qa", "", `{"track":"qa","releases":[{"versionCodes":["19"],"status":"completed"}]}`, 0},
				{http.MethodGet, testPlayEdit + "/tracks/qa", "", `{"track":"qa","releases":[{"versionCodes":["19"],"status":"completed"}]}`, 0},
			},
		},
		{
			name: "target already holds version code in completed release",
			from: "internal", to: "production",
			want: "already holds version code 19",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", activeSrc, 0},
				{http.MethodGet, testPlayProd, "", `{"track":"production","releases":[{"versionCodes":["19"],"status":"completed"}]}`, 0},
			},
		},
		{
			name: "target already holds one of multi-ABI version codes",
			from: "internal", to: "production",
			want: "already holds version code 20",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", multiABISrc, 0},
				{http.MethodGet, testPlayProd, "", `{"track":"production","releases":[{"versionCodes":["20"],"status":"draft"}]}`, 0},
			},
		},
		{
			name: "target holds inProgress staged rollout on full promote",
			from: "internal", to: "production",
			want: "-replace-staged",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", activeSrc, 0},
				{http.MethodGet, testPlayProd, "", stagedProd, 0},
			},
		},
		{
			name: "target holds inProgress staged rollout on staged promote",
			from: "internal", to: "production",
			fraction: &fraction,
			want:     "-replace-staged",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", activeSrc, 0},
				{http.MethodGet, testPlayProd, "", stagedProd, 0},
			},
		},
		{
			name: "target holds halted staged rollout without -replace-staged",
			from: "internal", to: "production",
			want: "-replace-staged",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", activeSrc, 0},
				{http.MethodGet, testPlayProd, "", haltedProd, 0},
			},
		},
		{
			name: "track PUT API error",
			from: "internal", to: "production",
			want: "track update failed",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", activeSrc, 0},
				{http.MethodGet, testPlayProd, "", `{"track":"production"}`, 0},
				{http.MethodPut, testPlayProd, `{"track":"production","releases":[{"versionCodes":["19"],"status":"completed"}]}`, `{"error":{"message":"track update failed"}}`, http.StatusConflict},
			},
		},
		{
			name: "commit API error",
			from: "internal", to: "production",
			want: "edit changed",
			steps: []playExchange{
				{http.MethodGet, testPlayTrack, "", activeSrc, 0},
				{http.MethodGet, testPlayProd, "", `{"track":"production"}`, 0},
				{http.MethodPut, testPlayProd, `{"track":"production","releases":[{"versionCodes":["19"],"status":"completed"}]}`, `{"track":"production"}`, 0},
				{http.MethodPost, testPlayEdit + ":commit", "", `{"error":{"status":"ABORTED","message":"edit changed"}}`, http.StatusConflict},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			steps := append([]playExchange{{http.MethodPost, testPlayEdits, `{}`, `{"id":"edit1"}`, 0}}, tc.steps...)
			steps = append(steps, playExchange{http.MethodDelete, testPlayEdit, "", "", http.StatusNoContent})
			c := mockPlay(t, steps)
			_, err := promoteGooglePlayRelease(t.Context(), c, testPlayApp, playPromoteOptions{
				from:     tc.from,
				to:       tc.to,
				fraction: tc.fraction,
			}, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("promote returned %v, want %q", err, tc.want)
			}
		})
	}
}

func TestPlayPromoteRejectsInvalidInputBeforeRequests(t *testing.T) {
	c := mockPlay(t, nil)
	for _, tc := range []struct {
		name, want string
		o          playPromoteOptions
	}{
		{"missing from", "-from is required", playPromoteOptions{to: "production"}},
		{"missing to", "-to is required", playPromoteOptions{from: "internal"}},
		{"same track", "must be different tracks", playPromoteOptions{from: "internal", to: "internal"}},
		{"same track with whitespace", "must be different tracks", playPromoteOptions{from: " internal ", to: "internal"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := promoteGooglePlayRelease(t.Context(), c, testPlayApp, tc.o, nil); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
	for _, f := range []float64{-0.1, 0, 1, 1.1, math.NaN(), math.Inf(1)} {
		o := playPromoteOptions{from: "internal", to: "production", fraction: &f}
		if _, err := promoteGooglePlayRelease(t.Context(), c, testPlayApp, o, nil); err == nil || !strings.Contains(err.Error(), "strictly between 0 and 1") {
			t.Errorf("fraction %g: err = %v", f, err)
		}
	}
}

func TestPlayPromoteDryRun(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml":                   "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
		"listings/listing.yaml":       "version: 1\n",
		"listings/en-US/listing.yaml": "version: 1\nrelease_notes: Release notes.\n",
	})
	fraction := 0.15
	var err error
	out := captureStderr(t, func() {
		err = publishPlayPromote(t.Context(), playPromoteOptions{
			from:                    "internal",
			to:                      "production",
			fraction:                &fraction,
			listings:                "listings",
			replaceStaged:           true,
			dryRun:                  true,
			changesNotSentForReview: true,
			client:                  mockPlay(t, nil),
		}, dir)
	})
	if err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	for _, want := range []string{
		"dry run: would promote " + testPlayApp,
		"internal to production",
		"staged rollout at 0.15",
		"1 locales",
		"would be replaced",
		"changesNotSentForReview=true",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stderr = %q, want %q", out, want)
		}
	}

	t.Run("without listings keeps source notes", func(t *testing.T) {
		var err error
		out := captureStderr(t, func() {
			err = publishPlayPromote(t.Context(), playPromoteOptions{
				from:   "internal",
				to:     "production",
				dryRun: true,
				client: mockPlay(t, nil),
			}, dir)
		})
		if err != nil {
			t.Fatalf("dry-run without listings failed: %v", err)
		}
		for _, want := range []string{"dry run: would promote " + testPlayApp, "full rollout, 100%", "keep source track's notes"} {
			if !strings.Contains(out, want) {
				t.Errorf("stderr = %q, want %q", out, want)
			}
		}
	})
}

func TestPlayUploadThenPromoteWithoutReuploading(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"nsgo.yaml": "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
	})

	var (
		mu         sync.Mutex
		nextEdit   int
		uploads    int
		committed  int
		openEdits  = map[string]map[string]playTrack{}
		liveTracks = map[string]playTrack{
			"internal": {ID: "internal"},
			"production": {
				ID:       "production",
				Releases: []playRelease{{VersionCodes: []string{"18"}, Status: "completed", Name: "1.2.2"}},
			},
		}
	)
	cloneTracks := func(src map[string]playTrack) map[string]playTrack {
		out := make(map[string]playTrack, len(src))
		for k, v := range src {
			cp := v
			cp.Releases = append([]playRelease(nil), v.Releases...)
			out[k] = cp
		}
		return out
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.Method == http.MethodPost && r.URL.Path == testPlayEdits:
			nextEdit++
			id := "edit" + string(rune('0'+nextEdit))
			openEdits[id] = cloneTracks(liveTracks)
			_, _ = io.WriteString(w, `{"id":"`+id+`"}`)
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/upload"+testPlayEdits+"/") && strings.HasSuffix(r.URL.Path, "/bundles"):
			uploads++
			_, _ = io.WriteString(w, `{"versionCode":19}`)
		case strings.HasPrefix(r.URL.Path, testPlayEdits+"/"):
			rest := strings.TrimPrefix(r.URL.Path, testPlayEdits+"/")
			if editID, ok := strings.CutSuffix(rest, ":commit"); ok && r.Method == http.MethodPost {
				liveTracks = cloneTracks(openEdits[editID])
				delete(openEdits, editID)
				committed++
				_, _ = io.WriteString(w, `{"id":"`+editID+`"}`)
				return
			}
			editID, trackPath, hasTrack := strings.Cut(rest, "/tracks/")
			if !hasTrack {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusNotFound)
				return
			}
			switch r.Method {
			case http.MethodGet:
				_ = json.NewEncoder(w).Encode(openEdits[editID][trackPath])
			case http.MethodPut:
				var tr playTrack
				if err := json.NewDecoder(r.Body).Decode(&tr); err != nil {
					t.Errorf("decode track: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				openEdits[editID][trackPath] = tr
				_ = json.NewEncoder(w).Encode(tr)
			default:
				t.Errorf("unexpected track method %s", r.Method)
				w.WriteHeader(http.StatusMethodNotAllowed)
			}
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer srv.Close()

	client := &googlePlayClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
		tokenFunc:  func(context.Context) (string, error) { return "test-access-token", nil },
	}
	priority := 3
	notes := []playReleaseNote{
		{Language: "en-US", Text: "Tested on internal."},
		{Language: "zh-CN", Text: "内部测试通过。"},
	}
	const bundle = "fake aab payload"
	if err := uploadGooglePlayBundle(t.Context(), client, apk.BundleIdentity{Package: testPlayApp, VersionCode: 19}, strings.NewReader(bundle), int64(len(bundle)), playPublishOptions{
		track:    "internal",
		name:     "1.2.3",
		priority: &priority,
	}, notes); err != nil {
		t.Fatalf("uploadGooglePlayBundle failed: %v", err)
	}
	if uploads != 1 || committed != 1 {
		t.Fatalf("after upload: uploads=%d committed=%d, want 1, 1", uploads, committed)
	}

	fraction := 0.1
	if err := publishPlayPromote(t.Context(), playPromoteOptions{
		from:     "internal",
		to:       "production",
		fraction: &fraction,
		client:   client,
	}, dir); err != nil {
		t.Fatalf("publishPlayPromote failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if uploads != 1 {
		t.Fatalf("promote triggered an upload: uploads=%d, want 1", uploads)
	}
	if committed != 2 || len(openEdits) != 0 {
		t.Fatalf("committed=%d openEdits=%d, want 2, 0", committed, len(openEdits))
	}
	prod := liveTracks["production"]
	if len(prod.Releases) != 2 {
		t.Fatalf("production releases = %+v, want 2 releases", prod.Releases)
	}
	if prod.Releases[0].Status != "completed" || len(prod.Releases[0].VersionCodes) != 1 || prod.Releases[0].VersionCodes[0] != "18" {
		t.Errorf("previous completed release altered: %+v", prod.Releases[0])
	}
	promoted := prod.Releases[1]
	if promoted.Status != "inProgress" || promoted.UserFraction == nil || *promoted.UserFraction != 0.1 {
		t.Errorf("promoted rollout = %+v, want inProgress at 0.1", promoted)
	}
	if len(promoted.VersionCodes) != 1 || promoted.VersionCodes[0] != "19" || promoted.Name != "1.2.3" {
		t.Errorf("promoted identity = %+v, want versionCode 19 name 1.2.3", promoted)
	}
	if promoted.InAppUpdatePriority == nil || *promoted.InAppUpdatePriority != 3 {
		t.Errorf("promoted priority = %v, want 3", promoted.InAppUpdatePriority)
	}
	if len(promoted.ReleaseNotes) != 2 || promoted.ReleaseNotes[0].Text != "Tested on internal." || promoted.ReleaseNotes[1].Language != "zh-CN" {
		t.Errorf("promoted notes = %+v, want copied source notes", promoted.ReleaseNotes)
	}
}

func TestPlayPromoteCommand(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	projectDir := t.TempDir()
	writeFiles(t, projectDir, map[string]string{
		"nsgo.yaml": "name: Example App\nid: " + testPlayApp + "\nversion: 1.2.3\n",
	})
	for _, tc := range []struct {
		args []string
		want string
		ok   bool
	}{
		{[]string{"promote"}, "-from is required", false},
		{[]string{"promote", "-from", "internal"}, "-to is required", false},
		{[]string{"promote", "-from", "internal", "-to", "internal"}, "must be different tracks", false},
		{[]string{"promote", "-from", "internal", "-to", "production", "-rollout", "1"}, "strictly between 0 and 1", false},
		{[]string{"promote", "-from", "internal", "-to", "production", "-rollout", "NaN"}, "strictly between 0 and 1", false},
		{[]string{"promote", "-from", "internal", "-to", "production", "-dry-run", projectDir}, "dry run: would promote " + testPlayApp, true},
	} {
		cmd := exec.CommandContext(t.Context(), exe, append([]string{"-test.run=^TestCLIProcess$", "--", "publish"}, tc.args...)...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(os.Environ(), "NSGO_CLI_PROCESS=1", googlePlayServiceAccountEnvVar+"=")
		out, err := cmd.CombinedOutput()
		if tc.ok {
			if err != nil || !strings.Contains(string(out), tc.want) {
				t.Errorf("publish %v exited with %v and %s, want success containing %q", tc.args, err, out, tc.want)
			}
			continue
		}
		if err == nil || !strings.Contains(string(out), tc.want) {
			t.Errorf("publish %v exited with %v and %s, want error containing %q", tc.args, err, out, tc.want)
		}
	}
}
