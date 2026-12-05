---
title: 遊戲
description: 把應用程式標記為遊戲、讀取遊戲手柄，以及使用 Game Center 和 Play 遊戲服務。
group: 平台功能
order: 70
---

## 標記為遊戲

在 `nsgo.yaml` 中：

```yaml
game: true     # 遊戲模式和遊戲分類
gamepad: true  # 應用支援遊戲手柄
```

引擎、場景和模板見 [NSGo Game](https://github.com/nsgo-dev/game)。微信和抖音見[小遊戲](building/mini-games.md)。

## 遊戲手柄

`gamepad` 包以標準版面配置讀取手柄，支援桌面、iOS、Android 和瀏覽器。在幀迴圈中輪詢：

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

- `gamepad.Pads(cx)` 列出已連線的手柄，包括 `Family`（Xbox、PlayStation、Nintendo）和是否 `CanRumble`。
- `gamepad.Rumble` 讓手柄震動；到時間或應用程式離開前臺時自動停止。
- `gamepad.EnableFocusNavigation(cx)` 讓手柄在選單中移動焦點；遊戲中用 `gamepad.CaptureInput(cx)` 暫停它。

## 遊戲服務

`gameservices` 包讓玩家登入 Game Center 或 Google Play 遊戲，並上報成就和分數：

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

- `LoadScores` 讀取排行榜；`ShowAchievements` 和 `ShowLeaderboard` 開啟系統介面。
- Android 需要 Play 遊戲服務 v2 程式庫，並在清單中宣告專案 ID：

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

其他平台上 `cx.Env().CanUseGameServices()` 為 false。測試用 `App.SetGameServicesPlayer` 等方法模擬。
