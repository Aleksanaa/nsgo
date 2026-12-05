---
title: Konum ve hareket
description: Konumu ve hareketi okuyun, adım sayın, bölgeleri izleyin ve arka planda hareket kaydedin.
group: Platform özellikleri
order: 68
---

## Konum

İzin isteyin, sonra bir konum alın:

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

- `cx.Locate` 30 saniyeye kadar bekleyerek tek bir konum alır; `MaxAge` yakın tarihli önbellekteki bir konumu kabul eder.
- `cx.WatchLocation` konum akışı sağlar. `Stop` onu sonlandırır, kapsamının bitmesi de.
- `Approximate`, kullanıcının yalnızca yaklaşık olarak izin verdiği bir konumu işaretler.

İzinleri `nsgo.yaml`'da bildirin:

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

Akışlar arka planda duraklar. `LocationOptions.Background`, arka plan konum izniyle birini çalışır tutar; Android bu sırada bir bildirim gösterir.

Konum Apple platformlarında, Android'de, Windows'ta, Linux'ta (GeoClue) ve güvenli web sayfalarında çalışır.

## Hareket

`cx.WatchMotion`, ivmeölçer, jiroskop, manyetometre ve birleşik hareket akışını varsayılan olarak her 20 ms'de sağlar. `core.PermissionMotion` gerektirir. Tarayıcılar hareketi yalnızca telefonlarda verir; Safari'de bir basıştan isteyin.

## Spor, bölgeler ve sınırlı hareket

- `cx.WatchSteps`, `cx.WatchActivity` ve `cx.WatchPressure` adım, etkinlik ve hava basıncı akışı sağlar. Önce `core.PermissionActivityRecognition` isteyin.
- `cx.WatchGeofences` yirmiye kadar dairesel bölgeye giriş ve çıkışı bildirir.
- `cx.RequestPreciseLocation` yaklaşık bir izni kesin izne yükseltmeyi ister.
- `cx.WatchBackgroundMotion`, iOS ve Android'de arka planda sınırlı bir süre hareket kaydeder.

Testler ölçümleri `FeedSteps`, `FeedActivity`, `FeedPressure` ve `FeedGeofence` ile verir.
