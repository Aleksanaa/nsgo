---
title: Ubicación y movimiento
description: Lee la ubicación y el movimiento, cuenta pasos, vigila regiones y registra el movimiento en segundo plano.
group: Funciones de plataforma
order: 68
---

## Ubicación

Pide permiso y luego obtén una posición:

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

- `cx.Locate` obtiene una posición, esperando hasta 30 segundos; `MaxAge` acepta una reciente en caché.
- `cx.WatchLocation` emite posiciones continuamente. `Stop` lo termina, igual que el fin de su scope.
- `Approximate` marca una posición que el usuario solo permitió de forma aproximada.

Declara los permisos en `nsgo.yaml`:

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

Los streams se pausan en segundo plano. `LocationOptions.Background` mantiene uno en marcha, con permiso de ubicación en segundo plano; Android muestra una notificación mientras corre.

La ubicación funciona en plataformas Apple, Android, Windows, Linux (GeoClue) y páginas web seguras.

## Movimiento

`cx.WatchMotion` emite el acelerómetro, el giroscopio, el magnetómetro y el movimiento combinado, cada 20 ms por defecto. Necesita `core.PermissionMotion`. Los navegadores solo dan movimiento en teléfonos; en Safari, pídelo desde una pulsación.

## Actividad física, regiones y movimiento acotado

- `cx.WatchSteps`, `cx.WatchActivity` y `cx.WatchPressure` emiten pasos, actividad y presión del aire. Pide antes `core.PermissionActivityRecognition`.
- `cx.WatchGeofences` informa de entradas y salidas de hasta veinte regiones circulares.
- `cx.RequestPreciseLocation` pide mejorar un permiso aproximado.
- `cx.WatchBackgroundMotion` registra movimiento durante un tiempo limitado en segundo plano, en iOS y Android.

Las pruebas inyectan lecturas con `FeedSteps`, `FeedActivity`, `FeedPressure` y `FeedGeofence`.
