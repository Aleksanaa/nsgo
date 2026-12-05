---
title: タブ
description: タブリスト、セグメントコントロール、タブバー。
group: コンポーネント
order: 50
---

`ui.Tabs` は少数の値から 1 つを、セグメントコントロールかタブリストで選びます。選んだ値の内容はアプリが表示します。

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

## バリアントとサイズ

- `Variant`：`TabsSegmented`（既定）か `TabsUnderline`。
- `Size`：`SizeDefault`、`SizeSmall`、`SizeLarge`。
- `Equal` でタブを同じ幅にします。
- 選択肢は `Icon`、`Disabled`、独自の `Content` を持てます。

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## タブバー

`ui.TabShell` はアプリのトップレベルのセクションを、下か横のタブバーの横に置きます。システムアイコンを使うと iOS と Android ではシステムのバーを使い、ほかでは自前で描きます。セクションを切り替えても各セクションの状態は保たれます。

`mobile.TabBar` は iOS と Android のシステムのタブバーそのもので、ほかでは場所を取りません。

[ナビゲーション](../navigation.md#タブ)を参照してください。

## キーボード

タブリストは 1 つの Tab 停止位置で、矢印キーでタブ間を移動します。

独自の見た目が必要なら [`base.Tabs`](../authoring/base.md#tabs) を使ってください。
