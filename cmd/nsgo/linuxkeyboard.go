package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func linuxKeyboardBinaryName(p *project) string {
	if p.Keyboard != nil && p.Keyboard.Main == "." {
		return p.Name
	}
	return p.packageSlug() + "-keyboard"
}

func ibusLanguageCode(lang string) string {
	lang = strings.TrimSpace(lang)
	if lang == "" || lang == "mul" {
		return "other"
	}
	base, _, _ := strings.Cut(lang, "-")
	return strings.ToLower(base)
}

func ibusSymbol(p *project) string {
	if p.Keyboard != nil && p.Keyboard.Symbol != "" {
		return p.Keyboard.Symbol
	}
	if p.Keyboard != nil {
		for _, r := range p.Keyboard.Name {
			return string(r)
		}
	}
	return "K"
}

// ibusComponentXML generates the IBus component descriptor installed to
// /usr/share/ibus/component/<id>.xml.
func ibusComponentXML(p *project, execPath string) []byte {
	desc := p.Keyboard.Description
	if desc == "" {
		desc = p.Keyboard.Name
	}
	version := p.Version
	if version == "" {
		version = "0.0.0"
	}
	var b bytes.Buffer
	writeTag := func(indent, tag, val string) {
		b.WriteString(indent)
		b.WriteString("<" + tag + ">")
		_ = xml.EscapeText(&b, []byte(val))
		b.WriteString("</" + tag + ">\n")
	}
	b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n")
	b.WriteString("<component>\n")
	writeTag("  ", "name", p.Keyboard.ID)
	writeTag("  ", "description", desc)
	writeTag("  ", "version", version)
	writeTag("  ", "exec", execPath+" --ibus")
	writeTag("  ", "textdomain", p.packageSlug())
	b.WriteString("  <engines>\n")
	b.WriteString("    <engine>\n")
	writeTag("      ", "name", p.Keyboard.ID)
	writeTag("      ", "language", ibusLanguageCode(p.Keyboard.Language))
	writeTag("      ", "layout", p.Keyboard.Layout)
	writeTag("      ", "longname", p.Keyboard.Name)
	writeTag("      ", "description", desc)
	writeTag("      ", "rank", "0")
	writeTag("      ", "symbol", ibusSymbol(p))
	b.WriteString("    </engine>\n")
	b.WriteString("  </engines>\n")
	b.WriteString("</component>\n")
	return b.Bytes()
}

// addLinuxKeyboard compiles keyboard.main (when separate from ".") into dir
// and writes the IBus component XML descriptor alongside it.
func addLinuxKeyboard(ctx context.Context, p *project, dir, arch string) error {
	if p.Keyboard == nil {
		return nil
	}
	stage(ctx, "building the Linux IBus input method")
	binName := linuxKeyboardBinaryName(p)
	if p.Keyboard.Main != "." {
		out := filepath.Join(dir, binName)
		env := []string{"GOOS=linux", "GOARCH=" + arch, "CGO_ENABLED=0"}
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
		if data, err := os.ReadFile(out); err != nil || bytes.HasPrefix(data, []byte("!<arch>\n")) {
			return fmt.Errorf("keyboard: %s built no executable; is it a main package?", p.Keyboard.Main)
		}
	}
	installedExec := "/opt/" + p.packageSlug() + "/" + binName
	xmlData := ibusComponentXML(p, installedExec)
	return os.WriteFile(filepath.Join(dir, p.ID+".ibus.xml"), xmlData, 0o644)
}
