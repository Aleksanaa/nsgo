---
title: Spiele
description: Eine App als Spiel kennzeichnen, Gamepads lesen und Game Center und Play Games nutzen.
group: Plattformfunktionen
order: 70
---

## Ein Spiel kennzeichnen

In `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Für Engines, Szenen und Vorlagen siehe [NSGo Game](https://github.com/nsgo-dev/game). Für WeChat und Douyin siehe [Minispiele](building/mini-games.md).

## Gamepads

Das Paket `gamepad` liest Controller im Standardlayout, auf Desktops, iOS, Android und in Browsern. Frage es in einer Frame-Schleife ab:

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

- `gamepad.Pads(cx)` listet verbundene Controller, mit ihrer `Family` (Xbox, PlayStation, Nintendo) und ob sie vibrieren können (`CanRumble`).
- `gamepad.Rumble` vibriert; es stoppt von selbst nach der Dauer oder wenn die App den Vordergrund verlässt.
- `gamepad.EnableFocusNavigation(cx)` lässt den Controller den Fokus durch Menüs bewegen; `gamepad.CaptureInput(cx)` pausiert das während des Spiels.

## Spieldienste

Das Paket `gameservices` meldet den Spieler bei Game Center oder Google Play Games an und meldet Erfolge und Punktestände:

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

- `LoadScores` liest Bestenlisten; `ShowAchievements` und `ShowLeaderboard` öffnen die Bildschirme des Systems.
- Android braucht die Bibliothek Play Games Services v2 und die Projekt-ID in seinem Manifest:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Anderswo ist `cx.Env().CanUseGameServices()` false. Tests nutzen eine Attrappe mit `App.SetGameServicesPlayer` und Verwandten.
