---
title: 位置とモーション
description: 位置とモーションを読み、歩数を数え、領域を監視し、バックグラウンドでモーションを記録する。
group: プラットフォーム機能
order: 68
---

## 位置

権限を求めてから位置を取得します。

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

- `cx.Locate` は位置を 1 回取得し、最大 30 秒待ちます。`MaxAge` で最近のキャッシュを受け付けます。
- `cx.WatchLocation` は位置を流し続けます。`Stop` で終わり、スコープが終わっても終わります。
- `Approximate` はユーザーがおおよその位置だけを許可したときの結果を示します。

`nsgo.yaml` で権限を宣言します。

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

位置のストリームはバックグラウンドで止まります。`LocationOptions.Background` はバックグラウンドの位置の権限があれば続け、Android では動作中に通知を表示します。

位置は Apple プラットフォーム、Android、Windows、Linux（GeoClue）、安全な Web ページで使えます。

## モーション

`cx.WatchMotion` は加速度計、ジャイロスコープ、磁力計、融合したモーションを既定で 20 ミリ秒ごとに流します。`core.PermissionMotion` が必要です。ブラウザはスマートフォンでだけモーションを提供し、Safari では押下時に求めてください。

## フィットネス、領域、時間制限付きのモーション

- `cx.WatchSteps`、`cx.WatchActivity`、`cx.WatchPressure` は歩数、活動、気圧を流します。先に `core.PermissionActivityRecognition` を求めます。
- `cx.WatchGeofences` は最大 20 個の円形の領域への出入りを報告します。
- `cx.RequestPreciseLocation` はおおよその位置の権限を正確な位置に上げるよう求めます。
- `cx.WatchBackgroundMotion` は iOS と Android で、時間を限ってバックグラウンドでモーションを記録します。

テストでは `FeedSteps`、`FeedActivity`、`FeedPressure`、`FeedGeofence` で値を与えます。
