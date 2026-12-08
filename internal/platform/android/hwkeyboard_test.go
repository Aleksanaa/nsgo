package android

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestHardwareKeyboardCapabilityAndProtocol(t *testing.T) {
	testhost.RequireSource(t)

	if capHardwareKeyboard == 0 || capHardwareKeyboard&(capHardwareKeyboard-1) != 0 {
		t.Fatalf("capHardwareKeyboard %d is not a single bit of the fifth capability byte", capHardwareKeyboard)
	}
	if capHardwareKeyboard&(capWebSnapshot|capWebSubresources|capNowPlaying|capAgeSignals|capAttest|capTrimMemory) != 0 {
		t.Fatalf("capHardwareKeyboard %d collides with existing fifth capability byte bits", capHardwareKeyboard)
	}

	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`static final int CAP_HARDWARE_KEYBOARD = (\d+);`)
	m := re.FindSubmatch(protocol)
	if m == nil || string(m[1]) != strconv.Itoa(capHardwareKeyboard) {
		t.Fatalf("Protocol.java CAP_HARDWARE_KEYBOARD = %q, want %d", m, capHardwareKeyboard)
	}

	view, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	viewSrc := string(view)
	for _, want := range []string{
		"Configuration.KEYBOARD_QWERTY",
		"Configuration.HARDKEYBOARDHIDDEN_NO",
		"hasHardwareKeyboard(config)",
		"Protocol.CAP_HARDWARE_KEYBOARD",
	} {
		if !strings.Contains(viewSrc, want) {
			t.Errorf("NsgoView.java is missing %q", want)
		}
	}

	encodeEnv := func(includeFifth bool, fifth byte) []byte {
		var w writer
		w.floats(0, 0, 0, 0, 0, 1, 2) // safe area, keyboard, fontScale, pixelRatio
		w.byte(0)                     // flags
		w.byte(0)                     // more
		w.byte(byte(driver.IdiomTablet))
		w.str("en-US")
		w.str("")
		w.str("")
		w.floats(44, 88)
		w.u32(34)
		w.byte(1) // thermal
		w.byte(1) // low power
		w.byte(0) // first day of week
		for range 4 {
			w.str("") // hour cycle, measurement, temperature, region
		}
		w.byte(capExtendedMessages)
		w.flags(false) // no display
		w.str("")      // openedURL
		w.byte(0)      // fourth capability byte
		if includeFifth {
			w.byte(fifth)
		}
		return w.buf
	}

	for _, tc := range []struct {
		name         string
		includeFifth bool
		fifth        byte
		want         bool
	}{
		{"legacy runtime without fifth byte", false, 0, false},
		{"detached", true, capWebSnapshot | capWebSubresources | capNowPlaying, false},
		{"attached", true, capWebSnapshot | capWebSubresources | capNowPlaying | capHardwareKeyboard, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := reader{buf: encodeEnv(tc.includeFifth, tc.fifth)}
			env := readEnvironment(&r)
			if env.HardwareKeyboard != tc.want {
				t.Errorf("readEnvironment HardwareKeyboard = %v, want %v", env.HardwareKeyboard, tc.want)
			}
			if len(r.buf) != 0 {
				t.Errorf("readEnvironment left %d trailing bytes", len(r.buf))
			}

			r2 := reader{buf: encodeEnv(tc.includeFifth, tc.fifth)}
			_, _, _ = readEnvironmentCapabilities(&r2)
			fifth := readFifthCapabilities(&r2)
			if got := fifth&capHardwareKeyboard != 0; got != tc.want {
				t.Errorf("readFifthCapabilities HardwareKeyboard = %v, want %v", got, tc.want)
			}
		})
	}
}
