---
title: Game
description: Đánh dấu ứng dụng là game, đọc tay cầm, và dùng Game Center và Play Games.
group: Tính năng nền tảng
order: 70
---

## Đánh dấu game

Trong `nsgo.yaml`:

```yaml
game: true     # Game Mode and the games category
gamepad: true  # the app takes game controllers
```

Về engine, cảnh và mẫu, xem [NSGo Game](https://github.com/nsgo-dev/game). Với WeChat và Douyin, xem [mini game](building/mini-games.md).

## Tay cầm

Package `gamepad` đọc tay cầm theo bố cục chuẩn, trên máy tính, iOS, Android và trình duyệt. Đọc nó trong vòng lặp khung hình:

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

- `gamepad.Pads(cx)` liệt kê tay cầm đã kết nối, kèm `Family` (Xbox, PlayStation, Nintendo) và việc chúng có rung được không (`CanRumble`).
- `gamepad.Rumble` rung; nó tự dừng sau thời lượng hoặc khi ứng dụng rời khỏi tiền cảnh.
- `gamepad.EnableFocusNavigation(cx)` cho tay cầm di chuyển focus qua menu; `gamepad.CaptureInput(cx)` tạm dừng điều đó khi đang chơi.

## Dịch vụ game

Package `gameservices` đăng nhập người chơi vào Game Center hoặc Google Play Games, và báo thành tích và điểm số:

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

- `LoadScores` đọc bảng xếp hạng; `ShowAchievements` và `ShowLeaderboard` mở các màn hình của hệ thống.
- Android cần thư viện Play Games Services v2 và ID dự án trong manifest:

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

Ở nơi khác, `cx.Env().CanUseGameServices()` là false. Kiểm thử dùng bản giả lập với `App.SetGameServicesPlayer` và các hàm cùng loại.
