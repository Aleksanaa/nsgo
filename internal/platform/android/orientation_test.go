package android

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestInterfaceOrientationEnvironmentTail(t *testing.T) {
	buildEnv := func(withFifth bool, withOrient bool, orient byte) []byte {
		var w writer
		writeBaseEnvironment(&w, "en-US")
		w.byte(1)
		for range 4 {
			w.str("")
		}
		w.byte(capExtendedMessages)
		w.flags(false) // no display
		w.str("")      // openedURL
		w.byte(0)      // fourth capability byte
		if withFifth {
			w.byte(capWebSnapshot | capWebSubresources | capNowPlaying)
		}
		if withOrient {
			w.byte(orient)
		}
		return w.buf
	}

	// Older runtimes ending at the fourth or fifth capability byte report 0.
	for _, tc := range []struct {
		name string
		buf  []byte
	}{
		{"ends at fourth", buildEnv(false, false, 0)},
		{"ends at fifth", buildEnv(true, false, 0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := reader{buf: tc.buf}
			if got := readEnvironment(&r); got.InterfaceOrientation != 0 || len(r.buf) != 0 {
				t.Fatalf("InterfaceOrientation=%v, tail=%d; want 0, 0", got.InterfaceOrientation, len(r.buf))
			}
		})
	}

	cases := []struct {
		raw  byte
		want driver.Orientation
	}{
		{0, 0},
		{byte(driver.OrientationPortrait), driver.OrientationPortrait},
		{byte(driver.OrientationPortraitUpsideDown), driver.OrientationPortraitUpsideDown},
		{byte(driver.OrientationLandscapeLeft), driver.OrientationLandscapeLeft},
		{byte(driver.OrientationLandscapeRight), driver.OrientationLandscapeRight},
		{byte(driver.OrientationLandscape), 0},
		{0xff, 0},
	}
	for _, tc := range cases {
		buf := buildEnv(true, true, tc.raw)
		r := reader{buf: buf}
		got := readEnvironment(&r)
		if got.InterfaceOrientation != tc.want || len(r.buf) != 0 {
			t.Errorf("readEnvironment raw=%d: InterfaceOrientation=%v, tail=%d; want %v, 0", tc.raw, got.InterfaceOrientation, len(r.buf), tc.want)
		}

		// Also verify readResize carries the orientation byte with the size.
		var rw writer
		rw.floats(844, 390)
		rw.u32(0) // no folds
		rw.buf = append(rw.buf, buf...)
		rr := reader{buf: rw.buf}
		size, _, env := readResize(&rr)
		if size != (driver.Size{Width: 844, Height: 390}) || env == nil || env.InterfaceOrientation != tc.want || len(rr.buf) != 0 {
			t.Errorf("readResize raw=%d: size=%v env=%+v tail=%d; want orient %v", tc.raw, size, env, len(rr.buf), tc.want)
		}
	}

	// Keep Protocol.java constants and NsgoView.java's environment writer in sync with Go.
	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	for pattern, want := range map[string]driver.Orientation{
		`static final int ORIENTATION_PORTRAIT = (\d+);`:             driver.OrientationPortrait,
		`static final int ORIENTATION_PORTRAIT_UPSIDE_DOWN = (\d+);`: driver.OrientationPortraitUpsideDown,
		`static final int ORIENTATION_LANDSCAPE_LEFT = (\d+);`:       driver.OrientationLandscapeLeft,
		`static final int ORIENTATION_LANDSCAPE_RIGHT = (\d+);`:      driver.OrientationLandscapeRight,
	} {
		m := regexp.MustCompile(pattern).FindSubmatch(protocol)
		if m == nil || string(m[1]) != strconv.Itoa(int(want)) {
			t.Errorf("Protocol.java %s = %q, want %d", pattern, m, want)
		}
	}
	view, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`d\.writeByte\(interfaceOrientation\(config, idiom\)\);`).Match(view) {
		t.Error("NsgoView.environmentPayload does not write interfaceOrientation(config, idiom)")
	}
}

func TestProtocolInterfaceOrientationJava(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	checkSrc := filepath.Join(dir, "OrientationCheck.java")
	const code = `package dev.oneo.nsgo;

public final class OrientationCheck {
    private static void check(int rotation, boolean portrait, int want) {
        int got = Protocol.interfaceOrientation(rotation, portrait);
        if (got != want) {
            throw new AssertionError("rotation=" + rotation + " portrait=" + portrait + " got=" + got + " want=" + want);
        }
    }

    public static void main(String[] args) {
        // Portrait-natural phone:
        check(0, true, Protocol.ORIENTATION_PORTRAIT);
        check(1, false, Protocol.ORIENTATION_LANDSCAPE_RIGHT);
        check(2, true, Protocol.ORIENTATION_PORTRAIT_UPSIDE_DOWN);
        check(3, false, Protocol.ORIENTATION_LANDSCAPE_LEFT);
        // Landscape-natural tablet:
        check(0, false, Protocol.ORIENTATION_LANDSCAPE_RIGHT);
        check(1, true, Protocol.ORIENTATION_PORTRAIT_UPSIDE_DOWN);
        check(2, false, Protocol.ORIENTATION_LANDSCAPE_LEFT);
        check(3, true, Protocol.ORIENTATION_PORTRAIT);
        // Unknown rotation:
        check(4, true, 0);
        check(-1, false, 0);
    }
}
`
	if err := os.WriteFile(checkSrc, []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, "-d", dir,
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"), checkSrc).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.OrientationCheck").CombinedOutput(); err != nil {
		t.Fatalf("java: %v\n%s", err, out)
	}
}
