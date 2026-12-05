---
title: Parole, test e pubblicazione
description: Traduci ciò che dice un componente, testalo come farebbe un utente e offrilo ad altre app.
group: Scrivere componenti
order: 104
---

## Parole

Un componente dice le sue parole, come le etichette per gli screen reader, tramite i cataloghi del suo package, mai con stringhe letterali:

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

`go generate ./locales` scrive una funzione per messaggio: `locales.Clear(cx)` lo dice nella lingua dell'app. Fai commit di `catalog_gen.go`, così le app compilano con il solo Go, e aggiungi un file per ogni lingua tradotta. Le app possono fornire altre lingue ([Le parole di NSGo](../localization.md#le-parole-di-nsgo)).

## Test

Monta il componente in una piccola radice e usalo per ruolo e testo:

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

`nsgo test` dalla radice della libreria testa ogni package; `-target macos` fa lo stesso in una finestra. Testa entrambi gli aspetti e `-lang en-XA` per scovare colori e parole fissati nel codice.

## Pubblicazione

Una libreria è un modulo Go; le app la aggiungono con `nsgo add <module>`. Tieni le forme senza stile e stilizzate in package separati, così le app con un aspetto proprio non importano stili.

Per inserirla nell'indice di NSGo, così che `nsgo add <name>` la trovi, apri una pull request che la aggiunga a [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Serve una release con tag, un percorso di modulo senza reindirizzamenti, dipendenze che tengano le app su un NSGo rilasciato e una licenza SPDX. Un workflow settimanale verifica ogni voce. I team possono avere un proprio [registro](../libraries.md#registri-personalizzati).

### Manifest del modulo

Un `nsgo-module.yaml` facoltativo accanto a `go.mod` dice a `nsgo add` e `nsgo check` ciò che le app devono sapere:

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

- `import`: i package che importano le app; `nsgo add` stampa le loro righe di import.
- `targets`: dove funziona la libreria; `nsgo check` avvisa per gli altri target.
- `notes`: testo semplice che mostra `nsgo add`, come gli obblighi di licenza.
- `components`: package che le app possono [copiare](../copying-components.md).

### Componenti copiabili

`nsgo check` applica a ogni componente dichiarato le regole con cui copia `nsgo add`:

- **File**: Go alla radice e in `locales/`, cataloghi, immagini, font, suoni, licenze e un README. Niente assembly, C, WebAssembly né moduli annidati.
- **Limiti**: 256 file, 1 MiB ciascuno, 4 MiB in totale, testo UTF-8.
- **Go**: niente cgo, niente import `internal` che una copia non potrebbe raggiungere, e nessun `//go:generate` tranne `go tool nsgo i18n` in `locales/`.
- **Segnalati**, che `nsgo add -y` rifiuta: caratteri di controllo invisibili, identificatori non ASCII e import di `unsafe`, `syscall`, `purego`, `os/exec` o `plugin`.
