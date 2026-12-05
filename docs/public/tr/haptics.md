---
title: Dokunsal geri bildirim
description: Hazır dokunsal geri bildirim veya zamanlanmış bir darbe deseni çalın.
group: Platform özellikleri
order: 73
---

## Birini çalmak

`mobile.PlayHaptic`, iOS ve Android'de geri bildirim çalar, başka yerlerde hiçbir şey yapmaz:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: bir seçicinin adımı gibi bir değer değişir.
- `HapticLight`'tan `HapticRigid`'e: bir şey ağırlığına göre yere iner.
- `HapticSuccess`, `HapticWarning` ve `HapticError`: bir görev biter.

Uygulama kendiliğinden bir şey yaptığında değil, kullanıcının hareketi sırasında çalın.

## Bir desen çalmak

`mobile.PlayHapticPattern`, her biri 0 ile 1 arasında `Intensity` ve `Sharpness` değerine sahip zamanlanmış darbeler çalar; bir `Duration` bir darbeyi sürdürür:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` çalışıp çalışmadığını söyler: iOS, Android ve Android tarayıcılarında. Boş bir desen çalmayı durdurur. Testler `app.HapticPatterns` değerini okur.
