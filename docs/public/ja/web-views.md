---
title: Web ビュー、動画、カメラ
description: アプリ内で Web ページを表示し、動画を再生し、カメラをプレビューする。
group: コアコンセプト
order: 25
---

## Web ビュー

`core.WebView` は Web ページか HTML を表示します。

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- `core.Ref` を付けると `Load`、`Reload`、`GoBack`、`GoForward`、`Evaluate` を呼べます。
- `OnNavigationStateChange` は URL、タイトル、履歴を報告します。
- `UserAgent` はユーザーエージェントを置き換え、`UserAgentSuffix` は末尾に追加します。
- `InjectedJavaScriptBeforeContent` はページ自身のスクリプトより先にスクリプトを実行します。

tvOS とミニプログラムには Web ビューがありません。そこでは `cx.Env().HasWebView()` が false で、ビューは `OnError` でエラーを報告します。それらのターゲットでは別のものを表示してください。

### 権限と制限

- **カメラとマイク**：`Media` を `core.WebCamera`、`core.WebMicrophone` またはその両方にし、`nsgo.yaml` で権限を宣言します（[権限](permissions.md)）。
- **ページが読み込めるもの**：`Subresources` はスクリプト、画像、リクエストを制限します。自分で書いていない HTML には `&core.WebSubresources{Schemes: []string{"data"}}` など。
- **ポップアップ**：`OnOpenWindow` が新しいウィンドウの要求を受け取ります。URL を自分で開くか無視します。
- **ダウンロード**：`OnDownload` はアプリのデータフォルダにファイルを保存します。なければダウンロードは取り消されます。
- **音**：`Muted` はページを消音します。
- **スマートフォン表示**：`Mobile` はデスクトップでページをスマートフォンのように表示します。

## 動画

`core.Video` はプラットフォームのプレーヤーでファイルや URL を再生します。

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`、`Rate`、`Muted` で再生を制御し、`Func` 形はシグナルに従います。`OnPlay` と `OnPause` は組み込みコントロールの操作を報告するので、状態を同期させてください。
- `OnLoad` は再生速度を変えられるかなどの `VideoInfo` を返します。
- `Headers` は Android、Apple プラットフォーム、Linux で `Referer` などの HTTP ヘッダーを送ります。
- `AudioSource` は Apple プラットフォームで別ファイルの音声を再生します。
- 透過動画：Apple プラットフォームではアルファ付き HEVC、Linux と対応ブラウザではアルファ付き VP9 WebM。アルファを保てないときは `OnError` に `core.MediaErrorAlphaUnsupported` の `*core.MediaError` が届きます。

Linux では動画に GStreamer のプラグインが必要で、速度変更には `scaletempo`、HTTP には `souphttpsrc` が必要です。

## カメラのプレビュー

`core.CameraPreview` は macOS でカメラのライブ映像をレイアウトの中に表示します。

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` は `cx.Env().Cameras()` から 1 台を選び、空なら既定のカメラです。
- 初回表示時にカメラの権限を求めるので、`apple.info` に `NSCameraUsageDescription` が必要です。拒否されると `OnError` に `core.CodeDenied` が届きます。
- `cx.Env().CanPreviewCamera()` でプラットフォームが対応しているかわかります。
