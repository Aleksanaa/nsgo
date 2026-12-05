---
title: Words, tests and publishing
description: Translate what a component says, test it as a user would, and offer it to other apps.
group: Writing components
order: 104
---

## Words

A component says its words, such as screen reader labels, through its package's catalogs, never string literals:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` writes a function per message: `locales.Clear(cx)` says it in the app's language. Commit `catalog_gen.go`, so apps build with Go alone, and add a file per language you translate. Apps can supply other languages ([NSGo's own words](../localization.md#nsgos-own-words)).

## Tests

Mount the component in a small root and use it by role and text:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` from the library's root tests every package; `-target macos` runs the same in a window. Test both appearances and `-lang en-XA` to catch hard-coded colors and words.

## Publishing

A library is a Go module; apps add it with `nsgo add <module>`. Keep unstyled and styled forms in separate packages, so apps with their own look import no styles.

To list it in NSGo's index, so `nsgo add <name>` finds it, open a pull request adding it to [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). It needs a tagged release, a module path without redirects, dependencies that keep apps on a released NSGo, and an SPDX license. A weekly workflow checks every entry. Teams can run their own [registry](../libraries.md#custom-registries).

### Module manifest

An optional `nsgo-module.yaml` beside `go.mod` tells `nsgo add` and `nsgo check` what apps should know:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: the packages apps import; `nsgo add` prints their import lines.
- `targets`: where the library works; `nsgo check` warns for other targets.
- `notes`: plain text `nsgo add` shows, such as license duties.
- `components`: packages apps can [copy](../copying-components.md).

### Copyable components

`nsgo check` holds each declared component to the rules `nsgo add` copies by:

- **Files**: Go at the root and in `locales/`, catalogs, images, fonts, sounds, licenses and a README. No assembly, C, WebAssembly or nested modules.
- **Limits**: 256 files, 1 MiB each, 4 MiB in total, UTF-8 text.
- **Go**: no cgo, no `internal` imports a copy could not reach, and no `//go:generate` but `go tool nsgo i18n` in `locales/`.
- **Flagged**, which `nsgo add -y` refuses: invisible control characters, non-ASCII identifiers, and imports of `unsafe`, `syscall`, `purego`, `os/exec` or `plugin`.
