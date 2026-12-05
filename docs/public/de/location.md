---
title: Standort und Bewegung
description: Standort und Bewegung lesen, Schritte zählen, Regionen überwachen und Bewegung im Hintergrund aufzeichnen.
group: Plattformfunktionen
order: 68
---

## Standort

Frage nach der Berechtigung, dann hole eine Position:

```go
cx.RequestPermission(core.PermissionLocation, func(s core.PermissionStatus) {
	if !s.Allowed() {
		return
	}
	cx.Locate(core.LocationOptions{}, func(f core.LocationFix, err error) {
		if err == nil {
			showPosition(f.Latitude, f.Longitude, f.Approximate)
		}
	})
})
```

- `cx.Locate` holt eine Position und wartet bis zu 30 Sekunden; `MaxAge` akzeptiert eine kürzlich gecachte.
- `cx.WatchLocation` streamt Positionen. `Stop` beendet es, ebenso das Ende seines Scopes.
- `Approximate` markiert eine Position, die der Nutzer nur ungefähr erlaubt hat.

Deklariere die Berechtigungen in `nsgo.yaml`:

```yaml
apple:
  info:
    NSLocationWhenInUseUsageDescription: Shows where you are on the map.
    NSLocationUsageDescription: Shows where you are on the map.  # macOS
    NSMotionUsageDescription: Counts your reps.
    UIBackgroundModes: [location]                                # background streams
android:
  permissions: [ACCESS_COARSE_LOCATION, ACCESS_FINE_LOCATION, FOREGROUND_SERVICE, FOREGROUND_SERVICE_LOCATION]
```

Streams pausieren im Hintergrund. `LocationOptions.Background` hält einen am Laufen, mit Berechtigung für Standort im Hintergrund; Android zeigt währenddessen eine Benachrichtigung.

Standort funktioniert auf Apple-Plattformen, Android, Windows, Linux (GeoClue) und sicheren Webseiten.

## Bewegung

`cx.WatchMotion` streamt Beschleunigungssensor, Gyroskop, Magnetometer und fusionierte Bewegung, standardmäßig alle 20 ms. Es braucht `core.PermissionMotion`. Browser liefern Bewegung nur auf Telefonen; in Safari frage aus einem Druck.

## Fitness, Regionen und begrenzte Bewegung

- `cx.WatchSteps`, `cx.WatchActivity` und `cx.WatchPressure` streamen Schritte, Aktivität und Luftdruck. Frage zuerst nach `core.PermissionActivityRecognition`.
- `cx.WatchGeofences` meldet Betreten und Verlassen von bis zu zwanzig kreisförmigen Regionen.
- `cx.RequestPreciseLocation` bittet darum, eine ungefähre Berechtigung zu einer genauen zu machen.
- `cx.WatchBackgroundMotion` zeichnet Bewegung für begrenzte Zeit im Hintergrund auf, auf iOS und Android.

Tests liefern Messwerte mit `FeedSteps`, `FeedActivity`, `FeedPressure` und `FeedGeofence`.
