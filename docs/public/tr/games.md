---
title: Oyunlar
description: Bir uygulamayı oyun olarak işaretleyin, oyun kumandalarını okuyun ve Game Center ile Play Games'i kullanın.
group: Platform özellikleri
order: 70
---

## Bir oyunu işaretlemek

`nsgo.yaml` içinde:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Motorlar, sahneler ve şablonlar için [NSGo Game](https://github.com/nsgo-dev/game) bölümüne bakın. WeChat ve Douyin için [mini oyunlar](building/mini-games.md) bölümüne bakın.

## Oyun kumandaları

`gamepad` paketi masaüstünde, iOS'ta, Android'de ve tarayıcılarda standart düzendeki kumandaları okur. Bir kare döngüsünde yoklayın:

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

- `gamepad.Pads(cx)` bağlı kumandaları `Family` değerleriyle (Xbox, PlayStation, Nintendo) ve titreşip titreşemeyecekleriyle (`CanRumble`) listeler.
- `gamepad.Rumble` titreştirir; süre dolduğunda veya uygulama ön plandan çıktığında kendiliğinden durur.
- `gamepad.EnableFocusNavigation(cx)` kumandanın menülerde odağı taşımasını sağlar; `gamepad.CaptureInput(cx)` bunu oyun sırasında duraklatır.

## Oyun servisleri

`gameservices` paketi oyuncuyu Game Center'a veya Google Play Games'e bağlar, başarıları ve skorları bildirir:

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

- `LoadScores` liderlik tablolarını okur; `ShowAchievements` ve `ShowLeaderboard` sistem ekranlarını açar.
- Android, Play Games Services v2 kitaplığını ve manifestte proje kimliğini gerektirir:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Başka yerlerde `cx.Env().CanUseGameServices()` false olur. Testler `App.SetGameServicesPlayer` ve benzerleriyle bir sahte kullanır.
