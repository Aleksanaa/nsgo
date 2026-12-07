---
title: Componenti e stato
description: Elementi, componenti, segnali e stili.
group: Concetti chiave
order: 20
---

## Elementi

Lo schermo è un albero di elementi, che sono semplici struct Go. `core` ha le primitive, come `View`, `Text`, `Image`, `Scroll` e `Input`. `ui` ha i controlli stilizzati, come `Button` e `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Altri elementi mostrano [pagine web, video e fotocamera](web-views.md).

## Componenti

Un componente è una funzione che riceve uno scope e restituisce un elemento. Viene eseguita **una sola volta**; i segnali guidano ciò che cambia in seguito.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Un componente con props è un tipo con un metodo `Render`:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Segnali

Un segnale contiene un valore. Una funzione che lo legge, come `ContentFunc`, viene rieseguita quando cambia, e si aggiorna solo quella parte dello schermo.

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

Per una lista, `core.NewCollection` tiene ogni voce nel proprio segnale, così cambiare una voce aggiorna una sola riga:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Altro stato costruito sui segnali:

- `core.NewSelector`: quale chiave è selezionata, aggiornando solo le righe che cambiano.
- `core.NewHistory`: un valore con annulla e ripeti.
- `core.NewPersisted`: un valore salvato nell'archiviazione dell'app.
- `core.From`: un valore dall'esterno, come un abbonamento su un'altra goroutine.

## Leggere un valore di contesto

`core.NewKey` crea una chiave di contesto. `key.Provide(cx, value)` dà il valore allo scope in esecuzione e a tutto ciò che sta sotto; `key.Use(cx)` restituisce il valore più vicino sopra lo scope in esecuzione, o sopra `cx` se nessuno è in esecuzione, altrimenti il valore predefinito della chiave.

Una funzione che riceve un altro scope, come quello di un'estensione, può essere eseguita mentre un'altra parte dell'albero viene renderizzata. Per leggere da quello scope, chiama `Use` dentro il suo `Run`:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` non traccia le letture: se la chiave contiene un segnale, chiama il suo `Get` dopo che `Run` è tornato, così il chiamante si aggiorna quando cambia.

## Stili

`core.Style` segue il CSS: flexbox e grid, spaziatura interna, angoli, bordi, ombre e altro. Gli elementi accettano anche classi Tailwind:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Vedi [Layout](layout.md) e [Stili e temi](styles.md).

## App desktop

`nsgo.Run(Root)` mostra una finestra. Un'app desktop che apre le proprie finestre, pannelli e icone nella barra di sistema passa invece una funzione dell'app: vedi [Finestre e pannelli](windows.md).

## Terminale

`base/terminal` esegue un terminale: vedi [Terminale](terminal.md).
