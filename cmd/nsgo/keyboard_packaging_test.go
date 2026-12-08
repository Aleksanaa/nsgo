package main

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

func TestIOSKeyboardInfoPlist(t *testing.T) {
	p := &project{
		Name:    "Pinyin",
		ID:      "dev.example.pinyin",
		Version: "1.2.3",
		Keyboard: &projectcfg.Keyboard{
			Main:         "./cmd/keyboard",
			ID:           "dev.example.pinyin.keyboard",
			Name:         "Pinyin Keyboard",
			Language:     "zh-Hans",
			OpenAccess:   true,
			ASCIICapable: new(false),
		},
	}
	info := iosKeyboardInfo(p, map[string]any{"DTPlatformName": "iphonesimulator"})
	if info["CFBundleIdentifier"] != "dev.example.pinyin.keyboard" {
		t.Fatalf("CFBundleIdentifier = %v", info["CFBundleIdentifier"])
	}
	if info["CFBundleExecutable"] != keyboardExecutable {
		t.Fatalf("CFBundleExecutable = %v", info["CFBundleExecutable"])
	}
	ext, _ := info["NSExtension"].(map[string]any)
	if ext["NSExtensionPointIdentifier"] != "com.apple.keyboard-service" {
		t.Fatalf("NSExtensionPointIdentifier = %v", ext["NSExtensionPointIdentifier"])
	}
	if ext["NSExtensionPrincipalClass"] != keyboardPrincipalClass {
		t.Fatalf("NSExtensionPrincipalClass = %v", ext["NSExtensionPrincipalClass"])
	}
	attrs, _ := ext["NSExtensionAttributes"].(map[string]any)
	if attrs["PrimaryLanguage"] != "zh-Hans" || attrs["RequestsOpenAccess"] != true || attrs["IsASCIICapable"] != false {
		t.Fatalf("NSExtensionAttributes = %+v", attrs)
	}

	exts := iosSigningExtensions(p, iOS)
	found := false
	for _, e := range exts {
		if e.ID == "dev.example.pinyin.keyboard" && e.Name == keyboardExecutable {
			found = true
		}
	}
	if !found {
		t.Fatalf("iosSigningExtensions missing keyboard: %+v", exts)
	}
}

func TestMacKeyboardInfoPlist(t *testing.T) {
	p := &project{
		Name:    "Pinyin",
		ID:      "dev.example.pinyin",
		Version: "1.0.0",
		Keyboard: &projectcfg.Keyboard{
			Main:     "./cmd/keyboard",
			ID:       "dev.example.pinyin.keyboard",
			Name:     "Pinyin IME",
			Language: "zh-Hans",
		},
	}
	raw := string(macKeyboardInfo(p, "13.0"))
	for _, want := range []string{
		"<key>LSBackgroundOnly</key>\n\t<true/>",
		"<key>InputMethodConnectionName</key>\n\t<string>dev.example.pinyin.keyboard_Connection</string>",
		"<key>InputMethodServerControllerClass</key>\n\t<string>NSGoIMKController</string>",
		"<key>TISIntendedLanguage</key>\n\t<string>zh-Hans</string>",
		"<string>Hans</string>",
		"<string>smSimpChinese</string>",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("macKeyboardInfo missing %s\n%s", want, raw)
		}
	}
	if got := macKeyboardAppPath("/tmp/Pinyin.app", p); got != filepath.Join("/tmp/Pinyin.app", "Contents", "Library", "Input Methods", "Pinyin IME.app") {
		t.Errorf("macKeyboardAppPath = %q", got)
	}
}

func TestLinuxIBusComponentXMLAndPackageFiles(t *testing.T) {
	dir := t.TempDir()
	p := &project{
		Dir:     dir,
		Name:    "Pinyin",
		ID:      "dev.example.pinyin",
		Version: "1.0.0",
		Keyboard: &projectcfg.Keyboard{
			Main:        "./cmd/keyboard",
			ID:          "dev.example.pinyin.keyboard",
			Name:        "Pinyin IME",
			Language:    "zh-Hans",
			Layout:      "us",
			Symbol:      "拼",
			Description: "Chinese & Pinyin <IME>",
		},
	}
	xmlBytes := ibusComponentXML(p, "/opt/pinyin/pinyin-keyboard")
	var parsed struct {
		Name        string `xml:"name"`
		Description string `xml:"description"`
		Exec        string `xml:"exec"`
		Engines     struct {
			Engine struct {
				Name     string `xml:"name"`
				Language string `xml:"language"`
				Layout   string `xml:"layout"`
				Longname string `xml:"longname"`
				Symbol   string `xml:"symbol"`
			} `xml:"engine"`
		} `xml:"engines"`
	}
	if err := xml.Unmarshal(xmlBytes, &parsed); err != nil {
		t.Fatalf("invalid XML: %v\n%s", err, xmlBytes)
	}
	if parsed.Name != "dev.example.pinyin.keyboard" || parsed.Exec != "/opt/pinyin/pinyin-keyboard --ibus" {
		t.Fatalf("component = %+v", parsed)
	}
	if parsed.Description != "Chinese & Pinyin <IME>" {
		t.Fatalf("description = %q", parsed.Description)
	}
	eng := parsed.Engines.Engine
	if eng.Language != "zh" || eng.Layout != "us" || eng.Longname != "Pinyin IME" || eng.Symbol != "拼" {
		t.Fatalf("engine = %+v", eng)
	}

	// Verify Linux package files place IBus XML in usr/share/ibus/component/ and symlink the keyboard binary.
	outDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(outDir, "Pinyin"), []byte("app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "pinyin-keyboard"), []byte("kb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, p.ID+".ibus.xml"), xmlBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := linuxPackageFiles(p, outDir)
	if err != nil {
		t.Fatalf("linuxPackageFiles: %v", err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.name)
	}
	if !slices.Contains(names, "usr/share/ibus/component/dev.example.pinyin.xml") {
		t.Errorf("missing IBus component XML in package files: %v", names)
	}
	if !slices.Contains(names, "usr/bin/pinyin-keyboard") {
		t.Errorf("missing keyboard binary symlink in package files: %v", names)
	}
	if slices.Contains(names, "opt/pinyin/dev.example.pinyin.ibus.xml") {
		t.Errorf("raw .ibus.xml leaked into /opt: %v", names)
	}
	_, rec := p.linuxRequirements("amd64")
	if !slices.Contains(rec.Deb, "ibus") || !slices.Contains(rec.Arch, "ibus: input method engine") {
		t.Errorf("linuxRequirements recommends = %+v, want ibus", rec)
	}
}
