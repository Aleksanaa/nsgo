---
title: Lista
description: Cualquier número de filas, construidas solo a la vista, con selección.
group: Componentes
order: 48
---

`ui.List` muestra filas en una vista de desplazamiento nativa y solo construye las cercanas a la pantalla.

```go preview=list/basic height=280
ui.List{
	Count:         func() int { return len(items) },
	Key:           func(i int) any { return items[i].ID },
	EstimatedSize: 44,
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		item := items[row.Index()]
		return ui.Text(item.Title, 13, ui.Regular, colors.Text)
	},
}
```

## Filas

`Count` dice cuántas, `Row` construye una, y `Key` da a cada fila una identidad. Usa un ID, no el índice, cuando las filas pueden moverse:

```go
ui.List{Count: count, Key: func(i int) any { return items[i].ID }, Row: func(cx *core.Scope, row core.ListRow) core.Node {
	return ui.Text(items[row.Index()].Title, 13, ui.Regular, colors.Text)
}}
```

Las filas pueden tener alturas distintas; `EstimatedSize` es una estimación para las que aún no se han construido.

`Header`, `Footer` y `Empty` añaden contenido alrededor de las filas; `Gap` y `Columns` las colocan.

## Selección

`ui.NewSelection(cx, multiple)` crea una selección. Las flechas la mueven, Mayús la amplía, y Retorno o un doble clic llaman a `OnActivate`.

```go preview=list/selection height=320
selected := ui.NewSelection(cx, true)
ui.List{
	Count: count, Key: func(i int) any { return items[i].ID },
	Selection: selected,
	OnActivate: func(i int) { open(items[i]) },
	RowLabel:   func(i int) string { return items[i].Title },
	Row: func(cx *core.Scope, row core.ListRow) core.Node { return rowContent(cx, items[row.Index()]) },
}
```

- `OnSelectionChange` se ejecuta cuando el usuario cambia la selección, no cuando lo hace la app.
- `TapSelects` hace que un toque seleccione en vez de abrir, en teléfonos.
- `RowLabel` da nombre a una fila para lectores de pantalla y búsqueda por tecleo.

## Carga y desplazamiento

`OnLoadMore` se ejecuta cerca del final. `Ref` desplaza con `ScrollToIndex` y `ScrollToEnd`. Más en [Listas y desplazamiento](../lists.md).
