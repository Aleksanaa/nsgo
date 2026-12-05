---
title: Wörter, Tests und Veröffentlichung
description: Übersetzen, was eine Komponente sagt, sie testen, wie ein Nutzer es täte, und sie anderen Apps anbieten.
group: Komponenten schreiben
order: 104
---

## Wörter

Eine Komponente sagt ihre Wörter, etwa Labels für Screenreader, über die Kataloge ihres Pakets, nie über String-Literale:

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

`go generate ./locales` schreibt eine Funktion pro Meldung: `locales.Clear(cx)` sagt sie in der Sprache der App. Committe `catalog_gen.go`, damit Apps allein mit Go bauen, und füge pro übersetzter Sprache eine Datei hinzu. Apps können weitere Sprachen beisteuern ([NSGos eigene Wörter](../localization.md#nsgos-eigene-wörter)).

## Tests

Hänge die Komponente in eine kleine Wurzel ein und bediene sie über Rolle und Text:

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

`nsgo test` aus der Wurzel der Bibliothek testet jedes Paket; `-target macos` tut dasselbe in einem Fenster. Teste beide Erscheinungsbilder und `-lang en-XA`, um fest codierte Farben und Wörter zu finden.

## Veröffentlichung

Eine Bibliothek ist ein Go-Modul; Apps fügen sie mit `nsgo add <module>` hinzu. Halte ungestylte und gestylte Formen in getrennten Paketen, damit Apps mit eigenem Aussehen keine Stile importieren.

Damit sie im Index von NSGo steht und `nsgo add <name>` sie findet, öffne einen Pull Request, der sie zu [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml) hinzufügt. Sie braucht ein getaggtes Release, einen Modulpfad ohne Weiterleitungen, Abhängigkeiten, die Apps auf einem veröffentlichten NSGo halten, und eine SPDX-Lizenz. Ein wöchentlicher Workflow prüft jeden Eintrag. Teams können eine eigene [Registry](../libraries.md#eigene-registrys) betreiben.

### Modul-Manifest

Eine optionale `nsgo-module.yaml` neben `go.mod` sagt `nsgo add` und `nsgo check`, was Apps wissen sollten:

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

- `import`: die Pakete, die Apps importieren; `nsgo add` gibt ihre Import-Zeilen aus.
- `targets`: wo die Bibliothek funktioniert; `nsgo check` warnt bei anderen Zielen.
- `notes`: Klartext, den `nsgo add` zeigt, etwa Lizenzpflichten.
- `components`: Pakete, die Apps [kopieren](../copying-components.md) können.

### Kopierbare Komponenten

`nsgo check` hält jede deklarierte Komponente an die Regeln, nach denen `nsgo add` kopiert:

- **Dateien**: Go in der Wurzel und in `locales/`, Kataloge, Bilder, Schriften, Töne, Lizenzen und ein README. Kein Assembler, C, WebAssembly oder verschachtelte Module.
- **Grenzen**: 256 Dateien, je 1 MiB, insgesamt 4 MiB, UTF-8-Text.
- **Go**: kein cgo, keine `internal`-Imports, die eine Kopie nicht erreichen könnte, und kein `//go:generate` außer `go tool nsgo i18n` in `locales/`.
- **Markiert**, was `nsgo add -y` ablehnt: unsichtbare Steuerzeichen, Nicht-ASCII-Bezeichner und Imports von `unsafe`, `syscall`, `purego`, `os/exec` oder `plugin`.
