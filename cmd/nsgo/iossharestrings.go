package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/cldr"
)

// shareCatalog is the package whose messages the share extension says, which an app's catalogs supply under its import path as they supply any of NSGo's.
const shareCatalog = nsgoModule + "/mobile/locales"

// shareCatalogSource and shareDefaultMessages mirror mobile/locales's share
// extension messages without importing mobile/locales (which imports core).
// TestIOSShareStringsMatchMobileLocales checks them against mobile/locales/*.yaml.
const shareCatalogSource = "en"

var shareDefaultLanguages = []string{"en", "ja", "zh-Hans"}

var shareDefaultMessages = map[string]map[string]string{
	"en": {
		"shareSaved":    "Saved. Open {app} to continue.",
		"shareFailed":   "{app} couldn't receive this. Try sharing it again.",
		"shareTooLarge": "This is too much to share at once. Share fewer or smaller items.",
		"shareDone":     "Done",
		"shareCancel":   "Cancel",
	},
	"ja": {
		"shareSaved":    "保存しました。続けるには{app}を開いてください。",
		"shareFailed":   "{app}で受け取れませんでした。もう一度共有してみてください。",
		"shareTooLarge": "一度に共有する内容が多すぎます。項目を減らすか、サイズを小さくして共有してください。",
		"shareDone":     "完了",
		"shareCancel":   "キャンセル",
	},
	"zh-Hans": {
		"shareSaved":    "已保存。打开{app}即可继续。",
		"shareFailed":   "{app}没能收到这些内容，请再分享一次。",
		"shareTooLarge": "一次分享的内容太多。请分享更少或更小的项目。",
		"shareDone":     "完成",
		"shareCancel":   "取消",
	},
}

// shareStrings are the share extension's Localizable.strings keys, by the mobile/locales message each says; appName is the app's name.
var shareStrings = []string{"appName", "shareSaved", "shareFailed", "shareTooLarge", "shareDone", "shareCancel"}

// writeShareStrings writes a Localizable.strings into the share extension's .lproj directory for each language the app shows, holding its name and the extension's words with the app named, which the extension reads by the user's languages as UIKit picks a bundle's localization. The words are mobile/locales', unless the app's catalogs supply them. It returns the source language, which the extension falls back to.
func writeShareStrings(p *project, appex string) (string, error) {
	source, langs := shareCatalogSource, []string{shareCatalogSource}
	supplied := map[string]map[string]*catalogMessage{}
	if p.I18n.Dir != "" && hasCatalogs(p.I18n.Dir) {
		c, ds := loadCatalog(p.I18n.Dir, p.I18n.Source)
		if err := ds.err(); err != nil {
			return "", err
		}
		source, langs = c.source, c.languages()
		for lang, f := range c.files {
			for _, s := range f.supplies {
				if s.importPath == shareCatalog {
					supplied[lang] = s.msgs
				}
			}
		}
	}
	names, err := p.appNames()
	if err != nil {
		return "", err
	}
	for _, lang := range langs {
		name := p.Name
		if names != nil {
			if n, ok := names.names[lang]; ok {
				name = n
			} else {
				name = names.names[names.source]
			}
		}
		texts, err := shareTexts(lang, name, supplied)
		if err != nil {
			return "", err
		}
		var b strings.Builder
		for _, key := range shareStrings {
			fmt.Fprintf(&b, "%s = %s;\n", appleString(key), appleString(texts[key]))
		}
		dir := filepath.Join(appex, lang+".lproj")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, "Localizable.strings"), []byte(b.String()), 0o644); err != nil {
			return "", err
		}
	}
	return source, nil
}

// shareTexts are the share extension's words in lang, looked up as the app's own code looks mobile/locales' up: in what the app supplies, then the catalog's own, along the language's CLDR parents, else in the source.
func shareTexts(lang, name string, supplied map[string]map[string]*catalogMessage) (map[string]string, error) {
	own := shareDefaultLanguages
	langs := slices.Clone(own)
	for l := range supplied {
		if !slices.Contains(langs, l) {
			langs = append(langs, l)
		}
	}
	slices.Sort(langs[len(own):])
	matched := lang
	if !cldr.IsPseudo(lang) {
		matched = cldr.MatchCatalog(langs, lang)
	}
	texts := map[string]string{"appName": name}
	for _, key := range shareStrings[1:] {
		found := false
		for l := matched; l != "" && !found; l = cldr.ParentLocale(l) {
			if m := supplied[l][key]; m != nil && (m.text != "" || len(m.parts) > 0) {
				text, err := shareText(m, name)
				if err != nil {
					return nil, err
				}
				texts[key], found = text, true
			} else if slices.Contains(own, l) {
				if msg, ok := shareDefaultMessages[l][key]; ok && msg != "" {
					texts[key], found = shareDefaultMessage(msg, name), true
				}
			}
		}
		if !found {
			texts[key] = shareDefaultMessage(shareDefaultMessages[shareCatalogSource][key], name)
		}
	}
	return texts, nil
}

// shareDefaultMessage formats one of mobile/locales' default share messages with name.
func shareDefaultMessage(tmpl, name string) string {
	return strings.ReplaceAll(tmpl, "{app}", name)
}

// shareText is a message the app supplies with {app} as its only argument, the app's name; the catalogs' checks have held it to the source's arguments.
func shareText(m *catalogMessage, name string) (string, error) {
	var b strings.Builder
	for _, part := range m.parts {
		switch part := part.(type) {
		case msgText:
			b.WriteString(string(part))
		case msgArg:
			if part.name != "app" || part.kind != "" {
				return "", fmt.Errorf("%s: the share extension writes only {app} in %s", shareCatalog, m.key)
			}
			b.WriteString(name)
		default:
			return "", fmt.Errorf("%s: the share extension writes %s without plurals or selects", shareCatalog, m.key)
		}
	}
	return b.String(), nil
}
