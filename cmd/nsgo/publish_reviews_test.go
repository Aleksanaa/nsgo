package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestReviewsAppStoreClient(t *testing.T, handler http.Handler) (*appStoreClient, *ecdsa.PublicKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &appStoreClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
		tokenFunc: func(context.Context) (string, error) {
			return signAppStoreJWT(priv, "KEY123", "ISSUER456", time.Now())
		},
	}, &priv.PublicKey
}

func newTestReviewsPlayClient(t *testing.T, handler http.Handler) *googlePlayClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return &googlePlayClient{
		baseURL:       srv.URL,
		uploadBaseURL: srv.URL,
		httpClient:    srv.Client(),
		tokenFunc: func(context.Context) (string, error) {
			return "play-test-token", nil
		},
	}
}

func writeReviewTestProject(t *testing.T, nsgoYAML string, extra map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{"nsgo.yaml": nsgoYAML}
	maps.Copy(files, extra)
	writeFiles(t, dir, files)
	return dir
}

func TestPublishReviewsListCurrentVersionBothStoresJSON(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", nil)

	var ascPub *ecdsa.PublicKey
	var ascCalls []string
	ascClient, pub := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verifyES256JWT(t, r.Header.Get("Authorization"), ascPub, "KEY123", "ISSUER456")
		ascCalls = append(ascCalls, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/apps":
			if got := r.URL.Query().Get("filter[bundleId]"); got != "dev.example.orbit" {
				t.Errorf("bundleId filter = %q, want dev.example.orbit", got)
			}
			io.WriteString(w, `{"data":[{"type":"apps","id":"app-42","attributes":{"bundleId":"dev.example.orbit"}}]}`)
		case "/v1/apps/app-42/appStoreVersions":
			if got := r.URL.Query().Get("filter[versionString]"); got != "1.4.0" {
				t.Errorf("versionString filter = %q, want 1.4.0", got)
			}
			io.WriteString(w, `{"data":[
				{"type":"appStoreVersions","id":"ver-ios-140","attributes":{"versionString":"1.4.0","platform":"IOS"}},
				{"type":"appStoreVersions","id":"ver-mac-140","attributes":{"versionString":"1.4.0","platform":"MAC_OS"}}
			]}`)
		case "/v1/appStoreVersions/ver-ios-140/customerReviews":
			q := r.URL.Query()
			if q.Get("filter[rating]") != "1,2" || q.Get("include") != "response" || q.Get("sort") != "-createdDate" {
				t.Errorf("unexpected iOS reviews query: %s", r.URL.RawQuery)
			}
			io.WriteString(w, `{
				"data":[{
					"type":"customerReviews",
					"id":"asc-r1",
					"attributes":{
						"rating":1,
						"title":"Crash on launch",
						"body":"Crashes immediately after update.",
						"reviewerNickname":"alex",
						"createdDate":"2026-12-08T10:00:00Z",
						"territory":"USA"
					},
					"relationships":{
						"response":{"data":{"type":"customerReviewResponses","id":"asc-resp-1"}}
					}
				}],
				"included":[{
					"type":"customerReviewResponses",
					"id":"asc-resp-1",
					"attributes":{
						"responseBody":"Fixed in 1.4.1.",
						"lastModifiedDate":"2026-12-08T11:30:00Z",
						"state":"PUBLISHED"
					}
				}]
			}`)
		case "/v1/appStoreVersions/ver-mac-140/customerReviews":
			io.WriteString(w, `{
				"data":[{
					"type":"customerReviews",
					"id":"asc-r2",
					"attributes":{
						"rating":2,
						"title":"Slow sync",
						"body":"Sync takes a while on macOS.",
						"reviewerNickname":"sam",
						"createdDate":"2026-12-07T08:00:00Z",
						"territory":"GBR"
					}
				}]
			}`)
		default:
			t.Errorf("unexpected App Store path: %s", r.URL.RequestURI())
			http.Error(w, "not found", http.StatusNotFound)
		}
	}))
	ascPub = pub

	var playCalls []string
	playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer play-test-token" {
			t.Errorf("Authorization = %q, want Bearer play-test-token", got)
		}
		playCalls = append(playCalls, r.Method+" "+r.URL.RequestURI())
		if r.URL.Path != "/androidpublisher/v3/applications/dev.example.orbit/reviews" {
			t.Errorf("unexpected Play path: %s", r.URL.Path)
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{
			"reviews":[
				{
					"reviewId":"gp-r1",
					"authorName":"Taylor",
					"comments":[
						{
							"userComment":{
								"text":"Freezes on Pixel 9",
								"lastModified":{"seconds":"1765200000","nanos":0},
								"starRating":2,
								"reviewerLanguage":"en",
								"device":"tokay",
								"androidOsVersion":35,
								"appVersionCode":10400,
								"appVersionName":"1.4.0"
							}
						},
						{
							"developerComment":{
								"text":"Thanks for reporting!",
								"lastModified":{"seconds":"1765203600","nanos":0}
							}
						}
					]
				},
				{
					"reviewId":"gp-old-version",
					"authorName":"Old",
					"comments":[{
						"userComment":{
							"text":"Old bug",
							"lastModified":{"seconds":"1765190000"},
							"starRating":1,
							"reviewerLanguage":"en",
							"appVersionCode":10300,
							"appVersionName":"1.3.0"
						}
					}]
				},
				{
					"reviewId":"gp-five-star",
					"authorName":"Happy",
					"comments":[{
						"userComment":{
							"text":"Love it!",
							"lastModified":{"seconds":"1765205000"},
							"starRating":5,
							"reviewerLanguage":"en",
							"appVersionCode":10400,
							"appVersionName":"1.4.0"
						}
					}]
				}
			]
		}`)
	}))

	var out bytes.Buffer
	err := runPublishReviews(t.Context(), []string{"-rating", "1,2", "-version", "current", "-json", dir}, publishReviewsEnv{
		appStoreClient:   ascClient,
		googlePlayClient: playClient,
		stdout:           &out,
	})
	if err != nil {
		t.Fatalf("runPublishReviews: %v", err)
	}

	var decoded storeReviewsOutput
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("decode JSON output: %v\nraw:\n%s", err, out.String())
	}
	if decoded.Version != "1.4.0" {
		t.Errorf("version = %q, want 1.4.0", decoded.Version)
	}
	if decoded.Count != 3 || len(decoded.Reviews) != 3 {
		t.Fatalf("got %d reviews (count=%d), want 3:\n%s", len(decoded.Reviews), decoded.Count, out.String())
	}
	// Sorted newest first: asc-r1 (2026-12-08) > asc-r2 (2026-12-07) > gp-r1 (2025-12-08).
	if decoded.Reviews[0].ID != "asc-r1" || decoded.Reviews[0].Store != "appstore" || decoded.Reviews[0].Platform != "IOS" {
		t.Errorf("reviews[0] = %+v, want asc-r1 IOS", decoded.Reviews[0])
	}
	if decoded.Reviews[0].Response == nil || decoded.Reviews[0].Response.ID != "asc-resp-1" || decoded.Reviews[0].Response.Body != "Fixed in 1.4.1." {
		t.Errorf("reviews[0].Response = %+v", decoded.Reviews[0].Response)
	}
	if decoded.Reviews[1].ID != "asc-r2" || decoded.Reviews[1].Platform != "MAC_OS" || decoded.Reviews[1].Territory != "GBR" {
		t.Errorf("reviews[1] = %+v, want asc-r2 MAC_OS GBR", decoded.Reviews[1])
	}
	gp := decoded.Reviews[2]
	if gp.ID != "gp-r1" || gp.Store != "play" || gp.Rating != 2 || gp.Version != "1.4.0" || gp.VersionCode != 10400 || gp.Device != "tokay" || gp.OSVersion != 35 {
		t.Errorf("reviews[2] = %+v", gp)
	}
	if gp.Response == nil || gp.Response.Body != "Thanks for reporting!" || gp.Response.LastModified == nil {
		t.Errorf("reviews[2].Response = %+v", gp.Response)
	}
	if len(ascCalls) != 4 {
		t.Errorf("asc calls = %d, want 4: %v", len(ascCalls), ascCalls)
	}
	if len(playCalls) != 1 {
		t.Errorf("play calls = %d, want 1: %v", len(playCalls), playCalls)
	}
}

func TestPublishReviewsPaginationAndEarlyStop(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", map[string]string{
		"store/listing.yaml": "version: 1\napp_store:\n  app_id: \"999\"\n",
	})

	t.Run("AppStore links.next pagination and early stop on -since", func(t *testing.T) {
		var page3Hit atomic.Bool
		var srvURL string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Query().Get("cursor") {
			case "":
				io.WriteString(w, `{
					"data":[{"type":"customerReviews","id":"r1","attributes":{"rating":1,"body":"p1","createdDate":"2026-12-08T10:00:00Z","territory":"USA"}}],
					"links":{"next":"`+srvURL+`/v1/apps/999/customerReviews?cursor=page2"}
				}`)
			case "page2":
				io.WriteString(w, `{
					"data":[
						{"type":"customerReviews","id":"r2","attributes":{"rating":2,"body":"p2-in","createdDate":"2026-12-05T00:00:00Z","territory":"USA"}},
						{"type":"customerReviews","id":"r3","attributes":{"rating":1,"body":"p2-old","createdDate":"2026-12-01T00:00:00Z","territory":"USA"}}
					],
					"links":{"next":"/v1/apps/999/customerReviews?cursor=page3"}
				}`)
			case "page3":
				page3Hit.Store(true)
				io.WriteString(w, `{"data":[]}`)
			}
		}))
		defer srv.Close()
		srvURL = srv.URL

		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"-store", "appstore", "-since", "2026-12-05", "-json", dir}, publishReviewsEnv{
			appStoreClient: &appStoreClient{baseURL: srv.URL, httpClient: srv.Client()},
			stdout:         &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if page3Hit.Load() {
			t.Fatal("expected early stop before page 3 once -since was crossed")
		}
		var res storeReviewsOutput
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Reviews) != 2 || res.Reviews[0].ID != "r1" || res.Reviews[1].ID != "r2" {
			t.Fatalf("unexpected reviews: %+v", res.Reviews)
		}
	})

	t.Run("GooglePlay tokenPagination", func(t *testing.T) {
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Query().Get("token") {
			case "":
				io.WriteString(w, `{
					"reviews":[{"reviewId":"gp-1","comments":[{"userComment":{"text":"first","starRating":1,"lastModified":{"seconds":"1765200000"}}}]}],
					"tokenPagination":{"nextPageToken":"tok-2"}
				}`)
			case "tok-2":
				io.WriteString(w, `{
					"reviews":[{"reviewId":"gp-2","comments":[{"userComment":{"text":"second","starRating":2,"lastModified":{"seconds":"1765100000"}}}]}]
				}`)
			default:
				t.Errorf("unexpected token %q", r.URL.Query().Get("token"))
			}
		}))
		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"-store", "play", "-json", dir}, publishReviewsEnv{
			googlePlayClient: playClient,
			stdout:           &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		var res storeReviewsOutput
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Reviews) != 2 || res.Reviews[0].ID != "gp-1" || res.Reviews[1].ID != "gp-2" {
			t.Fatalf("unexpected reviews: %+v", res.Reviews)
		}
	})

	t.Run("Reject cross-origin AppStore links.next", func(t *testing.T) {
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"data":[],"links":{"next":"https://evil.example/v1/apps/999/customerReviews?cursor=2"}}`)
		}))
		err := runPublishReviews(t.Context(), []string{"-store", "appstore", "-json", dir}, publishReviewsEnv{
			appStoreClient: ascClient,
			stdout:         io.Discard,
		})
		if err == nil || !strings.Contains(err.Error(), "differs from") {
			t.Fatalf("expected cross-origin pagination error, got %v", err)
		}
	})

	t.Run("Reject cyclic GooglePlay pagination token", func(t *testing.T) {
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"reviews":[],"tokenPagination":{"nextPageToken":"same-tok"}}`)
		}))
		err := runPublishReviews(t.Context(), []string{"-store", "play", "-json", dir}, publishReviewsEnv{
			googlePlayClient: playClient,
			stdout:           io.Discard,
		})
		if err == nil || !strings.Contains(err.Error(), "cyclic pagination") {
			t.Fatalf("expected cyclic pagination error, got %v", err)
		}
	})
}

func TestPublishReviewsFiltersAndSorting(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", map[string]string{
		"store/listing.yaml": "version: 1\napp_store:\n  app_id: \"999\"\n",
	})

	t.Run("Territory normalizes alpha-2 to alpha-3 and skips Play under -store all", func(t *testing.T) {
		var playHits atomic.Int32
		var gotTerritory, gotUnreplied string
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotTerritory = r.URL.Query().Get("filter[territory]")
			gotUnreplied = r.URL.Query().Get("exists[publishedResponse]")
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"data":[
				{"type":"customerReviews","id":"r-us","attributes":{"rating":1,"body":"us","createdDate":"2026-12-06T12:00:00Z","territory":"USA"}},
				{"type":"customerReviews","id":"r-replied","attributes":{"rating":1,"body":"has reply","createdDate":"2026-12-06T13:00:00Z","territory":"USA"},"relationships":{"response":{"data":{"type":"customerReviewResponses","id":"resp-1"}}}}
			]}`)
		}))
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			playHits.Add(1)
		}))

		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"-territory", "us,GBR", "-unreplied", "-until", "2026-12-06", "-json", dir}, publishReviewsEnv{
			appStoreClient:   ascClient,
			googlePlayClient: playClient,
			stdout:           &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if gotTerritory != "GBR,USA" {
			t.Errorf("filter[territory] = %q, want GBR,USA", gotTerritory)
		}
		if gotUnreplied != "false" {
			t.Errorf("exists[publishedResponse] = %q, want false", gotUnreplied)
		}
		if playHits.Load() != 0 {
			t.Errorf("expected Play not to be queried when only -territory is set, got %d requests", playHits.Load())
		}
		var res storeReviewsOutput
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Reviews) != 1 || res.Reviews[0].ID != "r-us" {
			t.Fatalf("unexpected reviews: %+v", res.Reviews)
		}
	})

	t.Run("Language prefix match, translate-to, sort and limit on Play", func(t *testing.T) {
		var gotTranslate string
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotTranslate = r.URL.Query().Get("translationLanguage")
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"reviews":[
				{"reviewId":"p1","comments":[{"userComment":{"text":"a","starRating":3,"reviewerLanguage":"en-US","lastModified":{"seconds":"1765200000"}}}]},
				{"reviewId":"p2","comments":[{"userComment":{"text":"b","starRating":1,"reviewerLanguage":"en","lastModified":{"seconds":"1765100000"}}}]},
				{"reviewId":"p3","comments":[{"userComment":{"text":"c","starRating":2,"reviewerLanguage":"zh_CN","lastModified":{"seconds":"1765300000"}}}]},
				{"reviewId":"p4","comments":[{"userComment":{"text":"d","starRating":1,"reviewerLanguage":"fr","lastModified":{"seconds":"1765300000"}}}]}
			]}`)
		}))

		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"-store", "play", "-rating", "1-3", "-language", "en,zh-cn", "-translate-to", "en", "-sort", "rating", "-limit", "2", "-json", dir}, publishReviewsEnv{
			googlePlayClient: playClient,
			stdout:           &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if gotTranslate != "en" {
			t.Errorf("translationLanguage = %q, want en", gotTranslate)
		}
		var res storeReviewsOutput
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Reviews) != 2 || res.Reviews[0].ID != "p2" || res.Reviews[1].ID != "p3" {
			t.Fatalf("unexpected sorted/limited reviews: %+v", res.Reviews)
		}
	})

	t.Run("Empty JSON result encodes reviews as [] not null", func(t *testing.T) {
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{}`)
		}))
		var out bytes.Buffer
		if err := runPublishReviews(t.Context(), []string{"-store", "play", "-json", dir}, publishReviewsEnv{
			googlePlayClient: playClient,
			stdout:           &out,
		}); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), `"reviews": []`) {
			t.Fatalf("expected non-null empty array in JSON output:\n%s", out.String())
		}
	})

	t.Run("Combined territory and language under -store all queries both stores", func(t *testing.T) {
		var ascPlatform, ascTerritory string
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/v1/apps/999/appStoreVersions":
				ascPlatform = r.URL.Query().Get("filter[platform]")
				io.WriteString(w, `{"data":[{"type":"appStoreVersions","id":"v-mac","attributes":{"versionString":"1.4.0","platform":"MAC_OS"}}]}`)
			case "/v1/appStoreVersions/v-mac/customerReviews":
				ascTerritory = r.URL.Query().Get("filter[territory]")
				io.WriteString(w, `{"data":[{"type":"customerReviews","id":"asc-mac-1","attributes":{"rating":2,"body":"mac","createdDate":"2026-12-07T00:00:00Z","territory":"USA"}}]}`)
			default:
				t.Errorf("unexpected ASC path %s", r.URL.Path)
			}
		}))
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"reviews":[
				{"reviewId":"gp-en","comments":[{"userComment":{"text":"en","starRating":1,"reviewerLanguage":"en-GB","appVersionName":"1.4.0","lastModified":{"seconds":"1796688000"}}}]},
				{"reviewId":"gp-de","comments":[{"userComment":{"text":"de","starRating":1,"reviewerLanguage":"de","appVersionName":"1.4.0","lastModified":{"seconds":"1796688000"}}}]}
			]}`)
		}))
		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"-store", "all", "-version", "1.4.0", "-platform", "macos", "-territory", "US", "-language", "en", "-json", dir}, publishReviewsEnv{
			appStoreClient:   ascClient,
			googlePlayClient: playClient,
			stdout:           &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if ascPlatform != "MAC_OS" || ascTerritory != "USA" {
			t.Fatalf("got platform=%q territory=%q, want MAC_OS USA", ascPlatform, ascTerritory)
		}
		var res storeReviewsOutput
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if len(res.Reviews) != 2 || res.Reviews[0].ID != "gp-en" || res.Reviews[1].ID != "asc-mac-1" {
			t.Fatalf("unexpected combined reviews: %+v", res.Reviews)
		}
	})
}

func TestPublishReviewsGet(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", nil)

	t.Run("AppStore", func(t *testing.T) {
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/customerReviews/rev-99" || r.URL.Query().Get("include") != "response" {
				t.Errorf("unexpected request: %s", r.URL.RequestURI())
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{
				"data":{
					"type":"customerReviews","id":"rev-99",
					"attributes":{"rating":4,"title":"Nice","body":"Works well","reviewerNickname":"kim","createdDate":"2026-12-08T01:00:00Z","territory":"JPN"},
					"relationships":{"response":{"data":{"type":"customerReviewResponses","id":"resp-99"}}}
				},
				"included":[{"type":"customerReviewResponses","id":"resp-99","attributes":{"responseBody":"Arigato!","state":"PUBLISHED"}}]
			}`)
		}))
		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"get", "-store", "appstore", "-id", "rev-99", "-json"}, publishReviewsEnv{
			appStoreClient: ascClient,
			stdout:         &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		var rev storeReview
		if err := json.Unmarshal(out.Bytes(), &rev); err != nil {
			t.Fatal(err)
		}
		if rev.ID != "rev-99" || rev.Territory != "JPN" || rev.Response == nil || rev.Response.ID != "resp-99" {
			t.Fatalf("unexpected review: %+v", rev)
		}
	})

	t.Run("GooglePlay", func(t *testing.T) {
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/androidpublisher/v3/applications/dev.example.orbit/reviews/gp-77" || r.URL.Query().Get("translationLanguage") != "en" {
				t.Errorf("unexpected request: %s", r.URL.RequestURI())
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"reviewId":"gp-77","authorName":"Pat","comments":[{"userComment":{"text":"Great","starRating":5,"reviewerLanguage":"ja","appVersionName":"1.4.0","lastModified":{"seconds":"1765200000"}}}]}`)
		}))
		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"get", "-store", "play", "-id", "gp-77", "-translate-to", "en", "-json", dir}, publishReviewsEnv{
			googlePlayClient: playClient,
			stdout:           &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		var rev storeReview
		if err := json.Unmarshal(out.Bytes(), &rev); err != nil {
			t.Fatal(err)
		}
		if rev.ID != "gp-77" || rev.Rating != 5 || rev.Language != "ja" {
			t.Fatalf("unexpected review: %+v", rev)
		}
	})
}

func TestPublishReviewsReplyAndUpdate(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", nil)

	t.Run("AppStore create or replace reply", func(t *testing.T) {
		var gotBody map[string]any
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v1/customerReviewResponses" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
				t.Fatal(err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{
				"data":{
					"type":"customerReviewResponses",
					"id":"resp-new-1",
					"attributes":{
						"responseBody":"We fixed the crash in 1.4.1!",
						"lastModifiedDate":"2026-12-08T14:00:00Z",
						"state":"PENDING_PUBLISH"
					}
				}
			}`)
		}))

		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"reply", "-store", "appstore", "-id", "rev-1", "-text", "We fixed the crash in 1.4.1!", "-json"}, publishReviewsEnv{
			appStoreClient: ascClient,
			stdout:         &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		data, _ := gotBody["data"].(map[string]any)
		attrs, _ := data["attributes"].(map[string]any)
		rels, _ := data["relationships"].(map[string]any)
		revRel, _ := rels["review"].(map[string]any)
		revData, _ := revRel["data"].(map[string]any)
		if data["type"] != "customerReviewResponses" || attrs["responseBody"] != "We fixed the crash in 1.4.1!" || revData["id"] != "rev-1" {
			t.Fatalf("unexpected request payload: %#v", gotBody)
		}
		var res storeReviewReplyResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Store != "appstore" || res.ResponseID != "resp-new-1" || res.State != "PENDING_PUBLISH" {
			t.Fatalf("unexpected reply result: %+v", res)
		}
	})

	t.Run("GooglePlay reply", func(t *testing.T) {
		var gotPayload map[string]string
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/androidpublisher/v3/applications/dev.example.orbit/reviews/gp-1:reply" {
				t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			}
			if err := json.NewDecoder(r.Body).Decode(&gotPayload); err != nil {
				t.Fatal(err)
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"result":{"replyText":"Thanks, fixed in 1.4.1!","lastEdited":{"seconds":"1765210000"}}}`)
		}))

		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"reply", "-store", "play", "-id", "gp-1", "-text", "Thanks, fixed in 1.4.1!", "-json", dir}, publishReviewsEnv{
			googlePlayClient: playClient,
			stdout:           &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if gotPayload["replyText"] != "Thanks, fixed in 1.4.1!" {
			t.Fatalf("unexpected Play reply payload: %#v", gotPayload)
		}
		var res storeReviewReplyResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if res.Store != "play" || res.ReviewID != "gp-1" || res.Body != "Thanks, fixed in 1.4.1!" || res.LastModified == nil {
			t.Fatalf("unexpected Play reply result: %+v", res)
		}
	})
}

func TestPublishReviewsReplyLengthLimitBeforeAnyRequest(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", nil)

	var ascHits, playHits atomic.Int32
	ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ascHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"type":"customerReviewResponses","id":"resp-ok","attributes":{"responseBody":"ok"}}}`)
	}))
	playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		playHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"result":{"replyText":"ok"}}`)
	}))

	// Over-long replies (using multi-byte Unicode runes so rune counting is verified).
	overASC := strings.Repeat("あ", appStoreReviewReplyMax+1)
	err := runPublishReviews(t.Context(), []string{"reply", "-store", "appstore", "-id", "rev-1", "-text", overASC}, publishReviewsEnv{
		appStoreClient: ascClient,
	})
	if err == nil || !strings.Contains(err.Error(), "5971 characters (max 5970)") {
		t.Fatalf("expected App Store length error, got %v", err)
	}
	if ascHits.Load() != 0 {
		t.Fatalf("expected 0 App Store requests on over-long reply, got %d", ascHits.Load())
	}

	overPlay := strings.Repeat("好", googlePlayReviewReplyMax+1)
	err = runPublishReviews(t.Context(), []string{"reply", "-store", "play", "-id", "gp-1", "-text", overPlay, dir}, publishReviewsEnv{
		googlePlayClient: playClient,
	})
	if err == nil || !strings.Contains(err.Error(), "351 characters (max 350)") {
		t.Fatalf("expected Google Play length error, got %v", err)
	}
	if playHits.Load() != 0 {
		t.Fatalf("expected 0 Google Play requests on over-long reply, got %d", playHits.Load())
	}

	// Empty reply fails before any request.
	err = runPublishReviews(t.Context(), []string{"reply", "-store", "play", "-id", "gp-1", "-text", "   ", dir}, publishReviewsEnv{
		googlePlayClient: playClient,
	})
	if err == nil || !strings.Contains(err.Error(), "must not be empty") {
		t.Fatalf("expected empty reply error, got %v", err)
	}
	if playHits.Load() != 0 {
		t.Fatalf("expected 0 Google Play requests on empty reply, got %d", playHits.Load())
	}

	// Over-long replies fail even with no credentials configured.
	t.Setenv("NSGO_APP_STORE_KEY", "")
	t.Setenv("NSGO_NOTARY_KEY", "")
	t.Setenv("NSGO_PLAY_SERVICE_ACCOUNT", "")
	err = runPublishReviews(t.Context(), []string{"reply", "-store", "appstore", "-id", "rev-1", "-text", overASC}, publishReviewsEnv{})
	if err == nil || !strings.Contains(err.Error(), "5971 characters (max 5970)") {
		t.Fatalf("expected App Store length error without credentials, got %v", err)
	}
	err = runPublishReviews(t.Context(), []string{"reply", "-store", "play", "-id", "gp-1", "-text", overPlay, dir}, publishReviewsEnv{})
	if err == nil || !strings.Contains(err.Error(), "351 characters (max 350)") {
		t.Fatalf("expected Google Play length error without credentials, got %v", err)
	}

	// Exact boundary (multi-byte runes at max) succeeds.
	exactASC := strings.Repeat("あ", appStoreReviewReplyMax)
	if err := runPublishReviews(t.Context(), []string{"reply", "-store", "appstore", "-id", "rev-1", "-text", exactASC}, publishReviewsEnv{
		appStoreClient: ascClient,
		stdout:         io.Discard,
	}); err != nil {
		t.Fatalf("exact 5970-rune App Store reply failed: %v", err)
	}
	exactPlay := strings.Repeat("好", googlePlayReviewReplyMax)
	if err := runPublishReviews(t.Context(), []string{"reply", "-store", "play", "-id", "gp-1", "-text", exactPlay, dir}, publishReviewsEnv{
		googlePlayClient: playClient,
		stdout:           io.Discard,
	}); err != nil {
		t.Fatalf("exact 350-rune Google Play reply failed: %v", err)
	}
	if ascHits.Load() != 1 || playHits.Load() != 1 {
		t.Fatalf("expected 1 request per store on valid boundary replies, got asc=%d play=%d", ascHits.Load(), playHits.Load())
	}
}

func TestPublishReviewsDryRun(t *testing.T) {
	dir := writeReviewTestProject(t, "name: Orbit\nid: dev.example.orbit\nversion: 1.4.0\n", nil)
	var hits atomic.Int32
	ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
	playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))

	var out bytes.Buffer
	if err := runPublishReviews(t.Context(), []string{"reply", "-store", "play", "-id", "gp-1", "-text", "Hello!", "-dry-run", "-json", dir}, publishReviewsEnv{
		googlePlayClient: playClient,
		stdout:           &out,
	}); err != nil {
		t.Fatal(err)
	}
	var replyRes storeReviewReplyResult
	if err := json.Unmarshal(out.Bytes(), &replyRes); err != nil {
		t.Fatal(err)
	}
	if !replyRes.DryRun || replyRes.Store != "play" || replyRes.ReviewID != "gp-1" {
		t.Fatalf("unexpected dry-run reply result: %+v", replyRes)
	}

	out.Reset()
	if err := runPublishReviews(t.Context(), []string{"delete-reply", "-response", "resp-1", "-dry-run", "-json"}, publishReviewsEnv{
		appStoreClient: ascClient,
		stdout:         &out,
	}); err != nil {
		t.Fatal(err)
	}
	var delRes storeReviewDeleteResult
	if err := json.Unmarshal(out.Bytes(), &delRes); err != nil {
		t.Fatal(err)
	}
	if !delRes.DryRun || delRes.Deleted || delRes.ResponseID != "resp-1" {
		t.Fatalf("unexpected dry-run delete result: %+v", delRes)
	}
	if hits.Load() != 0 {
		t.Fatalf("expected 0 HTTP requests during -dry-run, got %d", hits.Load())
	}
}

func TestPublishReviewsDeleteReply(t *testing.T) {
	t.Run("Delete directly by -response ID", func(t *testing.T) {
		var deletedPath string
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodDelete {
				t.Errorf("method = %s, want DELETE", r.Method)
			}
			deletedPath = r.URL.Path
			w.WriteHeader(http.StatusNoContent)
		}))
		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"delete-reply", "-response", "resp-123", "-json"}, publishReviewsEnv{
			appStoreClient: ascClient,
			stdout:         &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if deletedPath != "/v1/customerReviewResponses/resp-123" {
			t.Errorf("deleted path = %q", deletedPath)
		}
		var res storeReviewDeleteResult
		if err := json.Unmarshal(out.Bytes(), &res); err != nil {
			t.Fatal(err)
		}
		if !res.Deleted || res.ResponseID != "resp-123" {
			t.Fatalf("unexpected delete result: %+v", res)
		}
	})

	t.Run("Delete by -id resolves response first", func(t *testing.T) {
		var calls []string
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls = append(calls, r.Method+" "+r.URL.Path)
			switch r.Method {
			case http.MethodGet:
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, `{"data":{"type":"customerReviewResponses","id":"resp-from-review"}}`)
			case http.MethodDelete:
				w.WriteHeader(http.StatusNoContent)
			}
		}))
		var out bytes.Buffer
		err := runPublishReviews(t.Context(), []string{"delete-reply", "-id", "rev-55", "-json"}, publishReviewsEnv{
			appStoreClient: ascClient,
			stdout:         &out,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(calls) != 2 || calls[0] != "GET /v1/customerReviews/rev-55/response" || calls[1] != "DELETE /v1/customerReviewResponses/resp-from-review" {
			t.Fatalf("unexpected calls: %v", calls)
		}
	})

	t.Run("Delete by -id returns clear error when review has no response", func(t *testing.T) {
		ascClient, _ := newTestReviewsAppStoreClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"errors":[{"status":"404","code":"NOT_FOUND","title":"Not Found"}]}`)
		}))
		err := runPublishReviews(t.Context(), []string{"delete-reply", "-id", "rev-none"}, publishReviewsEnv{
			appStoreClient: ascClient,
		})
		if err == nil || !strings.Contains(err.Error(), "has no response to delete") {
			t.Fatalf("expected missing-response error, got %v", err)
		}
	})

	t.Run("Rejects Google Play before any request", func(t *testing.T) {
		var hits atomic.Int32
		playClient := newTestReviewsPlayClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) }))
		err := runPublishReviews(t.Context(), []string{"delete-reply", "-store", "play", "-id", "gp-1"}, publishReviewsEnv{
			googlePlayClient: playClient,
		})
		if err == nil || !strings.Contains(err.Error(), "only App Store Connect supports deleting review replies") {
			t.Fatalf("expected Play delete rejection, got %v", err)
		}
		if hits.Load() != 0 {
			t.Fatalf("expected 0 requests, got %d", hits.Load())
		}
	})
}

func TestPublishReviewsValidationAndTextOutput(t *testing.T) {
	emptyDir := t.TempDir()
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"invalid rating", []string{"-rating", "0"}, "invalid -rating"},
		{"invalid rating range", []string{"-rating", "4-2"}, "invalid -rating"},
		{"play with territory", []string{"-store", "play", "-territory", "US"}, "-territory is only supported for App Store Connect"},
		{"appstore with language", []string{"-store", "appstore", "-language", "en"}, "-language is only supported for Google Play"},
		{"invalid territory", []string{"-store", "appstore", "-territory", "XXXX"}, "invalid -territory"},
		{"invalid since", []string{"-since", "yesterday"}, "invalid -since"},
		{"since after until", []string{"-since", "2026-12-09", "-until", "2026-12-01"}, "-since must not be after -until"},
		{"invalid sort", []string{"-sort", "random"}, "unsupported -sort"},
		{"negative limit", []string{"-limit", "-1"}, "-limit must not be negative"},
		{"version current without project", []string{"-version", "current", emptyDir}, "-version current requires a version"},
		{"get missing store", []string{"get", "-id", "r1"}, "-store is required"},
		{"get store all", []string{"get", "-store", "all", "-id", "r1"}, "-store must select one store"},
		{"reply missing id", []string{"reply", "-store", "appstore", "-text", "hi"}, "-id is required"},
		{"delete missing ids", []string{"delete-reply"}, "provide -response or -id"},
		{"delete both ids", []string{"delete-reply", "-id", "r1", "-response", "resp1"}, "not both"},
		{"misplaced flag", []string{emptyDir, "-json"}, "flags go before the directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := runPublishReviews(t.Context(), tc.args, publishReviewsEnv{stdout: io.Discard})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("args %v: got %v, want substring %q", tc.args, err, tc.want)
			}
		})
	}

	// Verify human-readable text output includes key fields.
	var buf bytes.Buffer
	ts := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	writeStoreReviewText(&buf, storeReview{
		Store:     storeTargetAppStore,
		ID:        "rev-1",
		Rating:    1,
		Title:     "Crash",
		Body:      "Crashes on start",
		Author:    "alex",
		CreatedAt: ts,
		Version:   "1.4.0",
		Territory: "USA",
		Response:  &storeReviewResponse{ID: "resp-1", State: "PUBLISHED", Body: "Fixed!"},
	})
	text := buf.String()
	for _, sub := range []string{"[appstore]", "1/5", "2026-12-08", "v1.4.0", "USA", "id:rev-1", "Crash", "Crashes on start", "reply (id:resp-1, PUBLISHED): Fixed!"} {
		if !strings.Contains(text, sub) {
			t.Errorf("text output missing %q:\n%s", sub, text)
		}
	}
}
