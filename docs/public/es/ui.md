---
title: Referencia de componentes
description: Los componentes más usados, sus variantes, estados y accesibilidad.
group: Componentes
order: 40
---

Estos son los componentes de `ui`: con estilo, con tema y accesibles. Cada página empieza con el ejemplo más corto. La [galería](https://nsgo.dev/gallery/) muestra una demo de cada componente en el navegador.

## Tamaños y formas táctiles

Los componentes tienen el mismo tamaño y forma en todos los dispositivos. `ui.SetAdapt` en la raíz da a los dispositivos táctiles controles más grandes y hojas:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, el predeterminado, mantiene la forma de escritorio en todas partes; `ui.AdaptAuto` usa la forma táctil en teléfonos y tabletas, también en el navegador; `ui.AdaptTouch` la usa en todos los dispositivos.
- La forma táctil hace los botones de 40, 44 y 48 puntos de alto, los campos tan altos como un botón predeterminado y las filas de formulario de al menos 48 puntos, y abre diálogos, menús y selectores como hojas desde abajo.
- Un `SetAdapt` más profundo vale para su propio subárbol.

## Acciones

- [Botón](ui/button.md): botones, botones de icono y enlaces.

## Texto y entrada

- [Texto](ui/text.md): párrafos, spans y enlaces.
- [Entrada](ui/input.md): campos de texto.
- [Casilla](ui/checkbox.md), [Interruptor](ui/switch.md), [Selector](ui/select.md) y [Deslizador](ui/slider.md).

## Colecciones

- [Lista](ui/list.md): cualquier número de filas, con selección.
- [Desplazamiento](ui/scroll.md): vistas de desplazamiento con paginación, ajuste, zoom y actualización.

## Navegación

- [Pestañas](ui/tabs.md): listas de pestañas, controles segmentados y la barra de pestañas del sistema.

## Superposiciones

- [Diálogo](ui/dialog.md): modales, hojas y alertas.
- [Menú](ui/menu.md): menús y menús contextuales.

## Avisos

`ui.Toaster` muestra mensajes breves que se van solos. `Limit` los pone en cola, `ToastContent.Action` añade un botón y `Toasts.Style` les cambia el estilo a todos.

## Más en la galería

Tablas, gráficos, un editor de código, texto enriquecido, una terminal, un dock, una paleta de comandos y selectores de color, fecha y emoji.

Algunos componentes grandes se pueden copiar en tu app para editarlos: chat, editor de código, grafo de commits, vista de diferencias, selector de archivos, diagrama de flujo, editor enriquecido y terminal. Consulta [Copiar componentes](copying-components.md).
