---
title: 変更を送る
description: "NSGo へのプルリクエストに必要なもの：すべてのバックエンド、テスト、ドキュメント、変更履歴。"
group: コントリビュート
order: 112
---

## 始める前に

修正より大きなものは、先に issue か discussion を開いて設計を合意してください。未決の問題は [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions) で決めます。

## すべてのバックエンド

あるバックエンドの変更は、たいていほかにも必要です。すべてのターゲットで行うか、[ロードマップ](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)に足りない点を記録してください。

## チェック

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

変更にテストを加え、触れたプラットフォームで[ギャラリー](../contributing.md#ギャラリー)を動かしてください。`gofmt` で整形します。整形されていないファイルがあると CI が失敗します。

## プルリクエスト

1. `fix(linux): keep the caret after a paste` のように Conventional Commit の形式でタイトルを付けます。スカッシュしたコミットの件名になります。
2. テンプレートを埋めます：触れたターゲット、変更前後のスクリーンショット、実行したチェック。
3. `Local CI` ブロックを埋めます：プッシュしたコミット、その元の `main`、各コマンドと `→ N` の終了コード、結果、ローカルの実行で確かめられないこと。

ボットがそのブロックから `local-ci-pass`、`local-ci-fail`、`local-ci-skipped` のラベルを付けます。マージを決めるのは必須のチェックです。

## ドキュメントと変更履歴

- 事実が変わったドキュメントを更新します。NSGo のしくみは `docs/architecture/`、アプリの使い方は `docs/public/` です（[ドキュメントとサイト](docs.md)）。
- `README.md` と `docs/readme/README.zh-CN.md` の内容を揃えます。
- ユーザーに見える変更は `(#12 by @you)` のように 1 行で、`changelog.d/` の独立したファイルに `### Fixed` などの見出しの下に書きます（[形式](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)）。
- アプリにコードの変更を求めるものは `### Breaking` の下に、更新の仕方とともに書きます。
