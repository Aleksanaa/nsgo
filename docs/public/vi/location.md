---
title: Vị trí và chuyển động
description: Đọc vị trí và chuyển động, đếm bước, theo dõi vùng và ghi chuyển động trong nền.
group: Tính năng nền tảng
order: 70
---

`cx.Locate` lấy một lần định vị, `cx.WatchLocation` truyền liên tục các lần định vị và `cx.WatchMotion` truyền liên tục các mẫu gia tốc kế, con quay hồi chuyển, từ kế và chuyển động thiết bị tổng hợp. Mỗi hàm trả về một `*core.SensorStream` mà `Stop` của nó hủy luồng, cũng như việc scope đã khởi động nó kết thúc; các hàm gọi lại chạy trên goroutine của engine. Các quyền là `core.PermissionLocation`, `PermissionBackgroundLocation` và `PermissionMotion` ([quyền](permissions.md)): bắt đầu một luồng không bao giờ hỏi quyền, và một luồng không có quyền của nó sẽ thất bại với `core.SensorNotAllowed`.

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

`Locate` chờ một lần định vị mới, mặc định 30 giây (`Timeout`); chỉ `MaxAge` mới cho phép nó nhận một lần định vị đã lưu trong bộ nhớ đệm, và lần định vị đó cho biết điều này bằng `Cached` và `Age`. `Approximate` cho biết một lần định vị mà người dùng chỉ cho phép ở mức xấp xỉ; Android làm mới lần định vị như vậy tối đa mười phút một lần, nên hãy cho `Locate` một `MaxAge` cho nó ở đó. Tọa độ theo WGS 84; một phép đo mà nhà cung cấp thiếu có `Valid` là false, và `Altitude` là độ cao ellipsoid trong khi `MSLAltitude` là độ cao trên mực nước biển trung bình. Chuyển động dùng các trục tự nhiên của thiết bị, gia tốc tính bằng m/s² (+9.81 trên trục z khi nằm ngửa), tốc độ quay tính bằng rad/s và từ trường tính bằng µT, mặc định mỗi 20 ms, giới hạn trong khoảng 10 ms–1 s. Khi tải cao, một luồng giữ mẫu mới nhất cho mỗi cảm biến và đếm các mẫu bị thay thế trong `Dropped`.

Các luồng tiếp tục khi ứng dụng không hoạt động và tạm dừng ở nền, đánh dấu mẫu đầu tiên sau đó bằng `Gap`; một `Locate` đang chờ giữ phần thời gian chờ còn lại của nó. `LocationOptions.Background` giữ một luồng vị trí tiếp tục ở nền dưới `PermissionBackgroundLocation`: ứng dụng Apple thêm chế độ nền `location`, và trên Android một dịch vụ tiền cảnh hiển thị thông báo với `NotificationTitle` và `NotificationBody` và giữ ứng dụng chạy sau khi activity của nó kết thúc. Không có gì khởi động lại một tiến trình mà hệ thống đã kết thúc.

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

iOS và watchOS cung cấp vị trí và chuyển động, macOS cung cấp vị trí, tvOS từng lần định vị một, và Android cung cấp cả hai qua các nhà cung cấp riêng của framework. Linux lấy các lần định vị và luồng từ GeoClue 2 trên system bus, mà agent của nó hỏi người dùng khi yêu cầu đầu tiên của ứng dụng bắt đầu; vì GeoClue không thể được hỏi mà không hiện lời nhắc, quyền được đọc là chưa hỏi cho đến khi ứng dụng đã hỏi trong lần chạy đó, và vị trí nền không khả dụng. Windows lấy chúng từ `Geolocator` của WinRT; quyền được đọc là bị từ chối khi vị trí bị tắt cho ứng dụng, là được cấp khi ứng dụng đã hỏi trong lần chạy đó và được cho phép, và nếu không thì là chưa hỏi, và vị trí nền cũng không khả dụng ở đó. Một trình duyệt bảo mật cung cấp các lần định vị địa lý và, trên thiết bị di động, các số đo gia tốc kế, con quay hồi chuyển và chuyển động tổng hợp. Gọi `cx.RequestPermission(core.PermissionMotion, done)` từ một trình xử lý nhấn trên Safari. Trình duyệt báo vị trí không khả dụng khi không có `navigator.geolocation`, chuyển động không khả dụng trên máy tính và cho các luồng từ kế.

## Thể dục, vùng địa lý và chuyển động có giới hạn

`cx.WatchSteps`, `cx.WatchActivity` và `cx.WatchPressure` trả về các luồng có scope. Hãy yêu cầu `core.PermissionActivityRecognition` trước khi dùng bước chân/hoạt động, và trước khi dùng áp suất trên Apple. Apple cung cấp cả ba qua Core Motion; Android cung cấp bộ đếm bước chân và áp suất, và báo cáo việc phân loại hoạt động là không khả dụng. Các số đếm thuộc về cửa sổ `Since` của mẫu; các cửa sổ được tiếp tục mang `Gap`. Áp suất tính bằng pascal, với độ cao tương đối tùy chọn tính bằng mét. Khoảng cách, số tầng và độ cao bị thiếu có `Valid` là false.

`cx.WatchGeofences` nhận `core.GeofenceOptions` với từ một đến hai mươi vòng tròn `GeofenceRegion` riêng biệt (tọa độ WGS 84 và bán kính tính bằng mét). Nó báo cáo `GeofenceInside`, `GeofenceOutside` hoặc `GeofenceUnknown` cho mỗi vùng. `Background` yêu cầu quyền truy cập/khai báo vị trí nền và ủy quyền Always của Apple; Android cũng cần một tiêu đề thông báo. Dừng hoặc hủy sẽ gỡ các đăng ký của nó; không có đăng ký nào tồn tại sau khi tiến trình chết.

`cx.RequestPreciseLocation("route", done)` yêu cầu tường minh ủy quyền vị trí chính xác và trả lời bằng một giá trị boolean, không bao giờ là một vị trí. Trong `apple.info`, khai báo `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. Android cần cả quyền coarse lẫn fine. Một câu trả lời false có thể vẫn để vị trí xấp xỉ được ủy quyền.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` yêu cầu một luồng trực tiếp hữu hạn. Nó cần `AccessMotion` và `AccessBackgroundMotion`. iOS có thể khiến hợp đồng thực thi của nó hết hạn sớm hơn. Ứng dụng Android đặt `android.background_motion: true` và khai báo `FOREGROUND_SERVICE`; dịch vụ không cố định (nonsticky) dừng trong vòng ba phút ngay cả khi thời lượng được yêu cầu dài hơn. Hết thời lượng hoặc hệ điều hành thu hồi sẽ báo `SensorTimedOut`. Dừng/hủy sẽ kết thúc nhà cung cấp và hợp đồng thực thi; không có gì được ghi lại sau khi kết thúc. Các target khác báo không khả dụng.

Kiểm thử headless cấp dữ liệu qua `FeedSteps`, `FeedActivity`, `FeedPressure` và `FeedGeofence`, và đặt `PreciseLocationAnswer` cho các yêu cầu độ chính xác. Hành vi thể dục thực tế, đánh thức theo vùng và chạy nền khi bị tạm ngưng vẫn cần được nghiệm thu trên thiết bị.
