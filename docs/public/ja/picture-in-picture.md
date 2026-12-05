---
title: ピクチャ・イン・ピクチャ
description: Apple プラットフォーム、Android、Web でピクチャ・イン・ピクチャで動画を再生し、iOS では独自のビューを表示する。
group: プラットフォーム機能
order: 72
---

## 動画

iOS では、まずバックグラウンド再生を宣言します。

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

`PictureInPicture` を有効にして `Ref` を持ち、`Possible` が true になったら自分のボタンから開始します。

```go
ref := &core.Ref{}
state := core.NewSignal(cx, core.PictureInPictureState{})
video := core.Video{
    Source: "asset:clip.mp4", Ref: ref,
    PictureInPicture: true, AutoPictureInPicture: true,
    OnPictureInPicture: state.Set,
}
start := ui.Button{
    Text: "Picture in Picture", OnPress: ref.StartPictureInPicture,
    Disabled: func() bool { return !state.Get().Possible },
}
```

- `AutoPictureInPicture` は iOS か Android のアプリがバックグラウンドに移ると自動で開始します。
- `OnPictureInPictureRestore` はユーザーが戻ったときにプレーヤーを戻します。
- 小窓で再生しているあいだ、動画はマウントしたままにしてください。
- `Error` を処理してください。`Possible` が true でもシステムが拒否することがあります。

iOS、tvOS、macOS、Android、標準 API のあるブラウザで使え、それ以外は `Supported: false` です。Web では押下時に開始します。

NSGo を埋め込む Android のホストは `android:supportsPictureInPicture="true"` を宣言し、`onPictureInPictureModeChanged` と `onUserLeaveHint` を `NsgoView` に転送します。

## 独自のビュー（iOS）

`mobile.PictureInPicture` は小窓に独自のビューのツリー（既定 320 × 180 ポイント）を表示します。アプリが字幕を描く動画などです。`Ref` で開始と停止をし、`OnPlay`、`OnPause`、`OnSkip` が小窓のボタンを受け取り、`PausedFunc`、`PositionFunc`、`DurationFunc` が再生の状態を伝えます。Web ビューとシェーダーはそこに表示されません。動画と関係のない使い方は App Store の審査で却下されることがあります。

`nsgo dev -target ios examples/pip` で両方を試せます。

## テスト

`nsgotest.PictureInPictureSupport(supported, possible)` でシステムの対応を設定し、`app.ReportPictureInPicture` と `app.PictureInPictureControl` でシステムの操作を真似します。
