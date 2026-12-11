package locales_test

import (
	"os"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop/locales"
	"github.com/nsgo-dev/nsgo/i18n"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"go.yaml.in/yaml/v3"
)

func TestDesktopLocalesKeyCompleteness(t *testing.T) {
	testhost.RequireSource(t)

	readKeys := func(name string) map[string]bool {
		t.Helper()
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		keys := make(map[string]bool, len(doc))
		for k := range doc {
			keys[k] = true
		}
		return keys
	}

	enKeys := readKeys("en.yaml")
	for _, lang := range []string{"ja", "zh-Hans"} {
		keys := readKeys(lang + ".yaml")
		for k := range enKeys {
			if !keys[k] {
				t.Errorf("desktop/locales/%s.yaml is missing key %q", lang, k)
			}
		}
		for k := range keys {
			if !enKeys[k] {
				t.Errorf("desktop/locales/%s.yaml has extra key %q not in en.yaml", lang, k)
			}
		}
	}

	required := []string{
		"ok",
		"keyEnter", "keyEscape", "keyTab", "keyBackspace",
		"keyDelete", "keyHome", "keyEnd", "keyPageUp", "keyPageDown", "keySpace",
	}
	jaKeys := readKeys("ja.yaml")
	zhKeys := readKeys("zh-Hans.yaml")
	for _, k := range required {
		if !enKeys[k] {
			t.Errorf("desktop/locales/en.yaml is missing key %q", k)
		}
		if !jaKeys[k] {
			t.Errorf("desktop/locales/ja.yaml is missing key %q", k)
		}
		if !zhKeys[k] {
			t.Errorf("desktop/locales/zh-Hans.yaml is missing key %q", k)
		}
	}

	en := locales.In("en")
	xa := locales.In(i18n.PseudoAccents)
	for name, pair := range map[string][2]string{
		"Ok":           {en.Ok(), xa.Ok()},
		"KeyEnter":     {en.KeyEnter(), xa.KeyEnter()},
		"KeyEscape":    {en.KeyEscape(), xa.KeyEscape()},
		"KeyTab":       {en.KeyTab(), xa.KeyTab()},
		"KeyBackspace": {en.KeyBackspace(), xa.KeyBackspace()},
		"KeyDelete":    {en.KeyDelete(), xa.KeyDelete()},
		"KeyHome":      {en.KeyHome(), xa.KeyHome()},
		"KeyEnd":       {en.KeyEnd(), xa.KeyEnd()},
		"KeyPageUp":    {en.KeyPageUp(), xa.KeyPageUp()},
		"KeyPageDown":  {en.KeyPageDown(), xa.KeyPageDown()},
		"KeySpace":     {en.KeySpace(), xa.KeySpace()},
	} {
		if pair[0] == "" {
			t.Errorf("%s is empty in en", name)
		}
		if pair[1] == "" || pair[1] == pair[0] {
			t.Errorf("%s did not transform in en-XA: en=%q xa=%q", name, pair[0], pair[1])
		}
	}
}

func TestKeyLabelUsesDesktopLocales(t *testing.T) {
	locales.Supply("de", locales.Translation{
		Texts: map[string]string{
			"keyEnter":     "Eingabe",
			"keyEscape":    "Esc",
			"keyTab":       "Tab",
			"keyBackspace": "Rücktaste",
			"keyDelete":    "Entf",
			"keyHome":      "Pos1",
			"keyEnd":       "Ende",
			"keyPageUp":    "Bild↑",
			"keyPageDown":  "Bild↓",
			"keySpace":     "Leertaste",
		},
	})

	for _, c := range []struct {
		key   string
		os    core.OS
		apple bool
		lang  string
		want  string
	}{
		// Built-in English, Japanese and Simplified Chinese.
		{"space", core.OSMacOS, true, "en", "Space"},
		{"space", core.OSWindows, false, "en", "Space"},
		{"space", core.OSMacOS, true, "ja", "スペース"},
		{"mod+space", core.OSMacOS, true, "ja-JP", "⌘スペース"},
		{"enter", core.OSWindows, false, "ja", "Enter"},
		{"space", core.OSMacOS, true, "zh-Hans", "空格"},
		{"mod+space", core.OSMacOS, true, "zh-CN", "⌘空格"},
		{"enter", core.OSWindows, false, "zh-Hans", "回车"},
		{"backspace", core.OSLinux, false, "zh-Hans", "退格"},
		{"delete", core.OSWindows, false, "zh-Hans", "删除"},
		// Supplied German.
		{"space", core.OSMacOS, true, "de-DE", "Leertaste"},
		{"mod+space", core.OSMacOS, true, "de", "⌘Leertaste"},
		{"space", core.OSWindows, false, "de", "Leertaste"},
		{"mod+enter", core.OSWindows, false, "de", "Ctrl+Eingabe"},
		{"backspace", core.OSLinux, false, "de", "Rücktaste"},
		{"delete", core.OSWindows, false, "de", "Entf"},
		{"home", core.OSWindows, false, "de", "Pos1"},
		{"end", core.OSWindows, false, "de", "Ende"},
		{"pageup", core.OSWindows, false, "de", "Bild↑"},
		{"pagedown", core.OSWindows, false, "de", "Bild↓"},
		// Apple glyph forms stay unchanged in German and Chinese.
		{"enter", core.OSMacOS, true, "de", "↩"},
		{"escape", core.OSMacOS, true, "de", "⎋"},
		{"tab", core.OSMacOS, true, "de", "⇥"},
		{"backspace", core.OSMacOS, true, "de", "⌫"},
		{"delete", core.OSMacOS, true, "de", "⌦"},
		{"home", core.OSMacOS, true, "de", "↖"},
		{"end", core.OSMacOS, true, "de", "↘"},
		{"pageup", core.OSMacOS, true, "de", "⇞"},
		{"pagedown", core.OSMacOS, true, "de", "⇟"},
		{"mod+enter", core.OSMacOS, true, "zh-Hans", "⌘↩"},
		// Pseudo-locale transforms word labels, keeps Apple glyphs.
		{"enter", core.OSMacOS, true, i18n.PseudoAccents, "↩"},
		{"space", core.OSMacOS, true, i18n.PseudoAccents, locales.In(i18n.PseudoAccents).KeySpace()},
	} {
		if got := core.KeyLabel(c.key, c.os, c.apple, c.lang); got != c.want {
			t.Errorf("core.KeyLabel(%q, %s, apple=%v, %q) = %q, want %q", c.key, c.os, c.apple, c.lang, got, c.want)
		}
	}

	// Scope.KeyLabel follows the app's language and reacts to SetLocale.
	i18n.SetApp(i18n.NewCatalog("en", "de", "zh-Hans"))
	defer i18n.SetApp(nil)

	var root *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		return core.View{Children: []core.Node{
			core.Text{TestID: "space", ContentFunc: func() string { return cx.KeyLabel("space") }},
			core.Text{TestID: "enter", ContentFunc: func() string { return cx.KeyLabel("enter") }},
		}}
	}, nsgotest.Environment(core.Environment{OS: core.OSWindows, Locale: "de-DE"}))

	if !app.Exists("text:Leertaste") || !app.Exists("text:Eingabe") {
		t.Fatalf("expected German key labels\n%s", app.Dump())
	}

	root.SetLocale("zh-Hans")
	app.Settle()
	if !app.Exists("text:空格") || !app.Exists("text:回车") {
		t.Fatalf("expected Chinese key labels after SetLocale\n%s", app.Dump())
	}

	root.SetLocale("en")
	app.Settle()
	if !app.Exists("text:Space") || !app.Exists("text:Enter") {
		t.Fatalf("expected English key labels after SetLocale\n%s", app.Dump())
	}
}

func TestShowAlertEmptyActionsUsesDesktopLocales(t *testing.T) {
	locales.Supply("de", locales.Translation{
		Texts: map[string]string{"ok": "In Ordnung"},
	})
	i18n.SetApp(i18n.NewCatalog("en", "de", "zh-Hans"))
	defer i18n.SetApp(nil)

	var root *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		root = cx
		return core.View{}
	}, nsgotest.PendingAlerts(), nsgotest.Environment(core.Environment{OS: core.OSAndroid, Locale: "en"}))

	for _, tc := range []struct {
		locale string
		wantOK string
	}{
		{"en", "OK"},
		{"zh-Hans", "好"},
		{"de-DE", "In Ordnung"},
		{i18n.PseudoAccents, locales.In(i18n.PseudoAccents).Ok()},
	} {
		root.SetLocale(tc.locale)
		app.Settle()

		gotIndex := 99
		root.ShowAlert(core.AlertConfig{Title: "Saved"}, func(index int) { gotIndex = index })
		app.Settle()
		alerts := app.Alerts()
		if len(alerts) != 1 {
			t.Fatalf("%s: Alerts() = %d, want 1", tc.locale, len(alerts))
		}
		if len(alerts[0].Actions) != 1 || alerts[0].Actions[0].Label != tc.wantOK || !alerts[0].Cancelable {
			t.Fatalf("%s: alert = %+v, want 1 action %q and Cancelable=true", tc.locale, alerts[0], tc.wantOK)
		}
		app.Answer(0)
		if gotIndex != -1 {
			t.Fatalf("%s: pressing default dismissal button called done(%d), want -1", tc.locale, gotIndex)
		}
	}

	// base.ShowAlertDialog with no actions also shows a localized button and calls done("").
	root.SetLocale("zh-Hans")
	app.Settle()
	gotLabel := "unset"
	base.ShowAlertDialog(root, base.AlertDialog{Title: "Saved"}, func(label string) { gotLabel = label })
	app.Settle()
	alerts := app.Alerts()
	if len(alerts) != 1 || len(alerts[0].Actions) != 1 || alerts[0].Actions[0].Label != "好" {
		t.Fatalf("ShowAlertDialog alerts = %+v, want 1 action 好", alerts)
	}
	app.Answer(0)
	if gotLabel != "" {
		t.Fatalf("ShowAlertDialog with no actions answered %q, want empty string", gotLabel)
	}
}

// TestBuiltInAlertDismissLabelsMatchCatalog keeps the labels mini programs show, which do not link this catalog, saying what its ok message says.
func TestBuiltInAlertDismissLabelsMatchCatalog(t *testing.T) {
	for _, tag := range []string{"", "en", "en-US", "en-GB", "ja", "ja-JP", "zh", "zh-CN", "zh_CN", "zh-SG", "zh-Hans", "zh-Hans-HK", "zh-TW", "zh-HK", "zh-MO", "zh-Hant", "zh-Hant-CN", "fr-FR", "ko", "pt-BR"} {
		if got, want := driver.AlertDismissLabel(tag), locales.In(tag).Ok(); got != want {
			t.Errorf("driver.AlertDismissLabel(%q) = %q, want the catalog's %q", tag, got, want)
		}
	}
}
