---
title: 触感反馈
description: 播放预设的触感反馈或定时的脉冲序列。
group: 平台功能
order: 73
---

## 播放反馈

`mobile.PlayHaptic` 在 iOS 和 Android 上播放触感反馈，其他平台什么也不做：

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`：值发生变化，比如选择器的一格。
- `HapticLight` 到 `HapticRigid`：某物落下，按轻重区分。
- `HapticSuccess`、`HapticWarning` 和 `HapticError`：任务结束。

在用户手势发生的那一刻播放，不要在应用自己做事时播放。

## 播放序列

`mobile.PlayHapticPattern` 播放定时的脉冲，每个脉冲有 0 到 1 的 `Intensity` 和 `Sharpness`；`Duration` 让脉冲持续：

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` 说明是否支持：iOS、Android 和 Android 上的浏览器。空序列停止播放。测试读取 `app.HapticPatterns`。
