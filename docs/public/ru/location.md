---
title: Местоположение и движение
description: Читайте местоположение и движение, считайте шаги, следите за зонами и записывайте движение в фоне.
group: Возможности платформ
order: 68
---

## Местоположение

Запросите разрешение, затем получите координаты:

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

- `cx.Locate` получает одну точку, ожидая до 30 секунд; `MaxAge` принимает недавнюю из кэша.
- `cx.WatchLocation` выдаёт поток точек. `Stop` его завершает, как и конец его scope.
- `Approximate` помечает точку, которую пользователь разрешил только приблизительно.

Объявите разрешения в `nsgo.yaml`:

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

Потоки приостанавливаются в фоне. `LocationOptions.Background` оставляет поток работать, с разрешением на фоновое местоположение; Android всё это время показывает уведомление.

Местоположение работает на платформах Apple, Android, Windows, Linux (GeoClue) и защищённых веб-страницах.

## Движение

`cx.WatchMotion` выдаёт поток акселерометра, гироскопа, магнитометра и объединённого движения, по умолчанию каждые 20 мс. Нужно `core.PermissionMotion`. Браузеры дают движение только на телефонах; в Safari запрашивайте по нажатию.

## Фитнес, зоны и ограниченное движение

- `cx.WatchSteps`, `cx.WatchActivity` и `cx.WatchPressure` выдают шаги, активность и атмосферное давление. Сначала запросите `core.PermissionActivityRecognition`.
- `cx.WatchGeofences` сообщает о входе и выходе из до двадцати круглых зон.
- `cx.RequestPreciseLocation` просит повысить приблизительное разрешение до точного.
- `cx.WatchBackgroundMotion` записывает движение ограниченное время в фоне, на iOS и Android.

Тесты подают показания через `FeedSteps`, `FeedActivity`, `FeedPressure` и `FeedGeofence`.
