---
title: ゲーム
description: アプリをゲームとして示し、ゲームパッドを読み、Game Center と Play ゲームを使う。
group: プラットフォーム機能
order: 70
---

## ゲームとして示す

`nsgo.yaml` で次のように書きます。

```yaml
game: true     # ゲームモードとゲームのカテゴリ
gamepad: true  # ゲームコントローラーに対応
```

エンジン、シーン、テンプレートは [NSGo Game](https://github.com/nsgo-dev/game)、WeChat と Douyin は[ミニゲーム](building/mini-games.md)を参照してください。

## ゲームパッド

`gamepad` パッケージは標準配置でコントローラーを読み、デスクトップ、iOS、Android、ブラウザで動きます。フレームループでポーリングします。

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

- `gamepad.Pads(cx)` はつながっているコントローラーを、`Family`（Xbox、PlayStation、Nintendo）と `CanRumble` とともに一覧します。
- `gamepad.Rumble` は振動させ、時間が来るかアプリが前面を離れると自動で止まります。
- `gamepad.EnableFocusNavigation(cx)` はコントローラーでメニューのフォーカスを動かし、プレイ中は `gamepad.CaptureInput(cx)` で止めます。

## ゲームサービス

`gameservices` パッケージはプレイヤーを Game Center か Google Play ゲームにサインインさせ、実績とスコアを報告します。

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

- `LoadScores` はリーダーボードを読み、`ShowAchievements` と `ShowLeaderboard` はシステムの画面を開きます。
- Android には Play ゲーム サービス v2 のライブラリと、マニフェストのプロジェクト ID が必要です。

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

ほかでは `cx.Env().CanUseGameServices()` が false です。テストでは `App.SetGameServicesPlayer` などのフェイクを使います。
