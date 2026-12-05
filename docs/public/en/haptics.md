---
title: Haptics
description: Play preset haptic feedback or a timed pattern of pulses.
group: Platform features
order: 73
---

## Playing one

`mobile.PlayHaptic` plays feedback on iOS and Android, and does nothing elsewhere:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: a value changes, such as a picker's step.
- `HapticLight` to `HapticRigid`: something lands, by its weight.
- `HapticSuccess`, `HapticWarning` and `HapticError`: a task ends.

Play it as the user's gesture happens, not when the app does something on its own.

## Playing a pattern

`mobile.PlayHapticPattern` plays timed pulses, each with an `Intensity` and `Sharpness` from 0 to 1; a `Duration` sustains one:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` says whether it works: on iOS, Android and Android browsers. An empty pattern stops playback. Tests read `app.HapticPatterns`.
