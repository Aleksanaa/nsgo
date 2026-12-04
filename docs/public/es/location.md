---
title: Ubicación y movimiento
description: Lee la ubicación y el movimiento, cuenta pasos, vigila regiones y registra movimiento en segundo plano.
group: Funciones de plataforma
order: 70
---

`cx.Locate` obtiene una posición, `cx.WatchLocation` transmite posiciones de forma continua y `cx.WatchMotion` transmite muestras del acelerómetro, el giroscopio, el magnetómetro y del movimiento del dispositivo fusionado. Cada uno devuelve un `*core.SensorStream` cuyo `Stop` lo cancela, igual que el fin del ámbito que lo inició; las funciones de retorno se ejecutan en la goroutine del motor. Los permisos son `core.PermissionLocation`, `PermissionBackgroundLocation` y `PermissionMotion` ([permisos](permissions.md)): iniciar un flujo nunca pregunta, y uno sin su permiso falla con `core.SensorNotAllowed`.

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

`Locate` espera una posición nueva, 30 segundos de forma predeterminada (`Timeout`); solo `MaxAge` le permite tomar una en caché, lo que indica con `Cached` y `Age`. `Approximate` señala una posición que el usuario solo permitió de forma aproximada; Android actualiza esa posición como mucho cada diez minutos, así que allí da a `Locate` un `MaxAge` para ella. Las coordenadas son WGS 84; una medida de la que carece el proveedor tiene `Valid` en false, y `Altitude` es elipsoidal mientras que `MSLAltitude` es sobre el nivel medio del mar. El movimiento usa los ejes naturales del dispositivo, la aceleración en m/s² (+9.81 en z boca arriba), la rotación en rad/s y el campo magnético en µT, cada 20 ms de forma predeterminada, limitado a entre 10 ms y 1 s. Con carga, un flujo conserva la muestra más reciente por sensor y cuenta las que sustituyó en `Dropped`.

Los flujos continúan mientras la aplicación está inactiva y se pausan en segundo plano, marcando la primera muestra posterior con `Gap`; un `Locate` pendiente conserva el resto de su tiempo de espera. `LocationOptions.Background` mantiene un flujo de ubicación activo en segundo plano con `PermissionBackgroundLocation`: las aplicaciones de Apple añaden el modo en segundo plano `location`, y en Android un servicio en primer plano muestra una notificación con `NotificationTitle` y `NotificationBody` y mantiene la aplicación en ejecución después de que termine su actividad. Nada inicia un proceso que el sistema haya terminado.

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

iOS y watchOS dan ubicación y movimiento, macOS ubicación, tvOS una posición cada vez y Android ambos a través de los proveedores propios del framework. Linux obtiene posiciones y flujos de GeoClue 2 en el bus del sistema, cuyo agente pregunta al usuario cuando se inicia la primera solicitud de la aplicación; como no se puede consultar a GeoClue sin mostrar un aviso, el permiso se lee como no solicitado hasta que la aplicación lo ha solicitado en esa ejecución, y la ubicación en segundo plano no está disponible. Windows los obtiene del `Geolocator` de WinRT; el permiso se lee como denegado mientras la ubicación está desactivada para la aplicación, como concedido una vez que la aplicación lo ha solicitado en esa ejecución y se le ha permitido, y en otro caso como no solicitado, y la ubicación en segundo plano tampoco está disponible allí. Un navegador seguro proporciona posiciones de geolocalización y, en móviles, lecturas del acelerómetro, el giroscopio y del movimiento fusionado. Llama a `cx.RequestPermission(core.PermissionMotion, done)` desde un manejador de pulsación en Safari. El navegador informa de que la ubicación no está disponible sin `navigator.geolocation`, y de que el movimiento no está disponible en escritorios ni para los flujos del magnetómetro.

## Actividad física, regiones y movimiento acotado

`cx.WatchSteps`, `cx.WatchActivity` y `cx.WatchPressure` devuelven flujos ligados a un ámbito. Solicita `core.PermissionActivityRecognition` antes de los pasos o la actividad, y antes de la presión en Apple. Apple proporciona los tres mediante Core Motion; Android proporciona contadores de pasos y presión, e informa de que la clasificación de actividad no está disponible. Los recuentos pertenecen a la ventana `Since` de la muestra; las ventanas reanudadas llevan `Gap`. La presión está en pascales, con altitud relativa opcional en metros. Las distancias, los pisos y la altitud que faltan tienen `Valid` en false.

`cx.WatchGeofences` acepta `core.GeofenceOptions` con entre uno y veinte círculos `GeofenceRegion` distintos (coordenadas WGS 84 y radio en metros). Informa de `GeofenceInside`, `GeofenceOutside` o `GeofenceUnknown` por región. `Background` requiere acceso y declaraciones de ubicación en segundo plano y la autorización Siempre de Apple; Android también necesita un título de notificación. La detención o el desecho elimina sus registros; ninguna suscripción sobrevive al fin del proceso.

`cx.RequestPreciseLocation("route", done)` solicita explícitamente la autorización precisa y responde con un booleano, nunca con una posición. En `apple.info`, declara `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. Android necesita los permisos aproximado y preciso. Una respuesta false puede dejar autorizada la ubicación aproximada.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` solicita un flujo en directo finito. Necesita `AccessMotion` y `AccessBackgroundMotion`. iOS puede hacer expirar antes su concesión de ejecución. Las aplicaciones Android establecen `android.background_motion: true` y declaran `FOREGROUND_SERVICE`; el servicio no persistente se detiene en un máximo de tres minutos aunque la duración solicitada sea mayor. La expiración por duración o por el sistema operativo informa de `SensorTimedOut`. La detención o el desecho terminan el proveedor y la concesión; no se registra nada tras la finalización. Los demás destinos informan de que no está disponible.

Las pruebas sin interfaz gráfica suministran `FeedSteps`, `FeedActivity`, `FeedPressure` y `FeedGeofence`, y establecen `PreciseLocationAnswer` para las solicitudes de precisión. La actividad física real, la reactivación por región y el comportamiento en segundo plano con la aplicación suspendida siguen necesitando una validación en dispositivo.
