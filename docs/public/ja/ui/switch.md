---
title: スイッチ
description: オンかオフの設定。
group: コンポーネント
order: 45
---

`ui.Switch` はすぐに反映される設定です。値はアプリが持ち、`OnChange` で更新します。

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## サイズ

`Size` は `SizeDefault`、`SizeSmall`、`SizeLarge` です。

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

フォームの選択肢には[チェックボックス](checkbox.md)を、いくつかから 1 つには `ui.RadioGroup` か[セレクト](select.md)を使ってください。

## システムのスイッチ

[`ui.SetAdapt`](../ui.md) で `System: ui.SystemAuto` にすると macOS と iOS で、`ui.SystemOn` にすると Android でもプラットフォームのスイッチを使い、ほかでは既定の見た目のままです。

## アクセシビリティ

状態つきのスイッチとして読まれ、名前は `Label` です。Space で切り替えます。

独自の見た目が必要なら [`base.Switch`](../authoring/base.md#switch) を使ってください。
