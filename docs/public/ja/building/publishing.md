---
title: 公開とアップデート
description: GitHub と itch.io で公開し、チャンネルと段階的配信でアプリを自動更新する。
group: ビルドとリリース
order: 86
---

## GitHub での公開

デスクトップのビルドは `dist/releases` に `install.sh` と `install.ps1` を書きます。これらは `release.github` の GitHub リポジトリ（または Git のリモート `origin`）からインストールします。リリースのファイルをアップロードします。

```sh
gh release create v1.2.0 dist/releases/*.*
```

ユーザーは 1 行でインストール・更新でき、ビルドがその行を表示します。

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

スクリプトはチェックサムを確かめてから、ディスクイメージ、Linux のパッケージマネージャ、サイレントな Windows インストーラを使います。`HELLO_VERSION=1.1.0`（アプリ名の大文字）でリリースを選べます。

## itch.io での公開

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

`BUTLER_API_KEY` を設定したら、ビルドしてアップロードします。

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

最初の Web のアップロードのあと、itch.io でゲームの種類を HTML にします（[Butler](https://itch.io/docs/butler/pushing.html)）。

## アップデート

`updates` で、アプリを各プラットフォームのやり方で自動更新させます。

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. `nsgo keygen` を実行します。公開鍵は `updates.key` としてコミットし、秘密鍵は CI のシークレットなど、リリースをビルドする場所の `NSGO_UPDATES_KEY` に置きます。
2. 直接配布の各ビルドはインストーラに署名し、[Sparkle](https://sparkle-project.org) 形式のフィード `appcast-<target>.xml` を書きます。インストーラと一緒にアップロードしてください。
3. `-release-notes notes.md` で更新の案内にリリースノートを入れます。

| プラットフォーム | 更新の仕方 |
| --- | --- |
| macOS | Sparkle が新しいディスクイメージをダウンロード、検証、インストールし、アプリのメニューに「アップデートを確認…」が付きます |
| Windows | WinSparkle が新しいインストーラをサイレントで実行します |
| Linux、Android | アプリがパッケージをダウンロードして検証し、ユーザーの同意のうえインストールします |
| iOS | App Store が更新します |
| Web | `updater.Check` が新しいバージョンへの再読み込みを勧めます |

### リリースチャンネルと段階的配信

- `-release-channel beta` は `updater.SetChannel(cx, "beta")` で参加したユーザーにだけリリースを届けます。チャンネルの項目をまとめた `feed` を管理してください。
- `-phased-rollout 24h` は毎日ユーザーの 7 分の 1 ずつ広げ、手動の確認ではすぐに届きます。Windows には段階的配信がありません。

### チャンネル

チャンネルは誰がアプリを更新するかを決めます。`-channel` は `updates.channel` を上書きします。

| チャンネル | 用途 | 更新 |
| --- | --- | --- |
| `direct` | GitHub、自分のサイト、Homebrew、winget | アプリが自分で更新 |
| `store` | アプリストアと Flathub | ストアが更新（[ストア用パッケージ](stores.md)） |
| `steam` | Steam | Steam が更新（[デポ](stores.md#steam-デポ)） |
| `none` | Linux ディストリビューションと再パッケージ化する人 | 何もしない |

直接配布のビルドをストアにアップロードしないでください。直接配布のリリースは `dist/releases` に Homebrew の cask と winget のマニフェストも書きます。ストア、Flatpak、TestFlight がインストールしたアプリは、更新をそれらに任せます。

### アプリから確認する

- `updater.Check(cx)` はメニュー項目と同じく今すぐ確認し、`updater.CheckInBackground(cx)` は新しいものがあるときだけ知らせ、`updater.CheckDaily(cx)` は 1 日 1 回までです。
- `updater.Status(cx)` は Linux と Android でのダウンロードの進み具合を含めて状態を追います。
- `updater.SetAutomaticChecks` と `updater.SetChannel` はユーザーの選択を保存します。
- `updater.CapabilityOf(cx)` は、ネットワークに問い合わせずにこのコピーの更新方法を返します。

開発ビルドは更新されません。
