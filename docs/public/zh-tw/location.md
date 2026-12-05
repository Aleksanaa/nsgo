---
title: 位置與動作
description: 讀取位置和動作、計步、監測區域，以及在後臺記錄動作。
group: 平台功能
order: 68
---

## 位置

先請求權限，再獲取位置：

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

- `cx.Locate` 獲取一次位置，最多等 30 秒；`MaxAge` 允許使用最近的快取位置。
- `cx.WatchLocation` 持續獲取位置。`Stop` 結束它，它的 scope 結束時也會結束。
- `Approximate` 標記使用者只允許大致位置時得到的結果。

在 `nsgo.yaml` 中宣告權限：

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

位置流在後臺會暫停。`LocationOptions.Background` 在有後臺位置權限時讓它繼續；Android 在執行時會顯示通知。

位置可用於 Apple 平台、Android、Windows、Linux（GeoClue）和安全的網頁。

## 動作

`cx.WatchMotion` 持續讀取加速度計、陀螺儀、磁力計和融合的動作資料，預設每 20 毫秒一次。需要 `core.PermissionMotion`。瀏覽器只在手機上提供動作資料；在 Safari 上請在按下時請求。

## 健身、區域與限時動作

- `cx.WatchSteps`、`cx.WatchActivity` 和 `cx.WatchPressure` 讀取步數、活動和氣壓。先請求 `core.PermissionActivityRecognition`。
- `cx.WatchGeofences` 報告進入和離開最多二十個圓形區域。
- `cx.RequestPreciseLocation` 請求把大致位置權限升級為精確位置。
- `cx.WatchBackgroundMotion` 在 iOS 和 Android 上在後臺限時記錄動作。

測試用 `FeedSteps`、`FeedActivity`、`FeedPressure` 和 `FeedGeofence` 提供讀數。
