---
title: Izin
description: Periksa dan minta izin sistem, serta buka pengaturannya.
group: Fitur platform
order: 76
---

## Memeriksa dan meminta

`cx.PermissionStatus` memeriksa izin tanpa bertanya; `cx.RequestPermission` menampilkan permintaan sistem pertama kali. Mintalah saat pengguna melakukan sesuatu yang membutuhkannya:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` mendaftarnya: mikrofon, kamera, kontak, kalender, pengingat, foto, Bluetooth, pustaka media, jaringan lokal, lokasi, gerakan, dan notifikasi, plus Accessibility, Screen Recording, Input Monitoring, Full Disk Access, dan Automation di macOS. Face ID dan Touch ID termasuk [biometrik](accounts.md#biometrik).

| Status | Arti |
| --- | --- |
| `PermissionNotAsked` | Permintaan akan menampilkan dialog |
| `PermissionGranted` | Diizinkan |
| `PermissionLimited` | Diizinkan sebagian, seperti foto terpilih |
| `PermissionDenied` | Ditolak; hanya pengaturan yang bisa mengubahnya |
| `PermissionUnknown` | Sistem tidak memberi tahu |
| `PermissionNotGated` | Tidak ada yang membatasi, seperti di Linux |
| `PermissionUnavailable` | Platform tidak memiliki hal itu |

`Allowed()` bernilai true untuk diizinkan, terbatas, dan tidak dibatasi.

## Deskripsi penggunaan

Platform Apple butuh alasan untuk setiap izin di `apple.info`, dan Android butuh setiap izin di `android.permissions`. Tanpanya, permintaan menjawab tidak tersedia:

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

Pesan katalog dengan kunci yang sama, seperti `NSCameraUsageDescription`, menerjemahkan alasannya ([lokalisasi](localization.md)).

Di bawah `nsgo dev`, macOS bertanya atas nama terminal Anda; build aplikasinya untuk menguji izinnya sendiri.

## Jaringan lokal

Di iOS dan macOS 15+, koneksi jaringan lokal gagal sampai pengguna mengizinkannya, dan sistem tidak memberi tahu apakah sudah bertanya. Minta `core.PermissionLocalNetwork` sebelum koneksi pertama:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Ia butuh `NSLocalNetworkUsageDescription`.

## Membuka pengaturan

`cx.OpenPermissionSettings` membuka halaman pengaturan sebuah izin, agar pengguna yang menolak bisa berubah pikiran.

## Memandu pengguna

Di macOS, `desktop.GuidePermission` membuka System Settings dan menampilkan panel kecil di sampingnya, berisi aplikasi yang diseret pengguna ke daftar. Ia berakhir saat izin diberikan atau pengguna menutupnya:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Platform

Setiap platform melaporkan apa yang bisa dilaporkannya. Windows melaporkan mikrofon, kamera, dan notifikasi; Linux melaporkan sebagian besar sebagai tidak dibatasi; web melaporkan mikrofon, kamera, notifikasi, dan lokasi; Android melaporkan apa yang dideklarasikan `android.permissions`.

## Pengujian

Tes menjawab dari sebuah model: atur `app.PermissionAnswers`, atau berikan dengan `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Di target nyata, platform yang menjawab sampai tes mengatur jawabannya sendiri.
