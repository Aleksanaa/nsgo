package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	macKeyboardExec           = "Keyboard"
	macKeyboardControllerName = "NSGoIMKController"
)

func macKeyboardBundleName(p *project) string {
	name := strings.TrimSpace(p.Keyboard.Name)
	name = strings.ReplaceAll(name, "/", "-")
	name = strings.ReplaceAll(name, "\\", "-")
	if name == "" || name == "." || name == ".." {
		name = "Keyboard"
	}
	return name + ".app"
}

// macKeyboardAppPath is the InputMethodKit bundle embedded inside a macOS host
// app bundle, ready to be installed into ~/Library/Input Methods/.
func macKeyboardAppPath(app string, p *project) string {
	return filepath.Join(app, "Contents", "Library", "Input Methods", macKeyboardBundleName(p))
}

func macKeyboardRepertoire(lang string) (repertoire, script string) {
	lower := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(lower, "zh-hant"), strings.HasPrefix(lower, "zh-tw"), strings.HasPrefix(lower, "zh-hk"):
		return "Hant", "smTradChinese"
	case strings.HasPrefix(lower, "zh"):
		return "Hans", "smSimpChinese"
	case strings.HasPrefix(lower, "ja"):
		return "Jpan", "smJapanese"
	case strings.HasPrefix(lower, "ko"):
		return "Kore", "smKorean"
	default:
		return "Latn", "smRoman"
	}
}

func macKeyboardInfo(p *project, minimum string) []byte {
	lang := p.Keyboard.Language
	if lang == "" || lang == "mul" {
		lang = "en"
	}
	repertoire, script := macKeyboardRepertoire(lang)
	id := p.Keyboard.ID
	return encodePlist(map[string]any{
		"CFBundleName":                        p.Keyboard.Name,
		"CFBundleDisplayName":                 p.Keyboard.Name,
		"CFBundleIdentifier":                  id,
		"CFBundleVersion":                     p.BundleVersion(),
		"CFBundleShortVersionString":          p.Version,
		"CFBundleExecutable":                  macKeyboardExec,
		"CFBundlePackageType":                 "APPL",
		"CFBundleInfoDictionaryVersion":       "6.0",
		"CFBundleSupportedPlatforms":          []any{"MacOSX"},
		"LSMinimumSystemVersion":              minimum,
		"LSBackgroundOnly":                    true,
		"InputMethodConnectionName":           id + "_Connection",
		"InputMethodServerControllerClass":    macKeyboardControllerName,
		"TISIntendedLanguage":                 lang,
		"tsInputMethodCharacterRepertoireKey": []any{repertoire},
		"ComponentInputModeDict": map[string]any{
			"tsInputModeListKey": map[string]any{
				id: map[string]any{
					"TISIntendedLanguage":           lang,
					"tsInputModeIsVisibleKey":       true,
					"tsInputModeDefaultStateKey":    true,
					"tsInputModePrimaryInScriptKey": true,
					"tsInputModeScriptKey":          script,
				},
			},
			"tsVisibleInputModeOrderedArrayKey": []any{id},
		},
	})
}

// addMacKeyboard builds and embeds the macOS InputMethodKit bundle inside the
// host app's Contents/Library/Input Methods/ directory, ad-hoc signed.
func addMacKeyboard(ctx context.Context, p *project, app, arch string) error {
	if p.Keyboard == nil {
		return nil
	}
	minimum, err := p.appleMinimum(nil)
	if err != nil {
		return err
	}
	stage(ctx, "building the macOS input method")
	imApp := macKeyboardAppPath(app, p)
	contents := filepath.Join(imApp, "Contents")
	bin := filepath.Join(contents, "MacOS", macKeyboardExec)
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return err
	}
	if err := p.buildMacKeyboard(ctx, arch, minimum, bin); err != nil {
		return err
	}
	if data, err := os.ReadFile(bin); err != nil || bytes.HasPrefix(data, []byte("!<arch>\n")) {
		return fmt.Errorf("keyboard: %s built no executable; is it a main package?", p.Keyboard.Main)
	}
	resources := filepath.Join(contents, "Resources")
	if err := copyResources(p, resources); err != nil {
		return err
	}
	if err := os.MkdirAll(resources, 0o755); err != nil {
		return err
	}
	if err := p.writePrivacyManifest(resources); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), macKeyboardInfo(p, minimum), 0o644); err != nil {
		return err
	}
	return signMacKeyboard(ctx, p, app, "-")
}

func (p *project) buildMacKeyboard(ctx context.Context, arch, minimum, out string) error {
	env := []string{"GOOS=darwin", "GOARCH=" + arch, "CGO_ENABLED=0"}
	tags, err := goTags(ctx, p, env)
	if err != nil {
		return err
	}
	if err := enforceBuildCgo(ctx, p.Dir, "", env, tags, nil, "", p.Keyboard.Main); err != nil {
		return fmt.Errorf("keyboard: %s: %w", p.Keyboard.Main, err)
	}
	args := append([]string{"build"}, tagsArgs(tags)...)
	var ldflags []string
	if p.Release {
		args = append(args, "-trimpath", "-buildvcs=false")
		ldflags = append(ldflags, "-s", "-w")
	}
	ldflags = append(ldflags, "-macos="+minimum)
	allFlags := append([]string{}, p.Build.LDFlags...)
	allFlags = append(allFlags, p.identityLdflags())
	allFlags = append(allFlags, p.keyboardLdflags()...)
	if p.Release {
		allFlags = append(allFlags, "-X "+corePath+".appRelease=1")
	}
	allFlags = append(allFlags, ldflags...)
	args = append(args, "-ldflags", strings.Join(allFlags, " "))
	if err := goTool(ctx, p.Dir, env, append(args, "-o", out, "--", p.Keyboard.Main)...); err != nil {
		return fmt.Errorf("keyboard: %s: %w", p.Keyboard.Main, err)
	}
	return nil
}

func signMacKeyboard(ctx context.Context, p *project, app, identity string) error {
	if p.Keyboard == nil {
		return nil
	}
	imApp := macKeyboardAppPath(app, p)
	if _, err := os.Stat(imApp); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	args := []string{"--force", "--sign", identity}
	if identity != "-" && p.notarizing() {
		args = append(args, "--options", "runtime", "--timestamp")
	}
	return run(ctx, "codesign", append(args, imApp)...)
}
