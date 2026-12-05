---
title: Jeux
description: Marquer une application comme jeu, lire les manettes, et utiliser Game Center et Play Games.
group: Fonctionnalités plateforme
order: 70
---

## Marquer un jeu

Dans `nsgo.yaml` :

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Pour les moteurs, scènes et modèles, voir [NSGo Game](https://github.com/nsgo-dev/game). Pour WeChat et Douyin, voir les [mini-jeux](building/mini-games.md).

## Manettes

Le package `gamepad` lit les manettes à disposition standard, sur ordinateur, iOS, Android et les navigateurs. Interrogez-le dans une boucle d'images :

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `gamepad.Pads(cx)` liste les manettes connectées, avec leur `Family` (Xbox, PlayStation, Nintendo) et si elles peuvent vibrer (`CanRumble`).
- `gamepad.Rumble` fait vibrer ; la vibration s'arrête seule après la durée ou quand l'application quitte le premier plan.
- `gamepad.EnableFocusNavigation(cx)` permet à la manette de déplacer le focus dans les menus ; `gamepad.CaptureInput(cx)` suspend cela pendant le jeu.

## Services de jeu

Le package `gameservices` connecte le joueur à Game Center ou Google Play Games, et signale succès et scores :

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

- `LoadScores` lit les classements ; `ShowAchievements` et `ShowLeaderboard` ouvrent les écrans du système.
- Android demande la bibliothèque Play Games Services v2 et l'ID du projet dans son manifeste :

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Ailleurs, `cx.Env().CanUseGameServices()` vaut false. Les tests utilisent un simulacre avec `App.SetGameServicesPlayer` et consorts.
