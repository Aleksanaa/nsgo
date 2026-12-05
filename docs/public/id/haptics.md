---
title: Haptik
description: Putar umpan balik haptik bawaan atau pola denyut berwaktu.
group: Fitur platform
order: 73
---

## Memutar satu

`mobile.PlayHaptic` memutar umpan balik di iOS dan Android, dan tidak melakukan apa-apa di tempat lain:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: nilai berubah, seperti langkah pemilih.
- `HapticLight` hingga `HapticRigid`: sesuatu mendarat, sesuai bobotnya.
- `HapticSuccess`, `HapticWarning`, dan `HapticError`: tugas selesai.

Putar saat gestur pengguna terjadi, bukan saat aplikasi melakukan sesuatu sendiri.

## Memutar pola

`mobile.PlayHapticPattern` memutar denyut berwaktu, masing-masing dengan `Intensity` dan `Sharpness` dari 0 sampai 1; `Duration` menahan satu denyut:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` memberi tahu apakah berfungsi: di iOS, Android, dan browser Android. Pola kosong menghentikan pemutaran. Tes membaca `app.HapticPatterns`.
