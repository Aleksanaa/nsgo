package android

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestHeaderSearchCapabilityMatchesProtocolJava(t *testing.T) {
	if capHeaderSearch == 0 || capHeaderSearch&(capHeaderSearch-1) != 0 {
		t.Fatalf("capHeaderSearch %d is not a single bit", capHeaderSearch)
	}
	if capHeaderSearch&(capCompressedETC2|capCompressedASTC|capWideColor|capScrollTarget|capImageStill|capDeviceCredential) != 0 {
		t.Fatalf("capHeaderSearch %d collides with sixth capability bits", capHeaderSearch)
	}
	testhost.RequireSource(t)
	src, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	checkConst := func(name string, want int) {
		t.Helper()
		re := regexp.MustCompile(name + `\s*=\s*(\d+)`)
		m := re.FindSubmatch(src)
		if m == nil || string(m[1]) != strconv.Itoa(want) {
			t.Fatalf("Protocol.java %s = %q, want %d", name, m, want)
		}
	}
	checkConst("CAP_HEADER_SEARCH", capHeaderSearch)
	checkConst("EVENT_SCREEN_SEARCH", int(driver.EventScreenSearch))
	checkConst("SCREEN_SEARCH_CHANGE", driver.ScreenSearchChange)
	checkConst("SCREEN_SEARCH_SUBMIT", driver.ScreenSearchSubmit)
	checkConst("SCREEN_SEARCH_CANCEL", driver.ScreenSearchCancel)
	checkConst("SCREEN_SEARCH_SCOPE", driver.ScreenSearchScope)
}

func TestWriteScreenConfigHeaderSearchGating(t *testing.T) {
	cfg := &driver.ScreenConfig{
		Title:        "Mail",
		TitleFills:   true,
		HeaderHeight: 64,
		Search: &driver.ScreenSearchConfig{
			Text:              "invoice",
			Placeholder:       "Search mail",
			HideWhenScrolling: true,
			Scopes:            []string{"All", "Unread"},
			SelectedScope:     1,
			TestID:            "mail-search",
		},
	}

	// Legacy runtime (sendHeaderSearch=false): bit 1 of flags2 stays 0 and no trailing search bytes are written.
	var legacy writer
	writeScreenConfig(&legacy, cfg, false)
	var withoutSearch writer
	noSearch := *cfg
	noSearch.Search = nil
	writeScreenConfig(&withoutSearch, &noSearch, true)
	if !bytes.Equal(legacy.buf, withoutSearch.buf) {
		t.Fatalf("legacy writeScreenConfig differed from Search=nil: %d vs %d bytes", len(legacy.buf), len(withoutSearch.buf))
	}

	// Capable runtime (sendHeaderSearch=true): bit 1 of flags2 is set and search fields follow LargeTitleFont.
	var modern writer
	writeScreenConfig(&modern, cfg, true)
	r := reader{modern.buf}
	if title := r.str(); title != "Mail" {
		t.Fatalf("title = %q", title)
	}
	_ = r.byte() // flags1
	flags2 := r.byte()
	if flags2&1 == 0 || flags2&2 == 0 {
		t.Fatalf("flags2 = %08b, want TitleFills (bit 0) and hasSearch (bit 1)", flags2)
	}
	_ = r.str()                         // backTitle
	_, _, _ = r.u32(), r.u32(), r.u32() // colors
	_, _, _ = r.u32(), r.u32(), r.u32() // left/right/titleView
	_ = r.points()                      // height
	for range 2 {                       // titleFont, largeTitleFont
		_ = r.str()
		_ = r.points()
		_, _ = r.byte(), r.byte()
		_ = r.byte()
	}
	text := r.str()
	placeholder := r.str()
	searchFlags := r.byte()
	scopeCount := int(r.u32())
	scopes := make([]string, scopeCount)
	for i := range scopeCount {
		scopes[i] = r.str()
	}
	selectedScope := int(r.u32())
	testID := r.str()
	if len(r.buf) != 0 {
		t.Fatalf("%d trailing bytes unread", len(r.buf))
	}
	if text != "invoice" || placeholder != "Search mail" || searchFlags&1 == 0 ||
		!slices.Equal(scopes, []string{"All", "Unread"}) || selectedScope != 1 || testID != "mail-search" {
		t.Fatalf("decoded search = (%q, %q, %08b, %v, %d, %q)", text, placeholder, searchFlags, scopes, selectedScope, testID)
	}
}

func TestHeaderJavaSearch(t *testing.T) {
	var w writer
	writeScreenConfig(&w, &driver.ScreenConfig{
		Title:        "Inbox",
		HeaderHeight: 64,
		Search: &driver.ScreenSearchConfig{
			Text:              "",
			Placeholder:       "Search inbox",
			HideWhenScrolling: true,
			Scopes:            []string{"All", "Unread"},
			SelectedScope:     0,
			TestID:            "inbox-search",
		},
	}, true)

	out := strings.TrimSpace(string(runJavaAlgorithm(t, "header", "HeaderSearchCheck", w.buf, "Header", "HeaderLayout", "Protocol")))
	want := strings.Join([]string{
		"hint=Search inbox tag=inbox-search",
		"change:apple",
		"submit:apple",
		"scope:1",
		"cancel:query=",
	}, "\n")
	if out != want {
		t.Fatalf("HeaderSearchCheck output:\n%s\nwant:\n%s", out, want)
	}
}
