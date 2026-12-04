---
title: アプリストア
description: ストアパッケージをビルドし、Google Play と App Store Connect に公開し、ストア掲載情報を書き、アセットパックと Steam デポを配布する。
group: ビルドとリリース
order: 35
---

`-channel store` または `updates.channel: store` を指定すると、インストーラーやインストールスクリプトの代わりに、アップデートをストア側が担うデスクトップおよび Android 向けパッケージをビルドします。

| ターゲット | ストアパッケージ |
| --- | --- |
| macOS | Mac App Store 向けの `<name>-<version>-macos-<arch>.pkg`。App Sandbox 内で動作し、プロビジョニングプロファイルのアイデンティティで署名され、チームのインストーラーアイデンティティでパッケージ化されます |
| Windows | Microsoft Store 向けの `<name>-<version>-windows-<arch>.msix`。公開時にストア側で署名されます |
| Linux | インストール可能な `<name>-<version>-linux-<arch>.flatpak` に加え、GNOME ランタイム上で Flathub または flatpak-builder 向けに使う AppStream 同梱 `.tar.gz` と `flatpak/<id>.yml` |
| Android | Google Play 向けの App Bundle `<name>-<version>-android-<arch>.aab`。アップロードキーである `sign.keystore` で署名されます |

MSIX は各言語の表示名をカタログの `appName` から読み取り、ない場合はソース言語にフォールバックします。スタートメニュー、タスクバー、ストア用ロゴには 100%、125%、150%、200%、400% のバリアントが含まれます。ツールはリソースインデックスを macOS 上で書き出すため、Windows SDK は不要です。

ストアチャンネルで `-target macos` を指定すると両方の macOS アーキテクチャが選択され、`-target macos_universal` と同様に 1 つの `<name>-<version>-macos-universal.pkg` が出力されます。`arm64-v8a` と `x86_64` の両方を含む 1 つの `<name>-<version>-android-universal.aab` を作るには `-target android_arm64,android_x64` を選択してください。x86_64 スライスには Android NDK が必要です。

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

`android.target_sdk` が未設定の場合、ランタイムは API 36 をターゲットにします。Android App Bundle ビルドは、2026 年 8 月 31 日以降に新規モバイルアプリおよびアップデートで [Google Play が必須とする](https://support.google.com/googleplay/android-developer/answer/11926878) API 36 未満では失敗します。スタンドアロン APK ビルドは警告を出して続行します。

アップロード用に Mac パッケージへ署名するには `sign.macos_profile` を設定します。ウィジェットがない場合、未署名のパッケージでもサンドボックス内で実行できるため、アプリコンテナ・ネットワーク・ユーザー選択ファイルへのアクセスをテストできます。ウィジェット付きのストアビルドでは、同じチームかつ `apple.app_group`（デフォルトは `group.<id>`）を付与した、`<id>` 用の `sign.macos_profile` と `<id>.widgets` 用の macOS `sign.widgets_profile` の両方が必要です。両バンドルはその共有コンテナを使用し、ホームディレクトリの例外は追加されません。`-installers=false` を指定すると `.pkg` とインストーラーアイデンティティを省略しつつ、サンドボックスとプロファイル署名は保持します。`.msix` はパートナーセンターへ、`.aab` は Play Console へアップロードしてください。リリースに指定のアーカイブが揃ったら、`flatpak/<id>.yml` を Flathub に提出します。ローカルでは `flatpak-builder` でもビルドできます。バンドルのインストールは `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak` で行います（対応する GNOME ランタイムがインストール済みであるか、設定済みリモートから取得できる必要があります）。ビルドは Linux ツールチェーンなしで Go 上でバンドルを生成します。ストアパッケージは、アートワークがない場合は透過アイコンを、`linux.categories` が未設定の場合は Utility を使用します。ストア外でのインストール向けに MSIX へ署名するには [`sign.certificate`](signing.md#windows-パッケージの署名) を設定します。証明書のサブジェクトは `windows.store.publisher` と一致する必要があり、インストール先のマシンがその証明書を信頼している必要があります。署名設定がない場合、アップロードされたパッケージはストア側が署名します。

## Google Play への公開

Google Play Developer API を有効にし、選択したトラックへアプリをリリースする権限をサービスアカウントに付与します。`NSGO_PLAY_SERVICE_ACCOUNT` にサービスアカウントの JSON キー本体またはキーファイルのパスを設定してください。[Google Play API の設定](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

このコマンドは `build.output/releases` からプロジェクトバージョンに一致する App Bundle を探します。複数ビルドがある場合はフラグの後に `.aab` パスを渡して選択できます。トラックには `internal`、`production`、またはクローズドテストのトラック ID を指定します。コマンドはバンドルからパッケージ名とバージョンコードを読み取り、そのトラックの既存リリースより大きいバージョンコードであることを検証した上で、バンドルをアップロードしてリリースを確定します。

## ストア掲載情報

ストアのメタデータ（タイトル、サブタイトル、説明、キーワード、リリースノート、URL、スクリーンショット、プレビュー）は、`store/`（または `nsgo.yaml` の `store.dir`）配下にプレーンテキストの YAML と Markdown としてリポジトリに保存します。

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

どちらの `listing.yaml` ファイルにも `version: 1` が必須であり、未知のキーは拒否されます。`zh-Hans` などの正規ロケールディレクトリは、`app_store.locale` または `google_play.locale` でストアごとに上書きしない限り、各ストアのコード（App Store Connect では `zh-Hans`、Google Play では `zh-CN`）へ自動的にマッピングされます。

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

検証は認証情報の読み取りや HTTP リクエストの前に実行され、必須フィールド、ロケールコード、URL スキーム、メディアファイルと枚数（App Store のディスプレイタイプごとにスクリーンショット最大 10 枚・プレビュー最大 3 本、Google Play の画像タイプごとにスクリーンショット最大 8 枚）、文字数制限（App Store: タイトル 30、サブタイトル 30、キーワード 100、プロモーションテキスト 170、説明 4000、リリースノート 4000。Google Play: タイトル 30、簡単な説明 80、詳しい説明 4000、リリースノート 500）をチェックします。

アップロード用認証情報は環境変数のみから取得します。App Store Connect には `NSGO_APP_STORE_KEY`、`NSGO_APP_STORE_KEY_ID`、`NSGO_APP_STORE_ISSUER`（未設定時は公証キーの `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID`、`NSGO_NOTARY_ISSUER` にフォールバック）を、Google Play には `NSGO_PLAY_SERVICE_ACCOUNT`（サービスアカウント JSON ファイルパスまたは JSON 文字列）を使用します。

### ストアコンプライアンス

各リリース向けアンケートの完了状況を `nsgo.yaml` で管理できます。

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

アンケートを完了したら対応するエントリを `true` に変更してください。該当する `-channel store` または `-channel steam` のビルド時に、`false` のままのエントリについてリマインダーが表示されます。YAML で管理しないエントリは省略できます。

- App Store Connect で[年齢制限アンケート](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)と[アプリのプライバシー詳細](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)を完了してください。
- Apple の[暗号化に関するアンケート](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)については、`apple.info.ITSAppUsesNonExemptEncryption` にアプリの回答を YAML の真偽値として設定します。Apple から承認コードが発行された場合は、`apple.info.ITSEncryptionExportComplianceCode` に文字列として設定してください。これらのキーを省略してアップロード時に回答することもできます。Apple ストアビルドではこれらのキーの型とバンドルのプライバシーマニフェストの構造がチェックされます。
- Play Console で[データセーフティ](https://support.google.com/googleplay/android-developer/answer/10787469)を完了してください。内部テストトラックのみで配布されるアプリは免除されます。
- ゲームを審査に提出する前に Steamworks で[コンテンツアンケート](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)を完了してください。

## App Store Connect

App Store Connect でアプリを作成し、iOS 実機用 IPA には App Store 配布プロファイルで、macOS ストア PKG にはチームのインストーラーアイデンティティで署名します。Xcode を備えた Mac 上で、`NSGO_APP_STORE_KEY` に App Store Connect チームキーの `.p8` ファイルまたはテキスト、`NSGO_APP_STORE_KEY_ID` にキー ID、`NSGO_APP_STORE_ISSUER` に Issuer ID を設定します。これらが未設定の場合は、ストア掲載情報と同様に公証キー（`NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID`、`NSGO_NOTARY_ISSUER`）が使用されます。そのキーには対象アプリへのアクセス権とビルドアップロード権限を付与しておいてください。

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

このコマンドはアップロード前にバンドルのビルド番号を確認し、TestFlight に対する Apple の処理結果を報告します。次回のアップロード時には `build_number` を増やしてください。macOS のビルド番号はすべてのアプリバージョンを通じて単調増加する必要がありますが、iOS では新バージョンごとに番号をリセットできます。処理済みのビルドを App Review へ提出する操作は App Store Connect 上で別途行います。[Apple の配布ガイド](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

macOS と iOS では、スクロールビューのエッジエフェクト（`Scroll.EdgeEffects`）、`IOS.BackdropMaterial` を指定しない macOS の背景ブラー、および背景カラーフィルター（単独、または `IOS.BackdropMaterial` なしのブラーとの併用）は、半径指定のブラー、ビュー内でのブラー変化、背景カラーマトリクス適用を行う公開 API が存在しないため、AppKit や UIKit 自身のマテリアルやエッジエフェクトと同じく Core Animation のプライベート API である `CABackdropLayer` と `CAFilter` を通じて描画します。App Store 審査はプライベート API を使用するアプリをリジェクトする場合があります。NSGo がそれらを呼び出すのはエッジバー付きスクロールビューと前述の背景フィルターを使用するときだけですが、macOS および iOS のすべてのビルドにそのシンボル名は含まれます。

`build` が出力するすべての Apple バンドル（アプリ、ウィジェット拡張、App Clip、Apple Watch アプリ、および `-dynamic` `-embed` フレームワーク）にはプライバシーマニフェスト `PrivacyInfo.xcprivacy` が含まれ、NSGo と Go ランタイムが使用する必須理由 API（UserDefaults: `CA92.1`、ファイルタイムスタンプ: `C617.1`、システム起動時刻: `35F9.1`）が宣言されます。`apple.privacy` ではアプリ自身の申告を追加できます（`accessed_apis` と各カテゴリーの理由、`tracking`、`tracking_domains`、Apple の名称に基づく `NSPrivacyCollectedDataTypes` のエントリである `collected_data`）。`resources/` に置かれた `PrivacyInfo.xcprivacy` は置き換えられるのではなくこれらとマージされます。

実機向けに `build` が書き出す各 iOS・tvOS・watchOS バンドル（アプリ、ウィジェット拡張、App Clip）の `Info.plist` には、App Store Connect が確認する SDK および Xcode の `DT` キー（ビルドに使用した Xcode から取得）と `UIRequiredDeviceCapabilities: [arm64]` が含まれます。シミュレーターバンドルには含まれず、`apple.info` で設定したキーはそちらの値が維持されます。`apple.multiple_scenes: true` は iOS アプリのシーンマニフェストで `UIApplicationSupportsMultipleScenes`（デフォルトは false）を有効にします。これにより iPad でユーザーがアプリの複数ウィンドウを開けるようになり、各ウィンドウはユーザーが閉じるまでアプリ共有のシグナルとストレージを使いつつ独立した状態を持ってメインビューを新しく表示します。

## ストアアセットパック

大規模なアセットディレクトリを `mobile.asset_packs` で宣言します。それらのディレクトリ内のファイルは、ベースの Android App Bundle および iOS アプリとは別に配信されます。パック名は小文字英字で始まり、小文字英字・数字・アンダースコアを含められます。

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Android パックは `go tool nsgo build -channel store -target android_arm64` でビルドします。実機でバンドルをテストするには `bundletool build-apks --local-testing` と `bundletool install-apks` を使用してください。NSGo はインストール済みの `install-time` パックを開けます。`fast-follow` モジュールは Play 配信用に含められますが、Play Asset Delivery SDK からそれらのパックを読み取る機能はまだ対応待ちです。

iOS では、`go tool nsgo build -target ios` が `install-time` を Apple の essential ポリシーに、`fast-follow` を prefetch にマッピングします（初回インストール時およびアップデート時の両方）。Xcode 26 以降で Background Assets ダウンローダーがビルドされます。共通の `apple.app_group` またはデフォルトの `group.<id>` を使用してください。アプリの `sign.profile` と `<id>.assetdownloader` 拡張の `sign.asset_packs_profile` の両方にそのグループが必要です。App Store Connect のアセットパックアップロードワークフローを使って、`dist/releases` の `.aar` ファイルを IPA とともにアップロードしてください。[マネージドアセットパックの作成](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

ゴルーチンから `mobile.AssetPackReady(ctx, "levels")` を呼んで準備状況を確認し、`mobile.OpenAssetPackFile("levels", "intro.map")` で宣言ディレクトリからの相対パス指定でファイルを開きます。使用後は返されたリーダーを閉じてください。[Apple アセットパックのローカルテスト](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Steam デポ

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

デフォルトでこのチャンネルを使うには `updates.channel: steam` を設定します。macOS、Windows、Linux ターゲットを選択してください。各 `dist/<name>-<version>-<target>` ディレクトリを対応する Steam デポにアップロードし、起動オプションには macOS ではアプリバンドル、Windows と Linux arm64 では実行ファイル、Linux x64 では `steam-launch.sh` を指定します。アップデートは Steam が処理します。これらのディレクトリにはインストーラー、自己アップデーター、`steam_appid.txt` は含まれません。

Linux x64 デポには Steam Linux Runtime 3.0 および 4.0 向けの GTK 4 とその依存ライブラリが含まれます。ランチャーはシステムに GTK 4.14 以降がない場合にのみこれらを使用します。`nsgo-gtk/` はランチャーの隣に置いたままにしてください。その中の `licenses/` にはライブラリのライセンス、ビルド元ソース、ビルドスクリプトが収められており、GLib、Pango、GTK の LGPL 要件を満たすために必要です。Linux arm64 ではランタイム環境側に GTK 4 が利用可能である必要があります。

Steam クライアント外でローカルテストを行う場合は、`nsgo.yaml` に `steam: {app_id: 480}` を設定し、480 を自分の Steamworks App ID に置き換えてください。`go tool nsgo dev` はネイティブビルドディレクトリに `steam_appid.txt` を書き出し、そのディレクトリを作業ディレクトリとしてアプリを起動します。[Steamworks API](https://partner.steamgames.com/doc/api/steam_api)、[SteamPipe](https://partner.steamgames.com/doc/sdk/uploading)。
