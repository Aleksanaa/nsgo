---
title: 플랫폼 서비스
description: 알림창, 클립보드, 링크와 파일, 메뉴, 앱 생명주기, 배터리, 방향, 제스처.
group: 플랫폼 기능
order: 62
---

## 알림창과 클립보드

`cx.ShowAlert`는 시스템의 알림창이나 액션 시트를 보여 주고, 누른 동작의 인덱스로 답합니다.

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

클립보드를 읽고 씁니다. 읽기는 비동기로 답합니다.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage`와 `ReadClipboardImage`는 이미지를 다룹니다.
- 데스크톱에서 `WriteClipboardFiles`는 파일 관리자처럼 파일을 복사합니다.

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- macOS와 Windows에서는 `ReadClipboardItems`와 `WriteClipboardItems`가 클립보드의 모든 형식을 저장하고 복원하며, `ClipboardChangeCount`로 새 복사를 알아챕니다.

## 링크와 파일 열기

`cx.OpenURL`은 링크를 브라우저나 해당 앱에서 엽니다. `core.CheckURL`은 URL을 받아들일 수 있는지 확인합니다.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile`은 파일을 기본 앱에서 엽니다.
- `cx.Share`는 파일이나 텍스트의 공유 시트를 보여 줍니다.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared`는 다른 앱이 공유한 것을 받습니다([공유 받기](building/integration.md#ios에서-공유-받기)).
- 데스크톱에서 `desktop.RevealFile`은 Finder나 탐색기에서 파일을 보여 주고, `desktop.TrashFile`은 휴지통으로 옮깁니다.
- `desktop.QuickLook`은 macOS, Windows, GNOME에서 파일을 미리 봅니다.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp`은 선택한 텍스트의 macOS 사전을 보여 줍니다.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## 네이티브 메뉴 아이콘

`desktop.MenuItem.Icon`은 애플리케이션, Dock, 트레이, 팝업 메뉴에 아이콘을 보여 줍니다. 단색 SVG는 메뉴의 글자색을 따릅니다.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## 생명주기와 기기

- `cx.Env().Lifecycle()`은 앱이 활성, 비활성, 백그라운드 중 어디인지 알려 줍니다.
- `cx.OnQuit`은 앱이 끝날 때 작업을 저장하며, 200밀리초가 주어집니다.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest`는 저장하지 않은 변경을 묻는 등 종료를 취소하거나 미룰 수 있습니다. 로그아웃 때와 Windows 설치 프로그램이나 제거 프로그램이 앱을 닫을 때는 `Forced()`가 true여서 기다릴 수 없습니다.
- `cx.OnKey`는 키보드 단축키를 연결하고, `core.KeyOptions`로 적용 범위를 정합니다.
- `cx.OnOpenFiles`는 앱으로 연 문서를 받습니다.
- `desktop.FrontmostApp`은 맨 앞의 앱을 알려 주어 데스크톱 펫이나 시간 기록에 쓰입니다.
- `cx.Env().DeviceName()`과 `DeviceModel()`로 기기를 식별합니다.
- `cx.Env().ThermalState()`와 `LowPowerMode()`는 작업을 줄이는 데 도움이 됩니다.

## 배터리

`cx.Env().Battery()`는 0~1의 충전량과 충전 중인지를 주고, `cx.OnBatteryChange`는 변화를 받습니다.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## 화면 켜 두기

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})`는 반환된 해제 함수를 부르거나 스코프가 끝날 때까지 화면을 켜 둡니다.

## 화면 방향

`cx.RequestOrientation(core.OrientationLandscape)`는 전체 화면 플레이어 등에서 스코프가 끝날 때까지 가로를 요청합니다. 브라우저에서는 먼저 누를 때 `desktop.ToggleFullScreen(cx)`로 전체 화면에 들어갑니다.

## 시스템 가장자리 제스처

화면 가장자리에 조작부가 있는 게임은 그것이 활성인 동안 시스템이 가장자리 제스처를 미루도록 요청할 수 있습니다.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Android 오버레이

`mobile.OpenOverlay`는 Android에서 떠 있는 점수판처럼 다른 앱 위에 뷰를 보여 줍니다. `android.permissions`의 `SYSTEM_ALERT_WINDOW`와 시스템 설정에서의 사용자 허용이 필요합니다.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
