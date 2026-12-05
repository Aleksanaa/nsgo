---
title: Jaringan
description: Buat permintaan, ikuti status jaringan, temukan layanan lokal, dan unduh di latar belakang.
group: Fitur platform
order: 66
---

## Permintaan

`net/http` milik Go berfungsi di setiap target. Sinyal milik goroutine mesin, jadi kembalikan hasil dengan `cx.Post`:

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

`core.NewResource` melakukannya untuk Anda: ia memuat di goroutine sendiri, memuat ulang saat sumbernya berubah, dan membatalkan permintaan yang usang:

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

- `items.Get()`, `items.Err()`, dan `items.Loading()` mengikuti pemuatan.
- `items.Refetch()` mencoba lagi; `items.Mutate` langsung mengatur nilai, untuk pembaruan optimistis.

`core.Suspense` menampilkan pengganti sampai resource di dalamnya selesai dimuat:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Status jaringan

`cx.Env().Network()` memberi tahu apakah perangkat `Online` dan apakah koneksi `Expensive`. `cx.OnNetworkChange` mendengar perubahan. Online tidak berarti server tertentu akan menjawab.

## Menemukan layanan lokal

`cx.AdvertiseService` menerbitkan layanan di jaringan lokal, dan `cx.BrowseServices` menemukannya, dengan Bonjour, NSD Android, atau Avahi. `cx.Env().CanDiscoverServices()` memberi tahu apakah berfungsi.

Di platform Apple, deklarasikan jenis layanan dan jelaskan akses jaringan lokal:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Unduhan latar belakang

`cx.Download` terus mengunduh saat aplikasi di latar belakang, di iOS, macOS, dan Android. Mulailah dari aksi pengguna; Android juga butuh `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` melaporkan kemajuan; daftarkan lagi saat peluncuran untuk melihat transfer yang berlanjut.
- `task.Pause()`, `Resume()`, dan `Cancel()` mengendalikannya.
- `CertificatePEM` mematok sertifikat server, seperti NAS rumah. Sertifikat self-signed juga butuh pengecualian App Transport Security di platform Apple:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Keep-alive dataSync di Android

Aplikasi dengan kode transfer sendiri bisa mencegah Android menghentikannya di latar belakang dengan `mobile.StartDataSync`. Aktifkan `android.data_sync: true` lebih dulu.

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

Setiap transfer bisa memulai sesinya sendiri; semuanya berbagi satu notifikasi sampai yang terakhir berhenti. Di tempat lain ia tidak melakukan apa-apa.
