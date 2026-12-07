---
title: Referência de componentes
description: Os componentes mais usados, suas variantes, estados e acessibilidade.
group: Componentes
order: 40
---

Estes são os componentes de `ui`: estilizados, com tema e acessíveis. Cada página começa pelo exemplo mais curto. A [galeria](https://nsgo.dev/gallery/) mostra cada componente no navegador.

## Tamanhos e formas de toque

Os componentes têm o mesmo tamanho e forma em todo dispositivo. `ui.SetAdapt` na raiz dá aos dispositivos de toque controles maiores e sheets:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, o padrão, mantém a forma de desktop em todo lugar; `ui.AdaptAuto` usa a forma de toque em celulares e tablets, no navegador também; `ui.AdaptTouch` a usa em todo dispositivo.
- A forma de toque deixa os botões com 40, 44 e 48 pontos de altura, os campos da altura de um botão padrão e as linhas de formulário com pelo menos 48 pontos, e abre diálogos, menus e seletores como sheets vindo de baixo.
- Um `SetAdapt` mais interno vale para a própria subárvore.

## Ações

- [Button](ui/button.md): botões, botões de ícone e links.

## Texto e entrada

- [Text](ui/text.md): parágrafos, trechos e links.
- [Input](ui/input.md): campos de texto.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md) e [Slider](ui/slider.md).

## Coleções

- [List](ui/list.md): qualquer número de linhas, com seleção.
- [Scroll](ui/scroll.md): scroll views com paginação, encaixe, zoom e atualização.

## Navegação

- [Tabs](ui/tabs.md): listas de abas, controles segmentados e a barra de abas do sistema.

## Sobreposições

- [Dialog](ui/dialog.md): modais, sheets e alertas.
- [Menu](ui/menu.md): menus e menus de contexto.

## Toasts

`ui.Toaster` mostra mensagens curtas que somem sozinhas. `Limit` as coloca em fila, `ToastContent.Action` adiciona um botão, e `Toasts.Style` reestiliza todas.

## Mais na galeria

Tabelas, gráficos, um editor de código, texto rico, um terminal, um dock, uma paleta de comandos e seletores de cor, data e emoji.

Alguns componentes maiores podem ser copiados para o seu app para editar: chat, editor de código, grafo de commits, visualização de diff, seletor de arquivos, diagrama de fluxo, editor rico e terminal. Veja [Copiar componentes](copying-components.md).
