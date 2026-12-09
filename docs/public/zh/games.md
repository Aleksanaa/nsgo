---
title: 游戏
description: 把应用标记为游戏、读取游戏手柄，以及使用 Game Center 和 Play 游戏服务。
group: 平台功能
order: 70
---

## 标记为游戏

在 `nsgo.yaml` 中：

```yaml
game: true     # 游戏模式和游戏分类
gamepad: true  # 应用支持游戏手柄
```

引擎、场景和模板见 [NSGo Game](https://github.com/nsgo-dev/game)。微信和抖音见[小游戏](building/mini-games.md)。

## 游戏手柄

`gamepad` 包以标准布局读取手柄，支持桌面、iOS、Android 和浏览器。在帧循环中轮询：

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

- `gamepad.Pads(cx)` 列出已连接的手柄，包括 `Family`（Xbox、PlayStation、Nintendo）、是否已映射到标准布局（`Mapped`）和是否 `CanRumble`。
- `Pad.Motion` 在手柄带陀螺仪时报告角速度（弧度/秒），目前支持 Windows 上的 Switch Pro 手柄与 Linux `hid-nintendo` IMU 节点。
- `gamepad.AddMappings(text)` 加载额外的 SDL GameControllerDB 映射行（覆盖内置映射），用于非标准浏览器、Windows 原始 HID 和 Linux evdev 手柄。
- `gamepad.Rumble` 让手柄震动；到时间或应用离开前台时自动停止。
- `gamepad.EnableFocusNavigation(cx)` 让手柄在菜单中移动焦点；游戏中用 `gamepad.CaptureInput(cx)` 暂停它。

## 游戏服务

`gameservices` 包让玩家登录 Game Center 或 Google Play 游戏，并上报成就和分数：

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

- `LoadScores` 读取排行榜；`ShowAchievements` 和 `ShowLeaderboard` 打开系统界面。
- Android 需要 Play 游戏服务 v2 库，并在清单中声明项目 ID：

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

其他平台上 `cx.Env().CanUseGameServices()` 为 false。测试用 `App.SetGameServicesPlayer` 等方法模拟。
