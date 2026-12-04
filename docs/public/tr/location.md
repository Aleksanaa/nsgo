---
title: Konum ve hareket
description: Konum ve hareket okuyun, adım sayın, bölgeleri izleyin ve arka planda hareket kaydedin.
group: Platform özellikleri
order: 70
---

`cx.Locate` tek bir konum belirlemesi alır, `cx.WatchLocation` konum belirlemelerini akış olarak iletir ve `cx.WatchMotion` ivmeölçer, jiroskop, manyetometre ve birleştirilmiş cihaz hareketi örneklerini akış olarak iletir. Her biri, `Stop`'u onu iptal eden bir `*core.SensorStream` döndürür; onu başlatan kapsamın sona ermesi de aynısını yapar; geri çağırmalar motor goroutine'inde çalışır. İzinler `core.PermissionLocation`, `PermissionBackgroundLocation` ve `PermissionMotion`'dır ([izinler](permissions.md)): bir akışı başlatmak hiçbir zaman izin istemez ve izni olmayan bir akış `core.SensorNotAllowed` ile başarısız olur.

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

`Locate` yeni bir konum belirlemesini varsayılan olarak 30 saniye (`Timeout`) bekler; yalnızca `MaxAge` önbelleğe alınmış birini almasına izin verir ve bu, `Cached` ile `Age` aracılığıyla bunu belirtir. `Approximate`, kullanıcının yalnızca yaklaşık olarak izin verdiği bir konum belirlemesini belirtir; Android böyle bir konum belirlemesini en fazla on dakikada bir yeniler, bu nedenle orada `Locate`'e bunun için bir `MaxAge` verin. Koordinatlar WGS 84'tür; sağlayıcının sahip olmadığı bir ölçümün `Valid` değeri false'tur ve `Altitude` elipsoidaldir, `MSLAltitude` ise ortalama deniz seviyesinin üzerindedir. Hareket, cihazın doğal eksenlerini kullanır: m/s² cinsinden ivme (yüzü yukarı yatarken z'de +9.81), rad/s cinsinden dönme ve µT cinsinden manyetik alan; varsayılan olarak her 20 ms'de bir, 10 ms–1 s aralığında tutulur. Yük altında bir akış, sensör başına en yeni örneği tutar ve yerini aldığı örnekleri `Dropped` içinde sayar.

Akışlar uygulama etkin değilken devam eder ve arka planda duraklar; ardından gelen ilk örneği `Gap` ile işaretler; bekleyen bir `Locate` zaman aşımının geri kalanını korur. `LocationOptions.Background`, `PermissionBackgroundLocation` altında bir konum akışını arka planda sürdürür: Apple uygulamaları `location` arka plan modunu ekler; Android'de ise bir ön plan hizmeti `NotificationTitle` ve `NotificationBody` ile bir bildirim gösterir ve etkinliği sona erdikten sonra uygulamayı çalışır durumda tutar. Sistemin sonlandırdığı bir süreci hiçbir şey başlatmaz.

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

iOS ve watchOS konum ve hareket, macOS konum, tvOS her seferinde tek bir konum belirlemesi verir; Android ise her ikisini de çatının kendi sağlayıcıları aracılığıyla verir. Linux konum belirlemelerini ve akışları sistem veri yolundaki GeoClue 2'den alır; GeoClue'nun aracısı, uygulamanın ilk isteği başlarken kullanıcıya sorar; GeoClue'ya istem göstermeden sorulamadığından, izin o çalıştırmada uygulama sorana kadar sorulmadı olarak okunur ve arka planda konum kullanılamaz. Windows bunları WinRT'nin `Geolocator`'ından alır; izin, uygulama için konum kapalıyken reddedildi, uygulama o çalıştırmada sorup izin aldıktan sonra verildi, aksi halde sorulmadı olarak okunur ve orada da arka planda konum kullanılamaz. Güvenli bir tarayıcı coğrafi konum belirlemeleri ve mobilde ivmeölçer, jiroskop ve birleştirilmiş hareket okumaları sağlar. Safari'de `cx.RequestPermission(core.PermissionMotion, done)`'u bir basma işleyicisinden çağırın. Tarayıcı, `navigator.geolocation` olmadan konumu, masaüstlerinde ve manyetometre akışları için hareketi kullanılamaz olarak bildirir.

## Fitness, bölgeler ve sınırlı hareket

`cx.WatchSteps`, `cx.WatchActivity` ve `cx.WatchPressure` kapsamlı akışlar döndürür. Adımlardan/etkinlikten önce ve Apple'da basınçtan önce `core.PermissionActivityRecognition` isteyin. Apple üçünü de Core Motion aracılığıyla sağlar; Android adım sayaçlarını ve basıncı sağlar, etkinlik sınıflandırmasını ise kullanılamaz olarak bildirir. Sayımlar örneğin `Since` penceresine aittir; sürdürülen pencereler `Gap` taşır. Basınç paskal cinsindendir ve isteğe bağlı olarak metre cinsinden göreli yükseklik içerir. Eksik mesafelerin, katların ve yüksekliğin `Valid` değeri false'tur.

`cx.WatchGeofences`, bir ile yirmi arasında farklı `GeofenceRegion` dairesi (WGS 84 koordinatları ve metre cinsinden yarıçap) içeren `core.GeofenceOptions` alır. Her bölge için `GeofenceInside`, `GeofenceOutside` veya `GeofenceUnknown` bildirir. `Background`, arka planda konum erişimi/bildirimleri ve Apple'ın Her Zaman yetkilendirmesini gerektirir; Android ayrıca bir bildirim başlığı gerektirir. Durdurma veya atma kayıtlarını kaldırır; hiçbir abonelik sürecin ölümünden sonra hayatta kalmaz.

`cx.RequestPreciseLocation("route", done)` açıkça hassas yetkilendirme ister ve hiçbir zaman bir konum değil, bir boolean ile yanıt verir. `apple.info` içinde `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}` bildirin. Android hem yaklaşık hem de hassas izinleri gerektirir. False bir yanıt, yaklaşık konumu yetkilendirilmiş bırakabilir.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` sonlu bir canlı akış ister. `AccessMotion` ve `AccessBackgroundMotion` gerektirir. iOS yürütme süresini daha erken sona erdirebilir. Android uygulamaları `android.background_motion: true` ayarlar ve `FOREGROUND_SERVICE` bildirir; yapışkan olmayan hizmet, istenen süre daha uzun olsa bile üç dakika içinde durur. Sürenin veya işletim sisteminin sona erdirmesi `SensorTimedOut` bildirir. Durdurma/atma sağlayıcıyı ve süreyi sona erdirir; sonlandırmadan sonra hiçbir şey kaydedilmez. Diğer hedefler kullanılamaz bildirir.

Başsız testler `FeedSteps`, `FeedActivity`, `FeedPressure` ve `FeedGeofence` ile veri besler ve doğruluk istekleri için `PreciseLocationAnswer` ayarlar. Fiziksel fitness, bölge uyandırması ve askıya alınmış arka plan davranışı hâlâ cihaz üzerinde kabul testi gerektirir.
