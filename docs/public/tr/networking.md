---
title: Ağ
description: İstek yapın, ağ durumunu izleyin, yerel servisleri bulun ve arka planda indirin.
group: Platform özellikleri
order: 66
---

## İstekler

Go'nun `net/http`'si her hedefte çalışır. Sinyaller motorun goroutine'ine aittir, bu yüzden sonuçları `cx.Post` ile geri verin:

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

`core.NewResource` bunu sizin için yapar: kendi goroutine'inde yükler, kaynağı değişince yeniden yükler ve eskimiş bir isteği iptal eder:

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

- `items.Get()`, `items.Err()` ve `items.Loading()` yüklemeyi izler.
- `items.Refetch()` yeniden dener; `items.Mutate` iyimser güncellemeler için bir değeri hemen ayarlar.

`core.Suspense`, içindeki kaynaklar yüklenene kadar bir yedek gösterir:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Ağ durumu

`cx.Env().Network()`, cihazın `Online` olup olmadığını ve bağlantının `Expensive` olup olmadığını söyler. `cx.OnNetworkChange` değişiklikleri dinler. Çevrimiçi olmak belirli bir sunucunun yanıt vereceği anlamına gelmez.

## Yerel servisleri bulmak

`cx.AdvertiseService` yerel ağda bir servis yayınlar, `cx.BrowseServices` ise Bonjour, Android'in NSD'si veya Avahi ile onları bulur. `cx.Env().CanDiscoverServices()` çalışıp çalışmadığını söyler.

Apple platformlarında servis türlerini bildirin ve yerel ağ erişimini açıklayın:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Arka plan indirmeleri

`cx.Download`, iOS, macOS ve Android'de uygulama arka plandayken indirmeye devam eder. Onu bir kullanıcı eyleminden başlatın; Android ayrıca `android.background_downloads: true` gerektirir.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` ilerlemeyi bildirir; devam eden aktarımları görmek için açılışta yeniden kaydedin.
- `task.Pause()`, `Resume()` ve `Cancel()` onu denetler.
- `CertificatePEM`, ev NAS'ı gibi bir sunucunun sertifikasını sabitler. Kendinden imzalı bir sertifika Apple platformlarında ayrıca bir App Transport Security istisnası gerektirir:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Android'de dataSync ile canlı tutma

Kendi aktarım kodu olan bir uygulama, `mobile.StartDataSync` ile Android'in onu arka planda durdurmasını engelleyebilir. Önce `android.data_sync: true`'yu etkinleştirin.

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

Her aktarım kendi oturumunu başlatabilir; sonuncusu durana kadar tek bir bildirimi paylaşırlar. Başka yerlerde hiçbir şey yapmaz.
