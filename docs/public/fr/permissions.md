---
title: Autorisations
description: Vérifier et demander les autorisations du système, et ouvrir leurs réglages.
group: Fonctionnalités plateforme
order: 76
---

## Vérifier et demander

`cx.PermissionStatus` vérifie une autorisation sans demander ; `cx.RequestPermission` affiche l'invite du système la première fois. Demandez quand l'utilisateur fait quelque chose qui en a besoin :

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` les liste : micro, caméra, contacts, calendriers, rappels, photos, Bluetooth, médiathèque, réseau local, position, mouvement et notifications, plus Accessibilité, Enregistrement de l'écran, Surveillance de l'entrée, Accès complet au disque et Automatisation de macOS. Face ID et Touch ID relèvent de la [biométrie](accounts.md#biométrie).

| Statut | Signification |
| --- | --- |
| `PermissionNotAsked` | Une demande affichera l'invite |
| `PermissionGranted` | Autorisé |
| `PermissionLimited` | Autorisé en partie, comme des photos sélectionnées |
| `PermissionDenied` | Refusé ; seuls les réglages le changent |
| `PermissionUnknown` | Le système ne le dit pas |
| `PermissionNotGated` | Rien ne le restreint, comme sur Linux |
| `PermissionUnavailable` | La plateforme n'a rien de tel |

`Allowed()` vaut true pour accordé, limité et non restreint.

## Descriptions d'usage

Les plateformes Apple demandent une raison pour chaque autorisation dans `apple.info`, et Android demande chacune dans `android.permissions`. Sans elles, une demande répond indisponible :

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

Un message de catalogue de même clé, comme `NSCameraUsageDescription`, traduit la raison ([localisation](localization.md)).

Sous `nsgo dev`, macOS demande au nom de votre terminal ; compilez l'application pour tester ses propres autorisations.

## Le réseau local

Sur iOS et macOS 15+, les connexions au réseau local échouent tant que l'utilisateur ne les autorise pas, et le système ne dit pas s'il a demandé. Demandez `core.PermissionLocalNetwork` avant la première connexion :

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Il demande `NSLocalNetworkUsageDescription`.

## Ouvrir les réglages

`cx.OpenPermissionSettings` ouvre la page de réglages d'une autorisation, pour qu'un utilisateur qui a refusé puisse changer d'avis.

## Guider l'utilisateur

Sur macOS, `desktop.GuidePermission` ouvre les Réglages Système et affiche à côté un petit panneau contenant l'application, que l'utilisateur fait glisser dans la liste. Il se termine quand l'autorisation est accordée ou que l'utilisateur le ferme :

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Plateformes

Chaque plateforme rapporte ce qu'elle peut. Windows rapporte le micro, la caméra et les notifications ; Linux rapporte la plupart comme non restreintes ; le web rapporte le micro, la caméra, les notifications et la position ; Android rapporte ce que déclare `android.permissions`.

## Tests

Les tests répondent depuis un modèle : fixez `app.PermissionAnswers`, ou accordez avec `app.GrantPermission` :

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Sur une vraie cible, la plateforme répond jusqu'à ce que le test fixe lui-même une réponse.
