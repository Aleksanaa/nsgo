---
title: ネットワーク
description: リクエストを送り、ネットワークの状態を追い、ローカルのサービスを見つけ、バックグラウンドでダウンロードする。
group: プラットフォーム機能
order: 66
---

## リクエスト

Go の `net/http` はすべてのターゲットで動きます。シグナルはエンジンのゴルーチンのものなので、結果は `cx.Post` で戻します。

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

`core.NewResource` はこれを代わりに行います。自分のゴルーチンで読み込み、ソースが変わると読み込み直し、古いリクエストを取り消します。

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

- `items.Get()`、`items.Err()`、`items.Loading()` で読み込みを追います。
- `items.Refetch()` で再試行し、`items.Mutate` で楽観的更新のためにすぐ値を設定します。

`core.Suspense` は中のリソースが読み込まれるまで代わりの表示を出します。

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## ネットワークの状態

`cx.Env().Network()` は端末が `Online` か、接続が `Expensive`（従量制）かを返し、`cx.OnNetworkChange` は変化を受け取ります。オンラインでも、特定のサーバーが応答するとは限りません。

## ローカルのサービスを見つける

`cx.AdvertiseService` はローカルネットワークにサービスを公開し、`cx.BrowseServices` は見つけます。Bonjour、Android の NSD、Avahi を使います。`cx.Env().CanDiscoverServices()` で対応状況がわかります。

Apple プラットフォームでは、サービスの種類を宣言し、ローカルネットワークの用途を説明します。

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## バックグラウンドダウンロード

`cx.Download` は iOS、macOS、Android で、アプリがバックグラウンドにあってもダウンロードを続けます。ユーザーの操作から始めてください。Android では `android.background_downloads: true` も必要です。

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` は進み具合を報告します。起動時に登録し直すと、続いていた転送が見えます。
- `task.Pause()`、`Resume()`、`Cancel()` で操作します。
- `CertificatePEM` は家庭用 NAS などサーバーの証明書を固定します。自己署名の証明書には、Apple プラットフォームで App Transport Security の例外も必要です。

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android の dataSync による維持

独自の転送処理を持つアプリは、`mobile.StartDataSync` で Android がバックグラウンドで止めないようにできます。先に `android.data_sync: true` を有効にします。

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

転送ごとにセッションを開始でき、最後の 1 つが止まるまで通知を共有します。ほかでは何もしません。
