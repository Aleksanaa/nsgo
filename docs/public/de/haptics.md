---
title: Haptik
description: Vordefiniertes haptisches Feedback oder ein zeitlich gesteuertes Impulsmuster abspielen.
group: Plattformfunktionen
order: 73
---

## Eines abspielen

`mobile.PlayHaptic` spielt Feedback auf iOS und Android und tut anderswo nichts:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: Ein Wert ändert sich, etwa der Schritt einer Auswahl.
- `HapticLight` bis `HapticRigid`: Etwas landet, nach seinem Gewicht.
- `HapticSuccess`, `HapticWarning` und `HapticError`: Eine Aufgabe endet.

Spiele es, während die Geste des Nutzers geschieht, nicht wenn die App von sich aus etwas tut.

## Ein Muster abspielen

`mobile.PlayHapticPattern` spielt zeitlich gesteuerte Impulse, jeder mit `Intensity` und `Sharpness` von 0 bis 1; eine `Duration` hält einen an:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` sagt, ob es funktioniert: auf iOS, Android und Android-Browsern. Ein leeres Muster stoppt die Wiedergabe. Tests lesen `app.HapticPatterns`.
