---
title: Tabs
description: Elenchi di schede, controlli segmentati e barre a schede.
group: Componenti
order: 50
---

`ui.Tabs` sceglie uno tra pochi valori, come controllo segmentato o elenco di schede. L'app mostra il contenuto del valore scelto.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Varianti e dimensioni

- `Variant`: `TabsSegmented` (predefinita) o `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` o `SizeLarge`.
- `Equal` rende le schede della stessa larghezza.
- Un'opzione può avere un'`Icon`, `Disabled` o un proprio `Content`.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Barre a schede

`ui.TabShell` tiene le sezioni di primo livello di un'app accanto a una barra a schede, in basso o su un lato. Con icone di sistema usa la barra del sistema su iOS e Android, e disegna la propria altrove. Cambiare sezione conserva lo stato di ognuna.

`mobile.TabBar` è solo la barra a schede del sistema su iOS e Android; altrove non occupa spazio.

Vedi [Navigazione](../navigation.md#schede).

## Tastiera

L'elenco di schede è una sola fermata del Tab; le frecce passano da una scheda all'altra.

Ti serve un aspetto tuo? Usa [`base.Tabs`](../authoring/base.md#tabs).
