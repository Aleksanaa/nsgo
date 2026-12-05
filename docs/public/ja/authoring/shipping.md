---
title: 文言、テスト、公開
description: コンポーネントの文言を翻訳し、ユーザーと同じようにテストし、ほかのアプリに提供する。
group: コンポーネントを書く
order: 104
---

## 文言

コンポーネントは、スクリーンリーダーのラベルなどの文言を文字列リテラルではなく、パッケージのカタログで話します。

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` はメッセージごとに関数を書きます。`locales.Clear(cx)` はアプリの言語で話します。アプリが Go だけでビルドできるよう `catalog_gen.go` をコミットし、翻訳する言語ごとにファイルを加えてください。アプリはほかの言語を補えます（[NSGo 自身の文言](../localization.md#nsgo-自身の文言)）。

## テスト

コンポーネントを小さなルートに載せ、ロールとテキストで使います。

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

ライブラリのルートで `nsgo test` を実行するとすべてのパッケージをテストし、`-target macos` でウィンドウで同じものを動かします。直書きの色や文言を見つけるため、両方の外観と `-lang en-XA` で試してください。

## 公開

ライブラリは Go のモジュールで、アプリは `nsgo add <module>` で加えます。独自の見た目のアプリがスタイルをインポートしなくて済むよう、スタイルなしとスタイル付きは別のパッケージにしてください。

`nsgo add <name>` で見つかるよう NSGo のインデックスに載せるには、[`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml) に加えるプルリクエストを出します。タグ付きのリリース、リダイレクトしないモジュールパス、アプリを NSGo の正式リリースに保つ依存、SPDX のライセンスが必要です。毎週ワークフローがすべての項目を確かめます。チームは自分の[レジストリ](../libraries.md#カスタムレジストリ)も運用できます。

### モジュールのマニフェスト

`go.mod` の横の任意の `nsgo-module.yaml` は、アプリが知るべきことを `nsgo add` と `nsgo check` に伝えます。

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`：アプリがインポートするパッケージ。`nsgo add` がインポート文を表示します。
- `targets`：ライブラリが動くターゲット。`nsgo check` はほかのターゲットで警告します。
- `notes`：`nsgo add` が表示するプレーンテキスト。ライセンスの義務など。
- `components`：アプリが[コピー](../copying-components.md)できるパッケージ。

### コピー可能なコンポーネント

`nsgo check` は宣言された各コンポーネントを、`nsgo add` がコピーするときの規則で確かめます。

- **ファイル**：ルートと `locales/` の Go、カタログ、画像、フォント、音、ライセンス、README。アセンブリ、C、WebAssembly、入れ子のモジュールは不可。
- **上限**：ファイル 256 個、1 つ 1 MiB、合計 4 MiB、テキストは UTF-8。
- **Go**：cgo なし、コピーから届かない `internal` のインポートなし、`locales/` の `go tool nsgo i18n` 以外の `//go:generate` なし。
- **警告されるもの**（`nsgo add -y` は拒否）：見えない制御文字、ASCII 以外の識別子、`unsafe`、`syscall`、`purego`、`os/exec`、`plugin` のインポート。
