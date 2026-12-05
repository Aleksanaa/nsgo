---
title: コードベース
description: NSGo の各部分がどこにあるかと、その理由を説明するドキュメント。
group: コントリビュート
order: 111
---

NSGo は 1 つの Go モジュールです。アプリは上からパッケージをインポートし、各プラットフォームのバックエンドは一番下で変更をネイティブのビューにします。

## パッケージ

| パッケージ | 中身 |
| --- | --- |
| `nsgo`（ルート） | `nsgo.Run` と `nsgo.NewView` |
| `core` | アプリの API：要素、スタイル、シグナル、サービス、レイアウトとテキスト |
| `base` | スタイルなしのコンポーネント |
| `ui` | 見た目付きの `base` のコンポーネント |
| `mobile`、`desktop` | スマートフォンだけ、デスクトップだけのもの |
| `nsgotest` | ユーザーのように操作するテスト |
| `internal/engine`、`internal/driver`、`internal/layout` | エンジン、マウントのプロトコル、レイアウト |
| `internal/platform/<target>` | 1 つのターゲットのバックエンド |
| `cmd/nsgo` | `nsgo` ツール |
| `examples/` | ギャラリーとほかの例 |

パッケージは下向きにだけインポートし、`internal/moduletest/layering_test.go` がそれを確かめます。

## 設計のドキュメント

[ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md) はパッケージ、スレッド、データの流れを描き、`docs/architecture/` の主題を一覧します。変える部分の主題を先に読んでください。

[AGENTS.md](https://github.com/nsgo-dev/nsgo/blob/main/AGENTS.md) にはすべての変更が従う規則があります。主なもの：

- 各 API の置き場所は 1 つ：`core`、`base`、`ui`、`mobile`、`desktop`。
- `base` は見た目を持たず、`ui` のコンポーネントは見た目付きの `base` です。
- `core` と `base` はデバイスに応じて勝手に何も変えません。
- ネイティブのビューで、どのプラットフォームでも同じに。あるプラットフォームにあるものは、ほかが真似します。
- C を手書きせず、ビルドに必要なのは macOS、Xcode、Go だけです。

足りないものは[ロードマップ](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)にあります。
