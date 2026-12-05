---
title: HarmonyOS
description: HarmonyOS 向けに Go アプリをビルドし、HAP に署名する。
group: ビルドとリリース
order: 91
---

実験的です。アプリは WebAssembly として動き、ArkUI がビューを描くので、テキスト、フィールド、スクロールはシステムのものです。

## 実行

```sh
nsgo build -target harmonyos -run
```

`.hap` を `dist/releases` に書き、`PATH` に `hdc` があれば、つながっているデバイスかエミュレータにインストールして起動します。`nsgo test -target harmonyos` はエミュレータでテストを実行します。

- アプリの `id` をバンドル名に使うには、`hvigorw` を `PATH` に置き、`OHOS_BASE_SDK_HOME` を API 26 の OpenHarmony SDK にします。SDK がなければ `build.harmonyos_bundles` が id を補います。
- `harmonyos.permissions` はアプリが求める `MICROPHONE` などの権限を並べます。
- [アーキテクチャのメモ](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)に ArkUI で描けるものがあります。

## 署名した HAP

エミュレータは署名なしの HAP をインストールできますが、スマートフォンには AppGallery Connect の素材で署名が必要です（[Huawei のガイド](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)）。

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

`NSGO_HARMONY_KEYSTORE_PASSWORD` と `NSGO_HARMONY_KEY_PASSWORD` を設定します。署名には SDK、`hvigorw`、Java が必要です。`nsgo doctor` が設定を確かめます。
