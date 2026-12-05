---
title: 権限
description: システムの権限を確認・要求し、その設定を開く。
group: プラットフォーム機能
order: 76
---

## 確認と要求

`cx.PermissionStatus` は尋ねずに権限を確認し、`cx.RequestPermission` は初回にシステムのプロンプトを表示します。それが必要なことをユーザーがしたときに求めてください。

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` は、マイク、カメラ、連絡先、カレンダー、リマインダー、写真、Bluetooth、メディアライブラリ、ローカルネットワーク、位置、モーション、通知、そして macOS のアクセシビリティ、画面収録、入力監視、フルディスクアクセス、オートメーションを一覧します。Face ID と Touch ID は[生体認証](accounts.md#生体認証)です。

| 状態 | 意味 |
| --- | --- |
| `PermissionNotAsked` | 要求するとプロンプトが出る |
| `PermissionGranted` | 許可済み |
| `PermissionLimited` | 一部だけ許可（選択した写真など） |
| `PermissionDenied` | 拒否。設定でしか変えられない |
| `PermissionUnknown` | システムが教えない |
| `PermissionNotGated` | 制限なし（Linux など） |
| `PermissionUnavailable` | プラットフォームにない |

`Allowed()` は許可済み、一部許可、制限なしのとき true です。

## 利用目的の説明

Apple プラットフォームでは各権限の目的を `apple.info` に、Android では `android.permissions` に書く必要があります。ないと要求は利用不可を返します。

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

同じキーのカタログのメッセージ（`NSCameraUsageDescription` など）が目的の説明を翻訳します（[ローカライズ](localization.md)）。

`nsgo dev` では macOS はターミナルとして権限を求めます。アプリ自身の権限を試すにはアプリをビルドしてください。

## ローカルネットワーク

iOS と macOS 15 以降では、ユーザーが許可するまでローカルネットワークへの接続は失敗し、システムは尋ねたかどうかもアプリに教えません。最初の接続の前に `core.PermissionLocalNetwork` を求めてください。

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

`NSLocalNetworkUsageDescription` が必要です。

## 設定を開く

`cx.OpenPermissionSettings` は権限の設定画面を開き、拒否したユーザーが考えを変えられるようにします。

## ユーザーを案内する

macOS では、`desktop.GuidePermission` がシステム設定を開き、その横にアプリを入れた小さなパネルを表示して、ユーザーがリストにドラッグできるようにします。許可されるかユーザーが閉じると終わります。

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## プラットフォームごと

各プラットフォームは報告できるものを報告します。Windows はマイク、カメラ、通知を、Linux はほとんどを制限なしと、Web はマイク、カメラ、通知、位置を、Android は `android.permissions` で宣言したものを報告します。

## テスト

テストはモデルで答えます。`app.PermissionAnswers` を設定するか、`app.GrantPermission` で許可します。

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

実際のターゲットでは、テストが自分で答えを設定するまでプラットフォームが答えます。
