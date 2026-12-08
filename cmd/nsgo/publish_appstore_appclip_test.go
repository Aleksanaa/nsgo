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
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func encodeSolidPNG(t *testing.T, w, h int, c color.RGBA, transparentPixel bool) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Fill row 0 and copy it to all rows so 1800x1200 generation stays fast.
	row := make([]byte, w*4)
	for x := range w {
		off := x * 4
		row[off] = c.R
		row[off+1] = c.G
		row[off+2] = c.B
		row[off+3] = c.A
	}
	for y := range h {
		copy(img.Pix[y*img.Stride:y*img.Stride+w*4], row)
	}
	if transparentPixel {
		img.SetNRGBA(0, 0, color.NRGBA{R: c.R, G: c.G, B: c.B, A: 128})
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func encodePalettedTransparentPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	pal := color.Palette{
		color.NRGBA{R: 10, G: 20, B: 30, A: 255},
		color.NRGBA{R: 40, G: 50, B: 60, A: 128},
	}
	img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	img.SetColorIndex(0, 0, 1)
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		t.Fatalf("encode paletted png: %v", err)
	}
	return buf.Bytes()
}

func encodeSolidJPEG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	row := make([]byte, w*4)
	for x := range w {
		off := x * 4
		row[off] = c.R
		row[off+1] = c.G
		row[off+2] = c.B
		row[off+3] = 255
	}
	for y := range h {
		copy(img.Pix[y*img.Stride:y*img.Stride+w*4], row)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 75}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func writeBinaryFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeValidAppClipListings(t *testing.T, root string) (enHeaderBytes, zhHeaderBytes []byte) {
	t.Helper()
	writeFiles(t, root, map[string]string{
		"nsgo.yaml": `name: Cafe Order
id: dev.example.cafe
version: 2.0.0
app_clip:
  main: ./clip
  domains: [cafe.example.com]
store:
  dir: store
`,
		"store/listing.yaml": `version: 1
default_locale: en-US
app_store:
  platform: ios
  app_clip:
    action: open
`,
		"store/en-US/listing.yaml": `version: 1
title: Cafe Order
subtitle: Coffee ahead
description: Order coffee without waiting in line.
support_url: https://cafe.example.com/support
app_store:
  app_clip:
    subtitle: Order coffee in seconds
    header_image: clip/header.png
`,
		"store/zh-Hans/listing.yaml": `version: 1
title: 咖啡点单
subtitle: 提前下单
description: 免排队提前点咖啡。
support_url: https://cafe.example.com/zh/support
app_store:
  app_clip:
    subtitle: 秒速点单免排队
    header_image: clip/header.jpg
`,
	})
	enHeaderBytes = encodeSolidPNG(t, 1800, 1200, color.RGBA{R: 30, G: 90, B: 140, A: 255}, false)
	zhHeaderBytes = encodeSolidJPEG(t, 1800, 1200, color.RGBA{R: 160, G: 60, B: 40, A: 255})
	writeBinaryFile(t, filepath.Join(root, "store/en-US/clip/header.png"), enHeaderBytes)
	writeBinaryFile(t, filepath.Join(root, "store/zh-Hans/clip/header.jpg"), zhHeaderBytes)
	return enHeaderBytes, zhHeaderBytes
}

type fakeAppClipASCServer struct {
	t      *testing.T
	server *httptest.Server
	ecKey  *ecdsa.PrivateKey
	keyID  string
	issuer string

	mu sync.Mutex

	notFoundOnEmpty bool
	noAppClips      bool

	clipBundleFilter string
	defaultExp       *fakeDefaultExp
	defaultLocs      map[string]*fakeDefaultExpLoc // locID -> loc
	headerImages     map[string]*fakeHeaderImg     // imgID -> img
	advImages        map[string]*fakeHeaderImg     // imgID -> img
	advExps          map[string]*fakeAdvExp        // expID -> exp
	uploadedBytes    map[string][]byte
	clipMutations    []string
	nextID           int
}

type fakeDefaultExp struct {
	ID        string
	AppClipID string
	VersionID string
	Action    string
}

type fakeDefaultExpLoc struct {
	ID       string
	ExpID    string
	Locale   string
	Subtitle string
}

type fakeHeaderImg struct {
	ID       string
	LocID    string
	FileName string
	FileSize int64
	MD5      string
	Uploaded bool
}

type fakeAdvExp struct {
	ID               string
	AppClipID        string
	Link             string
	Status           string
	Action           string
	DefaultLanguage  string
	IsPoweredBy      bool
	BusinessCategory string
	Place            json.RawMessage
	HeaderImageID    string
	Localizations    []appClipAdvancedExperienceLocalization
}

func newFakeAppClipASCServer(t *testing.T) *fakeAppClipASCServer {
	t.Helper()
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeAppClipASCServer{
		t:             t,
		ecKey:         ecKey,
		keyID:         "CLIPKEY123",
		issuer:        "issuer-clip-0001",
		defaultLocs:   map[string]*fakeDefaultExpLoc{},
		headerImages:  map[string]*fakeHeaderImg{},
		advImages:     map[string]*fakeHeaderImg{},
		advExps:       map[string]*fakeAdvExp{},
		uploadedBytes: map[string][]byte{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAppClipASCServer) client() *appStoreClient {
	return &appStoreClient{
		baseURL:    f.server.URL,
		httpClient: f.server.Client(),
		tokenFunc: func(context.Context) (string, error) {
			return signAppStoreJWT(f.ecKey, f.keyID, f.issuer, time.Now())
		},
	}
}

func (f *fakeAppClipASCServer) resetClipMutations() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clipMutations = nil
}

func (f *fakeAppClipASCServer) recordClipMutation(r *http.Request) {
	f.clipMutations = append(f.clipMutations, r.Method+" "+r.URL.Path)
}

func (f *fakeAppClipASCServer) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if strings.HasPrefix(r.URL.Path, "/upload/") {
		f.recordClipMutation(r)
		data, _ := io.ReadAll(r.Body)
		assetID := strings.TrimPrefix(r.URL.Path, "/upload/")
		f.uploadedBytes[assetID] = append(f.uploadedBytes[assetID], data...)
		w.WriteHeader(http.StatusOK)
		return
	}

	verifyES256JWT(f.t, r.Header.Get("Authorization"), &f.ecKey.PublicKey, f.keyID, f.issuer)
	w.Header().Set("Content-Type", "application/json")

	switch {
	// Standard app/version/listing endpoints
	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "app-1", "type": "apps"}},
		})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appInfos":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "info-1", "type": "appInfos", "attributes": map[string]any{"appStoreState": "PREPARE_FOR_SUBMISSION"}}},
		})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/appInfos/info-1/appInfoLocalizations":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appInfoLocalizations":
		f.nextID++
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "infoloc-" + strconv.Itoa(f.nextID), "type": "appInfoLocalizations"}})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appStoreVersions":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"id": "ver-1", "type": "appStoreVersions"}},
		})
	case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-1/appStoreVersionLocalizations":
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appStoreVersionLocalizations":
		f.nextID++
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "verloc-" + strconv.Itoa(f.nextID), "type": "appStoreVersionLocalizations"}})

	// App Clips lookup
	case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appClips":
		f.clipBundleFilter = r.URL.Query().Get("filter[bundleId]")
		if f.noAppClips {
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{
				{"id": "clip-1", "type": "appClips", "attributes": map[string]any{"bundleId": "dev.example.cafe.Clip"}},
			},
		})

	// Version -> Default Experience
	case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-1/appClipDefaultExperience":
		if f.defaultExp == nil {
			if f.notFoundOnEmpty {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"status": "404", "title": "Not Found"}}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": nil})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":         f.defaultExp.ID,
				"type":       "appClipDefaultExperiences",
				"attributes": map[string]any{"action": f.defaultExp.Action},
			},
		})

	// Create Default Experience
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appClipDefaultExperiences":
		f.recordClipMutation(r)
		var body struct {
			Data struct {
				Attributes struct {
					Action string `json:"action"`
				} `json:"attributes"`
				Relationships struct {
					AppClip struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"appClip"`
					ReleaseWithAppStoreVersion struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"releaseWithAppStoreVersion"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.nextID++
		id := "exp-" + strconv.Itoa(f.nextID)
		f.defaultExp = &fakeDefaultExp{
			ID:        id,
			AppClipID: body.Data.Relationships.AppClip.Data.ID,
			VersionID: body.Data.Relationships.ReleaseWithAppStoreVersion.Data.ID,
			Action:    body.Data.Attributes.Action,
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":         id,
				"type":       "appClipDefaultExperiences",
				"attributes": map[string]any{"action": f.defaultExp.Action},
			},
		})

	// Update Default Experience
	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appClipDefaultExperiences/"):
		f.recordClipMutation(r)
		var body struct {
			Data struct {
				Attributes struct {
					Action string `json:"action"`
				} `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if f.defaultExp != nil {
			f.defaultExp.Action = body.Data.Attributes.Action
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":         filepath.Base(r.URL.Path),
				"type":       "appClipDefaultExperiences",
				"attributes": map[string]any{"action": body.Data.Attributes.Action},
			},
		})

	// List Default Experience Localizations
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appClipDefaultExperienceLocalizations"):
		items := make([]map[string]any, 0, len(f.defaultLocs))
		for _, loc := range f.defaultLocs {
			items = append(items, map[string]any{
				"id":   loc.ID,
				"type": "appClipDefaultExperienceLocalizations",
				"attributes": map[string]any{
					"locale":   loc.Locale,
					"subtitle": loc.Subtitle,
				},
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": items})

	// Create Default Experience Localization
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appClipDefaultExperienceLocalizations":
		f.recordClipMutation(r)
		var body struct {
			Data struct {
				Attributes struct {
					Locale   string `json:"locale"`
					Subtitle string `json:"subtitle"`
				} `json:"attributes"`
				Relationships struct {
					AppClipDefaultExperience struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"appClipDefaultExperience"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.nextID++
		id := "cliploc-" + body.Data.Attributes.Locale
		f.defaultLocs[id] = &fakeDefaultExpLoc{
			ID:       id,
			ExpID:    body.Data.Relationships.AppClipDefaultExperience.Data.ID,
			Locale:   body.Data.Attributes.Locale,
			Subtitle: body.Data.Attributes.Subtitle,
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   id,
				"type": "appClipDefaultExperienceLocalizations",
				"attributes": map[string]any{
					"locale":   body.Data.Attributes.Locale,
					"subtitle": body.Data.Attributes.Subtitle,
				},
			},
		})

	// Update Default Experience Localization
	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appClipDefaultExperienceLocalizations/"):
		f.recordClipMutation(r)
		id := filepath.Base(r.URL.Path)
		var body struct {
			Data struct {
				Attributes struct {
					Subtitle string `json:"subtitle"`
				} `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if loc, ok := f.defaultLocs[id]; ok {
			loc.Subtitle = body.Data.Attributes.Subtitle
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id, "type": "appClipDefaultExperienceLocalizations"}})

	// Get Localization Header Image
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appClipHeaderImage"):
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
		locID := parts[2]
		var found *fakeHeaderImg
		for _, img := range f.headerImages {
			if img.LocID == locID {
				found = img
				break
			}
		}
		if found == nil {
			if f.notFoundOnEmpty {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]any{{"status": "404", "title": "Not Found"}}})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": nil})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   found.ID,
				"type": "appClipHeaderImages",
				"attributes": map[string]any{
					"fileName":           found.FileName,
					"fileSize":           found.FileSize,
					"sourceFileChecksum": found.MD5,
					"assetDeliveryState": map[string]any{"state": "COMPLETE"},
				},
			},
		})

	// Reserve Header Image
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appClipHeaderImages":
		f.recordClipMutation(r)
		var body struct {
			Data struct {
				Attributes struct {
					FileName string `json:"fileName"`
					FileSize int64  `json:"fileSize"`
				} `json:"attributes"`
				Relationships struct {
					AppClipDefaultExperienceLocalization struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"appClipDefaultExperienceLocalization"`
				} `json:"relationships"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.nextID++
		id := "hdr-" + strconv.Itoa(f.nextID)
		f.headerImages[id] = &fakeHeaderImg{
			ID:       id,
			LocID:    body.Data.Relationships.AppClipDefaultExperienceLocalization.Data.ID,
			FileName: body.Data.Attributes.FileName,
			FileSize: body.Data.Attributes.FileSize,
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   id,
				"type": "appClipHeaderImages",
				"attributes": map[string]any{
					"uploadOperations": []map[string]any{
						{
							"method": "PUT",
							"url":    f.server.URL + "/upload/" + id,
							"offset": 0,
							"length": body.Data.Attributes.FileSize,
						},
					},
				},
			},
		})

	// Commit Header Image
	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appClipHeaderImages/"):
		f.recordClipMutation(r)
		id := filepath.Base(r.URL.Path)
		var body struct {
			Data struct {
				Attributes struct {
					Uploaded           bool   `json:"uploaded"`
					SourceFileChecksum string `json:"sourceFileChecksum"`
				} `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if img, ok := f.headerImages[id]; ok {
			img.Uploaded = body.Data.Attributes.Uploaded
			img.MD5 = body.Data.Attributes.SourceFileChecksum
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id, "type": "appClipHeaderImages"}})

	// Delete Header Image
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/appClipHeaderImages/"):
		f.recordClipMutation(r)
		id := filepath.Base(r.URL.Path)
		delete(f.headerImages, id)
		w.WriteHeader(http.StatusNoContent)

	// Advanced Experience Image Reserve / Commit
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appClipAdvancedExperienceImages":
		f.recordClipMutation(r)
		var body struct {
			Data struct {
				Attributes struct {
					FileName string `json:"fileName"`
					FileSize int64  `json:"fileSize"`
				} `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.nextID++
		id := "advimg-" + strconv.Itoa(f.nextID)
		f.advImages[id] = &fakeHeaderImg{
			ID:       id,
			FileName: body.Data.Attributes.FileName,
			FileSize: body.Data.Attributes.FileSize,
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":   id,
				"type": "appClipAdvancedExperienceImages",
				"attributes": map[string]any{
					"uploadOperations": []map[string]any{
						{
							"method": "PUT",
							"url":    f.server.URL + "/upload/" + id,
							"offset": 0,
							"length": body.Data.Attributes.FileSize,
						},
					},
				},
			},
		})

	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appClipAdvancedExperienceImages/"):
		f.recordClipMutation(r)
		id := filepath.Base(r.URL.Path)
		var body struct {
			Data struct {
				Attributes struct {
					Uploaded           bool   `json:"uploaded"`
					SourceFileChecksum string `json:"sourceFileChecksum"`
				} `json:"attributes"`
			} `json:"data"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if img, ok := f.advImages[id]; ok {
			img.Uploaded = body.Data.Attributes.Uploaded
			img.MD5 = body.Data.Attributes.SourceFileChecksum
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id, "type": "appClipAdvancedExperienceImages"}})

	// List Advanced Experiences
	case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/appClipAdvancedExperiences"):
		data := make([]map[string]any, 0, len(f.advExps))
		included := make([]map[string]any, 0)
		for _, exp := range f.advExps {
			locRefs := make([]map[string]string, 0, len(exp.Localizations))
			for i, l := range exp.Localizations {
				locID := exp.ID + "-loc-" + strconv.Itoa(i)
				locRefs = append(locRefs, map[string]string{"type": "appClipAdvancedExperienceLocalizations", "id": locID})
				included = append(included, map[string]any{
					"type": "appClipAdvancedExperienceLocalizations",
					"id":   locID,
					"attributes": map[string]any{
						"language": l.Language,
						"title":    l.Title,
						"subtitle": l.Subtitle,
					},
				})
			}
			if img, ok := f.advImages[exp.HeaderImageID]; ok {
				included = append(included, map[string]any{
					"type": "appClipAdvancedExperienceImages",
					"id":   img.ID,
					"attributes": map[string]any{
						"sourceFileChecksum": img.MD5,
						"assetDeliveryState": map[string]any{"state": "COMPLETE"},
					},
				})
			}
			attrs := map[string]any{
				"link":             exp.Link,
				"status":           exp.Status,
				"action":           exp.Action,
				"defaultLanguage":  exp.DefaultLanguage,
				"isPoweredBy":      exp.IsPoweredBy,
				"businessCategory": exp.BusinessCategory,
			}
			if len(exp.Place) > 0 {
				attrs["place"] = exp.Place
			}
			data = append(data, map[string]any{
				"id":         exp.ID,
				"type":       "appClipAdvancedExperiences",
				"attributes": attrs,
				"relationships": map[string]any{
					"headerImage":   map[string]any{"data": map[string]string{"type": "appClipAdvancedExperienceImages", "id": exp.HeaderImageID}},
					"localizations": map[string]any{"data": locRefs},
				},
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": data, "included": included})

	// Create Advanced Experience
	case r.Method == http.MethodPost && r.URL.Path == "/v1/appClipAdvancedExperiences":
		f.recordClipMutation(r)
		var body struct {
			Data struct {
				Attributes struct {
					Link             string          `json:"link"`
					Action           string          `json:"action"`
					DefaultLanguage  string          `json:"defaultLanguage"`
					IsPoweredBy      bool            `json:"isPoweredBy"`
					BusinessCategory string          `json:"businessCategory"`
					Place            json.RawMessage `json:"place"`
				} `json:"attributes"`
				Relationships struct {
					AppClip struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"appClip"`
					HeaderImage struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"headerImage"`
				} `json:"relationships"`
			} `json:"data"`
			Included []struct {
				Attributes appClipAdvancedExperienceLocalization `json:"attributes"`
			} `json:"included"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.nextID++
		id := "adv-" + strconv.Itoa(f.nextID)
		locs := make([]appClipAdvancedExperienceLocalization, 0, len(body.Included))
		for _, inc := range body.Included {
			locs = append(locs, inc.Attributes)
		}
		f.advExps[id] = &fakeAdvExp{
			ID:               id,
			AppClipID:        body.Data.Relationships.AppClip.Data.ID,
			Link:             body.Data.Attributes.Link,
			Status:           "RECEIVED",
			Action:           body.Data.Attributes.Action,
			DefaultLanguage:  body.Data.Attributes.DefaultLanguage,
			IsPoweredBy:      body.Data.Attributes.IsPoweredBy,
			BusinessCategory: body.Data.Attributes.BusinessCategory,
			Place:            body.Data.Attributes.Place,
			HeaderImageID:    body.Data.Relationships.HeaderImage.Data.ID,
			Localizations:    locs,
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id, "type": "appClipAdvancedExperiences"}})

	// Update Advanced Experience
	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appClipAdvancedExperiences/"):
		f.recordClipMutation(r)
		id := filepath.Base(r.URL.Path)
		var body struct {
			Data struct {
				Attributes struct {
					Action           string          `json:"action"`
					DefaultLanguage  string          `json:"defaultLanguage"`
					IsPoweredBy      bool            `json:"isPoweredBy"`
					BusinessCategory string          `json:"businessCategory"`
					Place            json.RawMessage `json:"place"`
				} `json:"attributes"`
				Relationships struct {
					HeaderImage *struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"headerImage"`
				} `json:"relationships"`
			} `json:"data"`
			Included []struct {
				Attributes appClipAdvancedExperienceLocalization `json:"attributes"`
			} `json:"included"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if exp, ok := f.advExps[id]; ok {
			if body.Data.Attributes.Action != "" {
				exp.Action = body.Data.Attributes.Action
			}
			exp.DefaultLanguage = body.Data.Attributes.DefaultLanguage
			exp.IsPoweredBy = body.Data.Attributes.IsPoweredBy
			exp.BusinessCategory = body.Data.Attributes.BusinessCategory
			if len(body.Data.Attributes.Place) > 0 {
				exp.Place = body.Data.Attributes.Place
			}
			if body.Data.Relationships.HeaderImage != nil {
				exp.HeaderImageID = body.Data.Relationships.HeaderImage.Data.ID
			}
			if len(body.Included) > 0 {
				locs := make([]appClipAdvancedExperienceLocalization, 0, len(body.Included))
				for _, inc := range body.Included {
					locs = append(locs, inc.Attributes)
				}
				exp.Localizations = locs
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id, "type": "appClipAdvancedExperiences"}})

	default:
		f.t.Errorf("unexpected App Store Connect request: %s %s", r.Method, r.URL.String())
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestPublishAppStoreAppClipDefaultExperienceTwoLocalesIdempotent(t *testing.T) {
	appDir := t.TempDir()
	enBytes, zhBytes := writeValidAppClipListings(t, appDir)
	fake := newFakeAppClipASCServer(t)

	// Run 1: creates default experience linked to version, 2 localizations, and 2 header images.
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}

	if fake.clipBundleFilter != "dev.example.cafe.Clip" {
		t.Fatalf("appClips filter[bundleId] = %q, want dev.example.cafe.Clip", fake.clipBundleFilter)
	}
	if fake.defaultExp == nil {
		t.Fatal("default experience was not created")
	}
	if fake.defaultExp.AppClipID != "clip-1" || fake.defaultExp.VersionID != "ver-1" || fake.defaultExp.Action != "OPEN" {
		t.Fatalf("unexpected default experience: %+v", fake.defaultExp)
	}
	if len(fake.defaultLocs) != 2 {
		t.Fatalf("expected 2 default experience localizations, got %d", len(fake.defaultLocs))
	}
	if fake.defaultLocs["cliploc-en-US"].Subtitle != "Order coffee in seconds" {
		t.Errorf("en-US subtitle = %q", fake.defaultLocs["cliploc-en-US"].Subtitle)
	}
	if fake.defaultLocs["cliploc-zh-Hans"].Subtitle != "秒速点单免排队" {
		t.Errorf("zh-Hans subtitle = %q", fake.defaultLocs["cliploc-zh-Hans"].Subtitle)
	}
	if len(fake.headerImages) != 2 {
		t.Fatalf("expected 2 header images, got %d", len(fake.headerImages))
	}
	wantEnMD5 := md5HexBytes(enBytes)
	wantZhMD5 := md5HexBytes(zhBytes)
	seenMD5 := map[string]string{}
	for _, img := range fake.headerImages {
		if !img.Uploaded {
			t.Errorf("header image %s not committed as uploaded", img.ID)
		}
		if got := md5HexBytes(fake.uploadedBytes[img.ID]); got != img.MD5 {
			t.Errorf("header image %s uploaded bytes MD5 = %q, committed MD5 = %q", img.ID, got, img.MD5)
		}
		seenMD5[img.LocID] = img.MD5
	}
	if seenMD5["cliploc-en-US"] != wantEnMD5 || seenMD5["cliploc-zh-Hans"] != wantZhMD5 {
		t.Fatalf("header image MD5s = %+v, want en-US=%s zh-Hans=%s", seenMD5, wantEnMD5, wantZhMD5)
	}

	// Run 2: identical listings -> zero App Clip mutations.
	fake.resetClipMutations()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("second publish failed: %v", err)
	}
	if len(fake.clipMutations) != 0 {
		t.Fatalf("second publish should not mutate App Clip resources, got: %v", fake.clipMutations)
	}

	// Run 3: update action, en-US subtitle, and en-US header image only; zh-Hans stays untouched.
	replaceInFile(t, filepath.Join(appDir, "store/listing.yaml"), "action: open", "action: VIEW")
	replaceInFile(t, filepath.Join(appDir, "store/en-US/listing.yaml"), "subtitle: Order coffee in seconds", "subtitle: Skip the line at Cafe Order")
	newEnBytes := encodeSolidPNG(t, 1800, 1200, color.RGBA{R: 12, G: 180, B: 90, A: 255}, false)
	writeBinaryFile(t, filepath.Join(appDir, "store/en-US/clip/header.png"), newEnBytes)

	fake.resetClipMutations()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("third publish failed: %v", err)
	}
	if fake.defaultExp.Action != "VIEW" {
		t.Errorf("action = %q, want VIEW", fake.defaultExp.Action)
	}
	if fake.defaultLocs["cliploc-en-US"].Subtitle != "Skip the line at Cafe Order" {
		t.Errorf("updated en-US subtitle = %q", fake.defaultLocs["cliploc-en-US"].Subtitle)
	}
	for _, m := range fake.clipMutations {
		if strings.Contains(m, "zh-Hans") {
			t.Errorf("unexpected mutation touching unchanged zh-Hans: %s", m)
		}
	}
	// Verify only 2 header images exist (old en-US deleted, new uploaded; zh-Hans preserved).
	if len(fake.headerImages) != 2 {
		t.Fatalf("expected 2 header images after update, got %d", len(fake.headerImages))
	}
	wantNewEnMD5 := md5HexBytes(newEnBytes)
	foundNewEn := false
	for _, img := range fake.headerImages {
		if img.LocID == "cliploc-en-US" && img.MD5 == wantNewEnMD5 {
			foundNewEn = true
		}
	}
	if !foundNewEn {
		t.Fatalf("expected en-US header image updated to MD5 %s", wantNewEnMD5)
	}
}

func TestPublishAppStoreAppClipValidationFailsBeforeAnyRequest(t *testing.T) {
	cases := []struct {
		name    string
		mutate  func(t *testing.T, dir string)
		wantErr string
	}{
		{
			name: "wrong PNG dimensions",
			mutate: func(t *testing.T, dir string) {
				writeBinaryFile(t, filepath.Join(dir, "store/en-US/clip/header.png"),
					encodeSolidPNG(t, 1200, 800, color.RGBA{R: 10, G: 20, B: 30, A: 255}, false))
			},
			wantErr: "is 1200x800 pixels (must be 1800x1200)",
		},
		{
			name: "wrong JPEG dimensions",
			mutate: func(t *testing.T, dir string) {
				writeBinaryFile(t, filepath.Join(dir, "store/zh-Hans/clip/header.jpg"),
					encodeSolidJPEG(t, 1800, 1000, color.RGBA{R: 10, G: 20, B: 30, A: 255}))
			},
			wantErr: "is 1800x1000 pixels (must be 1800x1200)",
		},
		{
			name: "PNG with RGBA alpha channel",
			mutate: func(t *testing.T, dir string) {
				writeBinaryFile(t, filepath.Join(dir, "store/en-US/clip/header.png"),
					encodeSolidPNG(t, 1800, 1200, color.RGBA{R: 10, G: 20, B: 30, A: 255}, true))
			},
			wantErr: "must not contain transparency or an alpha channel",
		},
		{
			name: "paletted PNG with tRNS transparency",
			mutate: func(t *testing.T, dir string) {
				writeBinaryFile(t, filepath.Join(dir, "store/en-US/clip/header.png"),
					encodePalettedTransparentPNG(t, 1800, 1200))
			},
			wantErr: "must not contain transparency or an alpha channel",
		},
		{
			name: "corrupt image bytes",
			mutate: func(t *testing.T, dir string) {
				writeBinaryFile(t, filepath.Join(dir, "store/en-US/clip/header.png"), []byte("not-a-png"))
			},
			wantErr: "decode image",
		},
		{
			name: "unsupported image extension",
			mutate: func(t *testing.T, dir string) {
				writeBinaryFile(t, filepath.Join(dir, "store/en-US/clip/header.gif"), []byte("GIF89a"))
				replaceInFile(t, filepath.Join(dir, "store/en-US/listing.yaml"), "header_image: clip/header.png", "header_image: clip/header.gif")
			},
			wantErr: "unsupported extension",
		},
		{
			name: "invalid action",
			mutate: func(t *testing.T, dir string) {
				replaceInFile(t, filepath.Join(dir, "store/listing.yaml"), "action: open", "action: BUY")
			},
			wantErr: `app_store.app_clip.action "BUY" is invalid; use OPEN, VIEW or PLAY`,
		},
		{
			name: "subtitle over 56 ASCII chars",
			mutate: func(t *testing.T, dir string) {
				replaceInFile(t, filepath.Join(dir, "store/en-US/listing.yaml"),
					"subtitle: Order coffee in seconds", "subtitle: "+strings.Repeat("a", 57))
			},
			wantErr: "app_store app_clip.subtitle is 57 characters (max 56)",
		},
		{
			name: "subtitle over 56 CJK runes",
			mutate: func(t *testing.T, dir string) {
				replaceInFile(t, filepath.Join(dir, "store/zh-Hans/listing.yaml"),
					"subtitle: 秒速点单免排队", "subtitle: "+strings.Repeat("茶", 57))
			},
			wantErr: "app_store app_clip.subtitle is 57 characters (max 56)",
		},
		{
			name: "header_image path traversal",
			mutate: func(t *testing.T, dir string) {
				replaceInFile(t, filepath.Join(dir, "store/en-US/listing.yaml"),
					"header_image: clip/header.png", "header_image: ../../outside.png")
			},
			wantErr: "escapes the listings directory",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			appDir := t.TempDir()
			writeValidAppClipListings(t, appDir)
			tc.mutate(t, appDir)

			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.WriteHeader(http.StatusInternalServerError)
			}))
			defer srv.Close()

			err := publishWithContext(t.Context(), publishOptions{
				store:          "appstore",
				appStoreClient: &appStoreClient{baseURL: srv.URL, httpClient: srv.Client()},
			}, appDir)
			if err == nil {
				t.Fatalf("expected validation error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantErr)
			}
			if got := requests.Load(); got != 0 {
				t.Fatalf("validation failure sent %d HTTP requests, want 0", got)
			}
		})
	}
}

func TestPublishAppStoreAppClipDryRunSucceedsWithoutCredentials(t *testing.T) {
	appDir := t.TempDir()
	writeValidAppClipListings(t, appDir)

	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		dryRun:         true,
		appStoreClient: &appStoreClient{baseURL: srv.URL, httpClient: srv.Client()},
	}, appDir); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if got := requests.Load(); got != 0 {
		t.Fatalf("dry-run sent %d HTTP requests, want 0", got)
	}
}

func TestPublishAppStoreAppClipNotFound404AndNonIOSSkip(t *testing.T) {
	appDir := t.TempDir()
	writeValidAppClipListings(t, appDir)

	// 1. 404 on version's default experience and localization header image still creates both cleanly.
	fake := newFakeAppClipASCServer(t)
	fake.notFoundOnEmpty = true
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("publish with 404-on-empty failed: %v", err)
	}
	if fake.defaultExp == nil || len(fake.defaultLocs) != 2 || len(fake.headerImages) != 2 {
		t.Fatalf("expected default experience + 2 localizations + 2 header images, got exp=%v locs=%d imgs=%d",
			fake.defaultExp, len(fake.defaultLocs), len(fake.headerImages))
	}

	// 2. macOS platform skips App Clip sync cleanly on the same shared store/ directory.
	fakeMac := newFakeAppClipASCServer(t)
	fakeMac.noAppClips = true
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		platform:       "macos",
		appStoreClient: fakeMac.client(),
	}, appDir); err != nil {
		t.Fatalf("macos publish failed: %v", err)
	}
	if fakeMac.defaultExp != nil || len(fakeMac.clipMutations) != 0 {
		t.Fatalf("macos publish should not touch App Clip resources: exp=%v mutations=%v", fakeMac.defaultExp, fakeMac.clipMutations)
	}

	// 3. iOS publish fails clearly when no App Clip exists in App Store Connect.
	fakeMissing := newFakeAppClipASCServer(t)
	fakeMissing.noAppClips = true
	err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fakeMissing.client(),
	}, appDir)
	if err == nil || !strings.Contains(err.Error(), "no App Clip found") {
		t.Fatalf("expected missing App Clip error, got: %v", err)
	}
}

func TestPublishAppStoreAppClipAdvancedExperiencesIdempotent(t *testing.T) {
	appDir := t.TempDir()
	writeValidAppClipListings(t, appDir)

	replaceInFile(t, filepath.Join(appDir, "store/listing.yaml"),
		"    action: open",
		"    action: open\n    advanced_experiences: clip-advanced.yaml")

	advImgBytes := encodeSolidPNG(t, 1800, 1200, color.RGBA{R: 200, G: 120, B: 40, A: 255}, false)
	writeBinaryFile(t, filepath.Join(appDir, "store/clip/table-order.png"), advImgBytes)
	writeFiles(t, appDir, map[string]string{
		"store/clip-advanced.yaml": `version: 1
experiences:
  - link: https://cafe.example.com/table/1
    action: OPEN
    default_language: EN
    is_powered_by: false
    business_category: FOOD_AND_DRINK
    header_image: clip/table-order.png
    place:
      placeId: place-123
      names:
        - Cafe Downtown
    localizations:
      - language: EN
        title: Table 1 Order
        subtitle: Order directly from your table
      - language: ZH
        title: 1号桌点单
        subtitle: 扫码直接点单
`,
	})

	fake := newFakeAppClipASCServer(t)

	// Run 1: creates default experience + advanced experience.
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}
	if len(fake.advExps) != 1 {
		t.Fatalf("expected 1 advanced experience, got %d", len(fake.advExps))
	}
	var createdAdv *fakeAdvExp
	for _, e := range fake.advExps {
		createdAdv = e
	}
	if createdAdv.Link != "https://cafe.example.com/table/1" || createdAdv.BusinessCategory != "FOOD_AND_DRINK" || len(createdAdv.Localizations) != 2 {
		t.Fatalf("unexpected advanced experience: %+v", createdAdv)
	}
	if len(fake.advImages) != 1 {
		t.Fatalf("expected 1 advanced experience image, got %d", len(fake.advImages))
	}

	// Run 2: unchanged -> zero App Clip mutations.
	fake.resetClipMutations()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("second publish failed: %v", err)
	}
	if len(fake.clipMutations) != 0 {
		t.Fatalf("second publish should not mutate App Clip resources, got: %v", fake.clipMutations)
	}

	// Run 3: update subtitle only -> PATCHes advanced experience without re-uploading header image.
	replaceInFile(t, filepath.Join(appDir, "store/clip-advanced.yaml"),
		"subtitle: Order directly from your table",
		"subtitle: Fast ordering at table 1")
	fake.resetClipMutations()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir); err != nil {
		t.Fatalf("third publish failed: %v", err)
	}
	if len(fake.clipMutations) != 1 || !strings.HasPrefix(fake.clipMutations[0], "PATCH /v1/appClipAdvancedExperiences/") {
		t.Fatalf("expected only a single PATCH for advanced experience, got: %v", fake.clipMutations)
	}
	if len(fake.advImages) != 1 {
		t.Fatalf("unchanged advanced header image should not be re-uploaded, got %d images", len(fake.advImages))
	}

	// Validation failure on wrong advanced header image size fails before any request.
	writeBinaryFile(t, filepath.Join(appDir, "store/clip/table-order.png"),
		encodeSolidPNG(t, 640, 480, color.RGBA{R: 1, G: 2, B: 3, A: 255}, false))
	fake.resetClipMutations()
	err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, appDir)
	if err == nil || !strings.Contains(err.Error(), "is 640x480 pixels (must be 1800x1200)") {
		t.Fatalf("expected dimension error, got: %v", err)
	}
	if len(fake.clipMutations) != 0 {
		t.Fatalf("expected 0 mutations on validation failure, got: %v", fake.clipMutations)
	}
}

func md5HexBytes(b []byte) string {
	sum := md5.Sum(b)
	return hex.EncodeToString(sum[:])
}
