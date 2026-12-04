---
title: 位置與動作
description: 讀取位置與動作資料，計步，監看地理圍欄，並在背景記錄動作。
group: 平台功能
order: 70
---

`cx.Locate` 取得一次定位，`cx.WatchLocation` 串流定位結果，而 `cx.WatchMotion` 串流加速度計、陀螺儀、磁力計與融合後的裝置動作樣本。每個呼叫都會回傳一個 `*core.SensorStream`，其 `Stop` 會取消它，啟動它的作用域結束時也會如此；回呼函式在引擎 goroutine 上執行。權限為 `core.PermissionLocation`、`PermissionBackgroundLocation` 與 `PermissionMotion`（[權限](permissions.md)）：啟動串流絕不會詢問使用者，而缺少權限的串流會以 `core.SensorNotAllowed` 失敗。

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

`Locate` 會等待新的定位結果，預設為 30 秒（`Timeout`）；只有 `MaxAge` 能讓它採用快取的結果，並以 `Cached` 與 `Age` 標明。`Approximate` 表示使用者只允許大略位置的定位結果；Android 最多每十分鐘才更新一次這類結果，因此在那裡請為 `Locate` 設定 `MaxAge`。座標使用 WGS 84；提供者缺少的量測值其 `Valid` 為 false，而 `Altitude` 為橢球高，`MSLAltitude` 則為平均海平面以上的高度。動作使用裝置的自然軸向，加速度單位為 m/s²（面朝上平放時 z 軸為 +9.81），旋轉單位為 rad/s，磁場單位為 µT，預設每 20 ms 一次，範圍限制在 10 ms 至 1 s。負載過重時，串流會為每個感測器保留最新的樣本，並在 `Dropped` 中計算被取代的樣本數。

串流在應用程式非作用中時會繼續，在背景時會暫停，並以 `Gap` 標記其後的第一個樣本；待處理的 `Locate` 會保留其剩餘的逾時時間。`LocationOptions.Background` 會在 `PermissionBackgroundLocation` 下讓定位串流在背景繼續進行：Apple 應用程式會加入 `location` 背景模式，而在 Android 上，前景服務會顯示帶有 `NotificationTitle` 與 `NotificationBody` 的通知，並在活動結束後讓應用程式繼續執行。系統終止的行程不會被任何機制重新啟動。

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

iOS 與 watchOS 提供定位與動作，macOS 提供定位，tvOS 一次提供一個定位結果，而 Android 則透過框架本身的提供者提供兩者。Linux 從系統匯流排上的 GeoClue 2 取得定位結果與串流，其代理程式會在應用程式的第一個請求開始時詢問使用者；由於無法在不提示的情況下查詢 GeoClue，在應用程式於該次執行中詢問之前，權限會讀為尚未詢問，且背景定位無法使用。Windows 從 WinRT 的 `Geolocator` 取得它們；當應用程式的定位功能關閉時，權限讀為已拒絕；當應用程式在該次執行中詢問並獲准後，讀為已授予；否則讀為尚未詢問，而背景定位在那裡同樣無法使用。安全環境下的瀏覽器會提供地理定位結果，在行動裝置上還會提供加速度計、陀螺儀與融合動作讀數。在 Safari 上，請從按壓處理常式呼叫 `cx.RequestPermission(core.PermissionMotion, done)`。沒有 `navigator.geolocation` 時，瀏覽器會回報定位無法使用；在桌面平台上以及對於磁力計串流，則回報動作無法使用。

## 體適能、區域與限時動作

`cx.WatchSteps`、`cx.WatchActivity` 與 `cx.WatchPressure` 會回傳具作用域的串流。在使用步數／活動之前，以及在 Apple 上使用氣壓之前，請先請求 `core.PermissionActivityRecognition`。Apple 透過 Core Motion 提供這三者；Android 提供計步器與氣壓，並回報活動分類無法使用。計數屬於樣本的 `Since` 時間範圍；恢復後的時間範圍會帶有 `Gap`。氣壓以帕斯卡為單位，並可選擇性提供以公尺為單位的相對高度。缺少的距離、樓層與高度其 `Valid` 為 false。

`cx.WatchGeofences` 接受 `core.GeofenceOptions`，其中包含一到二十個不重複的 `GeofenceRegion` 圓形區域（WGS 84 座標與以公尺為單位的半徑）。它會為每個區域回報 `GeofenceInside`、`GeofenceOutside` 或 `GeofenceUnknown`。`Background` 需要背景定位存取權／宣告，以及 Apple 的「永遠」授權；Android 還需要通知標題。停止或釋放會移除其註冊；任何訂閱都不會在行程終止後存續。

`cx.RequestPreciseLocation("route", done)` 會明確請求精確位置授權，並回應一個布林值，絕不回應位置。請在 `apple.info` 中宣告 `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`。Android 需要大略與精確兩種權限。回應 false 時，大略位置仍可能維持授權。

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` 會請求一個有限時長的即時串流。它需要 `AccessMotion` 與 `AccessBackgroundMotion`。iOS 可能會提早使其執行租約到期。Android 應用程式需設定 `android.background_motion: true` 並宣告 `FOREGROUND_SERVICE`；即使請求的時長更長，非黏性服務也會在三分鐘內停止。時長到期或作業系統使其到期時會回報 `SensorTimedOut`。停止／釋放會結束提供者與租約；終止後不會再記錄任何資料。其他目標會回報無法使用。

無頭測試可透過 `FeedSteps`、`FeedActivity`、`FeedPressure` 與 `FeedGeofence` 提供資料，並設定 `PreciseLocationAnswer` 以回應精確度請求。實體的體適能、區域喚醒與背景暫停行為仍需在裝置上驗收。
