---
title: Pestañas
description: Listas de pestañas, controles segmentados y barras de pestañas.
group: Componentes
order: 50
---

`ui.Tabs` elige uno entre unos pocos valores, como control segmentado o lista de pestañas. La app muestra el contenido del valor elegido.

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

## Variantes y tamaños

- `Variant`: `TabsSegmented` (por defecto) o `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` o `SizeLarge`.
- `Equal` da a las pestañas el mismo ancho.
- Una opción puede tener `Icon`, `Disabled` o su propio `Content`.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Barras de pestañas

`ui.TabShell` mantiene las secciones principales de una app junto a una barra de pestañas, abajo o en un lateral. Con iconos del sistema usa la barra del sistema en iOS y Android, y dibuja la suya en otros sitios. Cambiar de sección conserva el estado de cada una.

`mobile.TabBar` es solo la barra de pestañas del sistema en iOS y Android; en otros sitios no ocupa espacio.

Consulta [Navegación](../navigation.md#pestañas).

## Teclado

La lista de pestañas es una sola parada de Tab; las flechas se mueven entre pestañas.

¿Necesitas tu propia apariencia? Usa [`base.Tabs`](../authoring/base.md#tabs).
