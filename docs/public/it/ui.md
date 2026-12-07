---
title: Riferimento dei componenti
description: I componenti più usati, le loro varianti, gli stati e l'accessibilità.
group: Componenti
order: 40
---

Questi sono i componenti di `ui`: stilizzati, con tema e accessibili. Ogni pagina inizia con l'esempio più breve. La [galleria](https://nsgo.dev/gallery/) mostra ogni componente nel browser.

## Dimensioni e forme touch

I componenti hanno la stessa dimensione e forma su ogni dispositivo. `ui.SetAdapt` alla radice dà ai dispositivi touch controlli più grandi e fogli:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, il valore predefinito, mantiene ovunque la forma desktop; `ui.AdaptAuto` usa la forma touch su telefoni e tablet, anche nel browser; `ui.AdaptTouch` la usa su ogni dispositivo.
- La forma touch rende i pulsanti alti 40, 44 e 48 punti, i campi alti quanto un pulsante predefinito e le righe dei moduli almeno 48 punti, e apre dialoghi, menu e selettori come fogli dal basso.
- Un `SetAdapt` più interno vale per il proprio sottoalbero.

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
