package project

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"

	"golang.org/x/mod/module"
)

// Plugin is a tool plugin nsgo.yaml's plugins enables.
type Plugin struct {
	// Tool is the package path of the Go tool go.mod declares.
	Tool string
	// Name is the plugin's name: its tool's command name without a leading nsgo-, which names it in nsgo's output, its -plugin flags, its files and its dev server events.
	Name string
	// Settings is its value in nsgo.yaml as YAML decodes it into any: nil, a scalar, a list or a map[string]any.
	Settings any
}

// reservedPluginNames are the events nsgo dev's server sends of its own, which a plugin's events, named by the plugin, cannot be.
var reservedPluginNames = []string{"ok", "error", "reload", "devtools", "handoff"}

// PluginName is the name of the plugin whose tool is at path: the command name go tool knows it by, the path's last element or the one before a major version's, without a leading nsgo-.
func PluginName(p string) string {
	dir, elem := path.Split(p)
	if dir != "" && isMajorVersion(elem) {
		_, elem = path.Split(path.Dir(p))
	}
	return strings.TrimPrefix(elem, "nsgo-")
}

// isMajorVersion reports whether elem is a module path's major version suffix from v2 on, as v2 or v17.
func isMajorVersion(elem string) bool {
	if len(elem) < 2 || elem[0] != 'v' || elem[1] == '0' || elem == "v1" {
		return false
	}
	for _, r := range elem[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ParsePlugins reads nsgo.yaml's plugins in the order of their names.
func (c *Config) ParsePlugins() ([]Plugin, error) {
	var out []Plugin
	names := map[string]string{}
	for tool, node := range c.Plugins {
		if err := module.CheckImportPath(tool); err != nil {
			return nil, fmt.Errorf("nsgo.yaml: plugins: %q is not a tool's package path: %w", tool, err)
		}
		name := PluginName(tool)
		if !ValidCommandName(name) || slices.Contains(reservedPluginNames, name) {
			return nil, fmt.Errorf("nsgo.yaml: plugins: %s is no plugin's name; name the tool's package nsgo-<name> or <name>, with letters, digits, - and _, and not %s", tool, strings.Join(reservedPluginNames, ", "))
		}
		if other, ok := names[name]; ok {
			return nil, fmt.Errorf("nsgo.yaml: plugins: %s and %s are both named %s", min(tool, other), max(tool, other), name)
		}
		names[name] = tool
		var settings any
		if !node.IsZero() {
			if err := node.Decode(&settings); err != nil {
				return nil, fmt.Errorf("nsgo.yaml: plugins: %s: %w", tool, err)
			}
		}
		out = append(out, Plugin{Tool: tool, Name: name, Settings: settings})
	}
	slices.SortFunc(out, func(a, b Plugin) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}
