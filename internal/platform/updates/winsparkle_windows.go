package updates

import "strings"

// WinSparkleLanguage maps the catalog language an app shows to the name WinSparkle's win_sparkle_set_lang takes for a translation WinSparkle 0.9.4 ships, or to "en" for English, the language its own strings are written in. An empty result, for an app without catalogs or a language WinSparkle does not translate, leaves WinSparkle to follow the Windows UI language, as it does when no language is set: once one is set, WinSparkle shows English rather than that default when it lacks the translation.
//
// The names are in lower case, as zh_cn: wxWidgets lists the translations WinSparkle.dll holds by their resource names, which it lowers, and compares the language set with them case-sensitively, so zh_CN, as the translation's file is named, finds none and shows English.
func WinSparkleLanguage(tag string) string {
	s := strings.TrimSpace(tag)
	if s == "" {
		return ""
	}
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 0 {
		return ""
	}
	for _, p := range parts {
		if p == "" {
			return ""
		}
		for i := range len(p) {
			c := p[i]
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
				return ""
			}
		}
	}
	base := strings.ToLower(parts[0])
	if len(base) < 2 || len(base) > 3 {
		return ""
	}
	for i := range len(base) {
		if base[i] < 'a' || base[i] > 'z' {
			return ""
		}
	}
	// Legacy BCP 47 aliases WinSparkle maps.
	switch base {
	case "iw":
		base = "he"
	case "in":
		base = "id"
	}
	var script, region string
	for _, p := range parts[1:] {
		if len(p) == 1 {
			break // extension / private-use subtag
		}
		if script == "" && len(p) == 4 && isASCIIAlpha(p) {
			script = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
			continue
		}
		if region == "" && ((len(p) == 2 && isASCIIAlpha(p)) || (len(p) == 3 && isASCIIDigits(p))) {
			region = strings.ToUpper(p)
			continue
		}
	}
	switch base {
	case "en":
		return "en"
	case "zh":
		switch script {
		case "Hans":
			return "zh_cn"
		case "Hant":
			return "zh_tw"
		case "":
			switch region {
			case "TW", "HK", "MO":
				return "zh_tw"
			default:
				return "zh_cn"
			}
		}
		return ""
	case "pt":
		if region == "PT" {
			return "pt_pt"
		}
		return "pt_br"
	case "sr":
		if script == "Latn" {
			return "sr@latin"
		}
		return "sr"
	case "no":
		// Norwegian's written Bokmål, the translation WinSparkle has.
		return "nb"
	case "ca":
		return "ca_es"
	case "fy":
		return "fy_nl"
	case "gl":
		return "gl_es"
	}
	if _, ok := winSparkleTranslations[base]; ok {
		return base
	}
	return ""
}

func isASCIIAlpha(s string) bool {
	for i := range len(s) {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}

func isASCIIDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// winSparkleTranslations are the translations WinSparkle 0.9.4 ships named by language alone (its translations directory); those named with a region or script are mapped above.
var winSparkleTranslations = map[string]struct{}{
	"af": {}, "ar": {}, "be": {}, "bg": {}, "bs": {}, "co": {}, "cs": {},
	"da": {}, "de": {}, "el": {}, "es": {}, "et": {}, "eu": {}, "fi": {},
	"fr": {}, "ga": {}, "he": {}, "hr": {}, "hu": {}, "hy": {}, "id": {},
	"is": {}, "it": {}, "ja": {}, "ka": {}, "kk": {}, "ko": {}, "lt": {},
	"nb": {}, "nl": {}, "pl": {}, "ru": {}, "sk": {}, "sv": {}, "th": {},
	"tr": {}, "ug": {}, "uk": {}, "uz": {},
}
