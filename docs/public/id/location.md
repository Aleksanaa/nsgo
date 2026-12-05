---
title: Lokasi dan gerakan
description: Baca lokasi dan gerakan, hitung langkah, pantau wilayah, dan rekam gerakan di latar belakang.
group: Fitur platform
order: 68
---

## Lokasi

Minta izin, lalu dapatkan posisi:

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

- `cx.Locate` mendapatkan satu posisi, menunggu hingga 30 detik; `MaxAge` menerima posisi cache yang baru.
- `cx.WatchLocation` men-stream posisi. `Stop` mengakhirinya, begitu juga saat scope-nya berakhir.
- `Approximate` menandai posisi yang hanya diizinkan pengguna secara perkiraan.

Deklarasikan izin di `nsgo.yaml`:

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

Stream berhenti sejenak di latar belakang. `LocationOptions.Background` menjaga satu tetap berjalan, dengan izin lokasi latar belakang; Android menampilkan notifikasi selama berjalan.

Lokasi berfungsi di platform Apple, Android, Windows, Linux (GeoClue), dan halaman web aman.

## Gerakan

`cx.WatchMotion` men-stream akselerometer, giroskop, magnetometer, dan gerakan gabungan, secara bawaan setiap 20 ms. Ia butuh `core.PermissionMotion`. Browser hanya memberi gerakan di ponsel; di Safari, minta dari sebuah tekanan.

## Kebugaran, wilayah, dan gerakan terbatas

- `cx.WatchSteps`, `cx.WatchActivity`, dan `cx.WatchPressure` men-stream langkah, aktivitas, dan tekanan udara. Minta `core.PermissionActivityRecognition` lebih dulu.
- `cx.WatchGeofences` melaporkan masuk dan keluar hingga dua puluh wilayah melingkar.
- `cx.RequestPreciseLocation` meminta peningkatan izin perkiraan menjadi tepat.
- `cx.WatchBackgroundMotion` merekam gerakan untuk waktu terbatas di latar belakang, di iOS dan Android.

Tes memasok bacaan dengan `FeedSteps`, `FeedActivity`, `FeedPressure`, dan `FeedGeofence`.
