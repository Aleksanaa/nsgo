---
title: Игры
description: Пометка приложения как игры, геймпады и сервисы Game Center и Play Игр.
group: Возможности платформ
order: 72
---

Установите `game: true` в `nsgo.yaml` для игры. Android классифицирует приложение как игру и применяет системные оптимизации Game Mode. macOS и iOS включают Game Mode, macOS по умолчанию выбирает категорию Games, а Linux добавляет `Game` в `.desktop`-файл. Явно заданные `macos.category` или ключ Game Mode в `apple.info` имеют приоритет.

Установите `gamepad: true`, если приложение поддерживает аппаратный геймпад. Android объявляет необязательными как геймпад, так и сенсорный экран. macOS, iOS и tvOS объявляют профиль Extended Gamepad, а tvOS также профиль Micro Gamepad для пульта Siri Remote; ключи контроллера в `apple.info` имеют приоритет.

## Геймпады

Пакет `gamepad` читает подключённые игровые контроллеры в стандартной раскладке W3C Standard Gamepad (от `ButtonSouth`/`ButtonA` до `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` сообщает, поддерживает ли цель контроллеры (macOS, iOS, Windows, Linux, Android и браузеры с Gamepad API).

`gamepad.Pads(cx)` — отслеживаемое реактивное чтение, которое перерисовывает области видимости при подключении или отключении контроллеров, не перерисовывая их при изменении кнопок или стиков. Каждый `gamepad.Pad` предоставляет своё семейство `Family` (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` или `FamilyGeneric`, которое также определяет `gamepad.DetectFamily`), USB `VendorID` и `ProductID` там, где платформа о них сообщает, и `CanRumble` для поддержки вибромоторов. Внутри цикла `RequestAnimationFrame` `gamepad.State(cx, id)` возвращает кнопки контроллера (`[0, 1]`, причём `Pad.Pressed` равно true при `>= 0.5`) и оси (`[-1, 1]`, отрицательные значения — влево/вверх, положительные — вправо/вниз), снимаемые один раз за кадр дисплея.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` управляет низкочастотным (тяжёлым/левым) и высокочастотным (лёгким/правым) вибромоторами с интенсивностью, ограниченной `[0, 1]`, заменяя любую текущую вибрацию на этом контроллере и автоматически останавливаясь по истечении `duration`, когда приложение уходит в фон или теряет фокус (`cx.Env().Lifecycle() != core.LifecycleActive`), когда освобождается `cx` или когда контроллер отключается. `gamepad.StopRumble(cx, id)` останавливает вибрацию досрочно; контроллеры с `CanRumble == false` корректно игнорируют вызовы вибрации.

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

Вызовите `gamepad.EnableFocusNavigation(cx)`, чтобы включить навигацию по нативным точкам остановки фокуса с контроллера (крестовина и левый стик перемещают фокус, `ButtonSouth` активирует элемент управления в фокусе, а `ButtonEast` выполняет возврат назад). Активные игровые представления вызывают `gamepad.CaptureInput(cx)`, чтобы приостановить навигацию фокусом, пока они смонтированы.

## Игровые сервисы

Пакет `gameservices` предоставляет независимый от поставщика API для входа игрока, достижений, таблиц лидеров и нативных оверлеев Game Center / Play Games там, где `cx.Env().CanUseGameServices()` равно true. Каждая функция обратного вызова выполняется в горутине движка, поэтому может напрямую устанавливать сигналы, не блокируя кадры.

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

`gameservices.ReportAchievement` ограничивает прогресс диапазоном `0..100` (`100` открывает достижение). `gameservices.LoadScores` читает упорядоченные по рангу строки `gameservices.ScoreEntry` для `Global` или `Friends` за `AllTime`, `Week` или `Today`, а `gameservices.ShowAchievements` и `gameservices.ShowLeaderboard` открывают нативные оверлеи платформы. macOS, iOS и tvOS обращаются к GameKit через purego; Android будет обращаться к Play Games Services через хук среды выполнения Java, которого в среде выполнения пока нет, поэтому сейчас он сообщает `CanUseGameServices() == false`; Windows, Linux, веб, watchOS и мини-программы сообщают `CanUseGameServices() == false` и отвечают `gameservices.ErrUnsupported`.

В тестах включите игровые сервисы с помощью `nsgotest.Environment(core.Environment{CanUseGameServices: true})` и управляйте изолированной имитацией каждого приложения с помощью `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` и `App.GameServicesShownLeaderboards`.
