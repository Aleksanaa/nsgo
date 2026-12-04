---
title: 遊戲
description: 將應用標記為遊戲，讀取遊戲控制器，使用 Game Center 和 Play 遊戲服務。
group: 平台功能
order: 72
---

針對遊戲應用程式，可在 `nsgo.yaml` 中設定 `game: true`。Android 會將應用程式歸類為遊戲並啟用系統的遊戲模式最佳化。macOS 與 iOS 會啟用遊戲模式，macOS 會預設歸類為「遊戲」類別，而 Linux 則會在桌面項目中加入 `Game`。若明確設定了 `macos.category` 或 `apple.info` 中的遊戲模式鍵值，則以明確設定優先。

當應用程式需要處理硬體遊戲控制器時，請設定 `gamepad: true`。Android 會將遊戲控制器與觸控螢幕皆宣告為選用。macOS、iOS 與 tvOS 會宣告 Extended Gamepad 設定檔，tvOS 同時還會宣告 Siri Remote 的 Micro Gamepad，若 `apple.info` 中另有設定控制器鍵值則以其為準。

## 遊戲控制器

`gamepad` 套件會以 W3C Standard Gamepad 配置（`ButtonSouth`／`ButtonA` 至 `ButtonHome`，`AxisLeftX`／`AxisLeftY`／`AxisRightX`／`AxisRightY`）讀取已連接的遊戲控制器。`cx.Env().SupportsGamepads()` 會回報目標是否支援控制器（macOS、iOS、Windows、Linux、Android，以及具備 Gamepad API 的瀏覽器）。

`gamepad.Pads(cx)` 是一個會被追蹤的反應式讀取，當控制器連接或中斷時會重新呈現作用域，但按鈕或搖桿變化時不會重新呈現。每個 `gamepad.Pad` 都提供其 `Family`（`FamilyXbox`、`FamilyPlayStation`、`FamilyNintendo` 或 `FamilyGeneric`，也可透過 `gamepad.DetectFamily` 分類）、平台有回報時的 USB `VendorID` 與 `ProductID`，以及表示是否支援觸覺馬達的 `CanRumble`。在 `RequestAnimationFrame` 迴圈中，`gamepad.State(cx, id)` 會回傳控制器的按鈕（`[0, 1]`，`>= 0.5` 時 `Pad.Pressed` 為 true）與軸（`[-1, 1]`，負值為左／上，正值為右／下），每個顯示影格擷取一次快照。

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` 會驅動低頻（重／左）與高頻（輕／右）震動馬達，強度限制在 `[0, 1]` 範圍內，並取代該控制器上任何進行中的震動；它會在 `duration` 結束後、應用程式進入背景或失去焦點時（`cx.Env().Lifecycle() != core.LifecycleActive`）、`cx` 被釋放時，或控制器中斷連接時自動停止。`gamepad.StopRumble(cx, id)` 可提早停止震動；`CanRumble == false` 的控制器會順利地忽略震動呼叫。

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

呼叫 `gamepad.EnableFocusNavigation(cx)` 即可選擇使用控制器在原生焦點停駐點之間導覽（方向鍵與左搖桿移動焦點，`ButtonSouth` 啟用具有焦點的控制項，`ButtonEast` 觸發返回）。進行中的遊戲畫面檢視會呼叫 `gamepad.CaptureInput(cx)`，在其掛載期間暫停焦點導覽。

## 遊戲服務

`gameservices` 套件提供一個與提供者無關的 API，可在 `cx.Env().CanUseGameServices()` 為 true 的地方使用玩家登入、成就、排行榜，以及原生的 Game Center／Play 遊戲服務覆蓋層。每個回呼函式都在引擎 goroutine 上執行，因此可以直接設定信號而不會阻塞影格。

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

`gameservices.ReportAchievement` 會將進度限制在 `0..100`（`100` 會解鎖該成就）。`gameservices.LoadScores` 會讀取 `Global` 或 `Friends` 在 `AllTime`、`Week` 或 `Today` 期間的排名 `gameservices.ScoreEntry` 列，而 `gameservices.ShowAchievements` 與 `gameservices.ShowLeaderboard` 會開啟平台的原生覆蓋層。macOS、iOS 與 tvOS 透過 purego 存取 GameKit；Android 將透過一個尚未納入執行階段的 Java 執行階段掛鉤存取 Play 遊戲服務，因此目前回報 `CanUseGameServices() == false`；Windows、Linux、網頁、watchOS 與小程式回報 `CanUseGameServices() == false`，並回應 `gameservices.ErrUnsupported`。

在測試中，使用 `nsgotest.Environment(core.Environment{CanUseGameServices: true})` 啟用遊戲服務，並以 `App.SetGameServicesPlayer`、`App.SetGameServicesFriends`、`App.SeedLeaderboardScores`、`App.SetGameServicesError`、`App.GameServicesAchievements`、`App.GameServicesScores`、`App.GameServicesShownAchievements` 與 `App.GameServicesShownLeaderboards` 操作每個應用程式隔離的模擬實作。
