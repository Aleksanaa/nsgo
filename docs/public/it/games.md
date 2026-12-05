---
title: Giochi
description: Segna un'app come gioco, leggi i controller e usa Game Center e Play Games.
group: Funzionalità di piattaforma
order: 70
---

## Segnare un gioco

In `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Per motori, scene e modelli, vedi [NSGo Game](https://github.com/nsgo-dev/game). Per WeChat e Douyin, vedi i [minigiochi](building/mini-games.md).

## Controller

Il package `gamepad` legge i controller con layout standard, su desktop, iOS, Android e browser. Interrogalo in un loop di frame:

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

- `gamepad.Pads(cx)` elenca i controller collegati, con la loro `Family` (Xbox, PlayStation, Nintendo) e se possono vibrare (`CanRumble`).
- `gamepad.Rumble` fa vibrare; si ferma da sé dopo la durata o quando l'app lascia il primo piano.
- `gamepad.EnableFocusNavigation(cx)` permette al controller di spostare il focus nei menu; `gamepad.CaptureInput(cx)` lo sospende durante il gioco.

## Servizi di gioco

Il package `gameservices` fa accedere il giocatore a Game Center o Google Play Games, e segnala obiettivi e punteggi:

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

- `LoadScores` legge le classifiche; `ShowAchievements` e `ShowLeaderboard` aprono le schermate del sistema.
- Android richiede la libreria Play Games Services v2 e l'ID del progetto nel manifest:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Altrove, `cx.Env().CanUseGameServices()` è false. I test usano una simulazione con `App.SetGameServicesPlayer` e simili.
