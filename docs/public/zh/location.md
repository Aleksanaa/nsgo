---
title: 位置与运动
description: 读取位置和运动、计步、监测区域，以及在后台记录运动。
group: 平台功能
order: 68
---

## 位置

先请求权限，再获取位置：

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

- `cx.Locate` 获取一次位置，最多等 30 秒；`MaxAge` 允许使用最近的缓存位置。
- `cx.WatchLocation` 持续获取位置。`Stop` 结束它，它的 scope 结束时也会结束。
- `Approximate` 标记用户只允许大致位置时得到的结果。

在 `nsgo.yaml` 中声明权限：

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

位置流在后台会暂停。`LocationOptions.Background` 在有后台位置权限时让它继续；Android 在运行时会显示通知。

位置可用于 Apple 平台、Android、Windows、Linux（GeoClue）和安全的网页。

## 运动

`cx.WatchMotion` 持续读取加速度计、陀螺仪、磁力计和融合的运动数据，默认每 20 毫秒一次。需要 `core.PermissionMotion`。浏览器只在手机上提供运动数据；在 Safari 上请在按下时请求。

## 健身、区域与限时运动

- `cx.WatchSteps`、`cx.WatchActivity` 和 `cx.WatchPressure` 读取步数、活动和气压。先请求 `core.PermissionActivityRecognition`。
- `cx.WatchGeofences` 报告进入和离开最多二十个圆形区域。
- `cx.RequestPreciseLocation` 请求把大致位置权限升级为精确位置。
- `cx.WatchBackgroundMotion` 在 iOS 和 Android 上在后台限时记录运动。

测试用 `FeedSteps`、`FeedActivity`、`FeedPressure` 和 `FeedGeofence` 提供读数。
