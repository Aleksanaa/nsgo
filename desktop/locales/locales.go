// Package locales says the words the backends show and announce in the language the app shows: those of the platforms' menus, the standard items' and the menus apps build around them, of macOS's permission guide, its panel with the titles of System Settings' privacy panes, the localized words core.KeyLabel shows for named keyboard keys, and the roles and states the screen readers of Android and Windows announce where the system has no word of its own. Apps supply other languages in their catalogs, under the key github.com/nsgo-dev/nsgo/desktop/locales.
package locales

import "github.com/nsgo-dev/nsgo/core"

//go:generate go tool nsgo i18n

func init() {
	core.SetKeyLabelLookup(keyLabel)
	core.SetAlertDismissLabelLookup(func(lang string) string { return In(lang).Ok() })
}

func keyLabel(key, lang string) string {
	msgs := In(lang)
	switch key {
	case "enter":
		return msgs.KeyEnter()
	case "escape":
		return msgs.KeyEscape()
	case "tab":
		return msgs.KeyTab()
	case "backspace":
		return msgs.KeyBackspace()
	case "delete":
		return msgs.KeyDelete()
	case "home":
		return msgs.KeyHome()
	case "end":
		return msgs.KeyEnd()
	case "pageup":
		return msgs.KeyPageUp()
	case "pagedown":
		return msgs.KeyPageDown()
	case "space":
		return msgs.KeySpace()
	}
	return ""
}
