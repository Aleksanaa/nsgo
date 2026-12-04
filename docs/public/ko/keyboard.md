---
title: 키보드와 포인터
description: 키보드 단축키와 그 기록, 키 폴링, 마우스 버튼, 포인터 잠금.
group: 플랫폼 기능
order: 66
---

## 단축키

애플리케이션 메뉴의 편집 역할은 `OnSelect` 대체 동작보다 포커스가 있는 편집기를 먼저 사용합니다. macOS에서 실행 취소와 다시 실행은 그 편집기의 기록을 따르고, 잘라내기는 앱이 비활성 상태일 때를 포함해 그 편집기의 선택 영역을 따릅니다. 편집기가 없으면 대체 동작이 활성화된 상태로 유지됩니다.

iOS에서는 `cx.OnKeyWith`에 `core.KeyOptions.Title` 함수를 제공하면 바인딩이 발동할 수 있는 동안 시스템의 키보드 메뉴에 단축키를 표시합니다. `Group`은 iPadOS 26 이상에서 메뉴 이름을 지정합니다. 이 함수들은 앱의 카탈로그를 읽을 수 있으므로 단축키 제목이 언어를 따릅니다. 테스트에서 현재 목록을 확인하려면 `app.KeyCommands()`를 사용하세요.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

단축키 녹화기는 사용자가 그런 키를 선택할 수 있게 합니다. `Focusable` 뷰의 `OnKeyDown`은 포커스를 가진 동안 눌리는 각 키를 앱의 바인딩보다 먼저, 누르고 있는 수정자 키와 함께 받으며, 수정자 키만 단독으로 누른 경우도 포함합니다. `true`를 반환하면 키가 바인딩에 전달되지 않으므로 Command+S를 녹화해도 저장되지 않습니다. `KeyEvent.Shortcut`은 누른 키를 `OnKey`와 `RegisterHotKey`가 받는 형식으로 각 수정자 키를 이름으로 써서 나타내고("ctrl+shift+k", "alt+space", Command+Shift+K는 "shift+meta+k"), 수정자 키 단독이면 ""입니다. `OnKeyUp`은 `OnKeyDown`이 키를 소비했거나 포커스가 이동한 뒤에도, 수정자 키를 여전히 누른 상태로, 그 키들이 올라오는 것을 각각 받습니다. 둘 다 macOS, Windows, Linux, 웹(브라우저는 페이지에 넘기지 않는 단축키를 유지합니다), Apple TV, 그리고 `nsgotest`에서 동작합니다. Android는 하드웨어 키보드 이벤트를 포커스된 뷰에 비동기로 전달하므로 `OnKeyDown`의 반환값으로 키를 소비할 수 없습니다. iPhone과 iPad는 하드웨어 키 폴링을 지원합니다. 앱이 전역으로 등록한 단축키는 뷰보다 먼저 키를 가져가므로, 녹화기는 녹화하는 동안 그 단축키를 등록 해제합니다.

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## 키와 마우스 버튼

게임이나 캔버스는 대신 키를 폴링합니다. `core.KeysDown(cx)`는 창에서 눌려 있는 키를 나열하고, `core.KeyHeld(cx, "left")`는 특정 키가 눌려 있는지 알려 줍니다. 이들은 추적되는 읽기이며, `RequestAnimationFrame` 루프에서도 읽을 수 있습니다. 첫 번째 읽기부터 플랫폼이 모든 키를 보고하게 되므로, 이미 눌려 있던 키는 다시 누를 때까지 알 수 없습니다. 필드나 웹 뷰에 입력된 키, 또는 입력기가 조합 중일 때의 키는 절대 눌린 것으로 간주되지 않으며, 창이 포커스를 잃을 때 여전히 눌려 있는 키는 그 시점에 올라온 것으로 처리됩니다. 이들은 `OnKeyUp`이 동작하는 곳과 하드웨어 키보드가 연결된 iPhone 및 iPad에서 동작합니다.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

물리적 위치에 연결된 컨트롤에는 `KeyEvent.Code`, `core.KeyCodesDown(cx)` 또는 `core.KeyCodeHeld(cx, "KeyW")`를 읽으세요. 코드는 `KeyboardEvent.code` 이름을 사용합니다. AZERTY에서 QWERTY의 W 위치는 `Code: "KeyW"`, `Key: "z"`입니다. `core.KeyCodeLabel(cx, "KeyW")`는 안내 문구에 쓸 활성 레이아웃의 표시 레이블을 제공합니다. iOS, Android, HarmonyOS, 그리고 레이아웃 맵이 없는 브라우저에서는 그 위치에서 마지막으로 보고된 키 이름을 사용하며, 키가 관찰될 때까지 빈 문자열을 반환합니다. HarmonyOS는 ArkUI가 스캔 코드를 보고하지 않기 때문에 위치와 키 모두 InputKit의 `KeyCode`에서 이름을 가져오므로, 그곳에서는 키 이름이 아직 QWERTY가 아닌 레이아웃을 따르지 않습니다.

마우스 버튼의 경우 `View.OnMouseDown`과 `View.OnMouseUp`은 macOS, Windows, Linux, 웹, `nsgotest`에서 모든 버튼(`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`)에 대해 `core.MouseButtonEvent`를 전달하며, 뷰를 키보드 포커스 정지 지점으로 만들지 않습니다. `core.MouseButtonsDown(cx)`와 `core.MouseButtonHeld(cx, core.MouseButtonRight)`는 창에서 눌려 있는 버튼에 대한 추적되는 읽기이며, 창이 포커스를 잃으면 자동으로 지워집니다.

## 포인터 잠금

게임 카메라나 화면 가장자리에서도 계속되어야 하는 드래그에서는 ref를 가진 뷰를 누를 때 `ref.LockPointer()`를 호출하세요. 포인터는 제자리에 머물고 숨겨지며, 뷰는 `OnPointerDelta(dx, dy)`로 상대 이동을 받습니다. 양수 값은 오른쪽과 아래쪽으로의 이동입니다.

잠금을 해제하려면 반환된 함수를 호출하세요. Escape, 창의 포커스 상실, 뷰를 숨기거나 제거하는 것으로도 해제됩니다. 서피스가 이를 지원하는지는 `cx.Env().CanLockPointer()`로 확인하세요. 웹에서는 누르기 같은 사용자 제스처가 필요합니다. Wayland의 Linux에서는 포인터 제약과 상대 이동을 지원하는 컴포지터가 필요합니다.
