---
title: Разрешения
description: Проверяйте и запрашивайте системные разрешения и открывайте их настройки.
group: Возможности платформ
order: 76
---

## Проверка и запрос

`cx.PermissionStatus` проверяет разрешение, не спрашивая; `cx.RequestPermission` в первый раз показывает системный запрос. Спрашивайте, когда пользователь делает что-то, для чего оно нужно:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` перечисляет их: микрофон, камера, контакты, календари, напоминания, фото, Bluetooth, медиатека, локальная сеть, местоположение, движение и уведомления, а также «Универсальный доступ», «Запись экрана», «Мониторинг ввода», «Полный доступ к диску» и «Автоматизация» в macOS. Face ID и Touch ID относятся к [биометрии](accounts.md#биометрия).

| Статус | Значение |
| --- | --- |
| `PermissionNotAsked` | Запрос покажет системное окно |
| `PermissionGranted` | Разрешено |
| `PermissionLimited` | Разрешено частично, например выбранные фото |
| `PermissionDenied` | Отказано; изменить можно только в настройках |
| `PermissionUnknown` | Система не сообщает |
| `PermissionNotGated` | Ничем не ограничено, как в Linux |
| `PermissionUnavailable` | У платформы такого нет |

`Allowed()` равно true для разрешённого, частичного и неограниченного.

## Описания использования

Платформам Apple нужна причина для каждого разрешения в `apple.info`, а Android — каждое разрешение в `android.permissions`. Без них запрос отвечает «недоступно»:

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

Сообщение каталога с тем же ключом, например `NSCameraUsageDescription`, переводит причину ([локализация](localization.md)).

Под `nsgo dev` macOS спрашивает от имени вашего терминала; соберите приложение, чтобы проверить его собственные разрешения.

## Локальная сеть

На iOS и macOS 15+ соединения в локальной сети не проходят, пока пользователь их не разрешит, и система не сообщает, спрашивала ли она. Запросите `core.PermissionLocalNetwork` до первого соединения:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Нужен `NSLocalNetworkUsageDescription`.

## Открыть настройки

`cx.OpenPermissionSettings` открывает страницу настроек разрешения, чтобы отказавший пользователь мог передумать.

## Подсказать пользователю

На macOS `desktop.GuidePermission` открывает «Системные настройки» и показывает рядом небольшую панель с приложением, которое пользователь перетаскивает в список. Она закрывается, когда разрешение выдано или пользователь её закрыл:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Платформы

Каждая платформа сообщает то, что может. Windows сообщает о микрофоне, камере и уведомлениях; Linux сообщает о большинстве как о неограниченных; веб — о микрофоне, камере, уведомлениях и местоположении; Android — о том, что объявлено в `android.permissions`.

## Тестирование

Тесты отвечают по модели: задайте `app.PermissionAnswers` или выдайте разрешение через `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

На настоящей цели отвечает платформа, пока тест не задаст ответ сам.
