---
title: ミニプログラム
description: Go のアプリを WeChat、QQ、Alipay、Douyin のミニプログラムとして動かし、アップロードする。
group: ビルドとリリース
order: 89
---

実験的です。ミニプログラムとして動くのは Go のアプリで、TSX のアプリは動きません。リアルタイムのゲームは[ミニゲーム](mini-games.md)としてビルドしてください。

## 実行

```sh
nsgo dev -target miniprogram_wechat
```

プラットフォームの開発者ツールでアプリを開き、保存すると再ビルドします。

| ターゲット | 開発者ツール |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)。サービスポートを有効に（設定 → セキュリティ） |
| `miniprogram_qq` | [QQ の開発者ツール](https://q.qq.com/wiki/tools/devtool/)、macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download)、macOS |
| `miniprogram_douyin` | [Douyin の開発者ツール](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)、macOS |

`nsgo.yaml` にプラットフォームごとの AppID を書きます。なければ WeChat はテスト用の AppID でプレビューします。

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # 2 MB のメインパッケージから外すリソース
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## 制限

- **パッケージあたり 2 MB**：メインパッケージと各サブパッケージはそれぞれ 2 MB に収める必要があります。モジュールが圧縮後 2 MB を超えると、`nsgo.yaml` で `wasm.split: off` を設定していない限り、`nsgo build` がリンク後にサブパッケージ（`nsgo-app`、`nsgo-app-1`、… および任意の `nsgo-data-0` ブロブ）へ自動分割します。`wasm.mode`（既定は `shared`、ホストがインスタンス間で可変 WebAssembly グローバルをインポートできない場合は `memregs`、単一の `.wasm` を保ちつつデータをサブパッケージへ外出しする場合は `data`）や `core.Deferred` / `wasm.chunks` を使って、重い画面をオンデマンドのサブパッケージに遅延できます（`subpackage:` で `miniprogram.subpackages` と同居させることも可能です）。大きなリソースは `resources/` 配下のファイル、フォルダ、または `path.Match` パターンで `miniprogram.subpackages` に移します。サブパッケージはアプリがその中のファイルを最初に読むとき（`Scope.ReadAsset`、画像、動画、バンドルフォント）、あるいは `preload: true` でアプリ起動前に読み込まれます。
- **使えないもの**：Web ビュー、独自のネイティブコンポーネント、シェーダー、`gpu`。
- **キャンバス**：QQ、Alipay、Douyin では変わるたびに画像として送るので、アニメーションはカクつきます。WeChat はアニメーションするキャンバスをそのまま描きます。
- **WeChat でしか試していません**。Alipay では戻る操作、キーフレーム、キーボードの高さがまだ動きません。

## 知っておくこと

- プラットフォームのナビゲーションバーにアプリのタイトルが表示されます。`miniprogram.custom_navigation: true` でアプリがページ全体を使います。
- Alipay と古い Douyin には安全な乱数源がなく、`Env.HasSecureRandom()` は false です。鍵やトークンはサーバーで作ってください。
- WeChat で `Speak` を使うには、MP コンソールで WechatSI プラグイン（`wx069ba97219f66d99`）を有効にし、`miniprogram.wechat_speech_plugin: "0.3.5"` を設定します。

## プレビューとアップロード

WeChat と Douyin だけで、ミニプログラムと[ミニゲーム](mini-games.md)の両方に使えます。まずビルドします。

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

プラットフォームのツールをインストールし、一度サインインします。

| プラットフォーム | インストール | サインイン |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | `NSGO_MINIPROGRAM_UPLOAD_KEY` をコードのアップロード鍵に（MP コンソール → 開発設定） |
| WeChat（鍵なし） | — | WeChat DevTools にログイン |
| Douyin のミニプログラム | `npm i -g tt-ide-cli` | `tma login` |
| Douyin のミニゲーム | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID は `nsgo.yaml` から取り、`NSGO_MINIPROGRAM_APP_ID` で上書きできます。WeChat がこのマシンの IP を拒否すると、鍵の許可リストに加えるアドレスがエラーに出ます。

## ミニプログラムとミニゲームのホスト API

`miniprogram` パッケージは WeChat と Douyin の共有、広告、決済、購読メッセージ、友達ランキング、ゲームクラブのボタンを呼びます。ほかでは呼び出しは `miniprogram.ErrUnsupported` を返します。

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | WeChat ミニゲーム | WeChat ミニプログラム | Douyin ミニゲーム | Douyin ミニプログラム |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **共有**：共有メニューは `OnShareRequest` が返すカードを共有し、カードはその `Query` でアプリを開き、`LaunchOptions` と `OnShow` で読めます。
- **決済**：`RequestPayment` のフィールドはアプリのサーバーが署名します。提供する前にサーバーで注文を確かめてください。
- **友達ランキング**：[ミニゲーム](mini-games.md#友達ランキング)を参照してください。
- **プラットフォームの判定**：`miniprogram.Current()` は、ミニプログラムかミニゲームか、どのプラットフォームかを返します。アプリ外へのリンクなど、審査で拒否されるものを隠すのに使います。
