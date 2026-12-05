---
title: Localização e movimento
description: Leia a localização e o movimento, conte passos, monitore regiões e grave movimento em segundo plano.
group: Recursos de plataforma
order: 68
---

## Localização

Peça permissão e depois obtenha uma posição:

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

- `cx.Locate` obtém uma posição, esperando até 30 segundos; `MaxAge` aceita uma recente em cache.
- `cx.WatchLocation` transmite posições. `Stop` o encerra, assim como o fim do seu escopo.
- `Approximate` marca uma posição que o usuário só permitiu de forma aproximada.

Declare as permissões no `nsgo.yaml`:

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

Os streams pausam em segundo plano. `LocationOptions.Background` mantém um rodando, com permissão de localização em segundo plano; o Android mostra uma notificação enquanto isso.

A localização funciona nas plataformas Apple, Android, Windows, Linux (GeoClue) e páginas web seguras.

## Movimento

`cx.WatchMotion` transmite acelerômetro, giroscópio, magnetômetro e movimento combinado, a cada 20 ms por padrão. Precisa de `core.PermissionMotion`. Navegadores só dão movimento em celulares; no Safari, peça a partir de um toque.

## Atividade, regiões e movimento limitado

- `cx.WatchSteps`, `cx.WatchActivity` e `cx.WatchPressure` transmitem passos, atividade e pressão do ar. Peça `core.PermissionActivityRecognition` antes.
- `cx.WatchGeofences` informa entrada e saída de até vinte regiões circulares.
- `cx.RequestPreciseLocation` pede para passar de uma permissão aproximada para precisa.
- `cx.WatchBackgroundMotion` grava movimento por um tempo limitado em segundo plano, no iOS e Android.

Os testes fornecem leituras com `FeedSteps`, `FeedActivity`, `FeedPressure` e `FeedGeofence`.
