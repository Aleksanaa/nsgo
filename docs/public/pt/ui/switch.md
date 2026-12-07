---
title: Switch
description: Uma configuração ligada ou desligada.
group: Componentes
order: 45
---

`ui.Switch` é uma configuração que vale na hora. O app guarda seu valor e atualiza em `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Tamanhos

`Size` é `SizeDefault`, `SizeSmall` ou `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Para uma escolha em um formulário, use uma [caixa de seleção](checkbox.md); para uma entre várias, um `ui.RadioGroup` ou um [select](select.md).

## O switch do sistema

[`ui.SetAdapt`](../ui.md) com `System: ui.SystemAuto` usa o switch da própria plataforma no macOS e iOS, e com `ui.SystemOn` também no Android; nos demais mantém a aparência padrão.

## Acessibilidade

É lido como switch com seu estado, nomeado por `Label`. Espaço o alterna.

Precisa de aparência própria? Use [`base.Switch`](../authoring/base.md#switch).
