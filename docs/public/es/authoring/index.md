---
title: Escribir componentes
description: Crea componentes que otras personas ponen en sus apps, como se hacen base y ui de NSGo.
group: Escribir componentes
order: 100
---

Estas páginas son para autores de bibliotecas de componentes, sistemas de diseño o una vista compleja que las apps importan como paquete Go. Lee antes [Componentes y estado](../components.md) y [Estilos y temas](../styles.md).

## Un componente

Un componente es un tipo con un método `Render`. Haz que el valor cero de cada campo sea el caso habitual, porque las apps dejan campos sin fijar:

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

Una app lo usa como cualquier elemento: `chips.Chip{Text: "New"}`.

## Comportamiento y aspecto

NSGo mantiene cada control en dos capas, y una biblioteca también puede:

- Un componente **sin estilo** se encarga de las pulsaciones, el teclado, el foco y la accesibilidad, y toma de la app el estilo de cada parte, como `base.Switch` ([Partes y estados](parts.md)).
- Un componente **con estilo** lo envuelve y solo elige estilos del tema, como `ui.Switch` ([Aspectos y temas](looks.md)).

Un componente sin comportamiento, como una insignia, puede tener solo la versión con estilo.

## Un paquete

- Un componente por archivo, con su nombre (`chip.go`).
- Un componente complejo tiene su propio paquete, cuya API omite su nombre, como `dock.Area` en `base/dock`.
- Las palabras van en el `locales/` del paquete ([Palabras, pruebas y publicación](shipping.md)).
- No cambies nada por dispositivo por tu cuenta: un tamaño para teléfonos es un campo que fija la app.
