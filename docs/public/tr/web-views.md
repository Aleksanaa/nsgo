---
title: Web görünümleri, video ve kamera
description: Uygulamanın içinde web sayfaları gösterin, video oynatın ve kamerayı önizleyin.
group: Temel kavramlar
order: 25
---

## Web görünümleri

`core.WebView` bir web sayfası veya HTML gösterir.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- `Load`, `Reload`, `GoBack`, `GoForward` ve `Evaluate` çağırmak için bir `core.Ref` bağlayın.
- `OnNavigationStateChange` URL'yi, başlığı ve geçmişi bildirir.
- `UserAgent` kullanıcı aracısını değiştirir; `UserAgentSuffix` sonuna ekler.
- `InjectedJavaScriptBeforeContent`, sayfanın kendi betiklerinden önce bir betik çalıştırır.

tvOS ve mini programlarda web görünümü yoktur: orada `cx.Env().HasWebView()` false olur ve görünüm `OnError` ile bir hata bildirir. Bu hedeflerde başka bir şey gösterin.

### Yetkiler ve sınırlar

- **Kamera ve mikrofon**: `Media`'yı `core.WebCamera`, `core.WebMicrophone` veya ikisine ayarlayın ve izinleri `nsgo.yaml`'da bildirin ([izinler](permissions.md)).
- **Sayfanın ne yükleyebileceği**: `Subresources` betikleri, görselleri ve istekleri kısıtlar; örneğin sizin yazmadığınız HTML için `&core.WebSubresources{Schemes: []string{"data"}}`.
- **Açılır pencereler**: `OnOpenWindow` yeni pencere isteklerini alır; URL'yi kendiniz açın veya yok sayın.
- **İndirmeler**: `OnDownload` dosyaları uygulamanın veri klasörüne kaydeder; o olmadan indirmeler iptal edilir.
- **Ses**: `Muted` sayfayı sessize alır.
- **Telefon yerleşimi**: `Mobile`, masaüstünde bir sayfayı telefonda göründüğü gibi gösterir.

## Video

`core.Video`, bir dosyayı veya URL'yi platformun oynatıcısında oynatır.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` ve `Muted` oynatmayı denetler; `Func` biçimleri sinyalleri izler. `OnPlay` ve `OnPause` yerleşik denetimleri bildirir, bu yüzden durumunuzu senkron tutun.
- `OnLoad`, hızın değiştirilip değiştirilemeyeceği gibi bilgileri içeren `VideoInfo` verir.
- `Headers`, Android, Apple platformları ve Linux'ta `Referer` gibi HTTP başlıkları gönderir.
- `AudioSource`, Apple platformlarında sesi ayrı bir dosyadan çalar.
- Saydam video, Apple platformlarında HEVC alfa, Linux'ta ve destekleyen tarayıcılarda VP9 alfa WebM ile çalışır. Alfanın korunamadığı yerde `OnError`, `core.MediaErrorAlphaUnsupported` içeren bir `*core.MediaError` alır.

Linux'ta video, hız değişikliği için `scaletempo` ve HTTP için `souphttpsrc` dahil GStreamer eklentilerini gerektirir.

## Kamera önizlemesi

`core.CameraPreview`, macOS'ta canlı kamerayı yerleşiminizin içinde gösterir.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device`, `cx.Env().Cameras()` içinden birini seçer; boş, varsayılan kamera demektir.
- İlk seferde kamera izni ister; bu, `apple.info` içinde `NSCameraUsageDescription` gerektirir. Reddedilirse `OnError`'a `core.CodeDenied` ulaşır.
- `cx.Env().CanPreviewCamera()` platformun bunu destekleyip desteklemediğini söyler.
