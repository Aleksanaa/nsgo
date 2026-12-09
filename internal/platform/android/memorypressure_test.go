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

func TestMemoryPressureProtocolAndCapability(t *testing.T) {
	testhost.RequireSource(t)

	if capTrimMemory == 0 || capTrimMemory&(capTrimMemory-1) != 0 {
		t.Fatalf("capTrimMemory %d is not a single bit", capTrimMemory)
	}
	if capTrimMemory&(capWebSnapshot|capWebSubresources|capNowPlaying|capAgeSignals|capAttest) != 0 {
		t.Fatalf("capTrimMemory %d collides with existing fifth capability bits", capTrimMemory)
	}

	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	goSrc, err := os.ReadFile("android.go")
	if err != nil {
		t.Fatal(err)
	}

	checkJavaConst := func(name string, want int) {
		t.Helper()
		re := regexp.MustCompile(`static final int ` + name + ` = (\d+);`)
		m := re.FindSubmatch(protocol)
		if m == nil || string(m[1]) != strconv.Itoa(want) {
			t.Fatalf("Protocol.java %s = %q, want %d", name, m, want)
		}
	}
	checkJavaConst("CAP_TRIM_MEMORY", capTrimMemory)
	checkJavaConst("MEMORY_PRESSURE_WARNING", int(driver.MemoryPressureWarning))
	checkJavaConst("MEMORY_PRESSURE_CRITICAL", int(driver.MemoryPressureCritical))

	goMsg := regexp.MustCompile(`msgMemoryPressure\s*=\s*(\d+)`).FindSubmatch(goSrc)
	if goMsg == nil {
		t.Fatal("android.go lacks msgMemoryPressure")
	}
	msgNum, _ := strconv.Atoi(string(goMsg[1]))
	checkJavaConst("MEMORY_PRESSURE", msgNum)

	goExt := regexp.MustCompile(`extTrimMemory\s*=\s*(\d+)`).FindSubmatch(goSrc)
	if goExt == nil {
		t.Fatal("android.go lacks extTrimMemory")
	}
	extNum, _ := strconv.Atoi(string(goExt[1]))
	checkJavaConst("EXT_TRIM_MEMORY", extNum)

	engineSrc, err := os.ReadFile("java/dev/oneo/nsgo/NsgoEngine.java")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"registerComponentCallbacks", "unregisterComponentCallbacks", "onTrimMemory", "onLowMemory", "Protocol.MEMORY_PRESSURE"} {
		if !strings.Contains(string(engineSrc), want) {
			t.Errorf("NsgoEngine.java missing %q", want)
		}
	}

	viewSrc, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Protocol.CAP_TRIM_MEMORY", "Protocol.EXT_TRIM_MEMORY", "canvasImages.trim()"} {
		if !strings.Contains(string(viewSrc), want) {
			t.Errorf("NsgoView.java missing %q", want)
		}
	}

	for _, c := range []struct {
		third, fifth byte
		want         bool
	}{
		{capExtendedMessages, 0, false},
		{0, capTrimMemory, false},
		{capExtendedMessages, capTrimMemory, true},
	} {
		if got := trimMemorySupported(c.third, c.fifth); got != c.want {
			t.Errorf("trimMemorySupported(%d, %d) = %v, want %v", c.third, c.fifth, got, c.want)
		}
	}
}

func TestReadMemoryPressure(t *testing.T) {
	cases := []struct {
		buf  []byte
		want driver.MemoryPressure
		ok   bool
	}{
		{nil, 0, false},
		{[]byte{0}, 0, false},
		{[]byte{1}, driver.MemoryPressureWarning, true},
		{[]byte{2}, driver.MemoryPressureCritical, true},
		{[]byte{3}, 0, false},
	}
	for _, c := range cases {
		r := reader{buf: c.buf}
		got, ok := readMemoryPressure(&r)
		if got != c.want || ok != c.ok {
			t.Errorf("readMemoryPressure(%v) = (%v, %v), want (%v, %v)", c.buf, got, ok, c.want, c.ok)
		}
	}
}
