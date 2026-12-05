---
title: Игры
description: Отмечайте приложение как игру, читайте геймпады и используйте Game Center и Play Games.
group: Возможности платформ
order: 70
---

## Отметить игру

В `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Движки, сцены и шаблоны — в [NSGo Game](https://github.com/nsgo-dev/game). Для WeChat и Douyin см. [мини-игры](building/mini-games.md).

## Геймпады

Пакет `gamepad` читает контроллеры со стандартной раскладкой на компьютерах, iOS, Android и в браузерах. Опрашивайте его в цикле кадров:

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

- `gamepad.Pads(cx)` перечисляет подключённые контроллеры с их `Family` (Xbox, PlayStation, Nintendo) и признаком вибрации (`CanRumble`).
- `gamepad.Rumble` включает вибрацию; она останавливается сама по истечении времени или когда приложение уходит с переднего плана.
- `gamepad.EnableFocusNavigation(cx)` позволяет контроллеру перемещать фокус по меню; `gamepad.CaptureInput(cx)` приостанавливает это во время игры.

## Игровые сервисы

Пакет `gameservices` подключает игрока к Game Center или Google Play Games и сообщает достижения и счёт:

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

- `LoadScores` читает таблицы лидеров; `ShowAchievements` и `ShowLeaderboard` открывают системные экраны.
- Android нужна библиотека Play Games Services v2 и ID проекта в манифесте:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

В других местах `cx.Env().CanUseGameServices()` равно false. Тесты используют подмену через `App.SetGameServicesPlayer` и подобные.
