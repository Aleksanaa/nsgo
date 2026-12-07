// Package keystroke splits a keyboard shortcut's stroke into its modifiers and key name. It imports only the standard library, so the nsgo tool and base/terminal share the runtime's spelling without linking internal/driver.
package keystroke

import "strings"

// Split separates one stroke's modifiers from its key name, without normalizing their case or aliases. Spaces around "+" are optional. A final literal plus is written "+" on its own or "++" after a modifier.
func Split(key string) (mods []string, name string) {
	key = strings.ReplaceAll(key, " ", "")
	if key == "+" {
		return nil, key
	}
	if prefix, ok := strings.CutSuffix(key, "++"); ok {
		return strings.Split(prefix, "+"), "+"
	}
	if i := strings.LastIndexByte(key, '+'); i >= 0 {
		return strings.Split(key[:i], "+"), key[i+1:]
	}
	return nil, key
}
