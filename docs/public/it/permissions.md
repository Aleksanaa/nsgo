---
title: Permessi
description: Verifica e richiedi i permessi del sistema, e apri le loro impostazioni.
group: Funzionalità di piattaforma
order: 76
---

## Verificare e richiedere

`cx.PermissionStatus` verifica un permesso senza chiedere; `cx.RequestPermission` mostra la richiesta del sistema la prima volta. Chiedi quando l'utente fa qualcosa che lo richiede:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` li elenca: microfono, fotocamera, contatti, calendari, promemoria, foto, Bluetooth, libreria multimediale, rete locale, posizione, movimento e notifiche, più Accessibilità, Registrazione schermo, Monitoraggio input, Accesso completo al disco e Automazione di macOS. Face ID e Touch ID rientrano nella [biometria](accounts.md#biometria).

| Stato | Significato |
| --- | --- |
| `PermissionNotAsked` | Una richiesta mostrerà il dialogo |
| `PermissionGranted` | Permesso |
| `PermissionLimited` | Permesso in parte, come foto selezionate |
| `PermissionDenied` | Rifiutato; solo le impostazioni lo cambiano |
| `PermissionUnknown` | Il sistema non lo dice |
| `PermissionNotGated` | Nulla lo limita, come su Linux |
| `PermissionUnavailable` | La piattaforma non ha nulla del genere |

`Allowed()` è true per permesso, limitato e non limitato.

## Descrizioni d'uso

Le piattaforme Apple richiedono un motivo per ogni permesso in `apple.info`, e Android richiede ciascuno in `android.permissions`. Senza di essi, una richiesta risponde non disponibile:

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

Un messaggio di catalogo con la stessa chiave, come `NSCameraUsageDescription`, traduce il motivo ([localizzazione](localization.md)).

Sotto `nsgo dev`, macOS chiede per conto del tuo terminale; compila l'app per testarne i permessi.

## La rete locale

Su iOS e macOS 15+, le connessioni alla rete locale falliscono finché l'utente non le permette, e il sistema non dice se ha chiesto. Chiedi `core.PermissionLocalNetwork` prima della prima connessione:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Richiede `NSLocalNetworkUsageDescription`.

## Aprire le impostazioni

`cx.OpenPermissionSettings` apre la pagina delle impostazioni di un permesso, così un utente che ha rifiutato può cambiare idea.

## Guidare l'utente

Su macOS, `desktop.GuidePermission` apre Impostazioni di Sistema e mostra accanto un piccolo pannello con l'app da trascinare nell'elenco. Termina quando il permesso è concesso o l'utente lo chiude:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Piattaforme

Ogni piattaforma riporta ciò che può. Windows riporta microfono, fotocamera e notifiche; Linux riporta quasi tutto come non limitato; il web riporta microfono, fotocamera, notifiche e posizione; Android riporta ciò che dichiara `android.permissions`.

## Test

I test rispondono da un modello: imposta `app.PermissionAnswers`, o concedi con `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Su un target reale, risponde la piattaforma finché il test non imposta una risposta.
