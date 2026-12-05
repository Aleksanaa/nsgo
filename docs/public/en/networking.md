---
title: Networking
description: Make requests, follow the network's state, discover local services and download in the background.
group: Platform features
order: 66
---

## Requests

Go's `net/http` works on every target. Signals belong to the engine's goroutine, so hand results back with `cx.Post`:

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

`core.NewResource` does this for you: it loads on its own goroutine, reloads when its source changes, and cancels a stale request:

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

- `items.Get()`, `items.Err()` and `items.Loading()` follow the load.
- `items.Refetch()` retries; `items.Mutate` sets a value at once, for optimistic updates.

`core.Suspense` shows a fallback until the resources inside have loaded:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Network state

`cx.Env().Network()` says whether the device is `Online` and whether the connection is `Expensive`. `cx.OnNetworkChange` hears changes. Being online does not mean a given server answers.

## Discovering local services

`cx.AdvertiseService` publishes a service on the local network, and `cx.BrowseServices` finds them, with Bonjour, Android's NSD or Avahi. `cx.Env().CanDiscoverServices()` says whether it works.

On Apple platforms, declare the service types and explain local network access:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Background downloads

`cx.Download` keeps downloading while the app is in the background, on iOS, macOS and Android. Start it from a user action; Android also needs `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` reports progress; register it again at launch to see transfers that continued.
- `task.Pause()`, `Resume()` and `Cancel()` control it.
- `CertificatePEM` pins a server's certificate, such as a home NAS's. A self-signed certificate also needs an App Transport Security exception on Apple platforms:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android dataSync keep-alive

An app with its own transfer code can keep Android from stopping it in the background with `mobile.StartDataSync`. Enable `android.data_sync: true` first.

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

Each transfer can start its own session; they share one notification until the last one stops. Elsewhere it does nothing.
