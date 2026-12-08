package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// makeMediaTestPNG builds a valid PNG of width x height. When withAlpha is false it encodes
// a 24-bit RGB PNG (color type 2, no alpha); when withAlpha is true it encodes a 32-bit
// RGBA PNG (color type 6) with alpha. seed differentiates pixel bytes so distinct files
// produce distinct MD5/SHA-256 digests.
func makeMediaTestPNG(t *testing.T, width, height int, withAlpha bool, seed byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if withAlpha {
		img := image.NewNRGBA(image.Rect(0, 0, width, height))
		img.SetNRGBA(0, 0, color.NRGBA{R: seed, G: 0x40, B: 0x80, A: 0x80})
		if err := enc.Encode(&buf, img); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	// Use a Paletted image without tRNS (color type 3) or opaque RGBA (color type 2).
	// Construct a tiny 2-color opaque palette so encoding large dimensions (e.g. 3840x2160) is fast.
	pal := color.Palette{
		color.RGBA{R: seed, G: 0x20, B: 0x40, A: 0xff},
		color.RGBA{R: seed ^ 0x55, G: 0x60, B: 0xa0, A: 0xff},
	}
	img := image.NewPaletted(image.Rect(0, 0, width, height), pal)
	if width > 0 && height > 0 {
		img.SetColorIndex(0, 0, 1)
	}
	if err := enc.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// makeOpaqueRGBAPNG produces a PNG with color type 6 (RGBA) whose pixels are all opaque,
// verifying that the alpha check catches color type 6 even without translucent pixels.
func makeOpaqueRGBAPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	raw := makeMediaTestPNG(t, width, height, true, 1)
	return raw
}

// makeIndexedTRNSPNG produces a paletted PNG carrying a tRNS transparency chunk.
func makeIndexedTRNSPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	pal := color.Palette{
		color.NRGBA{R: 0x10, G: 0x20, B: 0x30, A: 0x80},
		color.NRGBA{R: 0x40, G: 0x50, B: 0x60, A: 0xff},
	}
	img := image.NewPaletted(image.Rect(0, 0, width, height), pal)
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeMediaTestJPEG(t *testing.T, width, height int, seed byte) []byte {
	t.Helper()
	img := image.NewYCbCr(image.Rect(0, 0, width, height), image.YCbCrSubsampleRatio420)
	if len(img.Y) > 0 {
		img.Y[0] = seed
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 70}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// makeTestCMYKJPEG constructs a minimal valid 4-component CMYK JPEG header decodable by image/jpeg.
func makeTestCMYKJPEG(width, height int) []byte {
	var buf bytes.Buffer
	// SOI
	buf.Write([]byte{0xff, 0xd8})
	// SOF0 (Baseline DCT) with 4 components (CMYK)
	sof := []byte{
		0xff, 0xc0,
		0x00, 20, // length = 8 + 3*4
		8, // precision
		byte(height >> 8), byte(height),
		byte(width >> 8), byte(width),
		4,          // 4 components -> CMYKModel in Go's image/jpeg
		1, 0x11, 0, // C
		2, 0x11, 0, // M
		3, 0x11, 0, // Y
		4, 0x11, 0, // K
	}
	buf.Write(sof)
	// SOS marker so image/jpeg.DecodeConfig completes header parsing.
	sos := []byte{
		0xff, 0xda,
		0x00, 14, // length = 6 + 2*4
		4,
		1, 0,
		2, 0,
		3, 0,
		4, 0,
		0, 63, 0,
	}
	buf.Write(sos)
	// EOI
	buf.Write([]byte{0xff, 0xd9})
	return buf.Bytes()
}

func makeMP4Box(boxType string, payload []byte) []byte {
	out := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(out[:4], uint32(len(out)))
	copy(out[4:8], boxType)
	copy(out[8:], payload)
	return out
}

// makeTestMP4 constructs a minimal valid ISO BMFF MP4 container with ftyp, mdat and moov
// (mvhd + video trak with tkhd, mdhd, hdlr="vide", stsd and stts).
func makeTestMP4(width, height int, durationSec, fps float64, seed byte) []byte {
	const timescale = 1000
	durationUnits := uint32(durationSec * timescale)

	// ftyp
	ftypPayload := []byte("mp42\x00\x00\x00\x00mp42isom")
	ftyp := makeMP4Box("ftyp", ftypPayload)

	// mdat with seed byte to distinguish different previews
	mdat := makeMP4Box("mdat", []byte{seed, seed ^ 0xff, 0x01, 0x02})

	// mvhd (version 0, 100 bytes)
	mvhdPayload := make([]byte, 100)
	binary.BigEndian.PutUint32(mvhdPayload[12:16], timescale)
	binary.BigEndian.PutUint32(mvhdPayload[16:20], durationUnits)
	mvhd := makeMP4Box("mvhd", mvhdPayload)

	// tkhd (version 0, 84 bytes)
	tkhdPayload := make([]byte, 84)
	tkhdPayload[3] = 0x03 // flags: enabled | in_movie
	// Identity matrix at offset 40..75: a=1<<16, d=1<<16, w=1<<30
	binary.BigEndian.PutUint32(tkhdPayload[40:44], 0x00010000)
	binary.BigEndian.PutUint32(tkhdPayload[56:60], 0x00010000)
	binary.BigEndian.PutUint32(tkhdPayload[72:76], 0x40000000)
	binary.BigEndian.PutUint32(tkhdPayload[76:80], uint32(width)<<16)
	binary.BigEndian.PutUint32(tkhdPayload[80:84], uint32(height)<<16)
	tkhd := makeMP4Box("tkhd", tkhdPayload)

	// mdhd (version 0, 24 bytes)
	const mediaTimescale = 30000
	mediaDuration := uint32(durationSec * mediaTimescale)
	mdhdPayload := make([]byte, 24)
	binary.BigEndian.PutUint32(mdhdPayload[12:16], mediaTimescale)
	binary.BigEndian.PutUint32(mdhdPayload[16:20], mediaDuration)
	mdhd := makeMP4Box("mdhd", mdhdPayload)

	// hdlr
	hdlrPayload := make([]byte, 25)
	copy(hdlrPayload[8:12], "vide")
	hdlr := makeMP4Box("hdlr", hdlrPayload)

	// stsd with one avc1 VisualSampleEntry
	stsdPayload := make([]byte, 44)
	binary.BigEndian.PutUint32(stsdPayload[4:8], 1)
	binary.BigEndian.PutUint32(stsdPayload[8:12], 36)
	copy(stsdPayload[12:16], "avc1")
	binary.BigEndian.PutUint16(stsdPayload[40:42], uint16(width))
	binary.BigEndian.PutUint16(stsdPayload[42:44], uint16(height))
	stsd := makeMP4Box("stsd", stsdPayload)

	// stts
	var stts []byte
	if fps > 0 {
		sampleDelta := uint32(float64(mediaTimescale) / fps)
		sampleCount := uint32(durationSec * fps)
		sttsPayload := make([]byte, 16)
		binary.BigEndian.PutUint32(sttsPayload[4:8], 1)
		binary.BigEndian.PutUint32(sttsPayload[8:12], sampleCount)
		binary.BigEndian.PutUint32(sttsPayload[12:16], sampleDelta)
		stts = makeMP4Box("stts", sttsPayload)
	}

	stbl := makeMP4Box("stbl", append(stsd, stts...))
	minf := makeMP4Box("minf", stbl)
	var mdiaBody []byte
	mdiaBody = append(mdiaBody, mdhd...)
	mdiaBody = append(mdiaBody, hdlr...)
	mdiaBody = append(mdiaBody, minf...)
	mdia := makeMP4Box("mdia", mdiaBody)

	trak := makeMP4Box("trak", append(tkhd, mdia...))
	moov := makeMP4Box("moov", append(mvhd, trak...))

	var out []byte
	out = append(out, ftyp...)
	out = append(out, mdat...)
	out = append(out, moov...)
	return out
}

// appendPNGTextChunk appends a harmless tEXt chunk before IEND so tests can create
// oversized PNGs quickly without allocating giant pixel grids.
func appendPNGPadding(src []byte, extraBytes int) []byte {
	// Find IEND (last 12 bytes of a standard PNG).
	if len(src) < 12 {
		return src
	}
	iend := src[len(src)-12:]
	prefix := append([]byte(nil), src[:len(src)-12]...)
	data := make([]byte, extraBytes)
	chunk := make([]byte, 12+len(data))
	binary.BigEndian.PutUint32(chunk[:4], uint32(len(data)))
	copy(chunk[4:8], "tEXt")
	copy(chunk[8:8+len(data)], data)
	crc := crc32.ChecksumIEEE(chunk[4 : 8+len(data)])
	binary.BigEndian.PutUint32(chunk[8+len(data):], crc)
	return append(append(prefix, chunk...), iend...)
}

func TestValidateAppStoreMedia(t *testing.T) {
	dir := t.TempDir()
	writeBin := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}

	t.Run("valid screenshots", func(t *testing.T) {
		if err := validateAppStoreScreenshot(writeBin("iphone67.png", makeMediaTestPNG(t, 1290, 2796, false, 1)), "APP_IPHONE_67"); err != nil {
			t.Fatalf("unexpected error for valid portrait PNG: %v", err)
		}
		if err := validateAppStoreScreenshot(writeBin("iphone67-land.jpg", makeMediaTestJPEG(t, 2796, 1290, 2)), "APP_IPHONE_67"); err != nil {
			t.Fatalf("unexpected error for valid landscape JPEG: %v", err)
		}
		if err := validateAppStoreScreenshot(writeBin("mac.png", makeMediaTestPNG(t, 2560, 1600, false, 3)), "APP_DESKTOP"); err != nil {
			t.Fatalf("unexpected error for valid macOS screenshot: %v", err)
		}
	})

	t.Run("wrong dimensions names file, display type and accepted sizes", func(t *testing.T) {
		bad := writeBin("wrong-size.png", makeMediaTestPNG(t, 1000, 2000, false, 1))
		err := validateAppStoreScreenshot(bad, "APP_IPHONE_67")
		if err == nil {
			t.Fatal("expected dimension error, got nil")
		}
		for _, want := range []string{"wrong-size.png", "1000x2000", "APP_IPHONE_67", "1290x2796"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q missing %q", err.Error(), want)
			}
		}
	})

	t.Run("suggests matching display type", func(t *testing.T) {
		p := writeBin("ipad-in-iphone-slot.png", makeMediaTestPNG(t, 2048, 2732, false, 1))
		err := validateAppStoreScreenshot(p, "APP_IPHONE_67")
		if err == nil || !strings.Contains(err.Error(), "APP_IPAD_PRO_3GEN_129") {
			t.Fatalf("expected suggestion for APP_IPAD_PRO_3GEN_129, got %v", err)
		}
	})

	t.Run("orientation enforced on landscape-only and portrait-only types", func(t *testing.T) {
		portraitMac := writeBin("portrait-mac.png", makeMediaTestPNG(t, 800, 1280, false, 1))
		if err := validateAppStoreScreenshot(portraitMac, "APP_DESKTOP"); err == nil || !strings.Contains(err.Error(), "1280x800") {
			t.Fatalf("expected orientation rejection for APP_DESKTOP, got %v", err)
		}
		landscapeWatch := writeBin("landscape-watch.png", makeMediaTestPNG(t, 514, 422, false, 1))
		if err := validateAppStoreScreenshot(landscapeWatch, "APP_WATCH_ULTRA"); err == nil || !strings.Contains(err.Error(), "422x514") {
			t.Fatalf("expected orientation rejection for APP_WATCH_ULTRA, got %v", err)
		}
	})

	t.Run("rejects PNG alpha channel and tRNS transparency", func(t *testing.T) {
		rgba := writeBin("alpha.png", makeOpaqueRGBAPNG(t, 1290, 2796))
		if err := validateAppStoreScreenshot(rgba, "APP_IPHONE_67"); err == nil || !strings.Contains(err.Error(), "alpha") {
			t.Fatalf("expected alpha error for RGBA PNG, got %v", err)
		}
		trns := writeBin("trns.png", makeIndexedTRNSPNG(t, 1290, 2796))
		if err := validateAppStoreScreenshot(trns, "APP_IPHONE_67"); err == nil || !strings.Contains(err.Error(), "alpha") {
			t.Fatalf("expected alpha error for tRNS PNG, got %v", err)
		}
	})

	t.Run("rejects format mismatch and CMYK JPEG", func(t *testing.T) {
		mismatched := writeBin("actually-jpeg.png", makeMediaTestJPEG(t, 1290, 2796, 1))
		if err := validateAppStoreScreenshot(mismatched, "APP_IPHONE_67"); err == nil || !strings.Contains(err.Error(), "JPEG data") {
			t.Fatalf("expected format mismatch error, got %v", err)
		}
		cmyk := writeBin("cmyk.jpg", makeTestCMYKJPEG(1290, 2796))
		if err := validateAppStoreScreenshot(cmyk, "APP_IPHONE_67"); err == nil || !strings.Contains(err.Error(), "CMYK") {
			t.Fatalf("expected CMYK error, got %v", err)
		}
	})

	t.Run("previews validate dimensions, duration, fps and container", func(t *testing.T) {
		if err := validateAppStorePreview(writeBin("good.mp4", makeTestMP4(886, 1920, 20, 30, 1)), "IPHONE_67"); err != nil {
			t.Fatalf("valid preview failed: %v", err)
		}
		if err := validateAppStorePreview(writeBin("short.mp4", makeTestMP4(886, 1920, 10, 30, 1)), "IPHONE_67"); err == nil || !strings.Contains(err.Error(), "15-30s") {
			t.Fatalf("expected short duration error, got %v", err)
		}
		if err := validateAppStorePreview(writeBin("long.mp4", makeTestMP4(886, 1920, 35, 30, 1)), "IPHONE_67"); err == nil || !strings.Contains(err.Error(), "15-30s") {
			t.Fatalf("expected long duration error, got %v", err)
		}
		if err := validateAppStorePreview(writeBin("highfps.mp4", makeTestMP4(886, 1920, 20, 60, 1)), "IPHONE_67"); err == nil || !strings.Contains(err.Error(), "30 fps") {
			t.Fatalf("expected frame rate error, got %v", err)
		}
		if err := validateAppStorePreview(writeBin("badres.mp4", makeTestMP4(1080, 1920, 20, 30, 1)), "IPHONE_67"); err == nil || !strings.Contains(err.Error(), "886x1920") {
			t.Fatalf("expected preview resolution error, got %v", err)
		}
		if err := validateAppStorePreview(writeBin("bad-orient.mov", makeTestMP4(1080, 1920, 20, 30, 1)), "DESKTOP"); err == nil || !strings.Contains(err.Error(), "1920x1080") {
			t.Fatalf("expected landscape-only preview error for DESKTOP, got %v", err)
		}
		if err := validateAppStorePreview(writeBin("garbage.mp4", []byte("not-a-video")), "IPHONE_67"); err == nil {
			t.Fatal("expected container error for garbage.mp4, got nil")
		}
	})
}

func TestValidateGooglePlayMedia(t *testing.T) {
	dir := t.TempDir()
	writeBin := func(name string, data []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}

	t.Run("valid assets", func(t *testing.T) {
		if err := validateGooglePlayImage(writeBin("phone.png", makeMediaTestPNG(t, 1080, 1920, false, 1)), "phoneScreenshots"); err != nil {
			t.Fatalf("valid phone screenshot failed: %v", err)
		}
		if err := validateGooglePlayImage(writeBin("feature.jpg", makeMediaTestJPEG(t, 1024, 500, 1)), "featureGraphic"); err != nil {
			t.Fatalf("valid featureGraphic failed: %v", err)
		}
		if err := validateGooglePlayImage(writeBin("icon.png", makeMediaTestPNG(t, 512, 512, true, 1)), "icon"); err != nil {
			t.Fatalf("valid icon with alpha failed: %v", err)
		}
		if err := validateGooglePlayImage(writeBin("wear.png", makeMediaTestPNG(t, 400, 400, false, 1)), "wearScreenshots"); err != nil {
			t.Fatalf("valid wear screenshot failed: %v", err)
		}
		if err := validateGooglePlayImage(writeBin("tv.png", makeMediaTestPNG(t, 1920, 1080, false, 1)), "tvScreenshots"); err != nil {
			t.Fatalf("valid tv screenshot failed: %v", err)
		}
	})

	t.Run("rejects invalid dimensions, aspect ratios, alpha and oversize", func(t *testing.T) {
		if err := validateGooglePlayImage(writeBin("tiny.png", makeMediaTestPNG(t, 200, 300, false, 1)), "phoneScreenshots"); err == nil || !strings.Contains(err.Error(), "phoneScreenshots") || !strings.Contains(err.Error(), "320-3840") {
			t.Fatalf("expected min-side error, got %v", err)
		}
		// 1290x2796 exceeds Google Play's 2:1 aspect ratio limit.
		if err := validateGooglePlayImage(writeBin("tall.png", makeMediaTestPNG(t, 1290, 2796, false, 1)), "phoneScreenshots"); err == nil || !strings.Contains(err.Error(), "2:1") {
			t.Fatalf("expected aspect ratio error, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("alpha-phone.png", makeMediaTestPNG(t, 1080, 1920, true, 1)), "phoneScreenshots"); err == nil || !strings.Contains(err.Error(), "alpha") {
			t.Fatalf("expected alpha rejection on phoneScreenshots, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("bad-feature.png", makeMediaTestPNG(t, 1000, 500, false, 1)), "featureGraphic"); err == nil || !strings.Contains(err.Error(), "1024x500") {
			t.Fatalf("expected featureGraphic dimension error, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("alpha-feature.png", makeMediaTestPNG(t, 1024, 500, true, 1)), "featureGraphic"); err == nil || !strings.Contains(err.Error(), "alpha") {
			t.Fatalf("expected featureGraphic alpha error, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("bad-icon.png", makeMediaTestPNG(t, 256, 256, true, 1)), "icon"); err == nil || !strings.Contains(err.Error(), "512x512") {
			t.Fatalf("expected icon dimension error, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("big-icon.png", appendPNGPadding(makeMediaTestPNG(t, 512, 512, true, 1), googlePlayMaxGraphicBytes)), "icon"); err == nil || !strings.Contains(err.Error(), "max 1 MB") {
			t.Fatalf("expected icon max size error, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("non-square-wear.png", makeMediaTestPNG(t, 400, 500, false, 1)), "wearScreenshots"); err == nil || !strings.Contains(err.Error(), "1:1") {
			t.Fatalf("expected wear square error, got %v", err)
		}
		if err := validateGooglePlayImage(writeBin("portrait-tv.png", makeMediaTestPNG(t, 1080, 1920, false, 1)), "tvScreenshots"); err == nil || !strings.Contains(err.Error(), "landscape") {
			t.Fatalf("expected tv landscape error, got %v", err)
		}
	})
}

func TestStoreListingsDryRunFailsOnWrongSizeScreenshot(t *testing.T) {
	appDir := writeValidTwoLanguageListings(t, t.TempDir())
	// Replace en-US App Store screenshot with an unsupported size.
	badPath := filepath.Join(appDir, "store/en-US/screenshots/iphone-1.png")
	if err := os.WriteFile(badPath, makeMediaTestPNG(t, 800, 600, false, 9), 0o644); err != nil {
		t.Fatal(err)
	}

	err := publishWithContext(t.Context(), publishOptions{
		store:  "appstore",
		dryRun: true,
	}, appDir)
	if err == nil {
		t.Fatal("expected -dry-run to fail on wrong-sized screenshot, got nil")
	}
	for _, want := range []string{"iphone-1.png", "800x600", "APP_IPHONE_67", "1290x2796"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("dry-run error %q missing %q", err.Error(), want)
		}
	}
}

// fakeMediaAppStoreServer simulates stateful App Store Connect screenshot and preview sets
// with sourceFileChecksum tracking, deletions, uploads, and relationship reordering.
type fakeMediaAppStoreServer struct {
	mu            sync.Mutex
	server        *httptest.Server
	nextID        int
	sets          map[string]*fakeASCSet // setID -> set
	setsByKey     map[string]string      // "kind:verLocID:displayType" -> setID
	pending       map[string]*fakeASCItem
	uploadCount   int
	deleteCount   int
	reorderCount  int
	writeRequests int
	maxSetSeen    int
}

type fakeASCSet struct {
	id          string
	kind        string // "appScreenshotSets" or "appPreviewSets"
	displayType string
	items       []*fakeASCItem
}

type fakeASCItem struct {
	id       string
	resType  string
	setID    string
	fileName string
	data     []byte
	checksum string
	state    string
}

func newFakeMediaAppStoreServer(t *testing.T) *fakeMediaAppStoreServer {
	t.Helper()
	f := &fakeMediaAppStoreServer{
		sets:      map[string]*fakeASCSet{},
		setsByKey: map[string]string{},
		pending:   map[string]*fakeASCItem{},
	}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()

		if strings.HasPrefix(r.URL.Path, "/upload/") {
			f.writeRequests++
			id := strings.TrimPrefix(r.URL.Path, "/upload/")
			data, _ := io.ReadAll(r.Body)
			if item, ok := f.pending[id]; ok {
				item.data = append(item.data, data...)
			}
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method != http.MethodGet {
			f.writeRequests++
		}
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "app-1", "type": "apps"}}})

		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appInfos":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "info-1", "type": "appInfos", "attributes": map[string]any{"appStoreState": "PREPARE_FOR_SUBMISSION"}}}})

		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appInfos/info-1":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "info-1", "type": "appInfos"}})

		case r.Method == http.MethodGet && r.URL.Path == "/v1/appInfos/info-1/appInfoLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "infoloc-en", "type": "appInfoLocalizations", "attributes": map[string]any{"locale": "en-US"}}}})

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appInfoLocalizations/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": filepath.Base(r.URL.Path), "type": "appInfoLocalizations"}})

		case r.Method == http.MethodPost && r.URL.Path == "/v1/appInfoLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "infoloc-new", "type": "appInfoLocalizations"}})

		case r.Method == http.MethodGet && r.URL.Path == "/v1/apps/app-1/appStoreVersions":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "ver-1", "type": "appStoreVersions"}}})

		case r.Method == http.MethodPatch && r.URL.Path == "/v1/appStoreVersions/ver-1":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": "ver-1", "type": "appStoreVersions"}})

		case r.Method == http.MethodGet && r.URL.Path == "/v1/appStoreVersions/ver-1/appStoreVersionLocalizations":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"id": "verloc-en", "type": "appStoreVersionLocalizations", "attributes": map[string]any{"locale": "en-US"}}}})

		case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, "/v1/appStoreVersionLocalizations/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": filepath.Base(r.URL.Path), "type": "appStoreVersionLocalizations"}})

		case r.Method == http.MethodGet && (strings.HasSuffix(r.URL.Path, "/appScreenshotSets") || strings.HasSuffix(r.URL.Path, "/appPreviewSets")):
			kind := filepath.Base(r.URL.Path)
			attrName := "screenshotDisplayType"
			if kind == "appPreviewSets" {
				attrName = "previewType"
			}
			var out []map[string]any
			for _, s := range f.sets {
				if s.kind != kind {
					continue
				}
				out = append(out, map[string]any{
					"id":         s.id,
					"type":       kind,
					"attributes": map[string]any{attrName: s.displayType},
				})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": out})

		case r.Method == http.MethodPost && (r.URL.Path == "/v1/appScreenshotSets" || r.URL.Path == "/v1/appPreviewSets"):
			var body struct {
				Data struct {
					Type       string            `json:"type"`
					Attributes map[string]string `json:"attributes"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.nextID++
			setID := body.Data.Type + "-" + strconv.Itoa(f.nextID)
			dt := body.Data.Attributes["screenshotDisplayType"]
			if dt == "" {
				dt = body.Data.Attributes["previewType"]
			}
			s := &fakeASCSet{id: setID, kind: body.Data.Type, displayType: dt}
			f.sets[setID] = s
			f.setsByKey[body.Data.Type+":"+dt] = setID
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": setID, "type": body.Data.Type}})

		case r.Method == http.MethodGet && (strings.HasSuffix(r.URL.Path, "/appScreenshots") || strings.HasSuffix(r.URL.Path, "/appPreviews")):
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			setID := parts[2]
			s := f.sets[setID]
			var out []map[string]any
			if s != nil {
				for _, item := range s.items {
					state := item.state
					if state == "" {
						state = "COMPLETE"
					}
					attrs := map[string]any{
						"fileName":           item.fileName,
						"sourceFileChecksum": item.checksum,
						"assetDeliveryState": map[string]any{"state": state},
					}
					if item.resType == "appPreviews" {
						attrs["videoDeliveryState"] = map[string]any{"state": state}
					}
					out = append(out, map[string]any{
						"id":         item.id,
						"type":       item.resType,
						"attributes": attrs,
					})
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": out})

		case r.Method == http.MethodPost && (r.URL.Path == "/v1/appScreenshots" || r.URL.Path == "/v1/appPreviews"):
			var body struct {
				Data struct {
					Type       string `json:"type"`
					Attributes struct {
						FileName string `json:"fileName"`
						FileSize int64  `json:"fileSize"`
					} `json:"attributes"`
					Relationships map[string]struct {
						Data struct {
							ID string `json:"id"`
						} `json:"data"`
					} `json:"relationships"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			setID := ""
			for _, rel := range body.Data.Relationships {
				setID = rel.Data.ID
			}
			s := f.sets[setID]
			maxCap := appStoreMaxScreenshots
			if body.Data.Type == "appPreviews" {
				maxCap = appStoreMaxPreviews
			}
			if s != nil && len(s.items) >= maxCap {
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(`{"errors":[{"code":"LIMIT_EXCEEDED","detail":"set already at max capacity"}]}`))
				return
			}
			f.nextID++
			id := body.Data.Type + "-" + strconv.Itoa(f.nextID)
			item := &fakeASCItem{
				id:       id,
				resType:  body.Data.Type,
				setID:    setID,
				fileName: body.Data.Attributes.FileName,
			}
			f.pending[id] = item
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"id":   id,
					"type": body.Data.Type,
					"attributes": map[string]any{
						"uploadOperations": []map[string]any{{
							"method": "PUT",
							"url":    f.server.URL + "/upload/" + id,
							"offset": 0,
							"length": body.Data.Attributes.FileSize,
						}},
					},
				},
			})

		case r.Method == http.MethodPatch && strings.Contains(r.URL.Path, "/relationships/"):
			parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
			setID := parts[2]
			var body struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			s := f.sets[setID]
			byID := map[string]*fakeASCItem{}
			for _, item := range s.items {
				byID[item.id] = item
			}
			reordered := make([]*fakeASCItem, 0, len(body.Data))
			for _, ref := range body.Data {
				if it, ok := byID[ref.ID]; ok {
					reordered = append(reordered, it)
				}
			}
			s.items = reordered
			f.reorderCount++
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPatch && (strings.HasPrefix(r.URL.Path, "/v1/appScreenshots/") || strings.HasPrefix(r.URL.Path, "/v1/appPreviews/")):
			id := filepath.Base(r.URL.Path)
			var body struct {
				Data struct {
					Attributes struct {
						SourceFileChecksum string `json:"sourceFileChecksum"`
					} `json:"attributes"`
				} `json:"data"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if item, ok := f.pending[id]; ok {
				item.checksum = body.Data.Attributes.SourceFileChecksum
				item.state = "COMPLETE"
				if s := f.sets[item.setID]; s != nil {
					s.items = append(s.items, item)
					if len(s.items) > f.maxSetSeen {
						f.maxSetSeen = len(s.items)
					}
				}
				delete(f.pending, id)
				f.uploadCount++
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"id": id}})

		case r.Method == http.MethodDelete && (strings.HasPrefix(r.URL.Path, "/v1/appScreenshots/") || strings.HasPrefix(r.URL.Path, "/v1/appPreviews/")):
			id := filepath.Base(r.URL.Path)
			for _, s := range f.sets {
				s.items = slices.DeleteFunc(s.items, func(it *fakeASCItem) bool { return it.id == id })
			}
			f.deleteCount++
			w.WriteHeader(http.StatusNoContent)

		default:
			t.Errorf("unexpected ASC request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeMediaAppStoreServer) client() *appStoreClient {
	return &appStoreClient{baseURL: f.server.URL, httpClient: f.server.Client()}
}

func (f *fakeMediaAppStoreServer) resetCounters() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.uploadCount = 0
	f.deleteCount = 0
	f.reorderCount = 0
	f.writeRequests = 0
}

func (f *fakeMediaAppStoreServer) setOrderChecksums(kind, displayType string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	setID := f.setsByKey[kind+":"+displayType]
	s := f.sets[setID]
	if s == nil {
		return nil
	}
	out := make([]string, len(s.items))
	for i, it := range s.items {
		out[i] = it.checksum
	}
	return out
}

func mediaMD5Hex(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}

func mediaSHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func writeSingleLocaleListing(t *testing.T, root string, screenshots []string, previews []string, playScreenshots []string, includeGraphics bool) {
	t.Helper()
	var ascShotsYAML strings.Builder
	if len(screenshots) > 0 {
		ascShotsYAML.WriteString("  screenshots:\n    APP_IPHONE_67:\n")
		for _, s := range screenshots {
			ascShotsYAML.WriteString("      - " + s + "\n")
		}
	}
	if len(previews) > 0 {
		ascShotsYAML.WriteString("  previews:\n    IPHONE_67:\n")
		for _, p := range previews {
			ascShotsYAML.WriteString("      - " + p + "\n")
		}
	}
	var playYAML strings.Builder
	if len(playScreenshots) > 0 {
		playYAML.WriteString("  screenshots:\n    phoneScreenshots:\n")
		for _, s := range playScreenshots {
			playYAML.WriteString("      - " + s + "\n")
		}
	}
	if includeGraphics {
		playYAML.WriteString("  feature_graphic: screenshots/feature.png\n")
		playYAML.WriteString("  icon: screenshots/icon.png\n")
	}

	writeFiles(t, root, map[string]string{
		"nsgo.yaml": `name: Orbit Notes
id: dev.example.orbit
version: 1.4.0
store:
  dir: store
`,
		"store/listing.yaml": `version: 1
default_locale: en-US
app_store:
  platform: ios
google_play:
  package_name: dev.example.orbit
`,
		"store/en-US/listing.yaml": "version: 1\n" +
			"title: Orbit Notes\n" +
			"short_description: Fast local-first notes.\n" +
			"description: Orbit Notes keeps your ideas fast and local.\n" +
			"support_url: https://example.com/support\n" +
			"app_store:\n" + ascShotsYAML.String() +
			"google_play:\n" + playYAML.String(),
	})
}

func TestAppStoreIncrementalMediaSyncAndDryRunPlan(t *testing.T) {
	root := t.TempDir()
	shotA := makeMediaTestPNG(t, 1290, 2796, false, 1)
	shotB := makeMediaTestPNG(t, 1290, 2796, false, 2)
	shotC := makeMediaTestPNG(t, 1290, 2796, false, 3)
	shotB2 := makeMediaTestPNG(t, 1290, 2796, false, 4)
	prev1 := makeTestMP4(886, 1920, 20, 30, 1)
	prev2 := makeTestMP4(886, 1920, 22, 30, 2)

	writeSingleLocaleListing(t, root,
		[]string{"screenshots/a.png", "screenshots/b.png", "screenshots/c.png"},
		[]string{"previews/demo.mp4"},
		nil, false,
	)
	writeFileBytes := func(relPath string, data []byte) {
		p := filepath.Join(root, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFileBytes("store/en-US/screenshots/a.png", shotA)
	writeFileBytes("store/en-US/screenshots/b.png", shotB)
	writeFileBytes("store/en-US/screenshots/c.png", shotC)
	writeFileBytes("store/en-US/previews/demo.mp4", prev1)

	fake := newFakeMediaAppStoreServer(t)

	// 1. Initial upload: 3 screenshots + 1 preview.
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("initial publish failed: %v", err)
	}
	if fake.uploadCount != 4 || fake.deleteCount != 0 || fake.reorderCount != 0 {
		t.Fatalf("initial counts = upload:%d delete:%d reorder:%d, want 4/0/0", fake.uploadCount, fake.deleteCount, fake.reorderCount)
	}
	wantInitial := []string{mediaMD5Hex(shotA), mediaMD5Hex(shotB), mediaMD5Hex(shotC)}
	if got := fake.setOrderChecksums("appScreenshotSets", "APP_IPHONE_67"); !slices.Equal(got, wantInitial) {
		t.Fatalf("initial screenshot order = %v, want %v", got, wantInitial)
	}

	// 2. Re-run unchanged: 0 uploads, 0 deletes, 0 reorders.
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("unchanged publish failed: %v", err)
	}
	if fake.uploadCount != 0 || fake.deleteCount != 0 || fake.reorderCount != 0 {
		t.Fatalf("unchanged re-run mutated media: upload:%d delete:%d reorder:%d, want 0/0/0", fake.uploadCount, fake.deleteCount, fake.reorderCount)
	}

	// 3. Change middle screenshot (b.png -> shotB2) and run -dry-run first: zero writes, reports keep 2 / upload 1 / delete 1 / reorder.
	writeFileBytes("store/en-US/screenshots/b.png", shotB2)
	fake.resetCounters()
	var planBuf bytes.Buffer
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		dryRun:         true,
		appStoreClient: fake.client(),
		output:         &planBuf,
	}, root); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}
	if fake.writeRequests != 0 {
		t.Fatalf("dry-run sent %d write requests, want 0", fake.writeRequests)
	}
	planText := planBuf.String()
	for _, want := range []string{"appstore en-US APP_IPHONE_67: keep 2, upload 1, delete 1, reorder", "appstore en-US IPHONE_67: up to date (keep 1)"} {
		if !strings.Contains(planText, want) {
			t.Errorf("dry-run plan missing %q:\n%s", want, planText)
		}
	}

	// 4. Apply middle screenshot change: only 1 upload, 1 delete, 1 reorder, preserving exact [A, B2, C] order.
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("incremental publish failed: %v", err)
	}
	if fake.uploadCount != 1 || fake.deleteCount != 1 || fake.reorderCount != 1 {
		t.Fatalf("middle change counts = upload:%d delete:%d reorder:%d, want 1/1/1", fake.uploadCount, fake.deleteCount, fake.reorderCount)
	}
	wantUpdated := []string{mediaMD5Hex(shotA), mediaMD5Hex(shotB2), mediaMD5Hex(shotC)}
	if got := fake.setOrderChecksums("appScreenshotSets", "APP_IPHONE_67"); !slices.Equal(got, wantUpdated) {
		t.Fatalf("updated screenshot order = %v, want %v", got, wantUpdated)
	}

	// 5. Pure reorder ([C, A, B2]) + preview replacement: 0 screenshot uploads, 1 preview upload, 1 preview delete, 1 screenshot reorder.
	writeSingleLocaleListing(t, root,
		[]string{"screenshots/c.png", "screenshots/a.png", "screenshots/b.png"},
		[]string{"previews/demo.mp4"},
		nil, false,
	)
	writeFileBytes("store/en-US/previews/demo.mp4", prev2)
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("reorder + preview publish failed: %v", err)
	}
	if fake.uploadCount != 1 || fake.deleteCount != 1 || fake.reorderCount != 1 {
		t.Fatalf("reorder+preview counts = upload:%d delete:%d reorder:%d, want 1/1/1", fake.uploadCount, fake.deleteCount, fake.reorderCount)
	}
	wantReordered := []string{mediaMD5Hex(shotC), mediaMD5Hex(shotA), mediaMD5Hex(shotB2)}
	if got := fake.setOrderChecksums("appScreenshotSets", "APP_IPHONE_67"); !slices.Equal(got, wantReordered) {
		t.Fatalf("reordered screenshot order = %v, want %v", got, wantReordered)
	}
	if got := fake.setOrderChecksums("appPreviewSets", "IPHONE_67"); !slices.Equal(got, []string{mediaMD5Hex(prev2)}) {
		t.Fatalf("preview order = %v, want [%s]", got, mediaMD5Hex(prev2))
	}

	// 6. A remote asset in FAILED delivery state must be re-uploaded even when its checksum matches.
	fake.mu.Lock()
	setID := fake.setsByKey["appScreenshotSets:APP_IPHONE_67"]
	fake.sets[setID].items[1].state = "FAILED"
	fake.mu.Unlock()
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:          "appstore",
		appStoreClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("re-upload of FAILED asset failed: %v", err)
	}
	if fake.uploadCount != 1 || fake.deleteCount != 1 || fake.reorderCount != 1 {
		t.Fatalf("FAILED asset recovery counts = upload:%d delete:%d reorder:%d, want 1/1/1", fake.uploadCount, fake.deleteCount, fake.reorderCount)
	}
	if got := fake.setOrderChecksums("appScreenshotSets", "APP_IPHONE_67"); !slices.Equal(got, wantReordered) {
		t.Fatalf("order after FAILED recovery = %v, want %v", got, wantReordered)
	}
}

func TestAppStoreFullSetIncrementalSyncRespectsMaxCapacity(t *testing.T) {
	root := t.TempDir()
	var names []string
	var initialHashes []string
	for i := range appStoreMaxScreenshots {
		name := "screenshots/s" + strconv.Itoa(i) + ".png"
		names = append(names, name)
		data := makeMediaTestPNG(t, 1290, 2796, false, byte(i+1))
		initialHashes = append(initialHashes, mediaMD5Hex(data))
		p := filepath.Join(root, "store/en-US", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeSingleLocaleListing(t, root, names, nil, nil, false)
	fake := newFakeMediaAppStoreServer(t)

	if err := publishWithContext(t.Context(), publishOptions{store: "appstore", appStoreClient: fake.client()}, root); err != nil {
		t.Fatalf("initial 10-screenshot upload failed: %v", err)
	}

	// Replace slot 4 out of 10: must delete obsolete slot before uploading so the set never exceeds 10.
	replacement := makeMediaTestPNG(t, 1290, 2796, false, 99)
	if err := os.WriteFile(filepath.Join(root, "store/en-US/screenshots/s4.png"), replacement, 0o644); err != nil {
		t.Fatal(err)
	}
	initialHashes[4] = mediaMD5Hex(replacement)
	fake.resetCounters()

	if err := publishWithContext(t.Context(), publishOptions{store: "appstore", appStoreClient: fake.client()}, root); err != nil {
		t.Fatalf("full-set incremental update failed: %v", err)
	}
	if fake.uploadCount != 1 || fake.deleteCount != 1 || fake.reorderCount != 1 {
		t.Fatalf("full-set update counts = upload:%d delete:%d reorder:%d, want 1/1/1", fake.uploadCount, fake.deleteCount, fake.reorderCount)
	}
	if fake.maxSetSeen > appStoreMaxScreenshots {
		t.Fatalf("set exceeded max capacity %d (saw %d)", appStoreMaxScreenshots, fake.maxSetSeen)
	}
	if got := fake.setOrderChecksums("appScreenshotSets", "APP_IPHONE_67"); !slices.Equal(got, initialHashes) {
		t.Fatalf("full-set order mismatch:\ngot  %v\nwant %v", got, initialHashes)
	}
}

// fakeGooglePlayServer simulates stateful Android Publisher v3 edits and image sets with SHA-256 tracking.
type fakeGooglePlayServer struct {
	mu              sync.Mutex
	server          *httptest.Server
	nextID          int
	committed       map[string][]playRemoteImage // "lang/imageType" -> images
	draft           map[string][]playRemoteImage
	uploadCount     int
	deleteOneCount  int
	deleteAllCount  int
	commitCount     int
	discardEditHits int
}

func newFakeGooglePlayServer(t *testing.T) *fakeGooglePlayServer {
	t.Helper()
	f := &fakeGooglePlayServer{
		committed: map[string][]playRemoteImage{},
	}
	const editPrefix = "/androidpublisher/v3/applications/dev.example.orbit/edits"
	const uploadPrefix = "/upload/androidpublisher/v3/applications/dev.example.orbit/edits/edit-1/listings/"

	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == editPrefix:
			f.draft = make(map[string][]playRemoteImage, len(f.committed))
			for k, v := range f.committed {
				f.draft[k] = append([]playRemoteImage(nil), v...)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "edit-1"})

		case r.Method == http.MethodDelete && r.URL.Path == editPrefix+"/edit-1":
			f.draft = nil
			f.discardEditHits++
			w.WriteHeader(http.StatusNoContent)

		case r.Method == http.MethodPatch && r.URL.Path == editPrefix+"/edit-1/details":
			_ = json.NewEncoder(w).Encode(map[string]any{})

		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, editPrefix+"/edit-1/listings/"):
			_ = json.NewEncoder(w).Encode(map[string]any{})

		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, editPrefix+"/edit-1/listings/"):
			key := strings.TrimPrefix(r.URL.Path, editPrefix+"/edit-1/listings/")
			imgs := f.draft[key]
			if imgs == nil {
				imgs = []playRemoteImage{}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"images": imgs})

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, editPrefix+"/edit-1/listings/"):
			rest := strings.TrimPrefix(r.URL.Path, editPrefix+"/edit-1/listings/")
			parts := strings.Split(rest, "/")
			if len(parts) == 2 {
				key := parts[0] + "/" + parts[1]
				delete(f.draft, key)
				f.deleteAllCount++
			} else if len(parts) == 3 {
				key := parts[0] + "/" + parts[1]
				id := parts[2]
				f.draft[key] = slices.DeleteFunc(f.draft[key], func(img playRemoteImage) bool { return img.ID == id })
				f.deleteOneCount++
			}
			_ = json.NewEncoder(w).Encode(map[string]any{})

		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, uploadPrefix):
			key := strings.TrimPrefix(r.URL.Path, uploadPrefix)
			data, _ := io.ReadAll(r.Body)
			f.nextID++
			img := playRemoteImage{
				ID:     "img-" + strconv.Itoa(f.nextID),
				SHA256: mediaSHA256Hex(data),
			}
			f.draft[key] = append(f.draft[key], img)
			f.uploadCount++
			_ = json.NewEncoder(w).Encode(map[string]any{"image": img})

		case r.Method == http.MethodPost && r.URL.Path == editPrefix+"/edit-1:validate":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "edit-1"})

		case r.Method == http.MethodPost && r.URL.Path == editPrefix+"/edit-1:commit":
			f.committed = f.draft
			f.draft = nil
			f.commitCount++
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "edit-1"})

		default:
			t.Errorf("unexpected Google Play request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeGooglePlayServer) client() *googlePlayClient {
	return &googlePlayClient{baseURL: f.server.URL, uploadBaseURL: f.server.URL, httpClient: f.server.Client()}
}

func (f *fakeGooglePlayServer) resetCounters() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.uploadCount = 0
	f.deleteOneCount = 0
	f.deleteAllCount = 0
	f.commitCount = 0
	f.discardEditHits = 0
}

func (f *fakeGooglePlayServer) hashes(key string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	imgs := f.committed[key]
	out := make([]string, len(imgs))
	for i, img := range imgs {
		out[i] = img.SHA256
	}
	return out
}

func TestGooglePlayIncrementalMediaSyncAndDryRunPlan(t *testing.T) {
	root := t.TempDir()
	p1 := makeMediaTestPNG(t, 1080, 1920, false, 11)
	p2 := makeMediaTestPNG(t, 1080, 1920, false, 12)
	p3 := makeMediaTestPNG(t, 1080, 1920, false, 13)
	p3New := makeMediaTestPNG(t, 1080, 1920, false, 14)
	p2New := makeMediaTestPNG(t, 1080, 1920, false, 15)
	feature := makeMediaTestPNG(t, 1024, 500, false, 16)
	featureNew := makeMediaTestPNG(t, 1024, 500, false, 17)
	icon := makeMediaTestPNG(t, 512, 512, true, 18)

	writeSingleLocaleListing(t, root, nil, nil,
		[]string{"screenshots/p1.png", "screenshots/p2.png", "screenshots/p3.png"},
		true,
	)
	writeFileBytes := func(relPath string, data []byte) {
		p := filepath.Join(root, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFileBytes("store/en-US/screenshots/p1.png", p1)
	writeFileBytes("store/en-US/screenshots/p2.png", p2)
	writeFileBytes("store/en-US/screenshots/p3.png", p3)
	writeFileBytes("store/en-US/screenshots/feature.png", feature)
	writeFileBytes("store/en-US/screenshots/icon.png", icon)

	fake := newFakeGooglePlayServer(t)

	// 1. Initial upload: 3 screenshots + featureGraphic + icon = 5 uploads, 0 deletes.
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("initial play publish failed: %v", err)
	}
	if fake.uploadCount != 5 || fake.deleteOneCount != 0 || fake.deleteAllCount != 0 {
		t.Fatalf("initial play counts = upload:%d delOne:%d delAll:%d, want 5/0/0", fake.uploadCount, fake.deleteOneCount, fake.deleteAllCount)
	}

	// 2. Re-run unchanged: 0 uploads, 0 deletes.
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("unchanged play publish failed: %v", err)
	}
	if fake.uploadCount != 0 || fake.deleteOneCount != 0 || fake.deleteAllCount != 0 {
		t.Fatalf("unchanged play re-run mutated media: upload:%d delOne:%d delAll:%d, want 0/0/0", fake.uploadCount, fake.deleteOneCount, fake.deleteAllCount)
	}

	// 3. Change last screenshot (p3 -> p3New): dry-run reports keep 2, upload 1, delete 1 and discards temporary edit.
	writeFileBytes("store/en-US/screenshots/p3.png", p3New)
	fake.resetCounters()
	var planBuf bytes.Buffer
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		dryRun:           true,
		googlePlayClient: fake.client(),
		output:           &planBuf,
	}, root); err != nil {
		t.Fatalf("play dry-run failed: %v", err)
	}
	if fake.uploadCount != 0 || fake.commitCount != 0 || fake.discardEditHits != 1 {
		t.Fatalf("play dry-run side effects: upload:%d commit:%d discard:%d, want 0/0/1", fake.uploadCount, fake.commitCount, fake.discardEditHits)
	}
	for _, want := range []string{
		"play en-US phoneScreenshots: keep 2, upload 1, delete 1",
		"play en-US featureGraphic: up to date (keep 1)",
		"play en-US icon: up to date (keep 1)",
	} {
		if !strings.Contains(planBuf.String(), want) {
			t.Errorf("play dry-run plan missing %q:\n%s", want, planBuf.String())
		}
	}

	// 4. Apply change to last screenshot: uploads ONLY 1 file, deletes ONLY 1 image by ID, keeps [p1, p2, p3New].
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("play incremental update (last) failed: %v", err)
	}
	if fake.uploadCount != 1 || fake.deleteOneCount != 1 || fake.deleteAllCount != 0 {
		t.Fatalf("last-screenshot change counts = upload:%d delOne:%d delAll:%d, want 1/1/0", fake.uploadCount, fake.deleteOneCount, fake.deleteAllCount)
	}
	wantLast := []string{mediaSHA256Hex(p1), mediaSHA256Hex(p2), mediaSHA256Hex(p3New)}
	if got := fake.hashes("en-US/phoneScreenshots"); !slices.Equal(got, wantLast) {
		t.Fatalf("play order after last change = %v, want %v", got, wantLast)
	}

	// 5. Change middle screenshot (p2 -> p2New): keeps p1 untouched, deletes p2+p3New by ID and uploads p2New+p3New to preserve order [p1, p2New, p3New].
	writeFileBytes("store/en-US/screenshots/p2.png", p2New)
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("play incremental update (middle) failed: %v", err)
	}
	if fake.uploadCount != 2 || fake.deleteOneCount != 2 || fake.deleteAllCount != 0 {
		t.Fatalf("middle-screenshot change counts = upload:%d delOne:%d delAll:%d, want 2/2/0", fake.uploadCount, fake.deleteOneCount, fake.deleteAllCount)
	}
	wantMid := []string{mediaSHA256Hex(p1), mediaSHA256Hex(p2New), mediaSHA256Hex(p3New)}
	if got := fake.hashes("en-US/phoneScreenshots"); !slices.Equal(got, wantMid) {
		t.Fatalf("play order after middle change = %v, want %v", got, wantMid)
	}

	// 6. Change featureGraphic only: screenshots and icon stay untouched; only featureGraphic is replaced.
	writeFileBytes("store/en-US/screenshots/feature.png", featureNew)
	fake.resetCounters()
	if err := publishWithContext(t.Context(), publishOptions{
		store:            "play",
		googlePlayClient: fake.client(),
	}, root); err != nil {
		t.Fatalf("play featureGraphic update failed: %v", err)
	}
	if fake.uploadCount != 1 || fake.deleteAllCount != 1 || fake.deleteOneCount != 0 {
		t.Fatalf("featureGraphic change counts = upload:%d delAll:%d delOne:%d, want 1/1/0", fake.uploadCount, fake.deleteAllCount, fake.deleteOneCount)
	}
	if got := fake.hashes("en-US/featureGraphic"); !slices.Equal(got, []string{mediaSHA256Hex(featureNew)}) {
		t.Fatalf("featureGraphic hash = %v, want [%s]", got, mediaSHA256Hex(featureNew))
	}
}
