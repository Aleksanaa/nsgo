---
title: Escrevendo componentes
description: Crie componentes que outras pessoas colocam em seus apps, como são feitos o base e o ui do NSGo.
group: Escrevendo componentes
order: 100
---

Estas páginas são para autores de bibliotecas de componentes, design systems ou de uma view complexa que apps importam como pacote Go. Leia antes [Componentes e estado](../components.md) e [Estilos e temas](../styles.md).

## Um componente

Um componente é um tipo com um método `Render`. Faça do valor zero de cada campo o caso comum, pois os apps deixam campos sem definir:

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

Um app o usa como qualquer elemento: `chips.Chip{Text: "New"}`.

## Comportamento e aparência

O NSGo mantém cada controle em duas camadas, e uma biblioteca também pode:

- Um componente **sem estilo** cuida de toques, teclado, foco e acessibilidade, e recebe do app o estilo de cada parte, como o `base.Switch` ([Partes e estados](parts.md)).
- Um componente **estilizado** o envolve e só escolhe estilos do tema, como o `ui.Switch` ([Aparências e temas](looks.md)).

Um componente sem comportamento, como um badge, pode existir só estilizado.

## Um pacote

- Um componente por arquivo, com o nome dele (`chip.go`).
- Um componente complexo ganha seu próprio pacote, cuja API omite o nome dele, como `dock.Area` em `base/dock`.
- As palavras vão no `locales/` do pacote ([Palavras, testes e publicação](shipping.md)).
- Não mude nada por dispositivo por conta própria: um tamanho para celulares é um campo que o app define.
