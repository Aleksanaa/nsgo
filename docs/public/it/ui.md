---
title: Riferimento dei componenti
description: I componenti più usati, le loro varianti, gli stati e l'accessibilità.
group: Componenti
order: 40
---

Questi sono i componenti di `ui`: stilizzati, con tema e accessibili. Ogni pagina inizia con l'esempio più breve. La [galleria](https://nsgo.dev/gallery/) mostra ogni componente nel browser.

## Adattarsi a dispositivi e finestre

I componenti hanno la stessa dimensione, forma e aspetto su ogni dispositivo. `ui.SetAdapt` alla radice li adatta, ogni modo per conto suo:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})
	// ...
}
```

- `Touch` fa accettare a pulsanti, attivatori di menu e popover e campi dei selettori tocchi su 44 punti senza ingrandirli, e rende le righe dei moduli alte almeno 48 punti. `ui.TouchAuto` lo applica sugli schermi touch, anche nel browser di un telefono.
- `Compact` apre dialoghi, menu e selettori come fogli dal basso. `ui.CompactAuto` lo applica finché la finestra è più stretta di 600 punti.
- `System` mostra l'interruttore della piattaforma. `ui.SystemAuto` lo applica su macOS e iOS; `ui.SystemOn` aggiunge Android.
- Ogni modo è spento finché non viene impostato; `ui.TouchOn` e `ui.CompactOn` lo applicano su ogni dispositivo. Un `SetAdapt` più interno vale per il proprio sottoalbero; per cambiare un modo, modifica `ui.AdaptOf(cx)`.

## Azioni

- [Button](ui/button.md): pulsanti, pulsanti icona e link.

## Testo e input

- [Text](ui/text.md): paragrafi, segmenti e link.
- [Input](ui/input.md): campi di testo.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md) e [Slider](ui/slider.md).

## Collezioni

- [List](ui/list.md): un numero qualsiasi di righe, con selezione.
- [Scroll](ui/scroll.md): viste scorrevoli con paginazione, aggancio, zoom e aggiornamento.

## Navigazione

- [Tabs](ui/tabs.md): elenchi di schede, controlli segmentati e la barra a schede del sistema.

## Sovrapposizioni

- [Dialog](ui/dialog.md): modali, fogli e avvisi.
- [Menu](ui/menu.md): menu e menu contestuali.

## Toast

`ui.Toaster` mostra brevi messaggi che spariscono da soli. `Limit` li mette in coda, `ToastContent.Action` aggiunge un pulsante, e `Toasts.Style` li ristila tutti.

## Altro nella galleria

Tabelle, grafici, un editor di codice, testo formattato, un terminale, un dock, una palette di comandi e selettori di colore, data ed emoji.

Alcuni componenti più grandi si possono copiare nella tua app per modificarli: chat, editor di codice, grafo dei commit, vista diff, selettore di file, diagramma di flusso, editor formattato e terminale. Vedi [Copiare componenti](copying-components.md).
