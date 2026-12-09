---
title: Games
description: Mark an app as a game, read gamepads, and use Game Center and Play Games.
group: Platform features
order: 70
---

## Marking a game

In `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

For engines, scenes and templates, see [NSGo Game](https://github.com/nsgo-dev/game). For WeChat and Douyin, see [mini games](building/mini-games.md).

## Gamepads

Package `gamepad` reads controllers in the standard layout, on desktops, iOS, Android and browsers. Poll it in a frame loop:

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

- `gamepad.Pads(cx)` lists connected controllers, with their `Family` (Xbox, PlayStation, Nintendo), whether they are `Mapped` to the standard layout, and whether they `CanRumble`.
- `Pad.Motion` reports the controller's rotation rate in radians per second when it has a gyroscope, such as a Switch Pro Controller on Windows, or from the Linux `hid-nintendo` IMU node.
- `gamepad.AddMappings(text)` loads additional SDL GameControllerDB lines (overriding built-in entries) for non-standard browsers, Windows raw HID pads and Linux evdev controllers.
- `gamepad.Rumble` vibrates; it stops on its own after the duration or when the app leaves the foreground.
- `gamepad.EnableFocusNavigation(cx)` lets the controller move focus through menus; `gamepad.CaptureInput(cx)` pauses that during play.

## Game services

Package `gameservices` signs the player in to Game Center or Google Play Games, and reports achievements and scores:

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

- `LoadScores` reads leaderboards; `ShowAchievements` and `ShowLeaderboard` open the system screens.
- Keep Game Center and Google Play Games achievement and leaderboard definitions in `store/games.yaml` and sync them to both stores with `nsgo publish games` ([App stores](building/stores.md#game-center-and-play-games)).
- Android needs the Play Games Services v2 library and the project ID in its manifest:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Elsewhere, `cx.Env().CanUseGameServices()` is false. Tests use a fake with `App.SetGameServicesPlayer` and friends.
