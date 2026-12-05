---
title: Vị trí và chuyển động
description: Đọc vị trí và chuyển động, đếm bước, theo dõi vùng và ghi chuyển động ở nền.
group: Tính năng nền tảng
order: 68
---

## Vị trí

Xin quyền, rồi lấy vị trí:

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

- `cx.Locate` lấy một vị trí, chờ tối đa 30 giây; `MaxAge` chấp nhận vị trí gần đây đã lưu đệm.
- `cx.WatchLocation` gửi luồng vị trí. `Stop` kết thúc nó, scope kết thúc cũng vậy.
- `Approximate` đánh dấu vị trí mà người dùng chỉ cho phép ở mức gần đúng.

Khai báo quyền trong `nsgo.yaml`:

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

Luồng tạm dừng khi ở nền. `LocationOptions.Background` giữ một luồng chạy, với quyền vị trí nền; Android hiện thông báo trong lúc chạy.

Vị trí hoạt động trên nền tảng Apple, Android, Windows, Linux (GeoClue) và trang web bảo mật.

## Chuyển động

`cx.WatchMotion` gửi luồng gia tốc kế, con quay hồi chuyển, từ kế và chuyển động tổng hợp, mặc định mỗi 20 ms. Nó cần `core.PermissionMotion`. Trình duyệt chỉ cho chuyển động trên điện thoại; trên Safari, hãy xin từ một lần nhấn.

## Thể chất, vùng và chuyển động có giới hạn

- `cx.WatchSteps`, `cx.WatchActivity` và `cx.WatchPressure` gửi luồng bước chân, hoạt động và áp suất không khí. Xin `core.PermissionActivityRecognition` trước.
- `cx.WatchGeofences` báo việc vào và ra tối đa hai mươi vùng hình tròn.
- `cx.RequestPreciseLocation` xin nâng quyền gần đúng lên chính xác.
- `cx.WatchBackgroundMotion` ghi chuyển động trong thời gian giới hạn ở nền, trên iOS và Android.

Kiểm thử cung cấp số đo bằng `FeedSteps`, `FeedActivity`, `FeedPressure` và `FeedGeofence`.
