---
title: ミニゲーム
description: Go のゲームを WeChat と Douyin のミニゲームとして動かす。
group: ビルドとリリース
order: 90
---

実験的です。ミニゲームにはページがなく、Go がアプリ全体を 1 枚のキャンバスに描くので、リアルタイムのゲームに向いています。どちらのプラットフォームのツールでもまだ動かしていません。

## 実行

```sh
nsgo dev -target minigame_wechat
```

Douyin には `minigame_douyin`、両方には `minigame` を使います。プラットフォームの開発者ツールでゲームを開きます。アップロードは[ミニプログラム](mini-programs.md#プレビューとアップロード)と同じです。

## 設定

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # または portrait（既定）
  subpackages:                # 4 MB のメインパッケージから外すリソース
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

ミニゲームはミニプログラムとは別の自分の AppID を持ちます。WeChat のツールは AppID のないゲームを開かないので、それまでは[サンドボックス](https://developers.weixin.qq.com/sandbox)のテスト用 AppID を使えます。

## 使えるもの

- タップ、長押し、慣性とバウンスのあるスクロール
- キャンバス、画像、プラットフォームのキーボードを使うテキストフィールド、音、フォント、触覚フィードバック、クリップボード、リンク
- `net/http`、`fetch`、`WebSocket`

まだ使えないもの：トランジション（すぐに変わります）、マスクとフィルター、戻るボタン、テーマの変更、`core.Download`、Douyin での `Scope.Secrets`。

## カプセルを避ける

ホストのメニューと閉じるボタンは右上の角にかぶさり、そこへのタッチを受け取ります。自分のボタンはその枠である `miniprogram.MenuButton(cx)` の外に置いてください。

## サイズ

メインパッケージは最大 4 MB、ゲーム全体は WeChat で 30 MB、Douyin で 20 MB までです。超えると `build` が何が大きすぎるかを示します。

大きなリソースは `subpackages` で、`resources/` 以下のファイル、フォルダ、パターンを指定してメインパッケージから外します。サブパッケージはゲームがそのファイルを最初に読むときに、`preload: true` ならゲームの開始前に読み込まれます。

## シェーダー

シェーダーをコンパイルするか `gpu` を使うゲームは WebGL 2 で描きます。ほかのゲームは 2D で描き、約 0.5 MB 小さくなります。`webgl: false` か `true` で自分で選べます。

- iOS の WeChat で WebGL 2 が使えるのは高性能モードだけです。MP コンソールでゲームに有効にし、`ios_high_performance: true` を設定し、iPhone で試してください。
- WebGL 2 が使えないと、シェーダーは何も描かず、`Env.SupportsGPU()` は false です。

## ネットワーク

`net/http`、`fetch`、`WebSocket` はそのまま動きます。MP コンソールでゲームの許可リストに `https` と `wss` のドメインを加えてください。WeChat は `PATCH` を送らず、同時に開けるソケットは 5 つまでです。

## 友達ランキング

`minigame.friend_ranking: true` を設定します。`SetCloudStorage` で各プレイヤーのスコアを保存し、`ShowRanking` で友達のスコアを画像に描きます。

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

ゲームが自分のキャンバスを読み戻せなくなるので、既定では無効です。Douyin では `wxgame` の代わりに `ttgame` を使います。広告や決済などのほかのホスト API は[ミニプログラム](mini-programs.md#ミニプログラムとミニゲームのホスト-api)を参照してください。
