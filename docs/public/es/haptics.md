---
title: Háptica
description: Reproduce respuesta háptica predefinida o un patrón de pulsos temporizado.
group: Funciones de plataforma
order: 73
---

## Reproducir una

`mobile.PlayHaptic` reproduce una respuesta en iOS y Android, y no hace nada en otros sitios:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: cambia un valor, como un paso de un selector.
- `HapticLight` a `HapticRigid`: algo aterriza, según su peso.
- `HapticSuccess`, `HapticWarning` y `HapticError`: termina una tarea.

Reprodúcela mientras ocurre el gesto del usuario, no cuando la app hace algo por su cuenta.

## Reproducir un patrón

`mobile.PlayHapticPattern` reproduce pulsos temporizados, cada uno con una `Intensity` y una `Sharpness` de 0 a 1; una `Duration` mantiene uno:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` dice si funciona: en iOS, Android y navegadores de Android. Un patrón vacío detiene la reproducción. Las pruebas leen `app.HapticPatterns`.
