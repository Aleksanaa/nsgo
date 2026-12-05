---
title: Komponenten und Zustand
description: Elemente, Komponenten, Signale und Stile.
group: Kernkonzepte
order: 20
---

## Elemente

Der Bildschirm ist ein Baum aus Elementen, einfachen Go-Structs. `core` hat die Grundbausteine wie `View`, `Text`, `Image`, `Scroll` und `Input`. `ui` hat die gestylten Steuerelemente wie `Button` und `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Andere Elemente zeigen [Webseiten, Video und die Kamera](web-views.md).

## Komponenten

Eine Komponente ist eine Funktion, die einen Scope nimmt und ein Element zurückgibt. Sie läuft **einmal**; Signale steuern, was sich später ändert.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Eine Komponente mit Props ist ein Typ mit einer `Render`-Methode:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signale

Ein Signal hält einen Wert. Eine Funktion, die es liest, etwa `ContentFunc`, läuft erneut, wenn es sich ändert, und nur dieser Teil des Bildschirms aktualisiert sich.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

Für eine Liste hält `core.NewCollection` jeden Eintrag in einem eigenen Signal, sodass die Änderung eines Eintrags eine Zeile aktualisiert:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Weiterer Zustand auf Basis von Signalen:

- `core.NewSelector`: welcher Schlüssel ausgewählt ist, aktualisiert nur die Zeilen, die sich ändern.
- `core.NewHistory`: ein Wert mit Rückgängig und Wiederholen.
- `core.NewPersisted`: ein Wert, der im Speicher der App gesichert wird.
- `core.From`: ein Wert von außen, etwa ein Abonnement auf einer anderen Goroutine.

## Stile

`core.Style` folgt CSS: Flexbox und Grid, Innenabstände, Ecken, Rahmen, Schatten und mehr. Elemente nehmen auch Tailwind-Klassen:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Siehe [Layout](layout.md) und [Stile und Themes](styles.md).

## Desktop-Apps

`nsgo.Run(Root)` zeigt ein Fenster. Eine Desktop-App, die eigene Fenster, Panels und Tray-Icons öffnet, übergibt stattdessen eine Funktion der App: siehe [Fenster und Panels](windows.md).

## Terminal

`base/terminal` führt ein Terminal aus: siehe [Terminal](terminal.md).
