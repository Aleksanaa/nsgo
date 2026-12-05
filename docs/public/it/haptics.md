---
title: Feedback aptico
description: Riproduci un feedback aptico predefinito o una sequenza temporizzata di impulsi.
group: Funzionalità di piattaforma
order: 73
---

## Riprodurne uno

`mobile.PlayHaptic` riproduce un feedback su iOS e Android, e non fa nulla altrove:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: un valore cambia, come lo scatto di un selettore.
- Da `HapticLight` a `HapticRigid`: qualcosa si posa, secondo il suo peso.
- `HapticSuccess`, `HapticWarning` e `HapticError`: un'attività finisce.

Riproducilo mentre avviene il gesto dell'utente, non quando l'app fa qualcosa da sé.

## Riprodurre una sequenza

`mobile.PlayHapticPattern` riproduce impulsi temporizzati, ognuno con `Intensity` e `Sharpness` da 0 a 1; una `Duration` ne prolunga uno:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` dice se funziona: su iOS, Android e browser Android. Una sequenza vuota ferma la riproduzione. I test leggono `app.HapticPatterns`.
