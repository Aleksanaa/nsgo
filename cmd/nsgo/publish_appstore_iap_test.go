package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func makeTestPNG(t *testing.T, w, h int, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	c := color.RGBA{R: shade, G: shade, B: 200, A: 255}
	for y := 0; y < h; y += max(h/4, 1) {
		for x := 0; x < w; x += max(w/4, 1) {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeTestJPEG(t *testing.T, w, h int, shade uint8) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.SetRGBA(0, 0, color.RGBA{R: shade, G: 120, B: 180, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type fakeASCIAPServer struct {
	mu     sync.Mutex
	server *httptest.Server
	key    *ecdsa.PrivateKey
	keyID  string
	issuer string

	writeCount atomic.Int32
	totalReqs  atomic.Int32

	nextID int

	iaps                map[string]map[string]any // id -> resource
	iapLocs             map[string]map[string]any // locID -> resource (with parent iapID)
	iapPriceSchedules   map[string]map[string]any // iapID -> schedule record
	iapAvailabilities   map[string]map[string]any // iapID -> availability record
	iapScreenshots      map[string]map[string]any // iapID -> screenshot record
	iapOfferCodes       map[string]map[string]any // offerCodeID -> resource
	iapOfferCustomCodes map[string][]map[string]any
	iapSubmissions      map[string]string // iapID -> submissionID

	subGroups           map[string]map[string]any    // groupID -> resource
	subGroupLocs        map[string]map[string]any    // locID -> resource
	subs                map[string]map[string]any    // subID -> resource
	subLocs             map[string]map[string]any    // locID -> resource
	subPrices           map[string]map[string]string // subID -> territory -> pricePointID
	subAvailabilities   map[string]map[string]any
	subScreenshots      map[string]map[string]any
	subIntroOffers      map[string][]map[string]any
	subPromoOffers      map[string][]map[string]any
	subOfferCodes       map[string]map[string]any
	subOfferCustomCodes map[string][]map[string]any
	subSubmissions      map[string]string // subID -> submissionID

	uploadedBytes map[string][]byte // assetID -> raw bytes
	assetByID     map[string]struct {
		kind     string // "iap" or "sub"
		parentID string
	}
}

func newFakeASCIAPServer(t *testing.T) (*fakeASCIAPServer, *appStoreClient) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeASCIAPServer{
		key:                   key,
		keyID:                 "KEYIAP1234",
		issuer:                "issuer-iap-0001",
		iaps:                  map[string]map[string]any{},
		iapLocs:               map[string]map[string]any{},
		iapPriceSchedules:     map[string]map[string]any{},
		iapAvailabilities:     map[string]map[string]any{},
		iapScreenshots:        map[string]map[string]any{},
		iapOfferCodes:       map[string]map[string]any{},
		iapOfferCustomCodes: map[string][]map[string]any{},
		iapSubmissions:      map[string]string{},
		subGroups:           map[string]map[string]any{},
		subGroupLocs:        map[string]map[string]any{},
		subs:                map[string]map[string]any{},
		subLocs:             map[string]map[string]any{},
		subPrices:           map[string]map[string]string{},
		subAvailabilities:   map[string]map[string]any{},
		subScreenshots:      map[string]map[string]any{},
		subIntroOffers:      map[string][]map[string]any{},
		subPromoOffers:      map[string][]map[string]any{},
		subOfferCodes:       map[string]map[string]any{},
		subOfferCustomCodes: map[string][]map[string]any{},
		subSubmissions:      map[string]string{},
		uploadedBytes:         map[string][]byte{},
		assetByID: map[string]struct {
			kind     string
			parentID string
		}{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.handle(t, w, r)
	}))
	t.Cleanup(f.server.Close)

	client := &appStoreClient{
		baseURL:    f.server.URL,
		httpClient: f.server.Client(),
		tokenFunc: func(ctx context.Context) (string, error) {
			return signAppStoreJWT(key, f.keyID, f.issuer, time.Now())
		},
	}
	return f, client
}

func (f *fakeASCIAPServer) allocID(prefix string) string {
	f.nextID++
	return fmt.Sprintf("%s-%d", prefix, f.nextID)
}

func (f *fakeASCIAPServer) handle(t *testing.T, w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.totalReqs.Add(1)
	if r.Method != http.MethodGet {
		f.writeCount.Add(1)
	}

	// Pre-signed media upload target.
	if after, ok := strings.CutPrefix(r.URL.Path, "/upload/"); ok {
		assetID := after
		body, _ := io.ReadAll(r.Body)
		f.uploadedBytes[assetID] = append(f.uploadedBytes[assetID], body...)
		w.WriteHeader(http.StatusOK)
		return
	}

	verifyES256JWT(t, r.Header.Get("Authorization"), &f.key.PublicKey, f.keyID, f.issuer)
	w.Header().Set("Content-Type", "application/json")

	p := r.URL.Path
	q := r.URL.Query()

	switch {
	case r.Method == http.MethodGet && p == "/v1/apps":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "app-1", "type": "apps", "attributes": map[string]any{"bundleId": q.Get("filter[bundleId]"), "primaryLocale": "en-US"}}},
		})

	case r.Method == http.MethodGet && p == "/v1/territories":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "GBR", "type": "territories"},
				{"id": "JPN", "type": "territories"},
				{"id": "USA", "type": "territories"},
			},
		})

	case r.Method == http.MethodGet && p == "/v1/apps/app-1/appStoreVersions":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "appver-1", "type": "appStoreVersions", "attributes": map[string]any{"versionString": q.Get("filter[versionString]"), "platform": q.Get("filter[platform]")}},
			},
		})

	// --- IAPs ---
	case r.Method == http.MethodGet && p == "/v1/apps/app-1/inAppPurchasesV2":
		list := make([]map[string]any, 0, len(f.iaps))
		for _, item := range f.iaps {
			list = append(list, item)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v2/inAppPurchases":
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, has := body.Data.Attributes["contentHosting"]; has {
			t.Errorf("POST /v2/inAppPurchases must not send read-only contentHosting attribute")
		}
		if body.Data.Attributes["inAppPurchaseType"] == "CONSUMABLE" {
			if _, has := body.Data.Attributes["familySharable"]; has {
				t.Errorf("POST /v2/inAppPurchases must not send familySharable for CONSUMABLE product")
			}
		}
		id := f.allocID("iap")
		attrs := copyMap(body.Data.Attributes)
		attrs["state"] = "READY_TO_SUBMIT"
		res := map[string]any{"id": id, "type": "inAppPurchases", "attributes": attrs}
		f.iaps[id] = res
		_ = json.NewEncoder(w).Encode(map[string]any{"data": res})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.Count(p, "/") == 3:
		id := strings.TrimPrefix(p, "/v2/inAppPurchases/")
		res, ok := f.iaps[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": res})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.Count(p, "/") == 3:
		id := strings.TrimPrefix(p, "/v2/inAppPurchases/")
		res, ok := f.iaps[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		attrs := res["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": res})

	// IAP Localizations
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.HasSuffix(p, "/inAppPurchaseLocalizations"):
		iapID := trimBetween(p, "/v2/inAppPurchases/", "/inAppPurchaseLocalizations")
		var list []map[string]any
		for _, loc := range f.iapLocs {
			if loc["_parent"] == iapID {
				list = append(list, stripInternal(loc))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/inAppPurchaseLocalizations":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					IAP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchaseV2"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("iaploc")
		rec := map[string]any{
			"id":         id,
			"type":       "inAppPurchaseLocalizations",
			"attributes": copyMap(body.Data.Attributes),
			"_parent":    body.Data.Relationships.IAP.Data.ID,
		}
		f.iapLocs[id] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v1/inAppPurchaseLocalizations/"):
		id := strings.TrimPrefix(p, "/v1/inAppPurchaseLocalizations/")
		rec, ok := f.iapLocs[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		attrs := rec["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	// IAP Price Points & Schedules
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.HasSuffix(p, "/pricePoints"):
		terr := q.Get("filter[territory]")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": fakePricePoints("inAppPurchasePricePoints", terr)})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.HasSuffix(p, "/iapPriceSchedule"):
		iapID := trimBetween(p, "/v2/inAppPurchases/", "/iapPriceSchedule")
		sched, ok := f.iapPriceSchedules[iapID]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": sched["schedule"]})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/inAppPurchasePriceSchedules/") && strings.HasSuffix(p, "/manualPrices"):
		schedID := trimBetween(p, "/v1/inAppPurchasePriceSchedules/", "/manualPrices")
		for _, sched := range f.iapPriceSchedules {
			s := sched["schedule"].(map[string]any)
			if s["id"] == schedID {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data":     sched["manualPrices"],
					"included": sched["included"],
				})
				return
			}
		}
		w.WriteHeader(http.StatusNotFound)

	case r.Method == http.MethodPost && p == "/v1/inAppPurchasePriceSchedules":
		var body struct {
			Data struct {
				Relationships struct {
					IAP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchase"`
					BaseTerritory struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"baseTerritory"`
				} `json:"relationships"`
			} `json:"data"`
			Included []struct {
				ID            string         `json:"id"`
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					PP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchasePricePoint"`
				} `json:"relationships"`
			} `json:"included"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		iapID := body.Data.Relationships.IAP.Data.ID
		schedID := f.allocID("iapsched")
		manual := make([]map[string]any, 0, len(body.Included))
		inc := make([]map[string]any, 0, len(body.Included))
		for _, item := range body.Included {
			ppID := item.Relationships.PP.Data.ID
			terr := territoryFromFakePP(ppID)
			manual = append(manual, map[string]any{
				"id":         f.allocID("iapp"),
				"type":       "inAppPurchasePrices",
				"attributes": copyMap(item.Attributes),
				"relationships": map[string]any{
					"inAppPurchasePricePoint": map[string]any{"data": map[string]string{"type": "inAppPurchasePricePoints", "id": ppID}},
					"territory":               map[string]any{"data": map[string]string{"type": "territories", "id": terr}},
				},
			})
			inc = append(inc, map[string]any{
				"id":   ppID,
				"type": "inAppPurchasePricePoints",
				"relationships": map[string]any{
					"territory": map[string]any{"data": map[string]string{"type": "territories", "id": terr}},
				},
			})
		}
		schedObj := map[string]any{
			"id":   schedID,
			"type": "inAppPurchasePriceSchedules",
			"relationships": map[string]any{
				"baseTerritory": map[string]any{"data": map[string]string{"type": "territories", "id": body.Data.Relationships.BaseTerritory.Data.ID}},
			},
		}
		f.iapPriceSchedules[iapID] = map[string]any{
			"schedule":     schedObj,
			"manualPrices": manual,
			"included":     inc,
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": schedObj})

	// IAP Availability
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.HasSuffix(p, "/inAppPurchaseAvailability"):
		iapID := trimBetween(p, "/v2/inAppPurchases/", "/inAppPurchaseAvailability")
		av, ok := f.iapAvailabilities[iapID]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": av})

	case r.Method == http.MethodPost && p == "/v1/inAppPurchaseAvailabilities":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					IAP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchase"`
					Terrs struct {
						Data []map[string]string `json:"data"`
					} `json:"availableTerritories"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("iapavail")
		rec := map[string]any{
			"id":         id,
			"type":       "inAppPurchaseAvailabilities",
			"attributes": copyMap(body.Data.Attributes),
			"relationships": map[string]any{
				"availableTerritories": map[string]any{"data": body.Data.Relationships.Terrs.Data},
			},
		}
		f.iapAvailabilities[body.Data.Relationships.IAP.Data.ID] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rec})

	// IAP Review Screenshots
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.HasSuffix(p, "/appStoreReviewScreenshot"):
		iapID := trimBetween(p, "/v2/inAppPurchases/", "/appStoreReviewScreenshot")
		sc, ok := f.iapScreenshots[iapID]
		if !ok {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": nil})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": sc})

	case r.Method == http.MethodPost && p == "/v1/inAppPurchaseAppStoreReviewScreenshots":
		var body struct {
			Data struct {
				Attributes struct {
					FileName string `json:"fileName"`
					FileSize int64  `json:"fileSize"`
				} `json:"attributes"`
				Relationships struct {
					IAP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchaseV2"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("iapsc")
		iapID := body.Data.Relationships.IAP.Data.ID
		f.assetByID[id] = struct{ kind, parentID string }{"iap", iapID}
		f.iapScreenshots[iapID] = map[string]any{
			"id":   id,
			"type": "inAppPurchaseAppStoreReviewScreenshots",
			"attributes": map[string]any{
				"fileName": body.Data.Attributes.FileName,
				"fileSize": body.Data.Attributes.FileSize,
			},
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": id,
				"attributes": map[string]any{
					"uploadOperations": []map[string]any{{
						"method": http.MethodPut,
						"url":    f.server.URL + "/upload/" + id,
						"offset": 0,
						"length": body.Data.Attributes.FileSize,
					}},
				},
			},
		})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v1/inAppPurchaseAppStoreReviewScreenshots/"):
		id := strings.TrimPrefix(p, "/v1/inAppPurchaseAppStoreReviewScreenshots/")
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		meta := f.assetByID[id]
		sc := f.iapScreenshots[meta.parentID]
		attrs := sc["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": sc})

	case r.Method == http.MethodDelete && strings.HasPrefix(p, "/v1/inAppPurchaseAppStoreReviewScreenshots/"):
		id := strings.TrimPrefix(p, "/v1/inAppPurchaseAppStoreReviewScreenshots/")
		meta := f.assetByID[id]
		delete(f.iapScreenshots, meta.parentID)
		w.WriteHeader(http.StatusNoContent)

	// IAP Offer Codes
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v2/inAppPurchases/") && strings.HasSuffix(p, "/offerCodes"):
		iapID := trimBetween(p, "/v2/inAppPurchases/", "/offerCodes")
		var list []map[string]any
		for _, oc := range f.iapOfferCodes {
			if oc["_parent"] == iapID {
				list = append(list, stripInternal(oc))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/inAppPurchaseOfferCodes":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					IAP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchase"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("iapoc")
		attrs := copyMap(body.Data.Attributes)
		attrs["active"] = true
		rec := map[string]any{"id": id, "type": "inAppPurchaseOfferCodes", "attributes": attrs, "_parent": body.Data.Relationships.IAP.Data.ID}
		f.iapOfferCodes[id] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/inAppPurchaseOfferCodes/") && strings.HasSuffix(p, "/customCodes"):
		ocID := trimBetween(p, "/v1/inAppPurchaseOfferCodes/", "/customCodes")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": f.iapOfferCustomCodes[ocID]})

	case r.Method == http.MethodPost && p == "/v1/inAppPurchaseOfferCodeCustomCodes":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					OC struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"offerCode"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("iapcc")
		ocID := body.Data.Relationships.OC.Data.ID
		rec := map[string]any{"id": id, "type": "inAppPurchaseOfferCodeCustomCodes", "attributes": copyMap(body.Data.Attributes)}
		f.iapOfferCustomCodes[ocID] = append(f.iapOfferCustomCodes[ocID], rec)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rec})

	// IAP Submissions
	case r.Method == http.MethodPost && p == "/v1/inAppPurchaseSubmissions":
		var body struct {
			Data struct {
				Type          string `json:"type"`
				Relationships struct {
					IAP struct {
						Data struct {
							Type string `json:"type"`
							ID   string `json:"id"`
						} `json:"data"`
					} `json:"inAppPurchaseV2"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		iapID := body.Data.Relationships.IAP.Data.ID
		if iapID == "" {
			t.Errorf("POST /v1/inAppPurchaseSubmissions missing inAppPurchaseV2 relationship")
		}
		subID := f.allocID("iapsub")
		f.iapSubmissions[iapID] = subID
		if rec, ok := f.iaps[iapID]; ok {
			rec["attributes"].(map[string]any)["state"] = "WAITING_FOR_REVIEW"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": subID, "type": "inAppPurchaseSubmissions"}})

	// --- Subscription Groups ---
	case r.Method == http.MethodGet && p == "/v1/apps/app-1/subscriptionGroups":
		list := make([]map[string]any, 0, len(f.subGroups))
		for _, g := range f.subGroups {
			list = append(list, g)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/subscriptionGroups":
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("subgrp")
		res := map[string]any{"id": id, "type": "subscriptionGroups", "attributes": copyMap(body.Data.Attributes)}
		f.subGroups[id] = res
		_ = json.NewEncoder(w).Encode(map[string]any{"data": res})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptionGroups/") && strings.HasSuffix(p, "/subscriptionGroupLocalizations"):
		grpID := trimBetween(p, "/v1/subscriptionGroups/", "/subscriptionGroupLocalizations")
		var list []map[string]any
		for _, loc := range f.subGroupLocs {
			if loc["_parent"] == grpID {
				list = append(list, stripInternal(loc))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/subscriptionGroupLocalizations":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					Group struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscriptionGroup"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("subgrploc")
		rec := map[string]any{"id": id, "type": "subscriptionGroupLocalizations", "attributes": copyMap(body.Data.Attributes), "_parent": body.Data.Relationships.Group.Data.ID}
		f.subGroupLocs[id] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v1/subscriptionGroupLocalizations/"):
		id := strings.TrimPrefix(p, "/v1/subscriptionGroupLocalizations/")
		rec := f.subGroupLocs[id]
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		attrs := rec["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	// --- Subscriptions ---
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptionGroups/") && strings.HasSuffix(p, "/subscriptions"):
		grpID := trimBetween(p, "/v1/subscriptionGroups/", "/subscriptions")
		var list []map[string]any
		for _, s := range f.subs {
			if s["_parent"] == grpID {
				list = append(list, stripInternal(s))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/subscriptions":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					Group struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"group"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("sub")
		attrs := copyMap(body.Data.Attributes)
		attrs["state"] = "READY_TO_SUBMIT"
		rec := map[string]any{"id": id, "type": "subscriptions", "attributes": attrs, "_parent": body.Data.Relationships.Group.Data.ID}
		f.subs[id] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.Count(p, "/") == 3:
		id := strings.TrimPrefix(p, "/v1/subscriptions/")
		rec, ok := f.subs[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v1/subscriptions/") && strings.Count(p, "/") == 3:
		id := strings.TrimPrefix(p, "/v1/subscriptions/")
		rec, ok := f.subs[id]
		if !ok {
			http.NotFound(w, r)
			return
		}
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
			Included []struct {
				Type          string `json:"type"`
				Relationships struct {
					Sub any `json:"subscription"`
					PP  struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscriptionPricePoint"`
					Territory struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"territory"`
				} `json:"relationships"`
			} `json:"included"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		attrs := rec["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		if len(body.Included) > 0 {
			if f.subPrices[id] == nil {
				f.subPrices[id] = map[string]string{}
			}
			for _, inc := range body.Included {
				if inc.Type == "subscriptionPrices" {
					if inc.Relationships.Sub != nil {
						t.Errorf("inline subscriptionPrices in PATCH /v1/subscriptions must not include relationships.subscription")
					}
					f.subPrices[id][inc.Relationships.Territory.Data.ID] = inc.Relationships.PP.Data.ID
				}
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	// Subscription Localizations
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/subscriptionLocalizations"):
		subID := trimBetween(p, "/v1/subscriptions/", "/subscriptionLocalizations")
		var list []map[string]any
		for _, loc := range f.subLocs {
			if loc["_parent"] == subID {
				list = append(list, stripInternal(loc))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/subscriptionLocalizations":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					Sub struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscription"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("subloc")
		rec := map[string]any{"id": id, "type": "subscriptionLocalizations", "attributes": copyMap(body.Data.Attributes), "_parent": body.Data.Relationships.Sub.Data.ID}
		f.subLocs[id] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v1/subscriptionLocalizations/"):
		id := strings.TrimPrefix(p, "/v1/subscriptionLocalizations/")
		rec := f.subLocs[id]
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		attrs := rec["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	// Subscription Price Points, Equalizations, Prices
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/pricePoints"):
		terr := q.Get("filter[territory]")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": fakePricePoints("subscriptionPricePoints", terr)})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptionPricePoints/") && strings.HasSuffix(p, "/equalizations"):
		// Return equalized GBR and JPN price points for USA base point.
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{
					"id":            "subpp-GBR-4.99",
					"type":          "subscriptionPricePoints",
					"attributes":    map[string]any{"customerPrice": "4.99"},
					"relationships": map[string]any{"territory": map[string]any{"data": map[string]string{"type": "territories", "id": "GBR"}}},
				},
				{
					"id":            "subpp-JPN-800",
					"type":          "subscriptionPricePoints",
					"attributes":    map[string]any{"customerPrice": "800"},
					"relationships": map[string]any{"territory": map[string]any{"data": map[string]string{"type": "territories", "id": "JPN"}}},
				},
			},
		})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/prices"):
		subID := trimBetween(p, "/v1/subscriptions/", "/prices")
		prices := f.subPrices[subID]
		data := make([]map[string]any, 0, len(prices))
		for terr, ppID := range prices {
			data = append(data, map[string]any{
				"id":   "sp-" + subID + "-" + terr,
				"type": "subscriptionPrices",
				"relationships": map[string]any{
					"territory":              map[string]any{"data": map[string]string{"type": "territories", "id": terr}},
					"subscriptionPricePoint": map[string]any{"data": map[string]string{"type": "subscriptionPricePoints", "id": ppID}},
				},
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data})

	case r.Method == http.MethodPost && p == "/v1/subscriptionPrices":
		var body struct {
			Data struct {
				Relationships struct {
					Sub struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscription"`
					Terr struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"territory"`
					PP struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscriptionPricePoint"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		subID := body.Data.Relationships.Sub.Data.ID
		if f.subPrices[subID] == nil {
			f.subPrices[subID] = map[string]string{}
		}
		f.subPrices[subID][body.Data.Relationships.Terr.Data.ID] = body.Data.Relationships.PP.Data.ID
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": f.allocID("subprice"), "type": "subscriptionPrices"}})

	// Subscription Availability
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/subscriptionAvailability"):
		subID := trimBetween(p, "/v1/subscriptions/", "/subscriptionAvailability")
		av, ok := f.subAvailabilities[subID]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": av})

	case r.Method == http.MethodPost && p == "/v1/subscriptionAvailabilities":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					Sub struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscription"`
					Terrs struct {
						Data []map[string]string `json:"data"`
					} `json:"availableTerritories"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("subavail")
		rec := map[string]any{
			"id":         id,
			"type":       "subscriptionAvailabilities",
			"attributes": copyMap(body.Data.Attributes),
			"relationships": map[string]any{
				"availableTerritories": map[string]any{"data": body.Data.Relationships.Terrs.Data},
			},
		}
		f.subAvailabilities[body.Data.Relationships.Sub.Data.ID] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rec})

	// Subscription Review Screenshots
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/appStoreReviewScreenshot"):
		subID := trimBetween(p, "/v1/subscriptions/", "/appStoreReviewScreenshot")
		sc, ok := f.subScreenshots[subID]
		if !ok {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": nil})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": sc})

	case r.Method == http.MethodPost && p == "/v1/subscriptionAppStoreReviewScreenshots":
		var body struct {
			Data struct {
				Attributes struct {
					FileName string `json:"fileName"`
					FileSize int64  `json:"fileSize"`
				} `json:"attributes"`
				Relationships struct {
					Sub struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscription"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("subsc")
		subID := body.Data.Relationships.Sub.Data.ID
		f.assetByID[id] = struct{ kind, parentID string }{"sub", subID}
		f.subScreenshots[subID] = map[string]any{
			"id":   id,
			"type": "subscriptionAppStoreReviewScreenshots",
			"attributes": map[string]any{
				"fileName": body.Data.Attributes.FileName,
				"fileSize": body.Data.Attributes.FileSize,
			},
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": id,
				"attributes": map[string]any{
					"uploadOperations": []map[string]any{{
						"method": http.MethodPut,
						"url":    f.server.URL + "/upload/" + id,
						"offset": 0,
						"length": body.Data.Attributes.FileSize,
					}},
				},
			},
		})

	case r.Method == http.MethodPatch && strings.HasPrefix(p, "/v1/subscriptionAppStoreReviewScreenshots/"):
		id := strings.TrimPrefix(p, "/v1/subscriptionAppStoreReviewScreenshots/")
		var body struct {
			Data struct {
				Attributes map[string]any `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		meta := f.assetByID[id]
		sc := f.subScreenshots[meta.parentID]
		attrs := sc["attributes"].(map[string]any)
		maps.Copy(attrs, body.Data.Attributes)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": sc})

	case r.Method == http.MethodDelete && strings.HasPrefix(p, "/v1/subscriptionAppStoreReviewScreenshots/"):
		id := strings.TrimPrefix(p, "/v1/subscriptionAppStoreReviewScreenshots/")
		meta := f.assetByID[id]
		delete(f.subScreenshots, meta.parentID)
		w.WriteHeader(http.StatusNoContent)

	// Subscription Intro / Promo Offers / Offer Codes
	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/introductoryOffers"):
		subID := trimBetween(p, "/v1/subscriptions/", "/introductoryOffers")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": f.subIntroOffers[subID]})

	case r.Method == http.MethodPost && p == "/v1/subscriptionIntroductoryOffers":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships map[string]any `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		subRel := body.Data.Relationships["subscription"].(map[string]any)["data"].(map[string]any)
		subID := subRel["id"].(string)
		rec := map[string]any{
			"id":            f.allocID("intro"),
			"type":          "subscriptionIntroductoryOffers",
			"attributes":    copyMap(body.Data.Attributes),
			"relationships": body.Data.Relationships,
		}
		f.subIntroOffers[subID] = append(f.subIntroOffers[subID], rec)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rec})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/promotionalOffers"):
		subID := trimBetween(p, "/v1/subscriptions/", "/promotionalOffers")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": f.subPromoOffers[subID]})

	case r.Method == http.MethodPost && p == "/v1/subscriptionPromotionalOffers":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships map[string]any `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		subRel := body.Data.Relationships["subscription"].(map[string]any)["data"].(map[string]any)
		subID := subRel["id"].(string)
		rec := map[string]any{
			"id":            f.allocID("promo"),
			"type":          "subscriptionPromotionalOffers",
			"attributes":    copyMap(body.Data.Attributes),
			"relationships": body.Data.Relationships,
		}
		f.subPromoOffers[subID] = append(f.subPromoOffers[subID], rec)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rec})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptions/") && strings.HasSuffix(p, "/offerCodes"):
		subID := trimBetween(p, "/v1/subscriptions/", "/offerCodes")
		var list []map[string]any
		for _, oc := range f.subOfferCodes {
			if oc["_parent"] == subID {
				list = append(list, stripInternal(oc))
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": list})

	case r.Method == http.MethodPost && p == "/v1/subscriptionOfferCodes":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					Sub struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"subscription"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("suboc")
		attrs := copyMap(body.Data.Attributes)
		attrs["active"] = true
		rec := map[string]any{"id": id, "type": "subscriptionOfferCodes", "attributes": attrs, "_parent": body.Data.Relationships.Sub.Data.ID}
		f.subOfferCodes[id] = rec
		_ = json.NewEncoder(w).Encode(map[string]any{"data": stripInternal(rec)})

	case r.Method == http.MethodGet && strings.HasPrefix(p, "/v1/subscriptionOfferCodes/") && strings.HasSuffix(p, "/customCodes"):
		ocID := trimBetween(p, "/v1/subscriptionOfferCodes/", "/customCodes")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": f.subOfferCustomCodes[ocID]})

	case r.Method == http.MethodPost && p == "/v1/subscriptionOfferCodeCustomCodes":
		var body struct {
			Data struct {
				Attributes    map[string]any `json:"attributes"`
				Relationships struct {
					OC struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"offerCode"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		id := f.allocID("subcc")
		ocID := body.Data.Relationships.OC.Data.ID
		rec := map[string]any{"id": id, "type": "subscriptionOfferCodeCustomCodes", "attributes": copyMap(body.Data.Attributes)}
		f.subOfferCustomCodes[ocID] = append(f.subOfferCustomCodes[ocID], rec)
		_ = json.NewEncoder(w).Encode(map[string]any{"data": rec})

	// Subscription Submissions
	case r.Method == http.MethodPost && p == "/v1/subscriptionSubmissions":
		var body struct {
			Data struct {
				Type          string `json:"type"`
				Relationships struct {
					Sub struct {
						Data struct {
							Type string `json:"type"`
							ID   string `json:"id"`
						} `json:"data"`
					} `json:"subscription"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		subID := body.Data.Relationships.Sub.Data.ID
		if subID == "" {
			t.Errorf("POST /v1/subscriptionSubmissions missing subscription relationship")
		}
		submissionID := f.allocID("subsub")
		f.subSubmissions[subID] = submissionID
		if rec, ok := f.subs[subID]; ok {
			rec["attributes"].(map[string]any)["state"] = "WAITING_FOR_REVIEW"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": submissionID, "type": "subscriptionSubmissions"}})

	default:
		t.Errorf("unexpected App Store Connect request: %s %s?%s", r.Method, p, r.URL.RawQuery)
		http.NotFound(w, r)
	}
}

func fakePricePoints(resType, terr string) []map[string]any {
	prefix := "iappp"
	if resType == "subscriptionPricePoints" {
		prefix = "subpp"
	}
	prices := []string{"0.99", "1.99", "2.99", "4.99", "9.99", "160", "700", "800"}
	out := make([]map[string]any, 0, len(prices))
	for _, pr := range prices {
		out = append(out, map[string]any{
			"id":         fmt.Sprintf("%s-%s-%s", prefix, terr, pr),
			"type":       resType,
			"attributes": map[string]any{"customerPrice": pr},
			"relationships": map[string]any{
				"territory": map[string]any{"data": map[string]string{"type": "territories", "id": terr}},
			},
		})
	}
	return out
}

func territoryFromFakePP(ppID string) string {
	parts := strings.Split(ppID, "-")
	if len(parts) >= 2 {
		return parts[1]
	}
	return "USA"
}

func trimBetween(s, prefix, suffix string) string {
	s = strings.TrimPrefix(s, prefix)
	return strings.TrimSuffix(s, suffix)
}

func copyMap(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	maps.Copy(out, m)
	return out
}

func stripInternal(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		if !strings.HasPrefix(k, "_") {
			out[k] = v
		}
	}
	return out
}

func writeValidProductsFixture(t *testing.T, root string) {
	t.Helper()
	writeFiles(t, root, map[string]string{
		"nsgo.yaml": `name: Orbit Notes
id: dev.example.orbit
version: 1.4.0
apple:
  purchases: true
store:
  dir: store
`,
		"app.go": `package main

import "github.com/nsgo-dev/nsgo/core"

const monthlyProductID = "dev.example.orbit.pro_monthly"

func loadCatalog(cx *core.Scope) {
	cx.Products([]string{
		"dev.example.orbit.coins100",
		"dev.example.orbit.pro_unlock",
		monthlyProductID,
	}, nil)
}
`,
		"store/products.yaml": `version: 1
default_locale: en-US
base_territory: USA
app_store:
  platform: ios
google_play:
  package_name: dev.example.orbit
products:
  - id: dev.example.orbit.coins100
    type: consumable
    reference_name: 100 Coins Pack
    review_note: Purchase coins from the shop tab.
    review_screenshot: review/coins.png
    price:
      territory: USA
      amount: "0.99"
      overrides:
        JPN: "160"
    availability:
      available_in_new_territories: true
      territories: [USA, JPN, GBR]
    localizations:
      en-US:
        name: 100 Coins
        description: Spend coins on themes and hints.
    offer_codes:
      - name: Launch Coins
        customer_eligibilities: [NON_SPENDER]
        price: "0.99"
        custom_codes:
          - code: COINS100
            number_of_codes: 500
  - id: dev.example.orbit.pro_unlock
    type: non_consumable
    reference_name: Orbit Pro Unlock
    family_sharable: true
    review_note: Unlocks all themes permanently.
    review_screenshot: review/unlock.png
    price:
      amount: "9.99"
    localizations:
      en-US:
        display_name: Orbit Pro Unlock
        description: Permanently unlock all themes and exports.
subscription_groups:
  - reference_name: Orbit Pro
    localizations:
      en-US:
        name: Orbit Pro
        custom_app_name: Orbit Notes
    subscriptions:
      - id: dev.example.orbit.pro_monthly
        reference_name: Orbit Pro Monthly
        period: 1m
        group_level: 1
        family_sharable: true
        review_note: Monthly cloud sync subscription.
        review_screenshot: review/pro-monthly.jpg
        price:
          territory: USA
          amount: "4.99"
          overrides:
            JPN: "700"
        availability:
          available_in_new_territories: true
          territories: [ALL]
        localizations:
          en-US:
            name: Orbit Pro Monthly
            description: Unlimited cloud sync and markdown exports.
        introductory_offers:
          - mode: free_trial
            duration: 1w
            number_of_periods: 1
        promotional_offers:
          - name: Win Back Monthly
            offer_code: WINBACK20
            mode: pay_as_you_go
            duration: 1m
            number_of_periods: 3
            price: "1.99"
        offer_codes:
          - name: Friends Monthly
            customer_eligibilities: [NEW, EXPIRED]
            offer_eligibility: STACK_WITH_INTRO_OFFERS
            duration: 1m
            offer_mode: pay_up_front
            number_of_periods: 1
            price: "2.99"
            custom_codes:
              - code: FRIENDS2026
                number_of_codes: 1000
`,
		"store/zh-Hans/products.yaml": `version: 1
products:
  dev.example.orbit.coins100:
    name: 100 金币
    description: 用于购买主题与提示。
  dev.example.orbit.pro_unlock:
    name: 永久解锁专业版
    description: 永久解锁全部主题与导出功能。
  dev.example.orbit.pro_monthly:
    name: 专业版月度订阅
    description: 无限云同步与 Markdown 导出。
subscription_groups:
  Orbit Pro:
    name: 轨道专业版
    custom_app_name: 轨道笔记
`,
	})

	media := map[string][]byte{
		"store/review/coins.png":       makeTestPNG(t, 640, 920, 40),
		"store/review/unlock.png":      makeTestPNG(t, 1290, 2796, 80),
		"store/review/pro-monthly.jpg": makeTestJPEG(t, 1280, 800, 120),
	}
	for relPath, content := range media {
		full := filepath.Join(root, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPublishAppStoreProductsIdempotentEndToEnd(t *testing.T) {
	root := t.TempDir()
	writeValidProductsFixture(t, root)
	fake, client := newFakeASCIAPServer(t)

	// Run 1: creates consumable, non-consumable, subscription group + monthly subscription,
	// two localizations, prices (with equalization + override), review screenshots,
	// introductory/promotional offers, offer codes, and attaches all new products to the version's review submission.
	err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: client,
	}, root)
	if err != nil {
		t.Fatalf("first publish run failed: %v", err)
	}
	if fake.writeCount.Load() == 0 {
		t.Fatal("expected write requests on first publish run")
	}

	// Verify created IAPs, localizations, prices, availability, review screenshots and offer codes.
	if len(fake.iaps) != 2 {
		t.Fatalf("created IAPs = %d, want 2", len(fake.iaps))
	}
	typesSeen := map[string]string{}
	for id, res := range fake.iaps {
		attrs := res["attributes"].(map[string]any)
		pid := attrs["productId"].(string)
		typesSeen[pid] = attrs["inAppPurchaseType"].(string)
		// Check 2 localizations per IAP.
		locCount := 0
		for _, loc := range fake.iapLocs {
			if loc["_parent"] == id {
				locCount++
			}
		}
		if locCount != 2 {
			t.Errorf("IAP %s localizations = %d, want 2", pid, locCount)
		}
		if _, ok := fake.iapPriceSchedules[id]; !ok {
			t.Errorf("IAP %s missing price schedule", pid)
		}
		sc, ok := fake.iapScreenshots[id]
		if !ok {
			t.Errorf("IAP %s missing review screenshot", pid)
		} else {
			scAttrs := sc["attributes"].(map[string]any)
			if uploaded, _ := scAttrs["uploaded"].(bool); !uploaded {
				t.Errorf("IAP %s review screenshot not committed", pid)
			}
			assetID := sc["id"].(string)
			sum := md5.Sum(fake.uploadedBytes[assetID])
			if got := scAttrs["sourceFileChecksum"]; got != hex.EncodeToString(sum[:]) {
				t.Errorf("IAP %s screenshot checksum = %v, want %s", pid, got, hex.EncodeToString(sum[:]))
			}
		}
	}
	if typesSeen["dev.example.orbit.coins100"] != "CONSUMABLE" || typesSeen["dev.example.orbit.pro_unlock"] != "NON_CONSUMABLE" {
		t.Fatalf("unexpected IAP types: %+v", typesSeen)
	}

	// Verify subscription group, localizations, monthly subscription, equalized + overridden prices, intro/promo/offer codes.
	if len(fake.subGroups) != 1 || len(fake.subGroupLocs) != 2 {
		t.Fatalf("subGroups=%d subGroupLocs=%d, want 1 and 2", len(fake.subGroups), len(fake.subGroupLocs))
	}
	if len(fake.subs) != 1 {
		t.Fatalf("subs=%d, want 1", len(fake.subs))
	}
	var subID string
	for id, s := range fake.subs {
		subID = id
		attrs := s["attributes"].(map[string]any)
		if attrs["productId"] != "dev.example.orbit.pro_monthly" || attrs["subscriptionPeriod"] != "ONE_MONTH" {
			t.Fatalf("unexpected subscription attributes: %+v", attrs)
		}
	}
	if len(fake.subLocs) != 2 {
		t.Fatalf("subLocs=%d, want 2", len(fake.subLocs))
	}
	// Pricing: USA base (4.99), GBR equalized (4.99), JPN overridden (700 instead of equalized 800).
	if got := fake.subPrices[subID]; got["USA"] != "subpp-USA-4.99" || got["GBR"] != "subpp-GBR-4.99" || got["JPN"] != "subpp-JPN-700" {
		t.Fatalf("unexpected subscription prices: %+v", got)
	}
	if len(fake.subIntroOffers[subID]) != 1 {
		t.Fatalf("introductory offers = %d, want 1", len(fake.subIntroOffers[subID]))
	}
	if len(fake.subPromoOffers[subID]) != 1 {
		t.Fatalf("promotional offers = %d, want 1", len(fake.subPromoOffers[subID]))
	}
	if len(fake.subOfferCodes) != 1 {
		t.Fatalf("subscription offer codes = %d, want 1", len(fake.subOfferCodes))
	}
	if _, ok := fake.subScreenshots[subID]; !ok {
		t.Fatal("subscription missing review screenshot")
	}

	// Verify IAPs and subscription were submitted through real ASC submission endpoints.
	if len(fake.iapSubmissions) != 2 {
		t.Fatalf("inAppPurchaseSubmissions = %d, want 2", len(fake.iapSubmissions))
	}
	if len(fake.subSubmissions) != 1 {
		t.Fatalf("subscriptionSubmissions = %d, want 1", len(fake.subSubmissions))
	}

	// Run 2: second run MUST change nothing (zero POST/PATCH/PUT/DELETE requests).
	fake.writeCount.Store(0)
	err = publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: client,
	}, root)
	if err != nil {
		t.Fatalf("second publish run failed: %v", err)
	}
	if got := fake.writeCount.Load(); got != 0 {
		t.Fatalf("second publish run sent %d write request(s), want 0 (must be idempotent)", got)
	}

	// Run 3: edit a localization and test -dry-run sends zero write requests, then live updates only what changed.
	zhFile := filepath.Join(root, "store", "zh-Hans", "products.yaml")
	zhRaw, err := os.ReadFile(zhFile)
	if err != nil {
		t.Fatal(err)
	}
	updatedZH := strings.Replace(string(zhRaw), "100 金币", "100 枚金币", 1)
	if err := os.WriteFile(zhFile, []byte(updatedZH), 0o644); err != nil {
		t.Fatal(err)
	}

	fake.writeCount.Store(0)
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		dryRun:         true,
		appStoreClient: client,
	}, root); err != nil {
		t.Fatalf("dry-run update failed: %v", err)
	}
	if got := fake.writeCount.Load(); got != 0 {
		t.Fatalf("-dry-run sent %d write request(s), want 0", got)
	}

	fake.writeCount.Store(0)
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: client,
	}, root); err != nil {
		t.Fatalf("live update failed: %v", err)
	}
	if got := fake.writeCount.Load(); got != 1 {
		t.Fatalf("live update sent %d write request(s), want exactly 1 (single localization PATCH)", got)
	}
}

func TestPublishAppStoreProductsValidationBeforeAnyRequest(t *testing.T) {
	var hit atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hit.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	client := &appStoreClient{baseURL: srv.URL, httpClient: srv.Client()}

	cases := []struct {
		name    string
		mutate  func(t *testing.T, root string)
		wantErr string
	}{
		{
			name: "missing review screenshot on product",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), "review_screenshot: review/coins.png", "", 1)), 0o644)
			},
			wantErr: "review_screenshot is required",
		},
		{
			name: "missing primary locale localization on product",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				old := `    localizations:
      en-US:
        name: 100 Coins
        description: Spend coins on themes and hints.`
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), old, "", 1)), 0o644)
			},
			wantErr: `missing localization for app primary locale "en-US"`,
		},
		{
			name: "missing primary locale localization on subscription",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				old := `        localizations:
          en-US:
            name: Orbit Pro Monthly
            description: Unlimited cloud sync and markdown exports.`
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), old, "", 1)), 0o644)
			},
			wantErr: `missing localization for app primary locale "en-US"`,
		},
		{
			name: "invalid screenshot dimensions",
			mutate: func(t *testing.T, root string) {
				_ = os.WriteFile(filepath.Join(root, "store", "review", "coins.png"), makeTestPNG(t, 100, 100, 10), 0o644)
			},
			wantErr: "unsupported dimensions 100x100",
		},
		{
			name: "mismatched image format and extension",
			mutate: func(t *testing.T, root string) {
				_ = os.WriteFile(filepath.Join(root, "store", "review", "pro-monthly.jpg"), makeTestPNG(t, 1280, 800, 10), 0o644)
			},
			wantErr: `mismatched extension ".jpg"`,
		},
		{
			name: "display name exceeds 30 characters",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), "        name: 100 Coins", "        name: "+strings.Repeat("A", 31), 1)), 0o644)
			},
			wantErr: "31 characters (max 30)",
		},
		{
			name: "description exceeds 55 characters",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), "        description: Spend coins on themes and hints.", "        description: "+strings.Repeat("B", 56), 1)), 0o644)
			},
			wantErr: "56 characters (max 55)",
		},
		{
			name: "unknown product ID in per-locale products.yaml",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "zh-Hans", "products.yaml")
				b, _ := os.ReadFile(p)
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), "products:\n", "products:\n  dev.example.orbit.ghost:\n    name: Ghost\n    description: Missing product.\n", 1)), 0o644)
			},
			wantErr: `unknown product ID "dev.example.orbit.ghost"`,
		},
		{
			name: "conflicting localization between products.yaml and locale file",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				old := `      en-US:
        name: 100 Coins
        description: Spend coins on themes and hints.`
				rep := old + `
      zh-Hans:
        name: 100 金币 (不同)
        description: 用于购买主题与提示。`
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), old, rep, 1)), 0o644)
			},
			wantErr: `conflicts with`,
		},
		{
			name: "free_trial intro offer with price",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), "number_of_periods: 1\n        promotional_offers:", "number_of_periods: 1\n            price: \"0.99\"\n        promotional_offers:", 1)), 0o644)
			},
			wantErr: "free_trial offer must not specify price",
		},
		{
			name: "app Go code references undeclared product ID",
			mutate: func(t *testing.T, root string) {
				_ = os.WriteFile(filepath.Join(root, "app.go"), []byte(`package main
import "github.com/nsgo-dev/nsgo/core"
func buy(cx *core.Scope) {
	cx.Purchase("dev.example.orbit.does_not_exist", core.PurchaseOptions{}, nil)
}
`), 0o644)
			},
			wantErr: `app requests product ID "dev.example.orbit.does_not_exist"`,
		},
		{
			name: "review screenshot escapes store directory",
			mutate: func(t *testing.T, root string) {
				p := filepath.Join(root, "store", "products.yaml")
				b, _ := os.ReadFile(p)
				_ = os.WriteFile(p, []byte(strings.Replace(string(b), "review_screenshot: review/coins.png", "review_screenshot: ../escape.png", 1)), 0o644)
			},
			wantErr: "escapes the listings directory",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hit.Store(0)
			root := t.TempDir()
			writeValidProductsFixture(t, root)
			tc.mutate(t, root)

			err := publishWithContext(t.Context(), publishOptions{
				store:          "appstore",
				appStoreClient: client,
			}, root)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want substring %q", err, tc.wantErr)
			}
			if got := hit.Load(); got != 0 {
				t.Fatalf("sent %d HTTP request(s) after validation failure, want 0", got)
			}
		})
	}
}

func TestPublishAppStoreProductsOfflineDryRun(t *testing.T) {
	root := t.TempDir()
	writeValidProductsFixture(t, root)
	for _, env := range append(appStoreKeyEnv[:], notaryKeyEnv[:]...) {
		t.Setenv(env, "")
	}
	if err := publishWithContext(t.Context(), publishOptions{
		products: "store/products.yaml",
		dryRun:   true,
	}, root); err != nil {
		t.Fatalf("offline -dry-run failed: %v", err)
	}
}

func TestPublishAppStoreProductsStoreKitExport(t *testing.T) {
	root := t.TempDir()
	writeValidProductsFixture(t, root)
	for _, env := range append(appStoreKeyEnv[:], notaryKeyEnv[:]...) {
		t.Setenv(env, "")
	}
	outPath := filepath.Join(root, "dist", "Orbit.storekit")

	if err := publishWithContext(t.Context(), publishOptions{
		products: "store/products.yaml",
		storeKit: outPath,
	}, root); err != nil {
		t.Fatalf("-storekit export failed: %v", err)
	}
	first, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(first, &doc); err != nil {
		t.Fatalf("invalid .storekit JSON: %v", err)
	}
	ver := doc["version"].(map[string]any)
	if ver["major"] != float64(3) || ver["minor"] != float64(0) {
		t.Fatalf("unexpected storekit version: %+v", ver)
	}
	products := doc["products"].([]any)
	if len(products) != 2 {
		t.Fatalf("storekit products = %d, want 2", len(products))
	}
	groups := doc["subscriptionGroups"].([]any)
	if len(groups) != 1 {
		t.Fatalf("storekit subscriptionGroups = %d, want 1", len(groups))
	}
	grp := groups[0].(map[string]any)
	subs := grp["subscriptions"].([]any)
	if len(subs) != 1 {
		t.Fatalf("storekit subscriptions = %d, want 1", len(subs))
	}
	sub := subs[0].(map[string]any)
	if sub["recurringSubscriptionPeriod"] != "P1M" {
		t.Fatalf("recurringSubscriptionPeriod = %v, want P1M", sub["recurringSubscriptionPeriod"])
	}
	intro := sub["introductoryOffer"].(map[string]any)
	if intro["paymentMode"] != "free" || intro["subscriptionPeriod"] != "P1W" {
		t.Fatalf("unexpected introductoryOffer: %+v", intro)
	}

	// Second run produces byte-identical StoreKit configuration.
	if err := publishWithContext(t.Context(), publishOptions{
		products: "store/products.yaml",
		storeKit: outPath,
	}, root); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("StoreKit configuration export is not deterministic")
	}
}
