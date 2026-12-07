---
title: Referência de componentes
description: Os componentes mais usados, suas variantes, estados e acessibilidade.
group: Componentes
order: 40
---

Estes são os componentes de `ui`: estilizados, com tema e acessíveis. Cada página começa pelo exemplo mais curto. A [galeria](https://nsgo.dev/gallery/) mostra cada componente no navegador.

## Adaptar a dispositivos e janelas

Os componentes têm o mesmo tamanho, forma e aparência em todo dispositivo. `ui.SetAdapt` na raiz os adapta, cada modo por si:

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto, System: ui.SystemAuto})
	// ...
}
```

- `Touch` faz botões, gatilhos de menus e popovers e campos de seletores aceitarem toques em 44 pontos sem crescer, e deixa as linhas de formulário com pelo menos 48 pontos. `ui.TouchAuto` aplica isso em telas de toque, no navegador do celular também.
- `Compact` abre diálogos, menus e seletores como sheets vindo de baixo. `ui.CompactAuto` aplica isso enquanto a janela tem menos de 600 pontos de largura.
- `System` mostra o switch da própria plataforma. `ui.SystemAuto` aplica isso no macOS e iOS; `ui.SystemOn` inclui o Android.
- Cada modo fica desligado até ser definido; `ui.TouchOn` e `ui.CompactOn` o aplicam em todo dispositivo. Um `SetAdapt` mais interno vale para a própria subárvore; para mudar um modo, altere `ui.AdaptOf(cx)`.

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
