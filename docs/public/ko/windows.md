---
title: 창과 패널
description: 데스크톱 창의 크기, 위치, 층을 정하고, 패널과 트레이 아이콘을 열며, 전역 단축키를 등록하고, 포인터와 디스플레이, 전체 화면을 다룹니다.
group: 플랫폼 기능
order: 65
---

## 크기와 위치

`desktop.SetWindowConstraints`는 콘텐츠 크기를 제한하고 크기 조정, 최소화, 최대화를 제어합니다. 창을 열 때 `WindowOptions.Constraints`를 설정하거나, 메인 창에는 `nsgo.WindowConstraints`를 사용하세요. Linux는 X11에서 고정되지 않은 최댓값을 적용하며, X11과 Wayland에서 GTK 네이티브 제목 표시줄의 금지된 최소화/최대화 버튼을 제거합니다. Wayland는 현재 상한에 대해서만 고정 크기를 지원합니다.

macOS, Windows, Linux의 데스크톱 크기 조정은 그리기 전에 새 레이아웃을 최대 16 ms까지 기다립니다. 레이아웃이 이 기한을 맞출 수 있도록 반응형 계산과 이벤트 핸들러를 빠르게 유지하세요. 느린 I/O는 고루틴에서 수행하고 결과는 `cx.Post`로 게시하세요. 바쁜 앱은 크기 조정을 계속하다가 따라잡으면 레이아웃을 표시합니다.

`desktop.SetWindowFrame`은 `WindowFrame.Move`가 true이면 메인 화면의 왼쪽 위를 기준으로 한 포인트 단위의 `X`와 `Y`를 사용해 창을 이동합니다. 설정하지 않은 치수는 현재 크기를 유지합니다. `desktop.CanPlaceWindows`를 확인하세요. macOS, Windows, X11의 Linux는 위치 지정을 지원하며, 일반 Wayland 최상위 창은 컴포지터가 정한 위치를 유지합니다. 이 데스크톱들에서 `desktop.Frame`은 네이티브 창의 위치를 따릅니다.

macOS와 Windows에서 `WindowFrame{Animated: true}`는 보이는 패널을 새 프레임으로 부드럽게 전환하며, 도킹된 패널의 크기도 포함됩니다. 숨겨진 패널과 동작 줄이기 설정에서는 새 프레임이 즉시 적용됩니다. 일반 macOS 창은 AppKit의 애니메이션을 사용합니다.

`desktop.SetWindowLevel`은 창을 다른 창들 위에 띄우고, `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` 또는 `WindowOptions.Workspaces`는 데스크톱 펫, HUD, 타이머처럼 창을 모든 작업 공간에 유지합니다. macOS에서는 모든 Space와 다른 앱의 전체 화면 공간 위에 표시되며 Cmd-` 순환에서 제외되고, Linux에서는 X11 창 관리자의 모든 가상 데스크톱에 표시됩니다. Windows와 Wayland에서는 창이 열린 작업 공간에 남으며, `desktop.CanSetWindowWorkspaces`는 이 설정이 적용되는지 알려 줍니다. macOS와 `_NET_WM_DESKTOP`을 지원하는 X11 창 관리자에서 true입니다. 메인 창은 그 콘텐츠에서 `desktop.SetWindowWorkspaces`를 호출하면 모든 작업 공간에 표시됩니다. 테스트에서는 `nsgotest.App.Window`가 요청을 나열하고, `nsgotest.Environment`가 `CanSetWindowWorkspaces`를 설정합니다.

`desktop.WindowOptions.Parent`를 앱의 열린 창으로 설정하면 부모 창이 닫힐 때 둘 다 닫힙니다. 데스크톱에서 자식 창은 부모 위에 머물고, 부모가 숨겨지거나 최소화되면 따라갑니다. 명시적으로 숨긴 자식 창은 부모가 돌아와도 숨겨진 상태로 유지됩니다. macOS에서는 `Frame`이 설정되지 않은 경우 부모 위 가운데에 배치되며, 부모를 따라 전체 화면으로 전환됩니다.

`WindowOptions.NoShadow`와 `desktop.SetWindowShadow(cx, false)`는 제목 표시줄이 숨겨져 자체 크롬을 그리는 Windows 창의 그림자도 제거합니다. 시스템 제목 표시줄이 있는 창은 테두리와 그림자를 유지하며, 창 관리자가 장식하는 Linux 창도 마찬가지입니다. Linux에서 `NoShadow`는 GTK 자체 장식의 그림자만 제거합니다.

## 제목 표시줄

`desktop.TitleBarHidden`을 사용하면 Windows와 Linux는 Alt만 눌렀다 떼거나 F10을 누를 때 애플리케이션 메뉴를 팝업으로 제공합니다. Alt와 최상위 레이블의 첫 글자나 숫자를 함께 누르면 레이블의 문자 체계에서 해당 하위 메뉴가 열리거나 해당 명령이 선택됩니다. 앱 바인딩은 자신의 키를 유지합니다. Shift+F10은 여전히 컨텍스트 메뉴 키이며, 다른 Alt 조합은 시스템에 남습니다. Escape는 팝업을 닫고 키보드 포커스를 복원합니다.

## 클릭이 통과하는 창

`desktop.SetWindowPointerEvents`는 포인터가 창을 통과해 그 아래에 있는 어떤 앱의 창에든 전달되게 합니다. `WindowPointerNone`은 헤드업 디스플레이처럼 모든 곳에서, `WindowPointerPainted`는 뷰가 아무것도 그리지 않거나 포인터를 받지 않는 곳에서 통과시키므로, 자기 자신에 대한 누르기, 드래그, 오른쪽 클릭은 계속 받는 데스크톱 펫의 주변 같은 경우에 사용합니다. 시스템이 그리는 제목 표시줄은 아무것도 그려지지 않은 것으로 간주됩니다. `WindowOptions.PointerEvents`와 `PanelOptions.PointerEvents`는 창을 그런 상태로 엽니다. `Desktop.WindowDrag` 영역은 누를 수 있는 조상 안에서도 여전히 드래그되며, 더 가까이에 있는 누를 수 있는 컨트롤이나 편집 컨트롤은 창을 드래그하는 대신 자체 입력을 유지합니다. 포인터를 받지 않는 창은 누르기를 받지 못하므로, 앱은 단축키, 트레이 아이콘 또는 다른 창에서 포인터를 되돌려 줍니다. `Access`가 보유한 코드에는 `core.AccessOverlay`가 필요합니다.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

macOS와 Windows에서 painted 창 안의 이미지는 `Image.HitTestAlpha`를 0보다 크고 1 이하인 값으로 설정할 수 있습니다. 예를 들어 0.5는 불투명도가 절반 이상인 그림 픽셀에서 포인터를 받습니다. 이 임계값은 이미지의 `OnPress`에도 적용됩니다. 뷰의 배경이나 테두리는 여전히 그려진 것으로 간주됩니다. 0은 이미지 뷰 전체를 사용하며, Linux의 이미지도 마찬가지입니다.

painted macOS 창에서 `Video.HitTestAlpha`는 디코딩된 비디오 프레임에 같은 임계값을 적용합니다. `Controls`가 꺼져 있고 변환되지 않은 비디오 트랙, 예를 들어 데스크톱 펫을 위한 알파 채널이 있는 HEVC에서 동작합니다. 0, 사용할 수 없는 프레임, 그리고 다른 데스크톱 호스트에서는 비디오 뷰의 경계를 사용합니다.

## 패널

`desktop.OpenPanel`은 그런 단축키나 트레이 아이콘이 표시하는 패널, 즉 다른 창들 위에 있는 테두리 없는 창을 엽니다. `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound`, `core.NewHolder`와 마찬가지로, 이것은 실행 중인 핸들러의 소유자가 아니라 전달한 `cx`에 직접 속하므로, 버튼의 `OnPress`에서 앱의 스코프를 전달하면 그 버튼의 스코프가 사라진 뒤에도 창, 패널 또는 플레이어가 살아 있습니다. 반면 반응형 기본 요소(`Effect`, `Cleanup`, `AfterFunc`, `OnKey`)는 실행 중인 소유자에 속하며, 이 소유자는 `cx.Run`이 전환합니다. 팝업 카드는 `Transparent`를 지정한 패널 위에 스스로를 그립니다. 이 패널에는 자체 배경, 테두리, 그림자가 없으므로 카드의 둥근 모서리와 `BoxShadow`만 보이며, 패널 안에 그림자를 위한 공간이 있어야 합니다. `FitContent`는 패널이 처음 표시되기 전과 콘텐츠가 바뀔 때 패널 크기를 `Width`와 `Height`까지 콘텐츠에 맞춥니다. `desktop.Transparent`는 투명 창과 마찬가지로 패널이 지금 자체적으로 아무것도 그리지 않는지 알려 주며, `desktop.CanMakeWindowsTransparent`는 창이 투명해질 수 있는지만 알려 줍니다. 이 값이 false인 경우, 예를 들어 컴포지터가 없는 Linux에서는 콘텐츠에 배경을 지정하세요.

macOS에서 `Transparent`가 없는 패널은 어느 한 치수가 24포인트보다 작으면 각진 모서리를 사용하고, 일반 크기에서는 둥근 모서리를 복원합니다.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock`은 `Show`, `Focus`, `Toggle`, 콘텐츠 크기 조정 중에도 패널을 디스플레이의 사용 가능한 가장자리를 따라 가운데에 유지합니다. `Edge`를 `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` 또는 `PlaceRight`로, `Display`를 `Env.Displays` ID(기본 디스플레이는 빈 값)로, `Margin`을 해당 가장자리로부터의 포인트 단위 거리로 설정하세요. 도킹된 패널은 `ShowAt`이나 `MoveTo`를 사용할 수 없으며, `SetWindowFrame`은 크기만 변경합니다. 트레이 아이콘은 패널을 아이콘 아래가 아니라 도킹 위치에 표시합니다.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)`는 임의의 창 배치와 별도로 도킹 지원 여부를 보고합니다. macOS, Windows, X11은 이를 지원하며, Wayland에는 선택적 런타임 라이브러리 `libgtk4-layer-shell.so.0`과 `zwlr_layer_shell_v1`을 구현한 컴포지터가 필요합니다. NSGo는 GTK보다 먼저 이 라이브러리를 로드합니다. 이미 Wayland를 로드한 임베딩 호스트는 호스트를 시작하기 전에 gtk4-layer-shell을 미리 로드해야 합니다. 라이브러리, 프로토콜 또는 선택한 디스플레이가 없으면 패널은 숨겨진 상태로 남고 `OnPlacementError`가 호출됩니다. Wayland 도킹은 작업 공간을 예약하지 않고 top 레이어를 사용합니다. `NoActivate`는 키보드를 현재 창에 남겨 두며, 이것이 없는 패널은 숨겨질 때까지 독점적인 키보드 포커스를 가져갑니다. 일반 Wayland 창은 평소의 컴포지터 배치를 유지합니다.

## 트레이 아이콘

`desktop.NewTray`는 macOS, Windows, Linux에서 `TrayOptions.View`로 실시간 아이콘을 그릴 수 있습니다. Windows는 뷰의 투명 렌더링을 알림 영역의 아이콘 크기에 맞추고, Linux는 KDE Plasma나 GNOME의 AppIndicator 확장 같은 StatusNotifierItem 호스트가 쓰는 아이콘 크기로 그립니다. 둘 다 뷰가 바뀌거나 이미지 로드가 끝나면 갱신합니다. 동작에는 `TrayOptions.OnClick`, `Panel`, `Menu`를 사용하세요.

`desktop.NewTray`는 macOS에서 이미지나 그려진 뷰 옆에 `TrayOptions.Title`을 표시합니다. 사용자 지정 팝업의 경우 `OnClick` 또는 `Menu` 안에서 `tray.ClickBounds()`를 읽고, 사용 가능한 사각형을 `panel.ShowAt(bounds, core.PlaceBottom)`에 전달하세요. 이 값은 `Env.Displays`와 같은 화면 포인트를 사용하며 제목을 포함합니다. 첫 클릭 전, 제거된 후, Linux에서, 그리고 Windows 셸이 제공할 수 없는 경우에는 경계를 사용할 수 없습니다. 클릭할 때마다 이전 경계가 대체되므로, 사용할 수 없는 결과가 이전 사각형을 재사용하는 일은 없습니다. 대신 `TrayOptions.Panel`을 설정하면 내장된 클릭 시 토글 동작이 유지됩니다.

## 전역 단축키

`desktop.RegisterHotKey`는 macOS, Linux, 그리고 `nsgo.Run(App)`으로 실행한 Windows 앱에서 어떤 앱이 맨 앞에 있든 동작하는 전역 단축키를 바인딩합니다. 핸들의 `State`는 시스템이 이를 받아들였는지 알려 줍니다. 시스템이 응답할 때까지는 `HotKeyPending`이고, 그 뒤에는 `HotKeyRegistered`, 다른 등록이 그 조합을 가지고 있으면 `HotKeyTaken`, 전역 단축키를 지원하지 않는 키나 플랫폼이면 `HotKeyUnsupported`가 되므로, 단축키 녹화기는 다른 조합을 요청할 수 있습니다. macOS에서는 앱이 이미 그 조합을 가지고 있거나 다른 앱이 그것을 독점적으로 등록한 경우에만 사용 중인 것으로 간주합니다. Wayland에서는 컴포지터가 사용자에게 단축키를 바인딩하도록 요청하며, 사용자가 바인딩하면 등록되고, 사용자나 컴포지터가 제외하면 사용 중이 됩니다. 테스트에서는 `nsgotest.HotKeyTaken`과 `nsgotest.HotKeyUnsupported`가 조합이 그렇게 응답하도록 만듭니다.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## 포인터와 유휴 시간

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })`는 macOS, Windows, X11에서 앱의 창 밖에서도 포인터를 읽습니다. 호출마다 한 번 샘플링합니다. 좌표는 `desktop.Monitors(cx)` 및 `Window.ShowAt`과 같은 화면 좌표입니다. Wayland와 기타 지원되지 않는 타깃에서, 또는 스코프에 `core.AccessCursorPoint`가 없으면 `available`은 false입니다.

## 전체 화면

`desktop.SetFullScreen(cx, true, displayID)`는 macOS, Windows, Linux에서 `cx.Env().Displays()`가 지정한 디스플레이를 채웁니다. ID를 생략하면 창의 현재 디스플레이를 사용합니다. 알 수 없는 ID는 창을 그 자리에 둡니다. 같은 요청을 반복해도 효과가 없습니다. `desktop.SetFullScreen(cx, false)`는 전체 화면을 종료하고 창의 이전 프레임을 복원합니다. 웹에서는 누르기 핸들러에서 진입하세요. 디스플레이는 브라우저가 선택하며, `cx.Env().FullScreen()`은 Esc를 포함한 진입과 종료를 따릅니다.

## 디스플레이

`cx.Env().Display()`는 창의 현재 `core.DisplayInfo`를 반환하며, 창이 다른 디스플레이로 이동하면 바인딩을 갱신합니다. `cx.Env().Displays()`는 플랫폼이 보고하는 디스플레이를 나열합니다. `RefreshRate`와 `MaxRefreshRate`는 Hz 단위이며, 알 수 없는 주사율은 0입니다. iOS는 패널의 최대 주사율을 보고합니다. HarmonyOS는 창의 디스플레이와 그 현재 주사율, 지원되는 최고 주사율을 보고합니다. 웹은 현재 화면을 보고하며, 프레임 콜백으로 측정한 값에는 `RefreshRateEstimated`를 표시합니다. 테스트에서는 `nsgotest.Environment`를 통해 `Displays`와 `DisplayID`를 설정하세요.
