package android

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestAccessibilityPreferencesEnvironmentTail(t *testing.T) {
	testhost.RequireSource(t)

	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int{
		"A11Y_CAPTIONS":       a11yCaptions,
		"A11Y_MONO_AUDIO":     a11yMonoAudio,
		"A11Y_SWITCH_CONTROL": a11ySwitchControl,
	} {
		re := regexp.MustCompile(`static final int ` + name + ` = (\d+);`)
		m := re.FindSubmatch(protocol)
		if m == nil || string(m[1]) != strconv.Itoa(want) {
			t.Fatalf("Protocol.java %s = %q, want %d", name, m, want)
		}
	}

	view, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	viewSrc := string(view)
	for _, needle := range []string{
		"Protocol.A11Y_CAPTIONS",
		"Protocol.A11Y_MONO_AUDIO",
		"Protocol.A11Y_SWITCH_CONTROL",
		"CaptioningManager",
		"addCaptioningChangeListener",
		"removeCaptioningChangeListener",
		`"master_mono"`,
		"ENABLED_ACCESSIBILITY_SERVICES",
		"addAccessibilityStateChangeListener",
		"removeAccessibilityStateChangeListener",
	} {
		if !strings.Contains(viewSrc, needle) {
			t.Errorf("NsgoView.java missing %s", needle)
		}
	}

	writePrefix := func() writer {
		var w writer
		writeBaseEnvironment(&w, "en-US")
		w.byte(1)
		for range 4 {
			w.str("")
		}
		w.byte(capExtendedMessages) // third
		w.flags(false)              // no display
		w.str("")                   // openedURL
		w.byte(0)                   // fourth
		w.byte(capWebSnapshot)      // fifth
		return w
	}

	// Legacy runtime ending at the fifth capability byte leaves the new preferences false.
	legacy := writePrefix()
	lr := reader{buf: legacy.buf}
	if got := readEnvironment(&lr); got.Captions || got.MonoAudio || got.SwitchControl || len(lr.buf) != 0 {
		t.Fatalf("legacy tail = captions:%v mono:%v switch:%v remaining:%d", got.Captions, got.MonoAudio, got.SwitchControl, len(lr.buf))
	}

	// Every combination of the three Android accessibility bits decodes cleanly.
	for mask := range byte(8) {
		w := writePrefix()
		w.byte(0) // interfaceOrientation
		w.byte(mask)
		r := reader{buf: w.buf}
		got := readEnvironment(&r)
		wantCaptions := mask&a11yCaptions != 0
		wantMono := mask&a11yMonoAudio != 0
		wantSwitch := mask&a11ySwitchControl != 0
		if got.Captions != wantCaptions || got.MonoAudio != wantMono || got.SwitchControl != wantSwitch ||
			got.DifferentiateWithoutColor || got.DimFlashingLights || len(r.buf) != 0 {
			t.Errorf("mask %03b: got captions=%v mono=%v switch=%v diffColor=%v dimFlash=%v rem=%d",
				mask, got.Captions, got.MonoAudio, got.SwitchControl, got.DifferentiateWithoutColor, got.DimFlashingLights, len(r.buf))
		}
	}
}
