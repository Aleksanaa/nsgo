---
title: Tabs
description: Tab-Listen, segmentierte Steuerelemente und Tab-Leisten.
group: Komponenten
order: 50
---

`ui.Tabs` wählt einen von wenigen Werten, als segmentiertes Steuerelement oder Tab-Liste. Die App zeigt den Inhalt zum gewählten Wert.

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

## Varianten und Größen

- `Variant`: `TabsSegmented` (Standard) oder `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` oder `SizeLarge`.
- `Equal` macht Tabs gleich breit.
- Eine Option kann ein `Icon`, `Disabled` oder ihren eigenen `Content` haben.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Tab-Leisten

`ui.TabShell` hält die Abschnitte der obersten Ebene einer App neben einer Tab-Leiste, unten oder an einer Seite. Mit System-Icons nutzt es auf iOS und Android die Leiste des Systems und zeichnet anderswo seine eigene. Beim Wechsel behält jeder Abschnitt seinen Zustand.

`mobile.TabBar` ist nur die System-Tab-Leiste auf iOS und Android; anderswo nimmt sie keinen Platz ein.

Siehe [Navigation](../navigation.md#tabs).

## Tastatur

Die Tab-Liste ist ein Tab-Stopp; die Pfeiltasten wechseln zwischen Tabs.

Brauchst du ein eigenes Aussehen? Nutze [`base.Tabs`](../authoring/base.md#tabs).
