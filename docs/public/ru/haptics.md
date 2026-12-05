---
title: Тактильный отклик
description: Воспроизводите готовый тактильный отклик или рассчитанный по времени узор импульсов.
group: Возможности платформ
order: 73
---

## Воспроизвести отклик

`mobile.PlayHaptic` воспроизводит отклик на iOS и Android и ничего не делает в других местах:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: меняется значение, например шаг выбора.
- `HapticLight`–`HapticRigid`: что-то приземляется, по весу.
- `HapticSuccess`, `HapticWarning` и `HapticError`: задача завершается.

Воспроизводите его во время жеста пользователя, а не когда приложение что-то делает само.

## Воспроизвести узор

`mobile.PlayHapticPattern` воспроизводит импульсы по времени, каждый со своими `Intensity` и `Sharpness` от 0 до 1; `Duration` растягивает импульс:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` сообщает, работает ли это: на iOS, Android и в браузерах Android. Пустой узор останавливает воспроизведение. Тесты читают `app.HapticPatterns`.
