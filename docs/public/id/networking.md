---
title: Jaringan
description: Ikuti status jaringan, muat data di luar goroutine utama, temukan layanan lokal, dan unduh di latar belakang.
group: Fitur platform
order: 68
---

`cx.Env().Network()` melaporkan apakah sistem memiliki rute yang dapat digunakan (`Online`) dan apakah sistem menganggap rute itu berkuota atau mahal (`Expensive`). Binding mengikutinya seperti nilai lingkungan lainnya. `cx.OnNetworkChange(func(core.Network))` memanggil handler di goroutine engine untuk setiap perubahan selama cakupannya hidup. Rute sistem tidak menyatakan apa pun tentang apakah server tertentu menjawab. Target yang tidak dapat melaporkan konektivitas dianggap online secara default, dan biaya yang tidak diketahui dianggap false secara default.

Atur `core.Environment{Network: &core.Network{Online: false}}` melalui `nsgotest.Environment` atau `App.SetEnvironment` untuk menguji perilaku offline.

`net/http` milik Go sendiri membuat permintaan di setiap target, dengan pengaturan TLS dan proxy sistem. Signal adalah milik goroutine engine, sehingga respons dari goroutine lain mencapainya melalui `cx.Post`.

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

`cx.Post` menjalankan fungsinya di goroutine graf, tempat signal boleh diatur. Di Android, manifes meminta izin internet, dan unduhan gambar di-cache sendiri di disk.

`core.NewResource` melakukan hal yang sama untuk nilai yang dimuat dari sebuah sumber. Fetcher-nya berjalan di goroutine-nya sendiri dan memuat ulang saat sumber berubah:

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

`items.Get()`, `items.Err()`, dan `items.Loading()` adalah signal yang diikuti oleh binding. Kueri baru membatalkan permintaan yang masih berjalan melalui `ctx`, sehingga jawaban yang terlambat tidak pernah menggantikan jawaban yang lebih baru. `items.Refetch()` mencoba lagi, dengan mempertahankan daftar terakhir selama memuat, dan `items.Mutate` langsung mengatur nilai untuk pembaruan optimistis.

`core.Suspense` menampilkan cadangan (*fallback*) selama resource yang dibaca kontennya memuat nilai pertamanya, sehingga layar tidak memerlukan penanda pemuatan sendiri:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

Konten tetap terpasang tetapi tersembunyi selama menunggu, sehingga langsung tampil saat nilai tiba. Refetch tetap menampilkannya dengan nilai terakhir.

## Menemukan layanan lokal

Di macOS, iOS, Android, Windows, dan Linux, `cx.AdvertiseService` memublikasikan port yang sedang mendengarkan dan atribut TXT. `cx.BrowseServices` melaporkan layanan yang telah di-resolve beserta host, port, dan atribut TXT-nya. `Host` dapat berupa nama host DNS atau alamat IP. Saat sebuah layanan pergi, callback menerimanya lagi dengan `Removed` diatur. Periksa `cx.Env().CanDiscoverServices()` untuk dukungan platform. Kedua panggilan mengembalikan fungsi penghenti dan berakhir saat cakupannya dibuang. Galat platform dilaporkan secara asinkron di goroutine engine. Linux menggunakan Avahi dan melaporkan galat jika daemon tidak tersedia.

Untuk Bonjour di platform Apple, deklarasikan tipe layanan dan jelaskan akses jaringan lokal di `nsgo.yaml`. Sistem mengelola permintaan izin dan mengingat pilihan pengguna.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android menggunakan `NsdManager`. Android 12 dan sebelumnya serta Android 13 sebelum T Extensions 7 memerlukan `CHANGE_WIFI_MULTICAST_STATE` untuk penemuan Wi-Fi. Build mandiri mendeklarasikan izin tersebut. Jika Anda menyematkan NSGo di host Android, tambahkan izin itu ke manifes host untuk perangkat-perangkat tersebut. Nilai TXT yang diiklankan harus berupa UTF-8 yang valid di perangkat tanpa API TXT mentah Android (API 37 atau T Extensions 22). Penjelajahan mempertahankan nilai TXT mentah. Jika host Android menargetkan API 37 atau lebih tinggi, host tersebut harus mendeklarasikan dan meminta `ACCESS_LOCAL_NETWORK` di Android 17 atau lebih baru.

Gunakan `nsgotest.LocalServices` untuk menyediakan hasil penjelajahan dalam pengujian headless.

## Unduhan latar belakang

Gunakan `cx.Download` dan `cx.OnDownloadUpdate` di aplikasi iOS dan macOS mandiri, serta di Android. Tampilan Apple yang disematkan tidak memiliki host transfer. Aplikasi Android mengaktifkan `android.background_downloads: true` di `nsgo.yaml`. Mulai unduhan dari aksi pengguna selama aplikasi terlihat. Gunakan tujuan absolut dengan direktori induk yang sudah ada dan dapat ditulis oleh aplikasi.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Transfer menggunakan GET dan menerima header permintaan opsional. Transfer menggunakan trust store HTTPS normal kecuali `CertificatePEM` menyematkan (*pin*) sertifikat leaf server. Pin tersebut juga memerlukan nama host yang cocok dan sertifikat yang valid. Gunakan URL akhir karena layanan memerlukan respons sukses dari URL tersebut.

Di Apple, sertifikat self-signed pada nama host publik memerlukan pengecualian App Transport Security untuk host tersebut di `apple.info`. Transfer tetap memeriksa pin sertifikat yang tepat, nama host, dan validitasnya. Koneksi NAS lokal juga memerlukan `NSLocalNetworkUsageDescription` yang menjelaskan akses, dan host tanpa kualifikasi atau `.local` menggunakan `NSAllowsLocalNetworking`. [Pengaturan ATS Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Layanan foreground Android terus berjalan setelah activity meninggalkan layar. Layanan ini memasang notifikasi progres, bergantung pada izin notifikasi Android. Progres menggunakan hitungan byte dan mengatur `Total` ke -1 hingga diketahui. Keberhasilan menggantikan tujuan secara atomik. `task.Pause()` mempertahankan file parsial, `task.Resume()` menggunakan range HTTP ketika server menyediakan validator, dan `task.Cancel()` menghapus file parsial.

iOS menggunakan URLSession latar belakang sistem yang melanjutkan transfer selama aplikasi ditangguhkan. Aplikasi menyambungkan kembali sesinya saat diluncurkan dan memublikasikan file sebelum mengakui penyelesaian latar belakang. Transfer macOS berjalan di dalam proses. Platform Apple menggunakan data resume native untuk unduhan yang dijeda dan menyimpan metadata permintaan di penyimpanan privat aplikasi hingga hasil akhir disimpan. Server yang tidak dapat melanjutkan akan memulai transfer dari awal.

Daftarkan `OnDownloadUpdate` lagi saat aplikasi dimulai untuk melihat tugas aktif dan hasil yang tersimpan. Gunakan `p.Task.Forget()` setelah menangani hasil akhir. Android dapat menghentikan layanan, misalnya saat waktu transfer foreground-nya habis. Aplikasi kemudian menerima `DownloadInterrupted`. Di Windows, Linux, tvOS, watchOS, dan web, `Download` mengembalikan `ErrDownloadUnavailable`.
