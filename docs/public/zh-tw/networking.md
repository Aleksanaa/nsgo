---
title: 網路
description: 發起請求、跟蹤網路狀態、發現本地服務和後臺下載。
group: 平台功能
order: 66
---

## 請求

Go 的 `net/http` 在每個目標上都能用。訊號 屬於引擎的 goroutine，所以用 `cx.Post` 把結果交回去：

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

`core.NewResource` 替你完成這些：它在自己的 goroutine 上載入，來源變化時重新載入，並取消過期的請求：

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

- `items.Get()`、`items.Err()` 和 `items.Loading()` 跟蹤載入過程。
- `items.Refetch()` 重試；`items.Mutate` 立即設定值，用於樂觀更新。

`core.Suspense` 在內部的資源載入完成前顯示佔位：

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## 網路狀態

`cx.Env().Network()` 說明裝置是否 `Online`、連線是否 `Expensive`（按流量計費）。`cx.OnNetworkChange` 接收變化。線上不代表某個伺服器一定能訪問。

## 發現本地服務

`cx.AdvertiseService` 在本地網路上發佈服務，`cx.BrowseServices` 查詢服務，底層分別是 Bonjour、Android 的 NSD 或 Avahi。`cx.Env().CanDiscoverServices()` 說明是否可用。

在 Apple 平台上，宣告服務型別並說明本地網路的用途：

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## 後臺下載

`cx.Download` 在應用程式處於後臺時繼續下載，支援 iOS、macOS 和 Android。請從使用者操作開始下載；Android 還需要 `android.background_downloads: true`。

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` 報告進度；啟動時再次註冊，就能看到在後臺繼續的傳輸。
- `task.Pause()`、`Resume()` 和 `Cancel()` 控制下載。
- `CertificatePEM` 固定伺服器的證書，比如家用 NAS 的。自簽署證書在 Apple 平台上還需要 App Transport Security 例外：

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android dataSync 保活

有自己傳輸程式碼的應用程式，可以用 `mobile.StartDataSync` 防止 Android 在後臺停止它。先啟用 `android.data_sync: true`。

```go
ds, err := mobile.StartDataSync(mobile.DataSyncOptions{
	Notification: mobile.DataSyncNotification{
		Title:         "正在同步檔案",
		Body:          "準備傳輸...",
		Indeterminate: true,
	},
	OnTimeout: func() {
		flushTransferCheckpoints()
	},
})
if err != nil {
	// 非前臺狀態啟動時返回 mobile.ErrDataSyncNotAllowed；
	// 未啟用 android.data_sync 時返回 mobile.ErrDataSyncUnavailable。
	return err
}
defer ds.Stop()
ds.Update(mobile.DataSyncNotification{
	Title:   "正在同步檔案",
	Body:    "archive.zip",
	Current: sentBytes,
	Total:   totalBytes,
})
```

每個傳輸都可以啟動自己的會話；它們共用一個通知，直到最後一個停止。其他平台上它什麼也不做。
