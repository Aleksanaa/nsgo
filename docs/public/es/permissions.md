---
title: Permisos
description: Comprueba y pide los permisos del sistema, y abre sus ajustes.
group: Funciones de plataforma
order: 76
---

## Comprobar y pedir

`cx.PermissionStatus` comprueba un permiso sin preguntar; `cx.RequestPermission` muestra el aviso del sistema la primera vez. Pídelo cuando el usuario haga algo que lo necesite:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` los lista: micrófono, cámara, contactos, calendarios, recordatorios, fotos, Bluetooth, biblioteca multimedia, red local, ubicación, movimiento y notificaciones, más Accesibilidad, Grabación de pantalla, Monitorización de entrada, Acceso total al disco y Automatización en macOS. Face ID y Touch ID son [biometría](accounts.md#biometría).

| Estado | Significado |
| --- | --- |
| `PermissionNotAsked` | Una petición mostrará el aviso |
| `PermissionGranted` | Permitido |
| `PermissionLimited` | Permitido en parte, como fotos seleccionadas |
| `PermissionDenied` | Denegado; solo los ajustes lo cambian |
| `PermissionUnknown` | El sistema no lo dice |
| `PermissionNotGated` | Nada lo restringe, como en Linux |
| `PermissionUnavailable` | La plataforma no tiene esto |

`Allowed()` es true para permitido, permitido en parte y sin restricción.

## Descripciones de uso

Las plataformas Apple necesitan un motivo para cada permiso en `apple.info`, y Android necesita cada uno en `android.permissions`. Sin ellos, una petición responde no disponible:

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

Un mensaje de catálogo con la misma clave, como `NSCameraUsageDescription`, traduce el motivo ([localización](localization.md)).

Con `nsgo dev`, macOS pide en nombre de tu terminal; compila la app para probar sus propios permisos.

## La red local

En iOS y macOS 15+, las conexiones de red local fallan hasta que el usuario las permite, y el sistema no dice si preguntó. Pide `core.PermissionLocalNetwork` antes de la primera conexión:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Necesita `NSLocalNetworkUsageDescription`.

## Abrir los ajustes

`cx.OpenPermissionSettings` abre la página de ajustes de un permiso, para que un usuario que lo denegó cambie de opinión.

## Guiar al usuario

En macOS, `desktop.GuidePermission` abre Ajustes del Sistema y muestra un panel pequeño al lado, con la app para que el usuario la arrastre a la lista. Termina cuando se concede el permiso o el usuario lo cierra:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Plataformas

Cada plataforma informa de lo que puede. Windows informa de micrófono, cámara y notificaciones; Linux de casi todo como sin restricción; la web de micrófono, cámara, notificaciones y ubicación; Android de lo que declara `android.permissions`.

## Pruebas

Las pruebas responden con un modelo: fija `app.PermissionAnswers`, o concede con `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

En un objetivo real, la plataforma responde hasta que la prueba fija una respuesta.
