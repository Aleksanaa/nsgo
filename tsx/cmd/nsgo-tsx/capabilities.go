package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/project"
	"github.com/nsgo-dev/nsgo/toolplugin"
	"github.com/nsgo-dev/nsgo/tsx/pkg"
)

// capabilities is the capabilities setting: what the app's TSX may reach once signed into a package (nsgo tsx publish), and under nsgo dev within limits. YAML's keys are snake_case (open_url, status_bar, path_prefixes), the package's camelCase; it is read strictly, so a capability this runtime does not know is refused.
type capabilities struct {
	*pkg.Capabilities
}

func (c *capabilities) UnmarshalJSON(data []byte) error {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	if v == nil {
		c.Capabilities = nil
		return nil
	}
	data, err := json.Marshal(camelKeys(v))
	if err != nil {
		return fmt.Errorf("capabilities: %w", err)
	}
	caps, _, err := pkg.ParseCapabilities(data, true)
	if err != nil {
		return err
	}
	c.Capabilities = &caps
	return nil
}

// camelKeys turns YAML's snake_case keys in v into camelCase.
func camelKeys(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			parts := strings.Split(k, "_")
			for i := 1; i < len(parts); i++ {
				if parts[i] != "" {
					parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
				}
			}
			out[strings.Join(parts, "")] = camelKeys(x)
		}
		return out
	case []any:
		for i, x := range v {
			v[i] = camelKeys(x)
		}
	}
	return v
}

// pluginName is the plugin's name in nsgo.yaml's plugins, its tool's command name without nsgo-.
const pluginName = "tsx"

// appSettings are the plugin's settings in the nsgo.yaml of cfg, as nsgo gives its hooks; none when nsgo.yaml does not enable it.
func appSettings(cfg *project.Config) (settings, error) {
	var s settings
	plugins, err := cfg.ParsePlugins()
	if err != nil {
		return s, err
	}
	for _, p := range plugins {
		if p.Name != pluginName {
			continue
		}
		data, err := json.Marshal(p.Settings)
		if err != nil {
			return s, fmt.Errorf("nsgo.yaml: plugins: %s: %w", p.Tool, err)
		}
		req := toolplugin.Request{Name: p.Name, Settings: data}
		return s, req.Decode(&s)
	}
	return s, nil
}

// describeCapabilities lists what c grants, a line each.
func describeCapabilities(c pkg.Capabilities) []string {
	var out []string
	if n := c.Network; n != nil {
		for _, h := range n.Hosts {
			out = append(out, "network: "+h)
		}
		for _, r := range n.HTTP {
			line := "network: " + r.Host
			if len(r.Methods) > 0 {
				line += " " + strings.Join(r.Methods, ",")
			}
			if len(r.PathPrefixes)+len(r.Paths) > 0 {
				line += " " + strings.Join(append(append([]string(nil), r.Paths...), r.PathPrefixes...), ",")
			}
			out = append(out, line)
		}
	}
	if f := c.FS; f != nil && len(f.Read) > 0 {
		out = append(out, "fs.read: "+strings.Join(f.Read, ", "))
	}
	if w := c.WebView; w != nil {
		line := "webview: " + strings.Join(w.Hosts, ", ")
		if w.Input {
			line += ", with trusted input"
		}
		if len(w.Media) > 0 {
			line += ", capturing " + strings.Join(w.Media, " and ")
		}
		out = append(out, line)
	}
	if o := c.OpenURL; o != nil {
		schemes := "any URL"
		if len(o.Schemes) > 0 {
			schemes = strings.Join(o.Schemes, ", ")
		}
		out = append(out, "open_url: "+schemes)
	}
	for _, b := range []struct {
		on   bool
		name string
	}{{c.Clipboard, "clipboard"}, {c.Picker, "picker"}, {c.Speech, "speech"}, {c.TextToSpeech, "text_to_speech"}, {c.StatusBar, "status_bar"},
		{c.Notifications, "notifications"}, {c.Biometrics, "biometrics"}, {c.SignInWithApple, "sign_in_with_apple"}, {c.Purchases, "purchases"}, {c.Secrets, "secrets"}, {c.Audio, "audio"}, {c.Gamepad, "gamepad"}, {c.AuthSession, "auth_session"}} {
		if b.on {
			out = append(out, b.name)
		}
	}
	if len(c.Host) > 0 {
		out = append(out, "host: "+strings.Join(c.Host, ", "))
	}
	return out
}
