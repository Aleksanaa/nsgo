---
title: アプリストア
description: ストア用パッケージを作り、Google Play と App Store Connect に公開し、ストアの情報を書き、アセットパックと Steam のデポを出す。
group: ビルドとリリース
order: 85
---

## ストア用パッケージ

`-channel store`（または `updates.channel: store`）は、インストーラの代わりに、更新をストアに任せるパッケージを作ります。

| ターゲット | パッケージ |
| --- | --- |
| macOS | Mac App Store 用のサンドボックス化された `.pkg` |
| Windows | Microsoft Store 用の `.msix`。ストアが署名します |
| Linux | `.flatpak` と Flathub 用のマニフェスト |
| Android | Google Play 用の `.aab`。アップロード鍵で署名します |

ストアごとにいくつか設定が必要です。

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

- Google Play は API 36 を求め、これが既定です。
- Mac のパッケージには `sign.macos_profile` で署名します。ウィジェットがあれば、`apple.app_group` を共有する macOS の `sign.widgets_profile` も加えます。
- `-target macos` は 1 つのユニバーサル `.pkg` を、`-target android_arm64,android_x64` は 1 つのユニバーサル `.aab` を作ります。
- `.msix` は Partner Center に、`.aab` は Play Console にアップロードするか、下のとおり公開します。`flatpak/<id>.yml` は Flathub に出します。

## Google Play への公開

Play Console でサービスアカウントに公開の権限を与え（[設定](https://developers.google.com/android-publisher/getting_started)）、次を実行します。

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- 資格情報は `NSGO_PLAY_SERVICE_ACCOUNT`（鍵ファイルかその JSON）から、なければ CI の Workload Identity Federation などの Google のアプリケーションデフォルト認証情報から取ります。
- `-track` は `internal`、`production`、またはクローズドテストです。
- `-rollout 0.1` で段階的公開を始めます。

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

あとからアップロードし直さずに公開の進み具合を管理します。

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## ストアの情報

タイトル、説明、リリースノート、スクリーンショットをリポジトリの `store/` に置きます。

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

```sh
nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` はアップロードせずに長さ、言語、メディアを確かめます。App Store Connect は `NSGO_APP_STORE_KEY`、`NSGO_APP_STORE_KEY_ID`、`NSGO_APP_STORE_ISSUER`、または公証用の鍵を使います。

### ストアのコンプライアンス

各ストアのアンケートの状況を記録します。ストア向けビルドはまだ `false` のものを知らせます。

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Apple の[年齢制限](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)、[プライバシー](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)、[暗号化](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)、Google の[データセーフティ](https://support.google.com/googleplay/android-developer/answer/10787469)、Steam の[コンテンツアンケート](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)を済ませてください。`apple.info.ITSAppUsesNonExemptEncryption` はビルドの中で暗号化の質問に答えます。

## App Store Connect

iOS の IPA には App Store のプロファイルで、macOS の `.pkg` にはインストーラの ID で署名し、アップロードします。

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

ツールはビルド番号を確かめ、TestFlight の処理結果を報告します。アップロードごとに `build_number` を上げてください。審査には App Store Connect から提出します。

知っておくこと：

- すべての Apple のバンドルにはプライバシーマニフェストがあり、`apple.privacy` でアプリの宣言を加えます。
- スクロールの端の効果と一部の背景ぼかしは、Apple 自身のコントロールと同じく Core Animation の非公開 API を使います。App Review が異を唱える可能性があります。
- `apple.multiple_scenes: true` で iPad のユーザーがアプリのウィンドウを複数開けます。

## ストアのアセットパック

大きなアセットは、Android と iOS で基本のアプリとは別にダウンロードできます。

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` はアプリと一緒に、`fast-follow` はその直後に届きます。
- ゴルーチンから `mobile.AssetPackReady` と `mobile.OpenAssetPackFile` で読みます。
- iOS には Xcode 26、App Group、`sign.asset_packs_profile` が必要で、`.aar` ファイルを IPA と一緒にアップロードします（[Apple のガイド](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)）。

## Steam デポ

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

各 `dist/<name>-<version>-<target>` フォルダを対応するデポにアップロードします。更新は Steam が行います。Linux x64 のデポは Steam Linux Runtime 用に GTK 4 を持つので、`nsgo-gtk/` をランチャーの横に置いてください。ローカルで試すには `steam: {app_id: 480}` を自分の App ID にします。
