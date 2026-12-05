---
title: İzinler
description: Sistemin izinlerini denetleyin ve isteyin, ayarlarını açın.
group: Platform özellikleri
order: 76
---

## Denetlemek ve istemek

`cx.PermissionStatus` bir izni sormadan denetler; `cx.RequestPermission` ilk seferde sistemin istemini gösterir. Kullanıcı ona ihtiyaç duyan bir şey yaptığında isteyin:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` onları listeler: mikrofon, kamera, kişiler, takvimler, anımsatıcılar, fotoğraflar, Bluetooth, medya arşivi, yerel ağ, konum, hareket ve bildirimler; ayrıca macOS'un Erişilebilirlik, Ekran Kaydı, Giriş İzleme, Tam Disk Erişimi ve Otomasyon izinleri. Face ID ve Touch ID [biyometri](accounts.md#biyometri) kapsamındadır.

| Durum | Anlamı |
| --- | --- |
| `PermissionNotAsked` | Bir istek istemi gösterir |
| `PermissionGranted` | İzin verildi |
| `PermissionLimited` | Kısmen izin verildi, örneğin seçili fotoğraflar |
| `PermissionDenied` | Reddedildi; yalnızca ayarlar değiştirebilir |
| `PermissionUnknown` | Sistem söylemiyor |
| `PermissionNotGated` | Linux'ta olduğu gibi hiçbir şey kısıtlamıyor |
| `PermissionUnavailable` | Platformda böyle bir şey yok |

`Allowed()`, izin verilmiş, sınırlı ve kısıtlanmamış durumlar için true olur.

## Kullanım açıklamaları

Apple platformları her izin için `apple.info` içinde bir neden, Android ise her birinin `android.permissions` içinde olmasını gerektirir. Bunlar olmadan bir istek kullanılamaz yanıtı verir:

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

`NSCameraUsageDescription` gibi aynı anahtara sahip bir katalog mesajı nedeni çevirir ([yerelleştirme](localization.md)).

`nsgo dev` altında macOS terminaliniz adına sorar; uygulamanın kendi izinlerini test etmek için onu derleyin.

## Yerel ağ

iOS ve macOS 15+'te yerel ağ bağlantıları kullanıcı izin verene kadar başarısız olur ve sistem sorup sormadığını söylemez. İlk bağlantıdan önce `core.PermissionLocalNetwork` isteyin:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

`NSLocalNetworkUsageDescription` gerektirir.

## Ayarları açmak

`cx.OpenPermissionSettings` bir iznin ayar sayfasını açar; böylece reddeden bir kullanıcı fikrini değiştirebilir.

## Kullanıcıya yol göstermek

macOS'ta `desktop.GuidePermission` Sistem Ayarları'nı açar ve yanında, kullanıcının listeye sürükleyeceği uygulamayı içeren küçük bir panel gösterir. İzin verildiğinde veya kullanıcı kapattığında biter:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Platformlar

Her platform yapabildiğini bildirir. Windows mikrofonu, kamerayı ve bildirimleri; Linux çoğunu kısıtlanmamış olarak; web mikrofonu, kamerayı, bildirimleri ve konumu; Android ise `android.permissions`'ın bildirdiğini bildirir.

## Test

Testler bir modelden yanıt verir: `app.PermissionAnswers`'ı ayarlayın veya `app.GrantPermission` ile izin verin:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Gerçek bir hedefte, test kendisi bir yanıt ayarlayana kadar platform yanıt verir.
