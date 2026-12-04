---
title: Lokasi dan gerak
description: Baca lokasi dan gerak, hitung langkah, pantau wilayah, dan rekam gerak di latar belakang.
group: Fitur platform
order: 70
---

`cx.Locate` mendapatkan satu titik lokasi (*fix*), `cx.WatchLocation` mengalirkan titik lokasi, dan `cx.WatchMotion` mengalirkan sampel akselerometer, giroskop, magnetometer, serta gerakan perangkat gabungan. Masing-masing mengembalikan `*core.SensorStream` yang `Stop`-nya membatalkannya, sebagaimana berakhirnya cakupan yang memulainya; callback berjalan di goroutine engine. Izinnya adalah `core.PermissionLocation`, `PermissionBackgroundLocation`, dan `PermissionMotion` ([izin](permissions.md)): memulai stream tidak pernah meminta izin, dan stream tanpa izinnya gagal dengan `core.SensorNotAllowed`.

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

`Locate` menunggu titik lokasi baru, 30 detik secara default (`Timeout`); hanya `MaxAge` yang memungkinkannya mengambil titik lokasi yang di-cache, yang menyatakannya dengan `Cached` dan `Age`. `Approximate` menandai titik lokasi yang hanya diizinkan pengguna secara perkiraan; Android menyegarkan titik lokasi seperti itu paling sering setiap sepuluh menit, jadi berikan `MaxAge` kepada `Locate` untuknya di sana. Koordinat menggunakan WGS 84; pengukuran yang tidak dimiliki penyedia memiliki `Valid` false, dan `Altitude` bersifat elipsoidal sedangkan `MSLAltitude` diukur di atas permukaan laut rata-rata. Gerakan menggunakan sumbu alami perangkat, akselerasi dalam m/s² (+9.81 pada z saat berbaring menghadap ke atas), rotasi dalam rad/s, dan medan magnet dalam µT, setiap 20 ms secara default, dibatasi pada 10 ms–1 s. Di bawah beban, stream menyimpan sampel terbaru per sensor dan menghitung sampel yang digantikannya di `Dropped`.

Stream terus berjalan selama aplikasi tidak aktif dan dijeda di latar belakang, dengan menandai sampel pertama setelahnya dengan `Gap`; `Locate` yang tertunda mempertahankan sisa batas waktunya. `LocationOptions.Background` menjaga stream lokasi tetap berjalan di latar belakang di bawah `PermissionBackgroundLocation`: aplikasi Apple menambahkan mode latar belakang `location`, dan di Android layanan foreground menampilkan notifikasi dengan `NotificationTitle` dan `NotificationBody` serta menjaga aplikasi tetap berjalan setelah activity-nya berakhir. Tidak ada yang memulai proses yang telah diakhiri oleh sistem.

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

iOS dan watchOS memberikan lokasi dan gerakan, macOS memberikan lokasi, tvOS satu titik lokasi pada satu waktu, dan Android keduanya melalui penyedia milik framework sendiri. Linux mendapatkan titik lokasi dan stream dari GeoClue 2 di bus sistem, yang agennya bertanya kepada pengguna saat permintaan pertama aplikasi dimulai; karena GeoClue tidak dapat ditanya tanpa memunculkan prompt, izin terbaca sebagai belum ditanyakan hingga aplikasi bertanya dalam proses berjalan tersebut, dan lokasi latar belakang tidak tersedia. Windows mendapatkannya dari `Geolocator` milik WinRT; izin terbaca sebagai ditolak selama lokasi dimatikan untuk aplikasi, sebagai diberikan setelah aplikasi bertanya dalam proses berjalan tersebut dan diizinkan, dan selain itu sebagai belum ditanyakan, dan lokasi latar belakang juga tidak tersedia di sana. Peramban yang aman menyediakan titik lokasi geolokasi dan, di perangkat seluler, pembacaan akselerometer, giroskop, dan gerakan gabungan. Panggil `cx.RequestPermission(core.PermissionMotion, done)` dari handler tekan di Safari. Peramban melaporkan lokasi tidak tersedia tanpa `navigator.geolocation`, dan gerakan tidak tersedia di desktop serta untuk stream magnetometer.

## Kebugaran, wilayah, dan gerakan terbatas

`cx.WatchSteps`, `cx.WatchActivity`, dan `cx.WatchPressure` mengembalikan stream yang tercakup. Mintalah `core.PermissionActivityRecognition` sebelum langkah/aktivitas, dan sebelum tekanan udara di Apple. Apple menyediakan ketiganya melalui Core Motion; Android menyediakan penghitung langkah dan tekanan udara, serta melaporkan klasifikasi aktivitas tidak tersedia. Hitungan merupakan milik jendela `Since` pada sampel; jendela yang dilanjutkan membawa `Gap`. Tekanan udara dalam pascal, dengan ketinggian relatif opsional dalam meter. Jarak, jumlah lantai, dan ketinggian yang tidak ada memiliki `Valid` false.

`cx.WatchGeofences` menerima `core.GeofenceOptions` dengan satu hingga dua puluh lingkaran `GeofenceRegion` yang berbeda (koordinat WGS 84 dan radius dalam meter). Fungsi ini melaporkan `GeofenceInside`, `GeofenceOutside`, atau `GeofenceUnknown` per wilayah. `Background` memerlukan akses/deklarasi lokasi latar belakang dan otorisasi Always dari Apple; Android juga memerlukan judul notifikasi. Stop atau pembuangan menghapus pendaftarannya; tidak ada langganan yang bertahan setelah proses mati.

`cx.RequestPreciseLocation("route", done)` secara eksplisit meminta otorisasi presisi dan menjawab dengan boolean, tidak pernah dengan posisi. Di `apple.info`, deklarasikan `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. Android memerlukan izin kasar (*coarse*) dan halus (*fine*). Jawaban false masih dapat membiarkan lokasi perkiraan tetap diizinkan.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` meminta stream langsung yang terbatas waktunya. Fungsi ini memerlukan `AccessMotion` dan `AccessBackgroundMotion`. iOS dapat mengakhiri sewa eksekusinya lebih cepat. Aplikasi Android mengatur `android.background_motion: true` dan mendeklarasikan `FOREGROUND_SERVICE`; layanan non-sticky berhenti dalam tiga menit meskipun durasi yang diminta lebih lama. Berakhirnya durasi atau kedaluwarsa oleh OS melaporkan `SensorTimedOut`. Stop/pembuangan mengakhiri penyedia dan sewanya; tidak ada yang direkam setelah penghentian. Target lain melaporkan tidak tersedia.

Pengujian headless memasok `FeedSteps`, `FeedActivity`, `FeedPressure`, dan `FeedGeofence`, serta mengatur `PreciseLocationAnswer` untuk permintaan akurasi. Perilaku kebugaran fisik, pemicu bangun oleh wilayah (*region wake-up*), dan latar belakang yang ditangguhkan masih memerlukan uji penerimaan di perangkat.
