---
title: イントロダクション
description: NSGo とは何か、どこで動くか、どこから始めるか。
order: 1
---

NSGo は Go で書かれたクロスプラットフォームのネイティブ UI フレームワークです。アプリを Go で一度書けば、各プラットフォームが自分のビューで描画します。

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

アプリは Go の main パッケージです。コンポーネントはビュー、テキスト、`ui` のコントロールといった要素を返します。状態はシグナルに置かれ、シグナルが変わると、それを読んでいる部分だけが更新されます。同じアプリは [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) を使って TSX と Tailwind クラスでも書けます。

## 動作環境

| プラットフォーム | 描画方式 |
| --- | --- |
| iOS と App Clips | UIKit と Core Text |
| tvOS | UIKit、リモコンのフォーカスで操作 |
| watchOS | SwiftUI と Core Graphics |
| Android | Android View |
| macOS | AppKit と Core Text |
| Windows | Direct2D と DirectWrite |
| Linux | GTK 4、Pango、Cairo |
| Web | WebAssembly から操作する DOM 要素 |
| HarmonyOS（実験的） | ArkUI |
| [ミニプログラム](building/mini-programs.md)（実験的） | WeChat、QQ、Alipay、Douyin のビュー |
| [ミニゲーム](building/mini-games.md)（実験的） | Go がビューを描くキャンバス |

すべてのターゲットは Go を入れた Mac でビルドでき、Apple のターゲットには Xcode も必要です。`nsgo` ツールがアプリの作成、実行、テスト、パッケージ化を行います。ミニプログラムでは、`nsgo build` が大きな WebAssembly モジュールをサブパッケージへ自動分割して 2 MB のメインパッケージ制限内に収めます。

2D・3D ゲームには [NSGo Game](https://nsgo.dev/game/) があり、macOS、iOS、Windows、Linux、Android、Web、および WeChat・Douyin の[ミニゲーム](building/mini-games.md)向けに Go でマルチプラットフォームのゲームを開発できます。

Go のエンジンがアプリの状態、スタイル、レイアウト、テキストを管理します。更新ごとに変更がひとまとまりになり、薄いバックエンドがそれをプラットフォームのビューに反映します。

## 現状

今後の計画は[ロードマップ](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)にあります。NSGo は [Native Shell](https://github.com/longbridge/nsh) の設計を Go に移植したものです。

## どこから始めるか

この順に読んでください。各ステップはそれより前のステップだけを前提にしています。

1. **[セットアップ](getting-started.md)**：`nsgo` をインストールし、アプリを作って実行します。
2. **[ToDo アプリ](tutorials/todo.md)**：状態、リスト、テストを約 10 分で。続いて[メモアプリ](tutorials/notes.md)と[ネットワークから読み込むリスト](tutorials/repos.md)。
3. **コアコンセプト**：まず[コンポーネントと状態](components.md)、[レイアウト](layout.md)、[スタイル](styles.md)。残りは必要になったときに。
4. **[コンポーネント](ui.md)**：`ui` のコントロールとライブデモ。`base` は同じコントロールの見た目のない形で、コンポーネント作者向けです。
5. **[実行とデバッグ](debugging.md)** と **[テスト](testing.md)**。
6. **プラットフォーム機能**：[ファイル](files.md)、[ネットワーク](networking.md)、[通知](notifications.md)など、アプリに必要になったときに。
7. **[ビルドとリリース](building/index.md)**：パッケージ、署名、ストア、Web。

他の人のアプリ向けのコンポーネントは[コンポーネントを書く](authoring/index.md)、NSGo 自体の開発は[コントリビュート](contributing.md)を参照してください。[ライブデモ](https://nsgo.dev/gallery/)ではすべてのコンポーネントをブラウザで試せます。

コード例の `cx` はコンポーネントが受け取る `*core.Scope` です。ページに断りがない限り、コードブロックはコンポーネントの一部です。
