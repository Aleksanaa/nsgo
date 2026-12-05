---
title: 觸覺回饋
description: 播放預設的觸覺回饋或定時的脈衝序列。
group: 平台功能
order: 73
---

## 播放反饋

`mobile.PlayHaptic` 在 iOS 和 Android 上播放觸覺回饋，其他平台什麼也不做：

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`：值發生變化，比如選擇器的一格。
- `HapticLight` 到 `HapticRigid`：某物落下，按輕重區分。
- `HapticSuccess`、`HapticWarning` 和 `HapticError`：任務結束。

在使用者手勢發生的那一刻播放，不要在應用程式自己做事時播放。

## 播放序列

`mobile.PlayHapticPattern` 播放定時的脈衝，每個脈衝有 0 到 1 的 `Intensity` 和 `Sharpness`；`Duration` 讓脈衝持續：

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` 說明是否支援：iOS、Android 和 Android 上的瀏覽器。空序列停止播放。測試讀取 `app.HapticPatterns`。
