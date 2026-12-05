---
title: 권한
description: 시스템 권한을 확인하고 요청하며, 설정을 엽니다.
group: 플랫폼 기능
order: 76
---

## 확인과 요청

`cx.PermissionStatus`는 묻지 않고 권한을 확인하고, `cx.RequestPermission`은 처음에 시스템 요청 창을 띄웁니다. 그것이 필요한 일을 사용자가 할 때 요청하세요.

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()`는 마이크, 카메라, 연락처, 캘린더, 미리 알림, 사진, Bluetooth, 미디어 보관함, 로컬 네트워크, 위치, 동작, 알림, 그리고 macOS의 손쉬운 사용, 화면 기록, 입력 모니터링, 전체 디스크 접근, 자동화를 나열합니다. Face ID와 Touch ID는 [생체 인증](accounts.md#생체-인증)입니다.

| 상태 | 뜻 |
| --- | --- |
| `PermissionNotAsked` | 요청하면 요청 창이 뜸 |
| `PermissionGranted` | 허용됨 |
| `PermissionLimited` | 일부만 허용(선택한 사진 등) |
| `PermissionDenied` | 거부됨. 설정에서만 바꿀 수 있음 |
| `PermissionUnknown` | 시스템이 알려 주지 않음 |
| `PermissionNotGated` | 제한 없음(Linux 등) |
| `PermissionUnavailable` | 플랫폼에 없음 |

`Allowed()`는 허용됨, 일부 허용, 제한 없음일 때 true입니다.

## 사용 목적 설명

Apple 플랫폼은 각 권한의 목적을 `apple.info`에, Android는 `android.permissions`에 적어야 합니다. 없으면 요청은 사용할 수 없음을 반환합니다.

```yaml
apple:
  info:
    NSMicrophoneUsageDescription: Records your voice notes.
    NSCameraUsageDescription: Scans the codes you point it at.
    NSContactsUsageDescription: Finds friends who already use the app.
    NSCalendarsFullAccessUsageDescription: Adds your bookings to your calendar.  # macOS 14 and iOS 17; NSCalendarsUsageDescription before
    NSRemindersFullAccessUsageDescription: Turns tasks into reminders.            # NSRemindersUsageDescription before
    NSPhotoLibraryUsageDescription: Imports photos from your library.
    NSBluetoothAlwaysUsageDescription: Finds your headphones.
    NSAppleMusicUsageDescription: Plays your library.                            # iOS
    NSLocalNetworkUsageDescription: Finds your computer to sync with.            # iOS, macOS 15
    NSAppleEventsUsageDescription: Reveals files in Finder.                      # macOS Automation
android:
  permissions:
    - RECORD_AUDIO
    - CAMERA
    - READ_CALENDAR
    - WRITE_CALENDAR
    - BLUETOOTH_CONNECT      # Android 12+; BLUETOOTH on Android 9–11
    - READ_MEDIA_AUDIO       # Android 13+; READ_EXTERNAL_STORAGE on Android 9–12
windows:
  device_capabilities: [microphone, webcam]  # what a store build's MSIX declares
```

같은 키의 카탈로그 메시지(`NSCameraUsageDescription` 등)가 목적 설명을 번역합니다([지역화](localization.md)).

`nsgo dev`에서 macOS는 터미널로서 권한을 요청합니다. 앱 자체의 권한을 시험하려면 앱을 빌드하세요.

## 로컬 네트워크

iOS와 macOS 15 이상에서는 사용자가 허용할 때까지 로컬 네트워크 연결이 실패하며, 시스템은 물어봤는지도 앱에 알려 주지 않습니다. 첫 연결 전에 `core.PermissionLocalNetwork`를 요청하세요.

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

`NSLocalNetworkUsageDescription`이 필요합니다.

## 설정 열기

`cx.OpenPermissionSettings`는 권한의 설정 화면을 열어, 거부한 사용자가 마음을 바꿀 수 있게 합니다.

## 사용자 안내

macOS에서 `desktop.GuidePermission`은 시스템 설정을 열고 그 옆에 앱이 담긴 작은 패널을 보여 주어, 사용자가 목록으로 끌어다 놓게 합니다. 허용되거나 사용자가 닫으면 끝납니다.

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## 플랫폼별

각 플랫폼은 알려 줄 수 있는 것을 알려 줍니다. Windows는 마이크, 카메라, 알림을, Linux는 대부분 제한 없음으로, 웹은 마이크, 카메라, 알림, 위치를, Android는 `android.permissions`에 선언한 것을 알려 줍니다.

## 테스트

테스트는 모델로 답합니다. `app.PermissionAnswers`를 설정하거나 `app.GrantPermission`으로 허용합니다.

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

실제 타깃에서는 테스트가 직접 답을 정할 때까지 플랫폼이 답합니다.
