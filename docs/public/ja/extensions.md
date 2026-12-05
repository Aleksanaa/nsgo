---
title: 拡張コマンドとプラグイン
description: nsgo にコマンドを加え、プラグインでビルドに参加し、モジュールが固定した nsgo を実行する。
group: ツールチェーン
order: 60
---

## 拡張コマンド

`X` が組み込みのコマンドでなければ、git や cargo と同じく `nsgo X` は拡張を実行します。

1. モジュールの `go.mod` にある `X` か `nsgo-X` という名前のツール（要求されたバージョン）。
2. なければ `PATH` 上の `nsgo-X` というプログラム。

ライブラリはコマンド名の Go の main パッケージとして拡張を提供します。アプリは `go get -tool example.com/maps/cmd/maps@latest` で加え、`nsgo maps` を実行します。`nsgo help` は見つかった拡張を一覧します。

## プラグイン

プラグインは `nsgo build`、`dev`、`check`、`test` に参加し、ビルドへのファイル追加、自分のファイルの再読み込み、チェックやテストの追加ができます。[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) はその一つです。モジュールに加え、`nsgo.yaml` で有効にします。

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` は 1 回の実行だけ設定を変えます。プラグインは `toolplugin` パッケージで書き、その `Handle` が `nsgo` の JSON リクエストに応えます。

## モジュールの nsgo

`go.mod` はプロジェクトの NSGo を固定します。プロジェクト内では、別のバージョンの `nsgo` をインストールしていても固定されたものが実行されるので、全員が同じようにビルドできます。`nsgo version` でどれが動いたかわかります。`NSGO_NO_DELEGATE=1` でインストールしたものを実行します。
