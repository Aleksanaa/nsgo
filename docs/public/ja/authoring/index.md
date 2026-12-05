---
title: コンポーネントを書く
description: NSGo 自身の base と ui のように、ほかの人のアプリで使うコンポーネントを作る。
group: コンポーネントを書く
order: 100
---

これらのページは、アプリが Go パッケージとしてインポートするコンポーネントライブラリ、デザインシステム、複雑なビューの作者向けです。先に[コンポーネントと状態](../components.md)と[スタイルとテーマ](../styles.md)を読んでください。

## コンポーネント

コンポーネントは `Render` メソッドを持つ型です。アプリはフィールドを設定しないことが多いので、各フィールドのゼロ値をよくある場合にしてください。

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

アプリはほかの要素と同じように使います：`chips.Chip{Text: "New"}`。

## 振る舞いと見た目

NSGo は各コントロールを 2 層に分けており、ライブラリも同じようにできます。

- **スタイルなし**のコンポーネントは押下、キーボード、フォーカス、アクセシビリティを担い、各部品のスタイルはアプリから受け取ります。`base.Switch` のようにです（[部品と状態](parts.md)）。
- **スタイル付き**のコンポーネントはそれを包み、テーマからスタイルを選ぶだけです。`ui.Switch` のようにです（[見た目とテーマ](looks.md)）。

バッジのような振る舞いのないコンポーネントは、スタイル付きだけでかまいません。

## パッケージ

- コンポーネント 1 つにファイル 1 つ、名前はコンポーネントから（`chip.go`）。
- 複雑なコンポーネントは自分のパッケージを持ち、API から名前を省きます。`base/dock` の `dock.Area` のようにです。
- 文言はパッケージの `locales/` に置きます（[文言、テスト、公開](shipping.md)）。
- デバイスに応じて勝手に何かを変えないでください。スマートフォン向けのサイズはアプリが設定するフィールドです。
