---
title: 게임
description: 앱을 게임으로 표시하고, 게임패드를 읽고, Game Center와 Play 게임즈를 씁니다.
group: 플랫폼 기능
order: 70
---

## 게임으로 표시

`nsgo.yaml`에 적습니다.

```yaml
game: true     # 게임 모드와 게임 카테고리
gamepad: true  # 게임 컨트롤러 지원
```

엔진, 장면, 템플릿은 [NSGo Game](https://github.com/nsgo-dev/game)을, WeChat과 Douyin은 [미니 게임](building/mini-games.md)을 보세요.

## 게임패드

`gamepad` 패키지는 표준 배치로 컨트롤러를 읽으며, 데스크톱, iOS, Android, 브라우저에서 동작합니다. 프레임 루프에서 폴링합니다.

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

- `gamepad.Pads(cx)`는 연결된 컨트롤러를 `Family`(Xbox, PlayStation, Nintendo)와 `CanRumble`과 함께 나열합니다.
- `gamepad.Rumble`은 진동시키며, 시간이 지나거나 앱이 앞에서 벗어나면 저절로 멈춥니다.
- `gamepad.EnableFocusNavigation(cx)`는 컨트롤러로 메뉴의 포커스를 옮기고, 플레이 중에는 `gamepad.CaptureInput(cx)`로 멈춥니다.

## 게임 서비스

`gameservices` 패키지는 플레이어를 Game Center나 Google Play 게임즈에 로그인시키고 업적과 점수를 보고합니다.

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

- `LoadScores`는 리더보드를 읽고, `ShowAchievements`와 `ShowLeaderboard`는 시스템 화면을 엽니다.
- Android에는 Play 게임즈 서비스 v2 라이브러리와 매니페스트의 프로젝트 ID가 필요합니다.

```xml
<meta-data
    android:name="com.google.android.gms.games.APP_ID"
    android:value="@string/game_services_project_id" />
```

다른 곳에서는 `cx.Env().CanUseGameServices()`가 false입니다. 테스트는 `App.SetGameServicesPlayer` 등의 가짜 구현을 씁니다.
