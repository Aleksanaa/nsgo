---
title: Location and motion
description: Read location and motion, count steps, watch regions and record motion in the background.
group: Platform features
order: 68
---

## Location

Ask for permission, then get a fix:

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

- `cx.Locate` gets one fix, waiting up to 30 seconds; `MaxAge` accepts a recent cached one.
- `cx.WatchLocation` streams fixes. `Stop` ends it, as its scope ending does.
- `Approximate` marks a fix the user allowed only roughly.

Declare the permissions in `nsgo.yaml`:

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

Streams pause in the background. `LocationOptions.Background` keeps one running, with background location permission; Android shows a notification while it runs.

Location works on Apple platforms, Android, Windows, Linux (GeoClue) and secure web pages.

## Motion

`cx.WatchMotion` streams the accelerometer, gyroscope, magnetometer and fused motion, every 20 ms by default. It needs `core.PermissionMotion`. Browsers give motion on phones only; on Safari, ask from a press. Samples are in the natural device frame; call `v.InOrientation(cx.Env().InterfaceOrientation())` on a `core.SensorVector` to rotate it into the current interface frame.

## Fitness, regions and bounded motion

- `cx.WatchSteps`, `cx.WatchActivity` and `cx.WatchPressure` stream steps, activity and air pressure. Ask for `core.PermissionActivityRecognition` first.
- `cx.WatchGeofences` reports entering and leaving up to twenty circular regions.
- `cx.RequestPreciseLocation` asks to upgrade an approximate permission.
- `cx.WatchBackgroundMotion` records motion for a limited time in the background, on iOS and Android.

Tests feed readings with `FeedSteps`, `FeedActivity`, `FeedPressure` and `FeedGeofence`.
