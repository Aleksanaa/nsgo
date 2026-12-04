---
title: 网络
description: 跟踪网络状态，在主 goroutine 之外加载数据，发现局域网服务，以及后台下载。
group: 平台功能
order: 68
---

`cx.Env().Network()` 报告系统是否有可用的网络路由（`Online`），以及系统是否认为该路由按流量计费或费用较高（`Expensive`）。绑定会随网络状态变化。使用 `cx.OnNetworkChange(func(core.Network))` 可在作用域存活期间，让处理函数在引擎的 goroutine 上接收每次变化。系统的路由状态无法判断某个服务器是否会响应。无法报告连通性的目标默认视为在线，费用未知时 `Expensive` 为 false。

通过 `nsgotest.Environment` 或 `App.SetEnvironment` 设置 `core.Environment{Network: &core.Network{Online: false}}`，即可测试离线行为。

Go 自带的 `net/http` 在每个目标上都能发起请求，使用系统的 TLS 和代理设置。signal 属于引擎的 goroutine，因此其他 goroutine 得到的响应要通过 `cx.Post` 交给它。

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

`cx.Post` 在响应式图的 goroutine 上运行函数，因此可以在那里设置 signal。Android 的清单默认申请网络权限，图片下载会缓存在磁盘上。

从某个来源加载值时，`core.NewResource` 会替你完成这些：它的 fetcher 在自己的 goroutine 上运行，来源变化时重新加载：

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

`items.Get()`、`items.Err()` 和 `items.Loading()` 都是 signal，绑定会跟着它们更新。新的查询会通过 `ctx` 取消仍在进行的请求，迟到的响应不会覆盖较新的结果。`items.Refetch()` 用于重试，加载期间保留上一次的列表；`items.Mutate` 立即设置一个值，用于乐观更新。

`core.Suspense` 会在其内容读取的资源加载首个值时显示占位内容，页面无需自己维护加载状态：

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

等待期间内容保持挂载但处于隐藏状态，值一到就能立即显示。重新加载时会继续显示上一次的值。

## 发现局域网服务

在 macOS、iOS、Android、Windows 和 Linux 上，`cx.AdvertiseService` 发布监听端口和 TXT 属性。`cx.BrowseServices` 报告解析后的服务，包括主机名或 IP 地址、端口和 TXT 属性。服务离开时，回调收到设置了 `Removed` 的事件。通过 `cx.Env().CanDiscoverServices()` 检查平台支持。两个调用都会返回停止函数，作用域释放时自动停止。平台错误会通过引擎 goroutine 异步报告。Linux 使用 Avahi，守护进程不可用时会报告错误。

Apple 平台使用 Bonjour。请在 `nsgo.yaml` 中声明服务类型和访问局域网的用途。权限提示由系统显示，用户的选择也由系统保存；要在第一次连接之前询问并得知结果，请请求 [`core.PermissionLocalNetwork`](permissions.md#本地网络)。

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: 查找附近可同步的设备。
    NSBonjourServices:
      - _example._tcp
```

Android 使用 `NsdManager`。在 Android 12 及更早版本以及低于 T Extensions 7 的 Android 13 上，通过 Wi-Fi 发现服务需要 `CHANGE_WIFI_MULTICAST_STATE` 权限。独立应用已声明该权限。如果把 NSGo 嵌入 Android 宿主，请在宿主的清单中为这些设备声明该权限。在缺少原始 TXT 接口（API 37 或 T Extensions 22）的设备上，发布的 TXT 值必须是有效的 UTF-8。浏览仍会保留 TXT 值的原始字节。目标 API 为 37 或更高的 Android 宿主需要在 Android 17 或更高版本上声明并请求 `ACCESS_LOCAL_NETWORK` 权限。

可用 `nsgotest.LocalServices` 为无头测试提供浏览结果。

## 后台下载

在独立的 iOS、macOS 应用及 Android 上使用 `cx.Download` 和 `cx.OnDownloadUpdate`。嵌入式 Apple 视图尚无传输宿主。Android 应用需在 `nsgo.yaml` 中启用 `android.background_downloads: true`。应用可见时，通过用户操作启动下载。目标路径必须是绝对路径，且父目录已存在并可由应用写入。

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

下载使用 GET，可附加请求头。HTTPS 默认信任系统证书。填写 `CertificatePEM` 可以固定服务端的叶证书，并继续检查主机名和证书有效期。请传入最终 URL，以便直接取得成功响应。

在 Apple 平台上，公共主机名使用自签名证书时，需要在 `apple.info` 中为该主机配置 App Transport Security 例外。传输仍会验证证书固定值、主机名和有效期。连接本地 NAS 时，还应通过 `NSLocalNetworkUsageDescription` 说明用途，无限定主机名或 `.local` 主机使用 `NSAllowsLocalNetworking`。[Apple 的 ATS 配置](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Android 前台服务在界面退出前台后继续下载，并在获得通知权限时显示进度。进度以字节计，未知总长度时 `Total` 为 -1。下载成功后原子替换目标文件。`task.Pause()` 保留分片文件，服务器提供校验标识时 `task.Resume()` 使用 HTTP Range 续传，`task.Cancel()` 删除分片文件。

iOS 使用系统的后台 URLSession，在应用挂起时继续传输。应用启动时重新连接该会话，并在确认后台处理结束前发布文件。macOS 的传输在进程内运行。Apple 平台使用原生续传数据暂停和恢复下载，并将请求元数据保存在应用私有存储中，直到终态写入完成。不支持续传的服务器会从头开始传输。

启动应用后重新注册 `OnDownloadUpdate`，即可查看活动任务和保存的结果。处理完终态后调用 `p.Task.Forget()`。Android 停止下载服务时（例如前台传输超时），任务报告 `DownloadInterrupted`。在 Windows、Linux、tvOS、watchOS 和 Web 上，`Download` 返回 `ErrDownloadUnavailable`。

## Android dataSync 保活服务

自行运行 Go 传输引擎（如断点续传下载、分块上传或同步队列）的应用，可用 `mobile.StartDataSync` 在 Android 退到后台及 Activity 销毁期间保持 Go 进程存活。在 `nsgo.yaml` 中启用 `android.data_sync: true` 会声明 `DataSyncService`（`foregroundServiceType="dataSync"`）以及 `FOREGROUND_SERVICE`、`FOREGROUND_SERVICE_DATA_SYNC` 和 `POST_NOTIFICATIONS` 权限。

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

会话采用引用计数：多个并发传输各自调用 `mobile.StartDataSync`，共用同一个前台服务和进度通知，直到最后一个句柄调用 `Stop()` 才停止服务。`Total > 0` 显示确定进度，`Indeterminate: true`（或 `Total < 0`）显示不确定进度条，`Total == 0` 且 `Indeterminate: false` 仅显示文字。在 Android 15（API 35+）上，达到 `dataSync` 前台时长配额时会调用 `OnTimeout`，让应用在服务停止前刷盘保存断点。如需在息屏期间持有 `PARTIAL_WAKE_LOCK`，在 `android.permissions` 中加入 `WAKE_LOCK` 并设置 `WakeLock: true`。可用 `mobile.DataSyncSupported()` 检查是否已声明该服务；在非 Android 平台上 `mobile.StartDataSync` 返回安全的空操作句柄且错误为 `nil`。
