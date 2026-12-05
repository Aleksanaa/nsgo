---
title: ライブラリ
description: nsgo add と nsgo remove で Go のライブラリを追加・削除する。
group: ツールチェーン
order: 57
---

## ライブラリの追加

`nsgo add` は先に計画を表示する `go get` です。

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

計画には各モジュールのバージョン、所有者、ライセンス、ネイティブライブラリ、そして `go.mod` と `go.sum` に入る行が表示されます。

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- 書き込む前に確認し、`-y` で確認なしに適用します。
- `media` のような短い名前は NSGo の組み込みインデックスから引きます。
- アプリの `licenses` ポリシーに合わないライセンスのライブラリ、より新しい Go が必要なライブラリ、NSGo を正式リリースから外す変更は拒否します。
- 中断しても何も書きません。

### カスタムレジストリ

チームのライブラリに `nsgo.yaml` で名前を付けます。

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

レジストリは `items` を持つ YAML ファイルで、各項目に `name`、`module`、`description`、`license` があります。リモートのものはオフライン用にキャッシュされます。

## ライブラリの削除

どこからもインポートされなくなったら削除します。

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

`go mod tidy` の結果をプレビューし、まだインポートしているパッケージがあれば拒否します。

## Go パッケージのネイティブコード

アプリは cgo なしでビルドします。ネイティブライブラリが必要なライブラリは `nsgo-natives.yaml` でビルド済みのものを同梱し、NSGo がコピー、署名、パッケージ化するので、アプリ作者の手順は不要です（[ネイティブライブラリ](native-libraries.md)）。
