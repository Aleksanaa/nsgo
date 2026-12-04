---
title: 位置情報とモーション
description: 位置情報とモーションの読み取り、歩数の計測、領域の監視、バックグラウンドでのモーション記録。
group: プラットフォーム機能
order: 70
---

`cx.Locate` は位置を 1 回取得し、`cx.WatchLocation` は位置を連続して配信し、`cx.WatchMotion` は加速度計、ジャイロスコープ、磁力計、融合されたデバイスモーションのサンプルを連続して配信します。それぞれ `*core.SensorStream` を返し、その `Stop` でキャンセルできます。開始したスコープが終了した場合も同様です。コールバックはエンジンのゴルーチンで実行されます。権限は `core.PermissionLocation`、`PermissionBackgroundLocation`、`PermissionMotion` です（[権限](permissions.md)）。ストリームの開始で権限を求めることはなく、権限のないストリームは `core.SensorNotAllowed` で失敗します。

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

`Locate` は新しい位置を待ちます。デフォルトは 30 秒（`Timeout`）です。キャッシュされた位置を使えるのは `MaxAge` を指定した場合だけで、その場合は `Cached` と `Age` でそれを示します。`Approximate` は、ユーザーがおおよその位置のみを許可した位置であることを示します。Android はそのような位置を最大でも 10 分ごとにしか更新しないので、そこでは `Locate` に `MaxAge` を指定してください。座標は WGS 84 です。プロバイダーが持たない測定値は `Valid` が false になり、`Altitude` は楕円体高、`MSLAltitude` は平均海面からの高さです。モーションはデバイス本来の軸を使い、加速度は m/s²（表を上にして置くと z が +9.81）、回転は rad/s、磁場は µT です。デフォルトでは 20 ms ごとで、10 ms から 1 秒の範囲に制限されます。負荷が高いときは、ストリームはセンサーごとに最新のサンプルを保持し、置き換えたサンプルの数を `Dropped` に数えます。

ストリームはアプリが非アクティブな間も続き、バックグラウンドでは一時停止し、その後の最初のサンプルには `Gap` が付きます。保留中の `Locate` はタイムアウトの残り時間を保持します。`LocationOptions.Background` は、`PermissionBackgroundLocation` の下で位置情報のストリームをバックグラウンドでも続けます。Apple のアプリは `location` バックグラウンドモードを追加し、Android ではフォアグラウンドサービスが `NotificationTitle` と `NotificationBody` を持つ通知を表示して、アクティビティが終了した後もアプリを実行し続けます。システムが終了させたプロセスを起動するものはありません。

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

iOS と watchOS は位置情報とモーションを、macOS は位置情報を、tvOS は一度に 1 回の位置取得を提供し、Android はフレームワーク自身のプロバイダーを通じて両方を提供します。Linux は、システムバス上の GeoClue 2 から位置の取得とストリームを得ます。GeoClue のエージェントはアプリの最初の要求の開始時にユーザーに確認します。GeoClue には確認なしで問い合わせることができないため、権限はその実行中にアプリが要求するまでは未確認として読み取られ、バックグラウンドの位置情報は利用できません。Windows は WinRT の `Geolocator` から得ます。権限は、アプリに対して位置情報がオフの間は拒否、その実行中にアプリが要求して許可された後は許可、それ以外は未確認として読み取られ、こちらでもバックグラウンドの位置情報は利用できません。セキュアなブラウザーは、位置情報の取得と、モバイルでは加速度計、ジャイロスコープ、融合されたモーションの値を提供します。Safari では、プレスのハンドラーから `cx.RequestPermission(core.PermissionMotion, done)` を呼び出してください。ブラウザーは、`navigator.geolocation` がない場合は位置情報を、デスクトップおよび磁力計のストリームについてはモーションを利用不可と報告します。

## フィットネス、領域、期間限定のモーション

`cx.WatchSteps`、`cx.WatchActivity`、`cx.WatchPressure` はスコープ付きのストリームを返します。歩数／アクティビティの前、および Apple では気圧の前にも、`core.PermissionActivityRecognition` を要求してください。Apple は 3 つすべてを Core Motion で提供します。Android は歩数カウンターと気圧を提供し、アクティビティの分類は利用不可と報告します。カウントはサンプルの `Since` の期間に属し、再開した期間には `Gap` が付きます。気圧はパスカル単位で、任意でメートル単位の相対高度を伴います。欠けている距離、階数、高度は `Valid` が false になります。

`cx.WatchGeofences` は、1 から 20 個の互いに異なる `GeofenceRegion` の円（WGS 84 の座標とメートル単位の半径）を持つ `core.GeofenceOptions` を受け取ります。領域ごとに `GeofenceInside`、`GeofenceOutside`、`GeofenceUnknown` を報告します。`Background` には、バックグラウンドの位置情報へのアクセス／宣言と、Apple の「常に」の許可が必要です。Android では通知のタイトルも必要です。停止または破棄で登録が削除されます。プロセスの終了後も残るサブスクリプションはありません。

`cx.RequestPreciseLocation("route", done)` は正確な位置情報の許可を明示的に要求し、位置ではなくブール値で応答します。`apple.info` では `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}` を宣言します。Android では coarse と fine の両方の権限が必要です。false の応答でも、おおよその位置情報は許可されたままの場合があります。

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` は、期間が限られたライブストリームを要求します。`AccessMotion` と `AccessBackgroundMotion` が必要です。iOS は実行のリースをより早く失効させることがあります。Android アプリは `android.background_motion: true` を設定して `FOREGROUND_SERVICE` を宣言します。非 sticky のサービスは、要求された期間がより長くても 3 分以内に停止します。期間の終了や OS による失効は `SensorTimedOut` を報告します。停止／破棄でプロバイダーとリースが終了し、終了後は何も記録しません。その他のターゲットは利用不可と報告します。

ヘッドレステストでは `FeedSteps`、`FeedActivity`、`FeedPressure`、`FeedGeofence` でデータを与え、精度の要求には `PreciseLocationAnswer` を設定します。物理的なフィットネス、領域による起動、サスペンド中のバックグラウンドの動作については、引き続き実機での受け入れテストが必要です。
