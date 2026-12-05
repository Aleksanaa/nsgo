---
title: Game
description: Tandai aplikasi sebagai game, baca gamepad, dan gunakan Game Center dan Play Games.
group: Fitur platform
order: 70
---

## Menandai game

Di `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Untuk mesin, adegan, dan template, lihat [NSGo Game](https://github.com/nsgo-dev/game). Untuk WeChat dan Douyin, lihat [mini game](building/mini-games.md).

## Gamepad

Paket `gamepad` membaca pengendali dengan tata letak standar, di desktop, iOS, Android, dan browser. Baca di loop frame:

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

- `gamepad.Pads(cx)` mendaftar pengendali yang terhubung, dengan `Family`-nya (Xbox, PlayStation, Nintendo) dan apakah bisa bergetar (`CanRumble`).
- `gamepad.Rumble` menggetarkan; getaran berhenti sendiri setelah durasinya atau saat aplikasi meninggalkan latar depan.
- `gamepad.EnableFocusNavigation(cx)` memungkinkan pengendali memindahkan fokus di menu; `gamepad.CaptureInput(cx)` menjedanya selama bermain.

## Layanan game

Paket `gameservices` memasukkan pemain ke Game Center atau Google Play Games, dan melaporkan pencapaian dan skor:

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

- `LoadScores` membaca papan peringkat; `ShowAchievements` dan `ShowLeaderboard` membuka layar sistem.
- Android butuh pustaka Play Games Services v2 dan ID proyek di manifest-nya:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Di tempat lain, `cx.Env().CanUseGameServices()` bernilai false. Tes memakai tiruan dengan `App.SetGameServicesPlayer` dan sejenisnya.
