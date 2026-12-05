---
title: Posizione e movimento
description: Leggi posizione e movimento, conta i passi, sorveglia le aree e registra il movimento in background.
group: Funzionalità di piattaforma
order: 68
---

## Posizione

Chiedi il permesso, poi ottieni una posizione:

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

- `cx.Locate` ottiene una posizione, attendendo fino a 30 secondi; `MaxAge` accetta una recente in cache.
- `cx.WatchLocation` invia un flusso di posizioni. `Stop` lo termina, come la fine del suo scope.
- `Approximate` segna una posizione che l'utente ha permesso solo in modo approssimativo.

Dichiara i permessi in `nsgo.yaml`:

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

I flussi si mettono in pausa in background. `LocationOptions.Background` ne tiene uno attivo, con il permesso di posizione in background; Android mostra una notifica nel frattempo.

La posizione funziona sulle piattaforme Apple, Android, Windows, Linux (GeoClue) e nelle pagine web sicure.

## Movimento

`cx.WatchMotion` invia un flusso di accelerometro, giroscopio, magnetometro e movimento combinato, ogni 20 ms per impostazione predefinita. Richiede `core.PermissionMotion`. I browser danno il movimento solo sui telefoni; in Safari, chiedilo da una pressione.

## Attività, aree e movimento limitato

- `cx.WatchSteps`, `cx.WatchActivity` e `cx.WatchPressure` inviano passi, attività e pressione atmosferica. Chiedi prima `core.PermissionActivityRecognition`.
- `cx.WatchGeofences` segnala l'ingresso e l'uscita da fino a venti aree circolari.
- `cx.RequestPreciseLocation` chiede di passare da un permesso approssimativo a uno preciso.
- `cx.WatchBackgroundMotion` registra il movimento per un tempo limitato in background, su iOS e Android.

I test forniscono letture con `FeedSteps`, `FeedActivity`, `FeedPressure` e `FeedGeofence`.
