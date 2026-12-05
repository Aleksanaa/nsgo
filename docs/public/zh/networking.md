---
title: 网络
description: 发起请求、跟踪网络状态、发现本地服务和后台下载。
group: 平台功能
order: 66
---

## 请求

Go 的 `net/http` 在每个目标上都能用。signal 属于引擎的 goroutine，所以用 `cx.Post` 把结果交回去：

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

`core.NewResource` 替你完成这些：它在自己的 goroutine 上加载，来源变化时重新加载，并取消过期的请求：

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

- `items.Get()`、`items.Err()` 和 `items.Loading()` 跟踪加载过程。
- `items.Refetch()` 重试；`items.Mutate` 立即设置值，用于乐观更新。

`core.Suspense` 在内部的资源加载完成前显示占位：

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## 网络状态

`cx.Env().Network()` 说明设备是否 `Online`、连接是否 `Expensive`（按流量计费）。`cx.OnNetworkChange` 接收变化。在线不代表某个服务器一定能访问。

## 发现本地服务

`cx.AdvertiseService` 在本地网络上发布服务，`cx.BrowseServices` 查找服务，底层分别是 Bonjour、Android 的 NSD 或 Avahi。`cx.Env().CanDiscoverServices()` 说明是否可用。

在 Apple 平台上，声明服务类型并说明本地网络的用途：

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## 后台下载

`cx.Download` 在应用处于后台时继续下载，支持 iOS、macOS 和 Android。请从用户操作开始下载；Android 还需要 `android.background_downloads: true`。

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` 报告进度；启动时再次注册，就能看到在后台继续的传输。
- `task.Pause()`、`Resume()` 和 `Cancel()` 控制下载。
- `CertificatePEM` 固定服务器的证书，比如家用 NAS 的。自签名证书在 Apple 平台上还需要 App Transport Security 例外：

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android dataSync 保活

有自己传输代码的应用，可以用 `mobile.StartDataSync` 防止 Android 在后台停止它。先启用 `android.data_sync: true`。

```go
ds, err := mobile.StartDataSync(mobile.DataSyncOptions{
	Notification: mobile.DataSyncNotification{
		Title:         "正在同步文件",
		Body:          "准备传输...",
		Indeterminate: true,
	},
	OnTimeout: func() {
		flushTransferCheckpoints()
	},
})
if err != nil {
	// 非前台状态启动时返回 mobile.ErrDataSyncNotAllowed；
	// 未启用 android.data_sync 时返回 mobile.ErrDataSyncUnavailable。
	return err
}
defer ds.Stop()
ds.Update(mobile.DataSyncNotification{
	Title:   "正在同步文件",
	Body:    "archive.zip",
	Current: sentBytes,
	Total:   totalBytes,
})
```

每个传输都可以启动自己的会话；它们共用一个通知，直到最后一个停止。其他平台上它什么也不做。
