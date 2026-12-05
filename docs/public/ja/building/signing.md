---
title: 署名と公証
description: すべてのプラットフォームのパッケージに署名し、Windows のダウンロードに署名し、Mac アプリを公証する。
group: ビルドとリリース
order: 84
---

## 署名

`nsgo.yaml` で署名のファイルを指定します。

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # signs the macOS app, else ad hoc
  profile: assets/AppStore.mobileprovision  # signs the IPA
  keystore: assets/release.p12              # signs APKs, with key_alias
  certificate: assets/codesign.pfx          # signs the Windows app and its installer
  # widgets_profile: assets/Widgets.mobileprovision  # the iOS extension's profile; use a macOS profile for a Mac App Store build
  # share_profile: assets/Share.mobileprovision      # signs the IPA's share extension
  # clip_profile: assets/Clip.mobileprovision        # signs the IPA's App Clip
```

- パスワードは環境変数 `NSGO_KEYSTORE_PASSWORD`、`NSGO_KEY_PASSWORD`、`NSGO_CERTIFICATE_PASSWORD` から取ります。
- `-team` は iPhone 向けビルドに署名し、`-profile`、`-macos-profile` などの `-…-profile` フラグはプロファイルを上書きします。
- Apple Watch のアプリは watch 専用の IPA としてビルドします。`sign.watch_profile` で watch アプリに専用のプロファイルを与えるか、ワイルドカードのプロファイルを使います。

## Windows パッケージの署名

`sign.certificate`（`.pfx`）は実行ファイル、そのライブラリ、インストーラ、MSIX に署名します。署名は Go で行うので、Windows SDK なしで Mac から Windows のビルドに署名できます。

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

ハードウェアトークンやクラウドの証明書は、`%1` を対象ファイルとする自分のコマンドで署名します。

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

署名は発行元を証明しますが、[SmartScreen の評価](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)は別に積み上がります。

## 公証（Notarize）

公証した Mac アプリは Gatekeeper の警告なしで開きます。まず資格情報を一度保存します。

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

次に Developer ID で署名し、資格情報を指定します。

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` は Hardened Runtime で署名し、ディスクイメージを提出し、数分待ってチケットをステープルします。CI では代わりに App Store Connect の API キーから `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID`、`NSGO_NOTARY_ISSUER` を設定します。`apple.info` の利用目的の説明（マイクなど）が Hardened Runtime に必要なエンタイトルメントを加えます。
