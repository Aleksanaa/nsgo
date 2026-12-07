---
title: Componentes y estado
description: Elementos, componentes, señales y estilos.
group: Conceptos básicos
order: 20
---

## Elementos

La pantalla es un árbol de elementos, que son structs normales de Go. `core` tiene las primitivas, como `View`, `Text`, `Image`, `Scroll` e `Input`. `ui` tiene los controles con estilo, como `Button` y `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

Otros elementos muestran [páginas web, vídeo y la cámara](web-views.md).

## Componentes

Un componente es una función que recibe un scope y devuelve un elemento. Se ejecuta **una vez**; las señales dirigen lo que cambia después.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Un componente con propiedades es un tipo con un método `Render`:

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Señales

Una señal guarda un valor. Una función que la lee, como `ContentFunc`, se vuelve a ejecutar cuando cambia, y solo esa parte de la pantalla se actualiza.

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

Para una lista, `core.NewCollection` guarda cada elemento en su propia señal, así que cambiar un elemento actualiza una fila:

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

Más estado construido sobre señales:

- `core.NewSelector`: qué clave está seleccionada, actualizando solo las filas que cambian.
- `core.NewHistory`: un valor con deshacer y rehacer.
- `core.NewPersisted`: un valor guardado en el almacenamiento de la app.
- `core.From`: un valor de fuera, como una suscripción en otra goroutine.

## Consultar un valor de contexto

`core.NewKey` crea una clave de contexto. `key.Provide(cx, value)` da el valor al scope que se está ejecutando y a todo lo que tiene debajo; `key.Use(cx)` devuelve el valor más cercano por encima del scope en ejecución, o por encima de `cx` si no se ejecuta ninguno, y si no, el valor por defecto de la clave.

Una función que recibe otro scope, como el de una extensión, puede ejecutarse mientras se renderiza otra parte del árbol. Para consultar desde ese scope, llama a `Use` dentro de su `Run`:

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` no registra lecturas: si la clave guarda una señal, llama a su `Get` después de que `Run` regrese para que quien llama se actualice cuando cambie.

## Estilos

`core.Style` sigue a CSS: flexbox y grid, padding, esquinas, bordes, sombras y más. Los elementos también aceptan clases de Tailwind:

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Consulta [Diseño](layout.md) y [Estilos y temas](styles.md).

## Apps de escritorio

`nsgo.Run(Root)` muestra una ventana. Una app de escritorio que abre sus propias ventanas, paneles e iconos de bandeja pasa en su lugar una función de la app: consulta [Ventanas y paneles](windows.md).

## Terminal

`base/terminal` ejecuta una terminal: consulta [Terminal](terminal.md).
