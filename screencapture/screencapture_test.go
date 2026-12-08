package screencapture

import (
	"errors"
	"image"
	"io/fs"
	"path/filepath"
	"runtime"
	"testing"
)

func TestValidateOptions(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		ok   bool
	}{
		{"display only", Options{Display: "1"}, true},
		{"window only", Options{Window: 42}, true},
		{"neither display nor window", Options{}, false},
		{"both display and window", Options{Display: "1", Window: 42}, false},
		{"negative fps", Options{Display: "1", FPS: -1}, false},
		{"width without height", Options{Display: "1", Width: 640}, false},
		{"height without width", Options{Display: "1", Height: 360}, false},
		{"negative width", Options{Display: "1", Width: -640, Height: 360}, false},
		{"valid explicit size", Options{Display: "1", Width: 1280, Height: 720, FPS: 60}, true},
		{"valid region", Options{Display: "1", Region: image.Rect(10, 20, 310, 220)}, true},
		{"negative region origin", Options{Display: "1", Region: image.Rect(-5, 0, 100, 100)}, false},
		{"inverted region", Options{Display: "1", Region: image.Rectangle{Min: image.Pt(100, 100), Max: image.Pt(50, 50)}}, false},
		{"hevc codec", Options{Display: "1", Codec: CodecHEVC}, true},
		{"unknown codec", Options{Display: "1", Codec: Codec(99)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateOptions(tc.opts)
			if tc.ok && err != nil {
				t.Fatalf("validateOptions(%+v) = %v, want nil", tc.opts, err)
			}
			if !tc.ok && !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("validateOptions(%+v) = %v, want ErrInvalidOptions", tc.opts, err)
			}
		})
	}
}

func TestValidateRecordName(t *testing.T) {
	absMP4 := filepath.Join(t.TempDir(), "clip.mp4")
	cases := []struct {
		name    string
		input   string
		wantExt string
		wantErr error
	}{
		{"bare mp4", "capture.mp4", ".mp4", nil},
		{"bare mov uppercase", "Capture.MOV", ".mov", nil},
		{"bare m4v", "demo.m4v", ".m4v", nil},
		{"absolute mp4", absMP4, ".mp4", nil},
		{"empty", "", "", fs.ErrInvalid},
		{"hidden bare file", ".hidden.mp4", "", fs.ErrInvalid},
		{"relative subdir", "sub/clip.mp4", "", fs.ErrInvalid},
		{"nul byte", "clip\x00.mp4", "", fs.ErrInvalid},
		{"unsupported extension", "clip.avi", "", ErrInvalidOptions},
		{"no extension", "clip", "", ErrInvalidOptions},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ext, err := validateRecordName(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("validateRecordName(%q) err = %v, want %v", tc.input, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("validateRecordName(%q) unexpected error: %v", tc.input, err)
			}
			if ext != tc.wantExt {
				t.Fatalf("validateRecordName(%q) ext = %q, want %q", tc.input, ext, tc.wantExt)
			}
		})
	}
}

func TestResolveCaptureGeometry(t *testing.T) {
	t.Run("full display retina", func(t *testing.T) {
		crop, hasCrop, w, h, err := resolveCaptureGeometry(1440, 900, 2, Options{Display: "1"}, false)
		if err != nil {
			t.Fatal(err)
		}
		if hasCrop || crop != (image.Rectangle{}) {
			t.Fatalf("expected no crop, got hasCrop=%t crop=%v", hasCrop, crop)
		}
		if w != 2880 || h != 1800 {
			t.Fatalf("got %dx%d, want 2880x1800", w, h)
		}
	})

	t.Run("region cropped and clamped", func(t *testing.T) {
		crop, hasCrop, w, h, err := resolveCaptureGeometry(1000, 600, 2, Options{
			Display: "1",
			Region:  image.Rect(100, 50, 1200, 350),
		}, false)
		if err != nil {
			t.Fatal(err)
		}
		if !hasCrop || crop != image.Rect(100, 50, 1000, 350) {
			t.Fatalf("crop = %v (hasCrop=%t), want (100,50)-(1000,350)", crop, hasCrop)
		}
		if w != 1800 || h != 600 {
			t.Fatalf("got %dx%d, want 1800x600", w, h)
		}
	})

	t.Run("region outside target rejected", func(t *testing.T) {
		_, _, _, _, err := resolveCaptureGeometry(1000, 600, 1, Options{
			Display: "1",
			Region:  image.Rect(1200, 0, 1400, 200),
		}, false)
		if !errors.Is(err, ErrInvalidOptions) {
			t.Fatalf("err = %v, want ErrInvalidOptions", err)
		}
	})

	t.Run("odd dimensions rounded to even for recording", func(t *testing.T) {
		_, _, w, h, err := resolveCaptureGeometry(641, 361, 1, Options{Display: "1"}, true)
		if err != nil {
			t.Fatal(err)
		}
		if w != 642 || h != 362 {
			t.Fatalf("got %dx%d, want 642x362", w, h)
		}
	})

	t.Run("explicit output size overrides native", func(t *testing.T) {
		_, _, w, h, err := resolveCaptureGeometry(2560, 1440, 2, Options{Display: "1", Width: 1280, Height: 720}, true)
		if err != nil {
			t.Fatal(err)
		}
		if w != 1280 || h != 720 {
			t.Fatalf("got %dx%d, want 1280x720", w, h)
		}
	})
}

func TestCodecString(t *testing.T) {
	if got := CodecH264.String(); got != "h264" {
		t.Fatalf("CodecH264.String() = %q, want h264", got)
	}
	if got := CodecHEVC.String(); got != "hevc" {
		t.Fatalf("CodecHEVC.String() = %q, want hevc", got)
	}
}

func TestUnsupportedPlatformsReportErrUnsupported(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("darwin macOS 14+ supports screen capture")
	}
	if Supported(nil) {
		t.Fatal("Supported(nil) = true on unsupported platform")
	}
	var gotErr error
	Displays(nil, func(_ []Display, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Displays err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Windows(nil, func(_ []Window, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Windows err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Frames(nil, Options{Display: "1"}, func(Frame) {}, func(err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Frames err = %v, want ErrUnsupported", gotErr)
	}
	gotErr = nil
	Record(nil, filepath.Join(t.TempDir(), "out.mp4"), Options{Display: "1"}, func(_ Recording, err error) { gotErr = err })
	if !errors.Is(gotErr, ErrUnsupported) {
		t.Fatalf("Record err = %v, want ErrUnsupported", gotErr)
	}
}
