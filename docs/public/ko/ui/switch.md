---
title: 스위치
description: 켜거나 끄는 설정.
group: 컴포넌트
order: 45
---

`ui.Switch`는 바로 적용되는 설정입니다. 값은 앱이 갖고 `OnChange`에서 업데이트합니다.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## 크기

`Size`는 `SizeDefault`, `SizeSmall`, `SizeLarge`입니다.

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

폼의 선택지에는 [체크박스](checkbox.md)를, 여러 개 중 하나에는 `ui.RadioGroup`이나 [선택](select.md)을 쓰세요.

## 시스템 스위치

[`ui.SetAdapt`](../ui.md)에서 `System: ui.SystemAuto`로 하면 macOS와 iOS에서, `ui.SystemOn`으로 하면 Android에서도 플랫폼 자체 스위치를 쓰고, 다른 곳에서는 기본 외형을 유지합니다.

## 접근성

상태가 있는 스위치로 읽히며, 이름은 `Label`입니다. Space로 전환합니다.

자신만의 외형이 필요하면 [`base.Switch`](../authoring/base.md#switch)를 쓰세요.
