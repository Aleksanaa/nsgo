---
title: Mạng
description: Gửi yêu cầu, theo dõi trạng thái mạng, tìm dịch vụ cục bộ và tải xuống ở nền.
group: Tính năng nền tảng
order: 66
---

## Yêu cầu

`net/http` của Go chạy trên mọi target. Signal thuộc về goroutine của engine, nên hãy trả kết quả về bằng `cx.Post`:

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

`core.NewResource` làm việc đó giúp bạn: nó tải trên goroutine riêng, tải lại khi nguồn đổi, và hủy yêu cầu đã cũ:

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

- `items.Get()`, `items.Err()` và `items.Loading()` theo dõi việc tải.
- `items.Refetch()` thử lại; `items.Mutate` đặt giá trị ngay, cho cập nhật lạc quan.

`core.Suspense` hiện phần thay thế cho đến khi các resource bên trong tải xong:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Trạng thái mạng

`cx.Env().Network()` cho biết thiết bị có `Online` không và kết nối có `Expensive` không. `cx.OnNetworkChange` nghe thay đổi. Có mạng không có nghĩa là một server cụ thể sẽ trả lời.

## Tìm dịch vụ cục bộ

`cx.AdvertiseService` công bố dịch vụ trên mạng cục bộ, và `cx.BrowseServices` tìm chúng, bằng Bonjour, NSD của Android hoặc Avahi. `cx.Env().CanDiscoverServices()` cho biết có hoạt động không.

Trên nền tảng Apple, khai báo các loại dịch vụ và giải thích việc truy cập mạng cục bộ:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Tải xuống ở nền

`cx.Download` tiếp tục tải khi ứng dụng ở nền, trên iOS, macOS và Android. Hãy bắt đầu nó từ thao tác của người dùng; Android cũng cần `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` báo tiến độ; đăng ký lại khi khởi động để thấy các lượt truyền vẫn tiếp tục.
- `task.Pause()`, `Resume()` và `Cancel()` điều khiển nó.
- `CertificatePEM` ghim chứng chỉ của server, như NAS gia đình. Chứng chỉ tự ký cũng cần ngoại lệ App Transport Security trên nền tảng Apple:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Giữ dataSync trên Android

Ứng dụng có mã truyền tải riêng có thể ngăn Android dừng nó ở nền bằng `mobile.StartDataSync`. Bật `android.data_sync: true` trước.

```go
ds, err := mobile.StartDataSync(mobile.DataSyncOptions{
	Notification: mobile.DataSyncNotification{
		Title:         "Syncing files",
		Body:          "Preparing transfer...",
		Indeterminate: true,
	},
	OnTimeout: func() {
		flushTransferCheckpoints()
	},
})
if err != nil {
	// mobile.ErrDataSyncNotAllowed when started outside an eligible foreground state;
	// mobile.ErrDataSyncUnavailable when android.data_sync is not enabled.
	return err
}
defer ds.Stop()
ds.Update(mobile.DataSyncNotification{
	Title:   "Syncing files",
	Body:    "archive.zip",
	Current: sentBytes,
	Total:   totalBytes,
})
```

Mỗi lượt truyền có thể bắt đầu phiên riêng; chúng dùng chung một thông báo đến khi phiên cuối dừng. Ở nơi khác nó không làm gì.
