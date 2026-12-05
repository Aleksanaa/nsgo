---
title: Juegos
description: Marca una app como juego, lee mandos y usa Game Center y Play Juegos.
group: Funciones de plataforma
order: 70
---

## Marcar un juego

En `nsgo.yaml`:

```yaml
game: true     # modo juego y categoría de juegos
gamepad: true  # la app acepta mandos de juego
```

Para motores, escenas y plantillas, consulta [NSGo Game](https://github.com/nsgo-dev/game). Para WeChat y Douyin, consulta [minijuegos](building/mini-games.md).

## Mandos

El paquete `gamepad` lee mandos con la distribución estándar, en escritorio, iOS, Android y navegadores. Sondéalo en un bucle de fotogramas:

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

- `gamepad.Pads(cx)` lista los mandos conectados, con su `Family` (Xbox, PlayStation, Nintendo) y si `CanRumble`.
- `gamepad.Rumble` hace vibrar; se detiene solo al pasar el tiempo o cuando la app sale del primer plano.
- `gamepad.EnableFocusNavigation(cx)` deja que el mando mueva el foco por los menús; `gamepad.CaptureInput(cx)` lo pausa durante el juego.

## Servicios de juego

El paquete `gameservices` inicia la sesión del jugador en Game Center o Google Play Juegos e informa de logros y puntuaciones:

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

- `LoadScores` lee clasificaciones; `ShowAchievements` y `ShowLeaderboard` abren las pantallas del sistema.
- Android necesita la biblioteca Play Games Services v2 y el ID del proyecto en su manifiesto:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

En otros sitios, `cx.Env().CanUseGameServices()` es false. Las pruebas usan una simulación con `App.SetGameServicesPlayer` y similares.
