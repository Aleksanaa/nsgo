---
title: ローカライズ
description: アプリの文言を翻訳し、表示言語に従う。
group: コアコンセプト
order: 33
---

## メッセージ

`nsgo.yaml` の隣の `locales/` に、言語ごとの YAML ファイルを ICU MessageFormat で置きます。

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`、`build`、`test` は各メッセージを Go の関数にします。たとえば `locales.Greeting(cx, "Ada")` はアプリの言語の変化に従います。`nsgo i18n` はこの手順だけを行います。

- メッセージは複数形、数値、日付を整形できます：`{d, date, medium}`。
- `description` は翻訳者への説明です。
- `appName` は各言語でのアプリ名です。`NSCameraUsageDescription` のようなキーはその権限の説明を翻訳します（[権限](permissions.md#利用目的の説明)）。

## 言語

`cx.SetLocale("de")` で言語を選び、右から左の言語ではレイアウトが反転します。`cx.SetLocale("")` でシステムに戻ります。

未翻訳や切れた文字を見つけるには、疑似ロケールで実行します。

```sh
nsgo dev -lang en-XA
```

どのビルドも `--nsgo-lang=en-XA` を受け付けます。

## 週、時刻、単位

`i18n.Regional(cx)` はユーザーの週の始まり、12/24 時間制、単位を返します。日付ピッカーと時刻フィールドはこれに従います。`i18n.RegionalOf(lang)` は言語ごとの既定値と、カレンダーを作るための月と曜日の名前を返します。

## NSGo 自身の文言

NSGo のコンポーネントは翻訳済みです。ほかの言語には、`github.com/nsgo-dev/nsgo/base/locales` のようにパッケージ名のキーを自分のファイルに加え、そのメッセージを書きます。依存先にアプリの言語がないと `nsgo` が警告します。`nsgo.yaml` の `i18n: { coverage: off }` で止められます。
