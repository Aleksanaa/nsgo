---
title: 触覚フィードバック
description: 既定の触覚フィードバックか、時間を決めたパルスの並びを再生する。
group: プラットフォーム機能
order: 73
---

## 再生する

`mobile.PlayHaptic` は iOS と Android でフィードバックを再生し、ほかでは何もしません。

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`：ピッカーの 1 目盛りなど、値が変わる。
- `HapticLight`〜`HapticRigid`：何かが着地する。重さで使い分けます。
- `HapticSuccess`、`HapticWarning`、`HapticError`：タスクが終わる。

ユーザーのジェスチャーが起きたその瞬間に鳴らし、アプリが自分で何かをしたときには鳴らさないでください。

## パターンを再生する

`mobile.PlayHapticPattern` は時間を決めたパルスを再生し、各パルスは 0〜1 の `Intensity` と `Sharpness` を持ち、`Duration` で持続させます。

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` で対応状況がわかります（iOS、Android、Android のブラウザ）。空のパターンで止めます。テストでは `app.HapticPatterns` を読みます。
