---
title: ビルド
description: すべてのターゲット向けにリリースパッケージをビルドし、配布するファイルを見つける。
group: ビルドとリリース
order: 80
---

## ビルド

```sh
nsgo build
```

`build` は `nsgo.yaml` の `build.targets` の各ターゲット向けにリリースパッケージを作ります。

- `-target` でほかのものを選び、`all` は Go と Xcode だけで済むすべてのターゲットです。
- 実験的なターゲット：`miniprogram` と[ミニプログラム](mini-programs.md)、`minigame` と[ミニゲーム](mini-games.md)、[HarmonyOS](harmonyos.md) の `harmonyos`。`android_x64` には Android NDK が必要です。
- `-run` はこのマシンでビルド結果を起動するか、`-device` で選んだデバイスにインストールします。

## 配布するもの

すべて `dist/releases` に入ります。

| `dist/releases` 内のファイル | 内容 |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | macOS、Windows、Linux 用の[インストーラー](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate および互換ランチャー向けの差分更新制御ファイル |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | ストアまたは実機配布向けの iOS、tvOS、Android パッケージ |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz`, `flatpak/` | `store` ビルドの[ストアパッケージ](stores.md) |
| `install.sh`, `install.ps1` | [GitHub リリース](publishing.md#github-での公開)からアプリをインストールするスクリプト |
| `appcast-<target>.xml` | アプリの[アップデート](publishing.md#アップデート)が読み込むフィード |
| `homebrew/<name>.rb`, `winget/` | 直接配信用の [Homebrew cask および winget マニフェスト](publishing.md#チャンネル) |
| `*-web.zip` | 展開してそのまま配信できる Web サイト |
| `miniprogram/<platform>/` | 各プラットフォームの開発者ツールからアップロードするミニプログラムプロジェクト |

ファイル名は `hello-1.2.0-windows-x64-setup.exe` のように `<name>-<version>-<system>-<arch>` で、それぞれ横に `.sha256` があります。別のバージョンをビルドすると先にフォルダを空にします。

Web のビルドには事前圧縮した `.wasm.br` と `.wasm.gz` が含まれます。配信方法は [Web での公開](../web.md)を参照してください。

## 固定されたパッケージ用ダウンロード

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` は、`build` がパッケージのためにダウンロードするファイルを URL とチェックサムとともに一覧します。オフラインの CI では、それらをフォルダに置いて `NSGO_DOWNLOADS_DIR` で指定します。Go モジュールと[ライブラリのネイティブファイル](../libraries.md#go-パッケージのネイティブコード)は対象外です。

## ターミナル

`nsgo dev -target tui` はターミナルでアプリを動かし、`nsgo build -target tui_macos_arm64`（ほかの `tui_` ターゲットも）はコンソール用の実行ファイルを作ります。1 セルは 8×16 ポイントです。テキスト、ボーダー、スクロール、フォーカス、編集は使え、キャンバス、画像、メディア、アニメーションはまだです。`dev` がターミナルを使っているあいだ、ログは `.nsgo/tui.log` に出ます。`examples/tui` を参照してください。

## ライセンスの告知

`build` はアプリがリンクするすべてのライセンスを含む `THIRD_PARTY_NOTICES.txt` をパッケージに入れます。`core.ThirdPartyNotices()` がそれを返すので、クレジット画面に使えます。

不明なライセンスはビルドを失敗させ、コピーレフトのライセンスは警告します。ルールを変えたり、確認したモジュールを許可したりできます。

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## ほかのアプリへの埋め込み

`-embed` はアプリを自分の iOS や Android アプリ向けに XCFramework か AAR としてパッケージします。[埋め込み](../embedding.md)を参照してください。
