---
title: HarmonyOS
description: Go アプリの HarmonyOS プレビューをビルドし、HAP に署名する。
group: ビルドとリリース
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` は `dist/releases` に `<name>-<version>-harmonyos.hap` を書き出します。エンジンは ArkWeb 内の WebAssembly として動作し、ArkTS ホストがマウントされた内容を ArkUI ビューで描画するため、テキスト、フィールド、スクロール、ダイアログはシステムネイティブのものになります。`PATH` に `hdc` がある場合、`-run` は接続された実機またはエミュレーターに HAP をインストールして起動し、`nsgo test -target harmonyos` は別の `.nsgotest` バンドル ID を使ってエミュレーター上の未署名 HAP からアプリのテストを実行し、インストール済みのアプリを残したまま実行後にテスト用 HAP を削除します。

テンプレートから ArkTS ホストをコンパイルし、アプリの `id` をバンドル名として使用するには、`PATH` に `hvigorw` を通し、`OHOS_BASE_SDK_HOME` にテンプレートのコンパイルおよびターゲット SDK バージョンである API 26（`26.0.0`）の OpenHarmony SDK を設定してください。`build.harmonyos_bundles` にはデフォルトの `auto`、SDK が必須の `exact`、またはコミット済みホストの固定長に合わせて ID をパディングし SDK 不要でビルドできる `padded` を指定します。ターゲットテストも同じ設定を使用し、どのホストをパッケージ化したかを表示します。`harmonyos.permissions` はアプリが要求する `ohos.permission` 名（`MICROPHONE` や `CAMERA` など）を列挙し、`widget.title` はホーム画面カードに表示するタイトルを指定します。

HarmonyOS はプレビュー機能です。エミュレーターには未署名の HAP をインストールできます。プレビューが描画する ArkUI 機能の一覧は[アーキテクチャノート](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)に記載されています。

## 署名済み HAP

AppGallery Connect の署名資材で HAP に署名するには `harmonyos.signing` を設定します。Huawei 製スマートフォンへ直接インストールするには、その実機用のデバッグ証明書とプロファイルが必要です。配布にはリリース用資材を使用してください。[Huawei 署名ガイド](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

パスは `nsgo.yaml` からの相対パスです。環境変数 `NSGO_HARMONY_KEYSTORE_PASSWORD` と `NSGO_HARMONY_KEY_PASSWORD` を設定してください。署名には SDK の `hap-sign-tool.jar` と `JAVA_HOME` または `PATH` 上の Java を使用します。プロファイルに一致させるためビルドはアプリの正確な `id` を維持する必要があり、`auto` モードであっても署名には SDK と `hvigorw` が必要です。アプリディレクトリで `go tool nsgo doctor` を実行すると、パスワードを使わずに署名設定とプロファイルのバンドル名を検証できます。`build -run` は署名済み HAP を `hdc` に渡します。
