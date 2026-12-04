---
title: ミニプログラムとミニゲーム
description: Go アプリを WeChat、QQ、Alipay、Douyin のミニプログラムとミニゲームとしてビルドし、プレビュー・アップロードし、ホストの API を使う。
group: ビルドとリリース
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

各ターゲットはプラットフォームの開発者ツール用プロジェクトを出力し（`dist/releases/miniprogram/<platform>` にも置かれます）、`-run` と `dev` がそれを開きます。`dev` は保存のたびに再ビルドし、ツールがリロードします。

| ターゲット | プラットフォーム | ツール |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)（Settings > Security でサービスポートを有効化） |
| `miniprogram_qq` | QQ | [QQ 開発者ツール](https://q.qq.com/wiki/tools/devtool/)（macOS） |
| `miniprogram_alipay` | Alipay | [Alipay Mini Program Studio](https://opendocs.alipay.com/mini/ide/download)（macOS） |
| `miniprogram_douyin` | Douyin および ByteDance の他アプリ | [Douyin 開発者ツール](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)（macOS） |

`miniprogram.appid` には各プラットフォーム（`wechat`、`qq`、`alipay`、`douyin`）のミニプログラム AppID を設定します。設定しない場合、WeChat DevTools ではゲスト AppID でプレビューされ、他のツールでは AppID の入力を求められます。WeChat では `-run` および `dev` の各再ビルド時に CLI 経由でプロジェクトを閉じて自動的に開き直すため、DevTools が新しいファイルをコンパイルします。この動作は DevTools 2.01.2510290 で確認されています。プラットフォームのナビゲーションバーにはアプリのタイトルが表示され、`custom_navigation` を有効にするとアプリがページ全体を満たし、セーフエリアによってメニューボタンとの重なりが回避されます。アプリは `Env.Simulated` が true の状態でスマートフォンの OS を読み取ります（`--nsgo-os` を指定した Web と同様）。システムヘッダーが置き換わらないため、スタックの各ページには独自の `Header` が表示されます。QQ、Alipay、Douyin はそれぞれのツール上での実機／ツール検証がまだ済んでおらず、Alipay はまだアプリ経由の戻る操作、キーフレーム、キーボードの高さに対応していません。

ミニプログラムは実験的機能です。ミニプログラムでは Go アプリのみが動作します。また各プラットフォームが圧縮済みモジュールサイズを 2 MB に制限しているため、`examples/gallery-miniprogram` のように `base` を使った数画面のアプリは収まりますが、`ui` のコントロールを使ったアプリはまだ収まらず、収まらない場合は `build` がその旨を通知します。シェーダーは描画されず、WebView、動画、ネイティブコンポーネント、アプリのフォントファイルもまだ表示されません。
