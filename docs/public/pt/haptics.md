---
title: Háptica
description: Reproduza feedback háptico predefinido ou um padrão cronometrado de pulsos.
group: Recursos de plataforma
order: 73
---

## Reproduzir um

`mobile.PlayHaptic` reproduz feedback no iOS e Android, e não faz nada nos demais:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: um valor muda, como o passo de um seletor.
- `HapticLight` a `HapticRigid`: algo pousa, conforme seu peso.
- `HapticSuccess`, `HapticWarning` e `HapticError`: uma tarefa termina.

Reproduza durante o gesto do usuário, não quando o app faz algo por conta própria.

## Reproduzir um padrão

`mobile.PlayHapticPattern` reproduz pulsos cronometrados, cada um com `Intensity` e `Sharpness` de 0 a 1; uma `Duration` sustenta um:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` diz se funciona: no iOS, Android e navegadores Android. Um padrão vazio para a reprodução. Os testes leem `app.HapticPatterns`.
