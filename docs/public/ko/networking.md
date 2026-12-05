---
title: 네트워킹
description: 요청을 보내고, 네트워크 상태를 따르고, 로컬 서비스를 찾고, 백그라운드에서 내려받습니다.
group: 플랫폼 기능
order: 66
---

## 요청

Go의 `net/http`는 모든 타깃에서 동작합니다. 시그널은 엔진 고루틴의 것이므로 결과는 `cx.Post`로 돌려줍니다.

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

`core.NewResource`가 이것을 대신해 줍니다. 자체 고루틴에서 불러오고, 소스가 바뀌면 다시 불러오며, 오래된 요청을 취소합니다.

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

- `items.Get()`, `items.Err()`, `items.Loading()`으로 로딩을 따릅니다.
- `items.Refetch()`는 다시 시도하고, `items.Mutate`는 낙관적 업데이트를 위해 바로 값을 설정합니다.

`core.Suspense`는 안의 리소스가 불러와질 때까지 대체 화면을 보여 줍니다.

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## 네트워크 상태

`cx.Env().Network()`는 기기가 `Online`인지, 연결이 `Expensive`(데이터 요금제)인지 알려 주고, `cx.OnNetworkChange`는 변화를 받습니다. 온라인이라고 특정 서버가 응답하는 것은 아닙니다.

## 로컬 서비스 찾기

`cx.AdvertiseService`는 로컬 네트워크에 서비스를 알리고, `cx.BrowseServices`는 찾습니다. Bonjour, Android의 NSD, Avahi를 씁니다. `cx.Env().CanDiscoverServices()`로 지원 여부를 압니다.

Apple 플랫폼에서는 서비스 종류를 선언하고 로컬 네트워크 사용 목적을 설명합니다.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## 백그라운드 다운로드

`cx.Download`는 iOS, macOS, Android에서 앱이 백그라운드에 있어도 다운로드를 계속합니다. 사용자 동작에서 시작하세요. Android에는 `android.background_downloads: true`도 필요합니다.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate`는 진행 상황을 보고합니다. 시작할 때 다시 등록하면 계속된 전송이 보입니다.
- `task.Pause()`, `Resume()`, `Cancel()`로 제어합니다.
- `CertificatePEM`은 가정용 NAS 같은 서버의 인증서를 고정합니다. 자체 서명 인증서에는 Apple 플랫폼에서 App Transport Security 예외도 필요합니다.

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android dataSync 유지

자체 전송 코드가 있는 앱은 `mobile.StartDataSync`로 Android가 백그라운드에서 멈추지 않게 할 수 있습니다. 먼저 `android.data_sync: true`를 켭니다.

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

전송마다 세션을 시작할 수 있고, 마지막 하나가 멈출 때까지 알림을 공유합니다. 다른 곳에서는 아무것도 하지 않습니다.
