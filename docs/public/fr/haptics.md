---
title: Retour haptique
description: Jouer un retour haptique prédéfini ou un motif d'impulsions minuté.
group: Fonctionnalités plateforme
order: 73
---

## En jouer un

`mobile.PlayHaptic` joue un retour sur iOS et Android, et ne fait rien ailleurs :

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection` : une valeur change, comme le cran d'un sélecteur.
- `HapticLight` à `HapticRigid` : quelque chose se pose, selon son poids.
- `HapticSuccess`, `HapticWarning` et `HapticError` : une tâche se termine.

Jouez-le au moment du geste de l'utilisateur, pas quand l'application fait quelque chose d'elle-même.

## Jouer un motif

`mobile.PlayHapticPattern` joue des impulsions minutées, chacune avec une `Intensity` et une `Sharpness` de 0 à 1 ; une `Duration` en prolonge une :

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` dit si cela fonctionne : sur iOS, Android et les navigateurs Android. Un motif vide arrête la lecture. Les tests lisent `app.HapticPatterns`.
