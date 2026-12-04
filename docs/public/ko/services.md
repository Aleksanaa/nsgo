---
title: 플랫폼 서비스
description: 알림 대화상자, 클립보드, 링크와 파일 열기, 메뉴 아이콘, 앱 생명주기, 배터리, 화면 방향, 시스템 제스처.
group: 플랫폼 기능
order: 64
---

## 알림 대화상자와 클립보드

`cx.ShowAlert`는 플랫폼의 알림 대화상자 또는 액션 시트를 표시합니다. `Actions`는 인덱스로 결과가 돌아오며, 역할(role)에 따라 취소 버튼과 파괴적 동작 버튼이 플랫폼 방식대로 그려집니다. macOS에서는 창이 보이는 동안 알림 대화상자와 파일 선택기가 시트를 사용합니다. 창이 숨겨져 있거나 최소화되어 있거나 화면 밖에 있는 경우, 또는 창이 없는 트레이 앱에서는 대화상자가 별도로 열립니다. 요청한 창을 닫으면 그 창의 대화상자도 취소됩니다.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard`는 텍스트를, `SetClipboardImage`는 이미지를 씁니다. `ReadClipboard`, `ReadClipboardImage`, `ReadClipboardFiles`는 비동기로 응답하며, `HasClipboardText`와 `HasClipboardImage`는 붙여넣기 알림 없이 클립보드에 무엇이 들어 있는지 읽습니다. `core.FileFromURL`은 `ReadClipboardFiles`와 `View.OnFileDrop`이 제공하는 URL, 즉 `file:` URL과 웹에서의 `blob:` URL을 `core.File`로 엽니다.

tvOS에는 공용 페이스트보드가 없습니다. 클립보드 쓰기는 무시되고, 읽기는 아무 내용도 반환하지 않으며, 존재 여부 확인은 false를 반환합니다.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

macOS와 Windows에서 `ReadClipboardItems`는 사용 가능한 모든 바이트 표현을 최대 48 MiB까지 스냅숏으로 제공합니다. 각 항목은 순서가 있는 `ClipboardRepresentation` 값을 가지며, 각 값에는 네이티브 `Type`과 원시 `Data`가 들어 있고, 데이터가 비어 있는 존재 표시용 형식도 포함됩니다. `ClipboardFormats`는 페이로드를 복사하지 않고 네이티브 형식 이름만 나열합니다. 스냅숏을 복원하려면 쓰기 오류를 받는 선택적 콜백과 함께 `WriteClipboardItems`에 전달하세요. 빈 슬라이스를 전달하면 클립보드가 비워집니다. 새 복사가 일어났는지 감지하려면 `ClipboardChangeCount`의 값이 같은지 비교하세요. 복사된 텍스트가 이전과 동일한 경우에도 감지됩니다.

macOS는 항목 경계와 페이스트보드 타입 이름을 유지합니다. Windows는 하나의 항목을 사용하며, `CF_HDROP` 같은 바이트 기반 Win32 이름과 `Rich Text Format` 같은 등록 형식을 보존합니다. 쓰기 시에는 서로 다른 형식을 가진 항목들을 합치고, 빈 페이로드에는 0 바이트 하나를 사용합니다. GDI 핸들, owner-display 형식, 비공개 숫자 형식 ID는 제외됩니다. 다른 플랫폼에서는 읽기 및 쓰기 콜백이 `CodeUnavailable`을 받고, 카운트 콜백은 `-1`을 받습니다.

## 링크와 파일 열기

`cx.OpenURL`은 시스템의 브라우저나 앱에서 URL을 열고, `core.CheckURL`은 거부하는 경우를 알려 줍니다. 스킴이 없는 경우, 16 KiB를 넘는 경우, 공백이 있는 경우, 호스트가 없는 웹 주소, 그리고 `javascript:`, `data:`, `blob:`, `file:`, `about:`, `asset:`입니다.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile`은 앱이 가진 파일을 해당 형식에 연결된 앱에서 열고, `cx.Share`는 macOS, iOS, Android, Windows, Linux(데스크톱 포털 또는 파일 관리자를 통해), 웹(`navigator.share`)에서 파일, 텍스트 또는 둘 다를 위한 시스템 공유 시트를 표시합니다. `core.SharedFile`은 디스크상의 경로이며, 웹에서의 `Share`처럼 파일이 메모리에 있는 경우에는 `Data` 바이트이고, 다른 앱이 보게 될 이름과 형식을 함께 가집니다. 데스크톱에서 `desktop.RevealFile`은 Finder, 탐색기 또는 파일 관리자에서 파일이나 폴더를 선택된 상태로 보여 주고, `desktop.TrashFile`은 그것을 휴지통으로 옮깁니다. 영구 삭제는 절대 하지 않으며, 볼륨에 휴지통이 없거나 휴지통이 보관할 수 없는 경우(예: 휴지통보다 큰 파일)에는 `core.ErrNoTrash`로 응답하고 항목을 그 자리에 둡니다.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })`는 [`android.share_types`](building/integration.md#android에서-공유-받기) 또는 [`apple.share_types`](building/integration.md#ios에서-공유-받기)에 대한 텍스트와 파일을 받습니다. Android 공유는 앱을 시작할 수 있으며, iOS는 앱이 활성화되거나 사용자가 다음에 앱을 열 때까지 공유를 App Group에 대기시킵니다. 대기 중인 공유는 첫 번째 핸들러를 기다립니다. iOS는 콜백이 반환될 때까지 수신함 배치를 유지하므로, 프로세스가 종료되더라도 최소 한 번은 전달됩니다. 텍스트는 `Text`로 도착하고, 파일은 `Path`, `Name`, `MIME`을 가진 읽기 가능한 캐시 사본으로 도착합니다. 파일이 캐시보다 오래 남아야 한다면 영구 저장소로 옮기거나 복사하세요.

`desktop.LookUp`은 macOS에서 세 손가락 탭을 했을 때처럼 텍스트에 대한 시스템 사전 패널을 뷰의 특정 영역 위에 표시합니다. 선택 영역의 텍스트와 영역을 그 `Selectable` 뷰의 `Ref`와 함께 전달합니다. `desktop.CanLookUp`은 macOS의 창 안에서 이것이 가능한지 알려 줍니다. Windows, Linux, 웹에는 그런 패널이 없습니다. 테스트에서는 `nsgotest.Environment`가 `CanLookUp`을 설정한 경우 `nsgotest.App.LookUps`가 표시된 패널을 나열합니다.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook`은 특정 인덱스부터 시작하는 파일 미리보기를 요청하며, 패널이 열려 있는 동안 다시 호출하면 파일을 갱신합니다. `desktop.CanQuickLook`은 macOS와 Windows에서는 앱 자체 창에서의 사용 가능 여부를, Linux에서는 세션이 GNOME Sushi의 실행 중이거나 활성화 가능한 D-Bus 서비스를 제공하는지를 알려 줍니다. Windows는 파일 형식에 등록된 미리보기 처리기를 사용하므로, 지원되는 형식은 설치된 처리기나 미리보기 프로그램에 따라 다릅니다. true 결과는 플랫폼에 요청했다는 뜻일 뿐, 파일을 렌더링했다는 뜻은 아닙니다.

Space나 Escape를 누르면 패널이 닫힙니다. 화살표 키는 Windows에서, 그리고 X11에서 선택과 소유권을 보고하는 Sushi 버전에서 요청된 파일 사이를 선택합니다. Wayland에서는 현재 Linux가 부모 창이 없는 미리보기를 열기 때문에 소유 창과 함께 자동으로 닫히는 기능과 화살표 선택을 사용할 수 없습니다. KDE 전용 미리보기 프로그램과 웹은 지원되지 않습니다.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## 네이티브 메뉴 아이콘

`desktop.MenuItem.Icon`은 macOS, Windows, Linux의 애플리케이션 메뉴, Dock 메뉴, 트레이 메뉴, 팝업 메뉴에서 항목 옆에 아이콘을 표시합니다. `desktop.MenuIcon`은 파싱된 벡터 아이콘(`SVG`, 예: `lucide.Folder()`), 인코딩된 이미지 바이트(`Data`, PNG, JPEG, GIF, WebP 또는 SVG), 또는 local/asset/pixel `core.ImageSource`(`Source`)를 받습니다. `Template`을 설정하면 흑백 이미지를 메뉴의 텍스트 색으로 칠하며, 라이트 및 다크 모드(그리고 macOS에서는 강조 상태)를 따릅니다. 흑백 `SVG` 아이콘은 기본적으로 템플릿으로 취급됩니다.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

아이콘은 로컬 소스에서 동기적으로 로드됩니다. 원격 URL이나 유효하지 않은 이미지는 항목을 아이콘 없이 남겨 둡니다. 메뉴 레이블, 단축키, 체크/라디오 표시는 네이티브 동작을 유지합니다.

테스트에서는 `nsgotest.MenuItem.Icon`이 `app.Menu`, `app.DockMenu`, `app.PopupMenu`에 각 항목의 아이콘을 기록합니다.

## 생명주기와 기기

`cx.Env().Lifecycle()`는 앱이 활성 상태인지, 비활성 상태인지, 백그라운드에 있는지 알려 줍니다. 데스크톱에서는 `cx`가 속한 창의 상태이므로 다른 창이 보이는 동안 최소화된 창의 콘텐츠를 일시 정지할 수 있고, 앱 자체 스코프에서는 앱의 모든 창을 합친 상태입니다. `desktop.Minimized(cx)`는 그 창이 최소화되어 있는지 알려 주고, `desktop.FrontmostApp(cx)`는 앱 자신을 포함해 데스크톱에서 어떤 애플리케이션이 맨 앞에 있는지와 그 창이 전체 화면인지 알려 주므로, 데스크톱 펫이나 시간 추적기처럼 이를 따라갈 수 있습니다. `desktop.CanReadFrontmostApp(cx)`는 macOS, Windows, X11, 지원되는 Wayland 컴포지터에서 이를 따라갈 수 있는지 알려 줍니다. `cx.OnQuit`은 앱이 어떤 방식으로 종료되든 종료할 때 정리 작업을 하며, 그 작업에 200 ms가 주어집니다. `desktop.OnQuitRequest`는 데스크톱의 종료 메뉴 항목이나 `desktop.RequestQuit(cx)`를 취소하거나 연기할 수 있습니다. macOS, Windows, Linux에서는 창을 닫으면 앱이 종료되는 경우 `OnClosing` 다음에도 실행됩니다. `desktop.RequestRestart(cx)`는 재시작 전에 같은 핸들러에 묻고, `desktop.Restart(cx)`는 여전히 즉시 재시작합니다. Linux와 Windows에서 업데이터에 의한 재실행도 핸들러에 묻기 때문에 저장 작업이 이를 취소하거나 연기할 수 있습니다. 시스템이 로그아웃, 재시작 또는 시스템 종료를 보고하면 `q.Forced()`가 true이며 앱은 `OnQuit`으로 진행합니다. 사용자에게 결정을 요청하기 전에 `Forced()`를 확인하세요. `cx.SetAppearance`는 라이트 또는 다크 모드를 강제하고, `cx.SetLocale`은 언어를 선택합니다. `cx.OnKey`는 키보드 단축키를 바인딩합니다. 이 바인딩은 `core.KeyOptions{OverModals: true}`로 유지하지 않는 한 소유자가 표시하는 것이 숨겨져 있거나 대화상자 아래에 있는 동안 쉬고, `YieldsToMenu`가 포커스가 있는 곳에서 같은 단축키를 가진 활성화된 메뉴 항목에 키를 양보하지 않는 한 애플리케이션 메뉴보다 먼저 키를 가져갑니다(텍스트 필드나 웹 뷰에 포커스가 있는 동안에는 `MenuNotEditing` 항목이 바인딩에 키를 남겨 두고 같은 단축키를 가진 이후 항목들이 그 키를 가져가지 못하게 하며, Linux의 메뉴는 Control, Alt 또는 로고 키 없이 눌린 키를 가져가지 않으므로 그곳에서는 바인딩이 그런 키를 유지합니다). 또한 `AllSurfaces`가 앱 전체 단축키를 위해 나중에 열리는 것을 포함한 앱의 모든 창과 패널에 바인딩하지 않는 한 `cx`가 속한 창에서 동작하며(이 경우 바인딩된 창에서 소유자가 표시하는 것이 숨겨져 있는 동안에는 모든 창에서 쉽니다), `core.KeyAlways` 또는 `core.KeyNotEditing`으로 바인딩하지 않는 한 포커스가 있는 컨트롤이 사용하는 키, 즉 버튼의 Return과 Space, 그리고 슬라이더, 탭 바, 라디오 그룹의 화살표 키는 그 컨트롤에 남겨 둡니다. `cx.OnOpenFiles`는 macOS, Windows, Linux, iOS에서 열린 문서를 받습니다. iOS는 일반 파일을 앱 소유의 임시 저장소로 가져오므로, 보관하려면 `cx.DataDir()`로 옮기세요. macOS에서 애플리케이션 메뉴를 제공한 창을 닫으면 남아 있는 가장 최근 창의 메뉴가 복원되고, 남은 창이 없으면 기본 메뉴가 복원됩니다.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Wayland에서 맨 앞 앱 추적에는 컴포지터의 wlr foreign-toplevel 프로토콜 버전 2 이상이 필요하며, 다른 컴포지터는 `CanReadFrontmostApp`을 false로 보고합니다. ID는 Wayland 애플리케이션 ID이고, 이름은 가능하면 데스크톱 엔트리에서 가져오며, PID는 0입니다. 패키지된 Windows 앱은 프레임 호스트 경로 대신 AUMID를 사용합니다. macOS는 창 크기로 추측하지 않고 AppKit의 전체 화면 표시 상태를 따릅니다.

`cx.Env().DeviceName()`은 사용자가 기기에 붙인 이름이고, `cx.Env().DeviceModel()`은 `Mac15,7`, `iPhone15,2`, `Google Pixel 8` 같은 하드웨어 모델이므로, 앱은 페어링된 두 기기를 구별할 수 있습니다. macOS, Android, Windows, Linux는 둘 다 제공합니다. iOS는 모델을 제공하며, 이름은 Apple의 사용자 지정 기기 이름 인타이틀먼트를 가진 앱에만 제공합니다. watchOS는 하드웨어 식별자를, HarmonyOS는 마케팅 이름 또는 제품 모델을, 미니 프로그램은 플랫폼의 브랜드와 모델을 제공하며, 이 타깃들은 사용자가 지정한 이름을 비워 둡니다. 웹은 둘 다 제공하지 않습니다. 테스트에서는 `nsgotest.Environment`로 설정합니다.

`cx.Env().ThermalState()`는 Apple 플랫폼과 Android API 29 이상에서 `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` 또는 `ThermalCritical`을 보고합니다. `cx.Env().LowPowerMode()`는 Apple 플랫폼, Android, Windows, 그리고 power-profiles-daemon이 있는 Linux 세션에서 `core.LowPowerOn` 또는 `LowPowerOff`를 보고합니다. 시스템이 값을 제공하지 않으면 `ThermalUnknown`과 `LowPowerUnknown`을 반환합니다. 각 읽기는 독립적으로 변경을 따르므로, 앱은 실행 중에 작업량을 조절할 수 있습니다. 테스트에서는 `nsgotest.Environment` 또는 `app.SetEnvironment`를 통해 `core.Environment`의 `ThermalState`와 `LowPowerMode`를 설정하세요.

## 화면 켜짐 유지

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})`는 반환된 해제 함수가 실행되거나 현재 스코프가 해제될 때까지 화면을 켜진 상태로 유지합니다. Android에서는 앱이 보이는 동안 유지가 적용됩니다. 웹에서는 Screen Wake Lock을 지원하는 보안 컨텍스트에서 동작하며, 페이지가 다시 보이게 되면 잠금을 다시 요청합니다. Safari는 첫 요청을 허용하기 전에 누르기나 키 입력을 요구할 수 있습니다. 컴퓨터만 깨어 있게 하는 유지는 이 두 플랫폼에서 효과가 없습니다.

## 화면 방향

전체 화면 플레이어의 스코프에서 `cx.RequestOrientation(core.OrientationLandscape)`를 호출해 iOS, Android, HarmonyOS 또는 브라우저에 가로 방향을 요청하세요. 스코프가 살아 있는 가장 최근 요청이 적용됩니다. 그 스코프가 끝나면 이전 요청이 다시 적용되거나 앱이 평소의 방향 정책으로 돌아갑니다.

iOS 16 이상에서는 요청이 인터페이스를 즉시 회전시킬 수 있습니다. 이전 iOS 버전에서는 다음 시스템 회전을 제한합니다. 표시된 모달의 `IOS.SupportedOrientations`가 우선합니다. Android와 HarmonyOS에서는 시스템이 표현할 수 없는 세로 및 가로 방향 조합이 허용되는 하나의 방향으로 줄어들며, 이미 표시된 방향이 우선됩니다. Android는 대화면이나 다중 창 모드에서 방향 요청을 무시할 수 있습니다.

웹 앱에서는 플레이어의 스코프를 여는 누르기 핸들러에서 `desktop.ToggleFullScreen(cx)`를 호출하세요. 브라우저가 누르기로부터 전체 화면에 진입한 다음 NSGo가 플레이어의 방향 요청을 적용합니다. 전체 화면을 종료하면 잠금이 해제됩니다. 지원되지 않는 작업과 거부는 브라우저 콘솔에 보고됩니다.

`nsgotest.App.Orientation`은 가장 최근에 요청된 마스크를 기록하며, 평소의 방향 정책이면 0입니다.

## 시스템 가장자리 제스처

화면 가장자리에 터치 컨트롤이 있는 게임은 컨트롤이 활성화된 동안 `mobile.DeferSystemGestures`를 호출할 수 있습니다. 반환된 함수를 사용하면 요청을 일찍 해제할 수 있습니다. 요청은 스코프가 정리될 때도 끝납니다. 같은 창에서 여러 스코프의 요청은 합쳐집니다.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS는 물리적인 화면 가장자리를 사용합니다. Android 10 이상은 왼쪽 위를 기준으로 측정한 서피스 포인트 단위의 사각형을 사용합니다. 사각형은 그것이 필요한 컨트롤 주변으로만 유지하세요. Android는 홈 제스처를 예약하며, 앱이 뒤로 가기에서 제외할 수 있는 영역을 제한합니다. `nsgotest.App.SystemGestures`는 테스트에 메인 서피스의 현재 합쳐진 요청을 제공합니다. 다른 창에는 `Surface.SystemGestures()`를 사용하세요.

## Android의 오버레이

`mobile.OpenOverlay`는 Android에서 앱의 뷰를 다른 앱 위에 표시합니다. 이 뷰는 앱의 시그널을 공유하는 자체 트리이며, 표시되는 동안 포그라운드 서비스가 앱을 계속 실행합니다. 앱은 `android.permissions` 아래에 `SYSTEM_ALERT_WINDOW`를 나열하고, 사용자는 `mobile.RequestOverlayPermission`이 여는 시스템 설정에서 이를 허용합니다. 권한이 없으면 오버레이는 즉시 끝나고 `OnEnd`가 그 이유를 받습니다. 오버레이는 터치를 받지만, `Focusable`이나 `Passive`가 아니면 키 입력과 주변의 터치는 맨 앞에 있는 앱에 맡기며, 콘텐츠에서 `desktop.SetWindowFrame`으로 이동합니다. 다른 플랫폼은 오버레이를 열지 않습니다.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## 다음 단계

- [알림](notifications.md): 권한, 배지, 누르기.
- [폼](forms.md): 텍스트 필드와 키보드.
- [임베딩](embedding.md): 호스트 앱이 임베드된 앱에 제공하는 서비스.
- [빌드와 배포](building/index.md): 패키지에 필요한 권한과 파일.
