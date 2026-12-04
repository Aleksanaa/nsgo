---
title: 게임
description: 앱을 게임으로 표시하고, 게임패드를 읽고, Game Center와 Play 게임즈 서비스를 사용합니다.
group: 플랫폼 기능
order: 72
---

게임인 경우 `nsgo.yaml`에 `game: true`를 설정하세요. Android는 앱을 게임으로 분류하고 시스템의 Game Mode 최적화를 사용합니다. macOS와 iOS는 Game Mode를 활성화하며, macOS는 기본적으로 Games 카테고리를 사용하고, Linux는 데스크톱 엔트리에 `Game`을 추가합니다. 명시적인 `macos.category`나 `apple.info`의 Game Mode 키가 있으면 그쪽이 우선합니다.

앱이 하드웨어 게임패드를 처리한다면 `gamepad: true`를 설정하세요. Android는 게임패드와 터치스크린을 모두 선택 사항(optional)으로 선언합니다. macOS, iOS, tvOS는 Extended Gamepad 프로필을 선언하며 tvOS는 Siri Remote의 Micro Gamepad도 함께 선언합니다. `apple.info`에 컨트롤러 키를 직접 적으면 그 값이 우선합니다.

## 게임패드

`gamepad` 패키지는 W3C Standard Gamepad 레이아웃(`ButtonSouth`/`ButtonA`부터 `ButtonHome`까지, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`)으로 연결된 게임 컨트롤러를 읽습니다. `cx.Env().SupportsGamepads()`는 타깃이 컨트롤러를 지원하는지 보고합니다(macOS, iOS, Windows, Linux, Android, 그리고 Gamepad API가 있는 브라우저).

`gamepad.Pads(cx)`는 추적되는 반응형 읽기로, 컨트롤러가 연결되거나 해제되면 스코프를 다시 렌더링하지만 버튼이나 스틱 변화에는 다시 렌더링하지 않습니다. 각 `gamepad.Pad`는 `Family`(`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` 또는 `FamilyGeneric`, `gamepad.DetectFamily`로도 분류 가능), 플랫폼이 보고하는 경우 USB `VendorID`와 `ProductID`, 그리고 햅틱 모터 지원 여부인 `CanRumble`을 제공합니다. `RequestAnimationFrame` 루프 안에서 `gamepad.State(cx, id)`는 디스플레이 프레임마다 한 번 스냅숏된 컨트롤러의 버튼(`[0, 1]`, `>= 0.5`에서 `Pad.Pressed`가 true)과 축(`[-1, 1]`, 음수는 왼쪽/위, 양수는 오른쪽/아래)을 반환합니다.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)`은 `[0, 1]`로 고정된 강도로 저주파(강한/왼쪽) 및 고주파(약한/오른쪽) 진동 모터를 구동합니다. 해당 컨트롤러에서 실행 중인 진동을 대체하며, `duration`이 지나거나, 앱이 백그라운드로 가거나 포커스를 잃거나(`cx.Env().Lifecycle() != core.LifecycleActive`), `cx`가 해제되거나, 컨트롤러가 연결 해제되면 자동으로 멈춥니다. `gamepad.StopRumble(cx, id)`는 진동을 일찍 멈춥니다. `CanRumble == false`인 컨트롤러는 진동 호출을 깔끔하게 무시합니다.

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

컨트롤러로 네이티브 포커스 정지 지점을 탐색하도록 하려면 `gamepad.EnableFocusNavigation(cx)`를 호출하세요(D-패드와 왼쪽 스틱이 포커스를 이동하고, `ButtonSouth`는 포커스된 컨트롤을 활성화하며, `ButtonEast`는 뒤로 가기를 실행합니다). 게임 플레이 중인 뷰는 마운트되어 있는 동안 포커스 탐색을 일시 정지하도록 `gamepad.CaptureInput(cx)`를 호출합니다.

## 게임 서비스

`gameservices` 패키지는 `cx.Env().CanUseGameServices()`가 true인 곳에서 플레이어 로그인, 업적, 리더보드, 네이티브 Game Center / Play Games 오버레이를 위한 제공자 중립적인 API를 제공합니다. 모든 콜백은 엔진 고루틴에서 실행되므로 프레임을 막지 않고 시그널을 직접 설정할 수 있습니다.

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

`gameservices.ReportAchievement`는 진행률을 `0..100`으로 고정합니다(`100`이면 업적이 잠금 해제됩니다). `gameservices.LoadScores`는 `AllTime`, `Week` 또는 `Today` 기간에 대해 `Global` 또는 `Friends`의 순위가 매겨진 `gameservices.ScoreEntry` 행을 읽고, `gameservices.ShowAchievements`와 `gameservices.ShowLeaderboard`는 플랫폼의 네이티브 오버레이를 엽니다. macOS, iOS, tvOS는 purego를 통해 GameKit에 접근합니다. Android는 아직 런타임에 없는 Java 런타임 훅을 통해 Play Games Services에 접근할 예정이므로 현재는 `CanUseGameServices() == false`를 보고합니다. Windows, Linux, 웹, watchOS, 미니 프로그램은 `CanUseGameServices() == false`를 보고하고 `gameservices.ErrUnsupported`로 응답합니다.

테스트에서는 `nsgotest.Environment(core.Environment{CanUseGameServices: true})`로 게임 서비스를 활성화하고, `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements`, `App.GameServicesShownLeaderboards`로 각 앱의 격리된 가짜 구현을 제어하세요.
