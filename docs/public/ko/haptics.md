---
title: 햅틱
description: 미리 정한 햅틱 피드백이나 시간을 맞춘 진동 패턴을 재생합니다.
group: 플랫폼 기능
order: 73
---

## 재생

`mobile.PlayHaptic`은 iOS와 Android에서 피드백을 재생하고, 다른 곳에서는 아무것도 하지 않습니다.

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: 선택기의 한 칸처럼 값이 바뀜.
- `HapticLight`~`HapticRigid`: 무언가가 닿음. 무게에 따라 고릅니다.
- `HapticSuccess`, `HapticWarning`, `HapticError`: 작업이 끝남.

사용자의 제스처가 일어나는 순간에 재생하고, 앱이 스스로 무언가를 할 때는 재생하지 마세요.

## 패턴 재생

`mobile.PlayHapticPattern`은 시간을 맞춘 진동을 재생하며, 각 진동은 0~1의 `Intensity`와 `Sharpness`를 갖고 `Duration`으로 지속됩니다.

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()`으로 지원 여부를 압니다(iOS, Android, Android 브라우저). 빈 패턴은 재생을 멈춥니다. 테스트는 `app.HapticPatterns`를 읽습니다.
