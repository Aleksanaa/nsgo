---
title: Mạng
description: Theo dõi trạng thái mạng, tải dữ liệu ngoài goroutine chính, khám phá dịch vụ cục bộ và tải xuống trong nền.
group: Tính năng nền tảng
order: 68
---

`cx.Env().Network()` báo cáo hệ thống có một tuyến dùng được hay không (`Online`) và hệ thống có coi tuyến đó là tính phí theo dung lượng hoặc đắt đỏ hay không (`Expensive`). Các binding theo dõi nó như bất kỳ giá trị môi trường nào khác. `cx.OnNetworkChange(func(core.Network))` gọi trình xử lý trên goroutine của engine cho mỗi thay đổi trong khi scope của nó còn tồn tại. Tuyến của hệ thống không nói gì về việc một máy chủ cụ thể có phản hồi hay không. Một target không báo cáo được kết nối mặc định là online, và chi phí không xác định mặc định là false.

Đặt `core.Environment{Network: &core.Network{Online: false}}` qua `nsgotest.Environment` hoặc `App.SetEnvironment` để kiểm thử hành vi ngoại tuyến.

`net/http` của chính Go thực hiện yêu cầu trên mọi target, với các thiết lập TLS và proxy của hệ thống. Signal thuộc về goroutine của engine, vì vậy một phản hồi từ goroutine khác đến được chúng thông qua `cx.Post`.

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`cx.Post` chạy hàm của nó trên goroutine của đồ thị, nơi signal có thể được đặt. Trên Android, manifest yêu cầu quyền internet, và các bản tải xuống hình ảnh tự lưu vào bộ nhớ đệm trên đĩa.

`core.NewResource` làm điều tương tự cho một giá trị được tải từ một nguồn. Hàm tải của nó chạy trên một goroutine riêng và tải lại khi nguồn thay đổi:

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

`items.Get()`, `items.Err()` và `items.Loading()` là các signal mà binding theo dõi. Một truy vấn mới sẽ hủy yêu cầu vẫn đang chạy thông qua `ctx`, nên một câu trả lời đến muộn không bao giờ thay thế một câu trả lời mới hơn. `items.Refetch()` thử lại, giữ danh sách cuối cùng trong khi tải, và `items.Mutate` đặt ngay một giá trị cho một cập nhật lạc quan.

`core.Suspense` hiển thị nội dung thay thế trong khi các resource mà nội dung của nó đọc đang tải giá trị đầu tiên, nhờ đó một màn hình không cần cờ đang tải riêng:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

Nội dung vẫn được gắn kết nhưng bị ẩn trong khi chờ, nên nó hiển thị ngay khi các giá trị đến. Một lần tải lại giữ nó hiển thị với giá trị cuối cùng.

## Khám phá dịch vụ cục bộ

Trên macOS, iOS, Android, Windows và Linux, `cx.AdvertiseService` công bố một cổng đang lắng nghe và các thuộc tính TXT. `cx.BrowseServices` báo cáo các dịch vụ đã phân giải cùng host, cổng và thuộc tính TXT của chúng. `Host` có thể là tên máy DNS hoặc địa chỉ IP. Khi một dịch vụ rời đi, hàm gọi lại nhận lại nó với `Removed` được đặt. Kiểm tra `cx.Env().CanDiscoverServices()` để biết nền tảng có hỗ trợ không. Cả hai lời gọi đều trả về một hàm dừng và kết thúc khi scope của chúng bị hủy. Lỗi nền tảng được báo cáo bất đồng bộ trên goroutine của engine. Linux dùng Avahi và báo lỗi nếu daemon không khả dụng.

Với Bonjour trên các nền tảng Apple, hãy khai báo các kiểu dịch vụ và giải thích việc truy cập mạng cục bộ trong `nsgo.yaml`. Hệ thống quản lý lời nhắc cấp quyền và ghi nhớ lựa chọn của người dùng.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android dùng `NsdManager`. Android 12 trở về trước và Android 13 trước T Extensions 7 cần `CHANGE_WIFI_MULTICAST_STATE` để khám phá qua Wi-Fi. Các bản dựng độc lập khai báo quyền đó. Nếu bạn nhúng NSGo vào một host Android, hãy thêm nó vào manifest của host cho các thiết bị đó. Các giá trị TXT được công bố phải là UTF-8 hợp lệ trên các thiết bị không có API TXT thô của Android (API 37 hoặc T Extensions 22). Việc duyệt giữ nguyên các giá trị TXT thô. Nếu một host Android nhắm tới API 37 trở lên, nó phải khai báo và yêu cầu `ACCESS_LOCAL_NETWORK` trên Android 17 trở lên.

Dùng `nsgotest.LocalServices` để cung cấp kết quả duyệt trong một bài kiểm thử headless.

## Tải xuống nền

Dùng `cx.Download` và `cx.OnDownloadUpdate` trong các ứng dụng iOS và macOS độc lập, và trên Android. Các view Apple được nhúng không có host truyền tải. Ứng dụng Android bật `android.background_downloads: true` trong `nsgo.yaml`. Bắt đầu một lần tải xuống từ một hành động của người dùng trong khi ứng dụng đang hiển thị. Dùng một đích tuyệt đối có thư mục cha đã tồn tại mà ứng dụng có thể ghi.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Việc truyền tải dùng GET và chấp nhận các header yêu cầu tùy chọn. Nó dùng kho tin cậy HTTPS thông thường trừ khi `CertificatePEM` ghim chứng chỉ lá của máy chủ. Việc ghim cũng yêu cầu tên máy khớp và chứng chỉ hợp lệ. Hãy dùng URL cuối cùng vì dịch vụ yêu cầu một phản hồi thành công từ URL đó.

Trên Apple, một chứng chỉ tự ký tại một tên máy công khai cần một ngoại lệ App Transport Security cho host đó trong `apple.info`. Việc truyền tải vẫn kiểm tra chính xác chứng chỉ được ghim, tên máy và tính hợp lệ. Một kết nối NAS cục bộ cũng cần một `NSLocalNetworkUsageDescription` giải thích việc truy cập, và các host không đủ điều kiện hoặc `.local` dùng `NSAllowsLocalNetworking`. [Các thiết lập ATS của Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Dịch vụ tiền cảnh (foreground service) của Android tiếp tục chạy sau khi activity rời khỏi màn hình. Nó đăng một thông báo tiến độ, tùy thuộc vào quyền thông báo của Android. Tiến độ dùng số byte và đặt `Total` thành -1 cho đến khi biết. Khi thành công, đích được thay thế một cách nguyên tử. `task.Pause()` giữ tệp tải dở, `task.Resume()` dùng một HTTP range khi máy chủ cung cấp validator, và `task.Cancel()` xóa tệp tải dở.

iOS dùng một URLSession nền của hệ thống, tiếp tục truyền tải trong khi ứng dụng bị tạm ngưng. Ứng dụng kết nối lại phiên của mình khi khởi chạy và công bố tệp trước khi xác nhận hoàn tất nền. Trên macOS, việc truyền tải chạy trong tiến trình. Các nền tảng Apple dùng dữ liệu tiếp tục gốc cho các bản tải xuống bị tạm dừng và giữ siêu dữ liệu yêu cầu trong bộ lưu trữ riêng của ứng dụng cho đến khi một kết quả cuối cùng được lưu. Một máy chủ không thể tiếp tục sẽ khiến việc truyền tải bắt đầu lại.

Đăng ký lại `OnDownloadUpdate` khi ứng dụng khởi động để thấy các tác vụ đang hoạt động và các kết quả đã lưu. Dùng `p.Task.Forget()` sau khi xử lý một kết quả cuối cùng. Android có thể dừng dịch vụ, chẳng hạn khi thời gian truyền tải tiền cảnh hết hạn. Khi đó ứng dụng nhận `DownloadInterrupted`. Trên Windows, Linux, tvOS, watchOS và web, `Download` trả về `ErrDownloadUnavailable`.
