---
title: 위치와 모션
description: 위치와 모션 읽기, 걸음 수 세기, 지역 감시, 백그라운드 모션 기록.
group: 플랫폼 기능
order: 70
---

`cx.Locate`는 위치를 한 번 가져오고, `cx.WatchLocation`은 위치를 스트리밍하며, `cx.WatchMotion`은 가속도계, 자이로스코프, 자력계, 융합된 기기 모션 샘플을 스트리밍합니다. 각각은 `*core.SensorStream`을 반환하며, 그 `Stop`은 스트림을 취소하고, 스트림을 시작한 스코프가 끝날 때도 마찬가지입니다. 콜백은 엔진 고루틴에서 실행됩니다. 권한은 `core.PermissionLocation`, `PermissionBackgroundLocation`, `PermissionMotion`입니다([권한](permissions.md)). 스트림을 시작해도 권한을 묻지 않으며, 권한이 없는 스트림은 `core.SensorNotAllowed`로 실패합니다.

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

`Locate`는 새 위치를 기다리며, 기본값은 30초(`Timeout`)입니다. `MaxAge`가 있어야만 캐시된 위치를 사용할 수 있으며, 그 경우 `Cached`와 `Age`로 이를 알려 줍니다. `Approximate`는 사용자가 대략적인 위치만 허용한 위치임을 알려 줍니다. Android는 그런 위치를 최대 10분마다 한 번만 갱신하므로, 그곳에서는 `Locate`에 `MaxAge`를 제공하세요. 좌표는 WGS 84이며, 제공자가 갖고 있지 않은 측정값은 `Valid`가 false이고, `Altitude`는 타원체 고도인 반면 `MSLAltitude`는 평균 해수면 기준 고도입니다. 모션은 기기의 자연 축을 사용하며, 가속도는 m/s²(화면이 위를 향하게 놓으면 z축이 +9.81), 회전은 rad/s, 자기장은 µT 단위이고, 기본적으로 20 ms마다이며 10 ms–1 s 범위로 제한됩니다. 부하가 걸리면 스트림은 센서별로 가장 최신 샘플을 유지하고 대체된 샘플 수를 `Dropped`에 셉니다.

스트림은 앱이 비활성 상태인 동안에도 계속되고 백그라운드에서는 일시 정지하며, 그 이후의 첫 샘플에 `Gap`을 표시합니다. 대기 중인 `Locate`는 남은 타임아웃을 유지합니다. `LocationOptions.Background`는 `PermissionBackgroundLocation` 하에서 위치 스트림을 백그라운드에서도 계속 유지합니다. Apple 앱은 `location` 백그라운드 모드를 추가하고, Android에서는 포그라운드 서비스가 `NotificationTitle`과 `NotificationBody`로 알림을 표시하며 액티비티가 끝난 뒤에도 앱을 계속 실행합니다. 시스템이 종료한 프로세스를 다시 시작하는 것은 없습니다.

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

iOS와 watchOS는 위치와 모션을, macOS는 위치를, tvOS는 한 번에 하나의 위치를, Android는 프레임워크 자체 제공자를 통해 둘 다 제공합니다. Linux는 시스템 버스의 GeoClue 2에서 위치와 스트림을 가져오며, 그 에이전트는 앱의 첫 요청이 시작될 때 사용자에게 묻습니다. GeoClue는 요청 창 없이는 물어볼 수 없으므로, 그 실행에서 앱이 요청하기 전까지 권한은 아직 묻지 않은 상태로 읽히며, 백그라운드 위치는 사용할 수 없습니다. Windows는 WinRT의 `Geolocator`에서 가져옵니다. 앱에 대해 위치가 꺼져 있는 동안 권한은 거부로 읽히고, 그 실행에서 앱이 요청해 허용되면 허용으로, 그 밖에는 아직 묻지 않은 상태로 읽히며, 그곳에서도 백그라운드 위치는 사용할 수 없습니다. 보안 브라우저는 지오로케이션 위치와, 모바일에서는 가속도계, 자이로스코프, 융합 모션 측정값을 제공합니다. Safari에서는 누르기 핸들러에서 `cx.RequestPermission(core.PermissionMotion, done)`을 호출하세요. 브라우저는 `navigator.geolocation`이 없으면 위치를, 데스크톱에서와 자력계 스트림에 대해서는 모션을 사용할 수 없다고 보고합니다.

## 피트니스, 지역, 제한된 모션

`cx.WatchSteps`, `cx.WatchActivity`, `cx.WatchPressure`는 스코프에 묶인 스트림을 반환합니다. 걸음 수/활동 전에, 그리고 Apple에서는 기압 전에 `core.PermissionActivityRecognition`을 요청하세요. Apple은 Core Motion을 통해 세 가지 모두를 제공합니다. Android는 걸음 수 카운터와 기압을 제공하며, 활동 분류는 사용할 수 없다고 보고합니다. 카운트는 샘플의 `Since` 구간에 속하며, 재개된 구간에는 `Gap`이 표시됩니다. 기압은 파스칼 단위이며, 선택적으로 미터 단위의 상대 고도를 포함합니다. 없는 거리, 층수, 고도는 `Valid`가 false입니다.

`cx.WatchGeofences`는 1개에서 20개까지의 서로 다른 `GeofenceRegion` 원(WGS 84 좌표와 미터 단위 반경)을 가진 `core.GeofenceOptions`를 받습니다. 지역별로 `GeofenceInside`, `GeofenceOutside` 또는 `GeofenceUnknown`을 보고합니다. `Background`에는 백그라운드 위치 접근 권한/선언과 Apple의 '항상' 권한이 필요하며, Android에는 알림 제목도 필요합니다. 중지하거나 해제하면 등록이 제거되며, 프로세스가 종료된 뒤에 살아남는 구독은 없습니다.

`cx.RequestPreciseLocation("route", done)`은 정확한 위치 권한을 명시적으로 요청하고 위치가 아닌 boolean으로 응답합니다. `apple.info`에 `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`를 선언하세요. Android에는 coarse와 fine 권한이 모두 필요합니다. false 응답이어도 대략적인 위치 권한은 허용된 상태로 남을 수 있습니다.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)`은 기간이 한정된 실시간 스트림을 요청합니다. `AccessMotion`과 `AccessBackgroundMotion`이 필요합니다. iOS는 실행 임대(lease)를 더 일찍 만료시킬 수 있습니다. Android 앱은 `android.background_motion: true`를 설정하고 `FOREGROUND_SERVICE`를 선언합니다. 비고정(nonsticky) 서비스는 요청한 기간이 더 길더라도 3분 안에 중지됩니다. 기간 만료나 OS에 의한 만료는 `SensorTimedOut`을 보고합니다. 중지/해제는 제공자와 임대를 종료하며, 종료 후에는 아무것도 기록하지 않습니다. 다른 타깃은 사용할 수 없다고 보고합니다.

헤드리스 테스트는 `FeedSteps`, `FeedActivity`, `FeedPressure`, `FeedGeofence`로 데이터를 공급하고, 정확도 요청에 대해 `PreciseLocationAnswer`를 설정합니다. 실제 피트니스, 지역 기반 깨우기, 일시 중단된 백그라운드 동작은 여전히 기기에서의 검수가 필요합니다.
