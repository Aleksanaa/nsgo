---
title: Berechtigungen
description: Berechtigungen des Systems prüfen und anfragen und ihre Einstellungen öffnen.
group: Plattformfunktionen
order: 76
---

## Prüfen und anfragen

`cx.PermissionStatus` prüft eine Berechtigung, ohne zu fragen; `cx.RequestPermission` zeigt beim ersten Mal die Abfrage des Systems. Frage, wenn der Nutzer etwas tut, das sie braucht:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` listet sie: Mikrofon, Kamera, Kontakte, Kalender, Erinnerungen, Fotos, Bluetooth, Mediathek, lokales Netzwerk, Standort, Bewegung und Benachrichtigungen, dazu Bedienungshilfen, Bildschirmaufnahme, Eingabeüberwachung, Festplattenvollzugriff und Automation von macOS. Face ID und Touch ID gehören zur [Biometrie](accounts.md#biometrie).

| Status | Bedeutung |
| --- | --- |
| `PermissionNotAsked` | Eine Anfrage zeigt die Abfrage |
| `PermissionGranted` | Erlaubt |
| `PermissionLimited` | Teilweise erlaubt, etwa ausgewählte Fotos |
| `PermissionDenied` | Abgelehnt; nur die Einstellungen ändern es |
| `PermissionUnknown` | Das System sagt es nicht |
| `PermissionNotGated` | Nichts schränkt es ein, wie unter Linux |
| `PermissionUnavailable` | Die Plattform hat so etwas nicht |

`Allowed()` ist true für erlaubt, eingeschränkt und nicht beschränkt.

## Nutzungsbeschreibungen

Apple-Plattformen brauchen für jede Berechtigung einen Grund in `apple.info`, und Android braucht jede in `android.permissions`. Ohne sie antwortet eine Anfrage mit nicht verfügbar:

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

Eine Katalogmeldung mit demselben Schlüssel, etwa `NSCameraUsageDescription`, übersetzt den Grund ([Lokalisierung](localization.md)).

Unter `nsgo dev` fragt macOS im Namen deines Terminals; baue die App, um ihre eigenen Berechtigungen zu testen.

## Das lokale Netzwerk

Auf iOS und macOS 15+ schlagen Verbindungen im lokalen Netzwerk fehl, bis der Nutzer sie erlaubt, und das System sagt nicht, ob es gefragt hat. Frage vor der ersten Verbindung nach `core.PermissionLocalNetwork`:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Es braucht `NSLocalNetworkUsageDescription`.

## Die Einstellungen öffnen

`cx.OpenPermissionSettings` öffnet die Einstellungsseite einer Berechtigung, damit ein Nutzer, der abgelehnt hat, es sich anders überlegen kann.

## Den Nutzer anleiten

Auf macOS öffnet `desktop.GuidePermission` die Systemeinstellungen und zeigt daneben ein kleines Panel mit der App, die der Nutzer in die Liste zieht. Es endet, wenn die Berechtigung erteilt ist oder der Nutzer es schließt:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Plattformen

Jede Plattform meldet, was sie kann. Windows meldet Mikrofon, Kamera und Benachrichtigungen; Linux meldet die meisten als nicht beschränkt; das Web meldet Mikrofon, Kamera, Benachrichtigungen und Standort; Android meldet, was `android.permissions` deklariert.

## Testen

Tests antworten aus einem Modell: Setze `app.PermissionAnswers` oder erteile mit `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Auf einem echten Ziel antwortet die Plattform, bis der Test selbst eine Antwort setzt.
