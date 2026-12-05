---
title: Layout
description: Flexbox, grid, tamanhos e posições, com a área segura e o teclado.
group: Conceitos principais
order: 21
---

## Caixas

Todo elemento é uma caixa em um flexbox, uma coluna por padrão, como no React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` ou suas formas `Reverse`; `Wrap` distribui os filhos em mais linhas.
- `JustifyContent` posiciona os filhos ao longo do eixo, `AlignItems` no eixo cruzado, `AlignSelf` para um filho só.
- `Gap` os separa. `Padding` e `Margin` aceitam `core.All`, `core.Symmetric` ou `core.Edges`.

## Tamanhos

`Width`, `Height` e seus `Min` e `Max` aceitam `core.Pt` para pontos ou `core.Pct` para uma porcentagem do pai. `FlexGrow` ocupa o espaço livre.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Sem tamanho, uma caixa assume o do seu conteúdo.
- Uma caixa que cresce também encolhe, assim como scroll views e as caixas ao redor, então uma lista rola por mais funda que esteja.
- Para um texto em uma linha quebrar, dê a ele `FlexGrow: 1` ou `FlexShrink: core.Shrink(1)`.
- `AspectRatio` é largura sobre altura. `AutoMargin` empurra uma caixa para um lado.
- Uma tela que preenche a janela usa `FlexGrow: 1`.

## Grid

`DisplayGrid` usa o grid do CSS, com a sintaxe de trilhas do CSS:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` cria tantas colunas quantas couberem.

## Posição

`Absolute` tira uma caixa do fluxo e a posiciona com `Top`, `Right`, `Bottom` e `Left` no ancestral posicionado mais próximo. `Fixed` a posiciona na janela, não importa o que role; `Sticky` a fixa dentro da scroll view mais próxima.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` empilha irmãos. `Overflow` recorta os filhos. `DisplayNone` tira uma caixa do layout.

## Área segura e teclado

`PaddingEnv` adiciona a área segura ou o teclado a um lado, para o conteúdo evitar entalhes e ficar acima do teclado enquanto ele se move.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` cobre todos os lados. `cx.Env().SafeArea()` e `cx.Env().KeyboardHeight()` leem os valores no código.

Em dobráveis, `cx.Env().Geometry()` lista as regiões em que uma dobra divide a janela, e quão aberto o dispositivo está. Nada muda sozinho: o app escolhe seus painéis.

## Direita para a esquerda

`LayoutDirection` organiza uma subárvore da direita para a esquerda. Esquerda e direita em espaçamentos e posições significam início e fim, então se invertem; `PhysicalEdges` as mantém fixas.

## Classes Tailwind

`Class` aceita classes Tailwind, com breakpoints que seguem a janela:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` a `2xl:` valem a partir de 40 a 96 rems de largura. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` e outras seguem o ambiente. As classes se mesclam por baixo de `Style`.
