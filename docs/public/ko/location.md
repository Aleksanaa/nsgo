---
title: 위치와 동작
description: 위치와 동작을 읽고, 걸음을 세고, 영역을 감시하고, 백그라운드에서 동작을 기록합니다.
group: 플랫폼 기능
order: 68
---

## 위치

권한을 요청한 뒤 위치를 얻습니다.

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

- `cx.Locate`는 위치를 한 번 얻으며 최대 30초 기다립니다. `MaxAge`는 최근 캐시를 받아들입니다.
- `cx.WatchLocation`은 위치를 계속 흘려보냅니다. `Stop`으로 끝나며, 스코프가 끝나도 끝납니다.
- `Approximate`는 사용자가 대략적인 위치만 허용했을 때의 결과를 표시합니다.

`nsgo.yaml`에 권한을 선언합니다.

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

위치 스트림은 백그라운드에서 멈춥니다. `LocationOptions.Background`는 백그라운드 위치 권한이 있으면 계속하며, Android는 실행 중에 알림을 보여 줍니다.

위치는 Apple 플랫폼, Android, Windows, Linux(GeoClue), 안전한 웹 페이지에서 동작합니다.

## 동작

`cx.WatchMotion`은 가속도계, 자이로스코프, 자력계, 융합 동작을 기본 20밀리초마다 흘려보냅니다. `core.PermissionMotion`이 필요합니다. 브라우저는 휴대폰에서만 동작 데이터를 주며, Safari에서는 누를 때 요청하세요.

## 피트니스, 영역, 제한된 동작

- `cx.WatchSteps`, `cx.WatchActivity`, `cx.WatchPressure`는 걸음, 활동, 기압을 흘려보냅니다. 먼저 `core.PermissionActivityRecognition`을 요청하세요.
- `cx.WatchGeofences`는 최대 20개의 원형 영역에 들어가고 나가는 것을 보고합니다.
- `cx.RequestPreciseLocation`은 대략적 위치 권한을 정확한 위치로 올려 달라고 요청합니다.
- `cx.WatchBackgroundMotion`은 iOS와 Android에서 정해진 시간 동안 백그라운드에서 동작을 기록합니다.

테스트는 `FeedSteps`, `FeedActivity`, `FeedPressure`, `FeedGeofence`로 값을 넣습니다.
