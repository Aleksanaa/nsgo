---
title: Ağ
description: Ağ durumunu izleyin, verileri ana goroutine dışında yükleyin, yerel hizmetleri keşfedin ve arka planda indirin.
group: Platform özellikleri
order: 68
---

`cx.Env().Network()` sistemin kullanılabilir bir rotası olup olmadığını (`Online`) ve bu rotayı ölçülü veya pahalı kabul edip etmediğini (`Expensive`) bildirir. Bağlamalar bunu diğer her ortam değeri gibi izler. `cx.OnNetworkChange(func(core.Network))`, kapsamı yaşadığı sürece her değişiklik için işleyiciyi motorun goroutine'inde çağırır. Sistemin rotası, belirli bir sunucunun yanıt verip vermediği hakkında hiçbir şey söylemez. Bağlantıyı bildiremeyen bir hedef varsayılan olarak çevrimiçidir ve bilinmeyen maliyet varsayılan olarak false'tur.

Çevrimdışı davranışı test etmek için `core.Environment{Network: &core.Network{Online: false}}` değerini `nsgotest.Environment` veya `App.SetEnvironment` aracılığıyla ayarlayın.

Go'nun kendi `net/http` paketi, sistemin TLS ve proxy ayarlarıyla her hedefte istek yapar. Sinyaller motorun goroutine'ine aittir; bu nedenle başka bir goroutine'den gelen bir yanıt onlara `cx.Post` aracılığıyla ulaşır.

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

`cx.Post` işlevini, sinyallerin ayarlanabildiği grafiğin goroutine'inde çalıştırır. Android'de manifest internet iznini ister ve görüntü indirmeleri kendilerini diskte önbelleğe alır.

`core.NewResource` aynı şeyi bir kaynaktan yüklenen bir değer için yapar. Getiricisi kendi goroutine'inde çalışır ve kaynak değiştiğinde yeniden yükler:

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

`items.Get()`, `items.Err()` ve `items.Loading()` bağlamaların izlediği sinyallerdir. Yeni bir sorgu hâlâ çalışan isteği `ctx` aracılığıyla iptal eder; böylece geç gelen bir yanıt hiçbir zaman daha yenisinin yerini almaz. `items.Refetch()` yeniden dener ve yüklenirken son listeyi korur; `items.Mutate` ise iyimser bir güncelleme için bir değeri hemen ayarlar.

`core.Suspense`, içeriğinin okuduğu kaynaklar ilk değerlerini yüklerken bir yedek gösterir; böylece bir ekranın kendine ait bir yükleme bayrağına ihtiyacı olmaz:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

İçerik beklerken bağlı ama gizli kalır; böylece değerler geldiğinde hemen görünür. Yeniden getirme, onu son değerle görünür tutar.

## Yerel hizmetleri keşfetme

macOS, iOS, Android, Windows ve Linux'ta `cx.AdvertiseService` dinlenen bir bağlantı noktasını ve TXT özniteliklerini yayımlar. `cx.BrowseServices` çözümlenen hizmetleri ana makineleri, bağlantı noktaları ve TXT öznitelikleriyle bildirir. `Host` bir DNS ana makine adı veya bir IP adresi olabilir. Bir hizmet ayrıldığında geri çağırma onu `Removed` ayarlanmış olarak yeniden alır. Platform desteği için `cx.Env().CanDiscoverServices()`'i denetleyin. Her iki çağrı da bir durdurma işlevi döndürür ve kapsamları atıldığında sona erer. Bir platform hatası motor goroutine'inde eşzamansız olarak bildirilir. Linux Avahi kullanır ve arka plan hizmeti (daemon) kullanılamıyorsa bir hata bildirir.

Apple platformlarında Bonjour için hizmet türlerini bildirin ve yerel ağ erişimini `nsgo.yaml` içinde açıklayın. Sistem izin istemini yönetir ve kullanıcının seçimini hatırlar.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android `NsdManager` kullanır. Android 12 ve öncesi ile T Extensions 7'den önceki Android 13, Wi-Fi keşfi için `CHANGE_WIFI_MULTICAST_STATE` gerektirir. Bağımsız derlemeler bu izni bildirir. NSGo'yu bir Android ana uygulamasına gömerseniz, bu cihazlar için izni ana uygulamanın manifestine ekleyin. Android'in ham TXT API'si (API 37 veya T Extensions 22) olmayan cihazlarda yayımlanan TXT değerleri geçerli UTF-8 olmalıdır. Tarama ham TXT değerlerini korur. Bir Android ana uygulaması API 37 veya üstünü hedefliyorsa, Android 17 veya sonrasında `ACCESS_LOCAL_NETWORK` iznini bildirmeli ve istemelidir.

Başsız bir testte tarama sonuçları sağlamak için `nsgotest.LocalServices` kullanın.

## Arka plan indirmeleri

`cx.Download` ve `cx.OnDownloadUpdate`'i bağımsız iOS ve macOS uygulamalarında ve Android'de kullanın. Gömülü Apple görünümlerinin aktarım ana makinesi yoktur. Android uygulamaları `nsgo.yaml` içinde `android.background_downloads: true`'yu etkinleştirir. Uygulama görünürken bir kullanıcı eyleminden bir indirme başlatın. Uygulamanın yazabileceği, üst dizini var olan mutlak bir hedef kullanın.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Aktarım GET kullanır ve isteğe bağlı istek üst bilgilerini kabul eder. `CertificatePEM` sunucunun yaprak sertifikasını sabitlemedikçe normal HTTPS güven deposunu kullanır. Sabitleme ayrıca eşleşen bir ana makine adı ve geçerli bir sertifika gerektirir. Hizmet o URL'den başarılı bir yanıt gerektirdiğinden son URL'yi kullanın.

Apple'da, herkese açık bir ana makine adındaki kendinden imzalı bir sertifika, `apple.info` içinde o ana makine için bir App Transport Security istisnası gerektirir. Aktarım yine de tam sertifika sabitlemesini, ana makine adını ve geçerliliği denetler. Yerel bir NAS bağlantısı ayrıca erişimi açıklayan bir `NSLocalNetworkUsageDescription` gerektirir; nitelenmemiş veya `.local` ana makineler `NSAllowsLocalNetworking` kullanır. [Apple'ın ATS ayarları](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Android ön plan hizmeti, etkinlik ekrandan ayrıldıktan sonra da devam eder. Android'in bildirim iznine bağlı olarak bir ilerleme bildirimi gönderir. İlerleme bayt sayılarını kullanır ve bilinene kadar `Total`'ı -1 olarak ayarlar. Başarı, hedefi atomik olarak değiştirir. `task.Pause()` kısmi dosyayı korur, `task.Resume()` sunucu bir doğrulayıcı sağladığında bir HTTP aralığı kullanır ve `task.Cancel()` kısmi dosyayı kaldırır.

iOS, uygulama askıya alınmışken aktarımları sürdüren bir sistem arka plan URLSession'ı kullanır. Uygulama açılışta oturumuna yeniden bağlanır ve arka plan tamamlanmasını onaylamadan önce dosyaları yayımlar. macOS aktarımları süreç içinde çalışır. Apple platformları duraklatılmış indirmeler için yerel sürdürme verilerini kullanır ve son bir sonuç kaydedilene kadar istek meta verilerini uygulamanın özel depolamasında tutar. Sürdüremeyen bir sunucu aktarımı yeniden başlatır.

Etkin görevleri ve kaydedilmiş sonuçları görmek için uygulama başladığında `OnDownloadUpdate`'i yeniden kaydedin. Son bir sonucu işledikten sonra `p.Task.Forget()` kullanın. Android hizmeti durdurabilir; örneğin ön plan aktarım süresi dolduğunda. Uygulama o zaman `DownloadInterrupted` alır. Windows, Linux, tvOS, watchOS ve web'de `Download`, `ErrDownloadUnavailable` döndürür.
