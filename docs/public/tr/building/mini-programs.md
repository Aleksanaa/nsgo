---
title: Mini programlar
description: Go uygulamalarını WeChat, QQ, Alipay ve Douyin mini programları olarak çalıştırın ve yükleyin.
group: Derleme ve yayınlama
order: 89
---

Deneysel. Mini program olarak bir TSX uygulaması değil, bir Go uygulaması çalışır. Gerçek zamanlı oyunlar için bir [mini oyun](mini-games.md) derleyin.

## Çalıştırmak

```sh
nsgo dev -target miniprogram_wechat
```

Bu, uygulamayı platformun geliştirici aracında açar ve kaydedince yeniden derler.

| Hedef | Geliştirici aracı |
| --- | --- |
| `miniprogram_wechat` | Servis bağlantı noktası açık [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html) (Ayarlar → Güvenlik) |
| `miniprogram_qq` | [QQ'nun aracı](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Douyin'in aracı](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Her platformun AppID'sini `nsgo.yaml`'da verin. Olmazsa WeChat bir misafir AppID'siyle önizler.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # 2 MB ana paketin dışında tutulan kaynaklar
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Sınırlar

- **Paket başına 2 MB.** Ana paket ve her alt paket ayrı ayrı 2 MB'a sığmalıdır. Sıkıştırılmış bir modül 2 MB'ı aştığında, `nsgo.yaml` içinde `wasm.split: off` ayarlanmadıkça `nsgo build` bağlama sonrasında onu otomatik olarak alt paketlere (`nsgo-app`, `nsgo-app-1`, … ve isteğe bağlı `nsgo-data-0` blokları) böler. Ağır ekranları isteğe bağlı yüklenen alt paketlere ertelemek için `wasm.mode` (varsayılan `shared`, bir ana makine örnekler arasında değiştirilebilir WebAssembly globallerini içe aktaramadığında `memregs`, veya tek bir `.wasm` koruyup verileri dış alt paketlere ayırmak için `data`) ile `core.Deferred` / `wasm.chunks` kullanın (isteğe bağlı olarak `subpackage:` ile `miniprogram.subpackages` ile birlikte yerleştirilebilir). Büyük kaynakları `resources/` altındaki dosya, klasör veya `path.Match` deseniyle `miniprogram.subpackages` içine taşıyın: bir alt paket, uygulama içindeki dosyalardan birini ilk kez okuduğunda (`Scope.ReadAsset`, görseller, videolar veya paketlenmiş yazı tipleri) ya da `preload: true` ile uygulama başlamadan önce yüklenir.
- **Kullanılamayanlar**: web görünümleri, özel yerel bileşenler, shader'lar ve `gpu`.
- **Tuvaller**: QQ, Alipay ve Douyin bir tuvali her değiştiğinde görsel olarak gönderir, bu yüzden animasyon takılır. WeChat animasyonlu tuvalleri canlı çizer.
- **Yalnızca WeChat'te test edildi.** Alipay'de geri gitme, anahtar kareler ve klavye yüksekliği henüz çalışmaz.

## Bilmekte fayda var

- Platformun gezinme çubuğu uygulamanın başlığını gösterir. `miniprogram.custom_navigation: true` uygulamanın sayfayı doldurmasını sağlar.
- Alipay ve eski Douyin sürümlerinde güvenli rastgele kaynak yoktur, bu yüzden orada `Env.HasSecureRandom()` false olur. Anahtarları ve belirteçleri sunucunuzda üretin.
- WeChat'te `Speak` için MP konsolunda WechatSI eklentisini (`wx069ba97219f66d99`) etkinleştirin ve `miniprogram.wechat_speech_plugin: "0.3.5"` ayarlayın.

## Önizleme ve yükleme

Yalnızca WeChat ve Douyin, mini programlar ve [mini oyunlar](mini-games.md) için. Önce derleyin:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Platformun aracını kurun ve bir kez oturum açın:

| Platform | Kurulum | Oturum açma |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | `NSGO_MINIPROGRAM_UPLOAD_KEY`'i kod yükleme anahtarına ayarlayın (MP konsolu → Geliştirme ayarları) |
| WeChat, anahtarsız | — | WeChat DevTools'ta oturum açın |
| Douyin mini programları | `npm i -g tt-ide-cli` | `tma login` |
| Douyin mini oyunları | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID `nsgo.yaml`'dan gelir; `NSGO_MINIPROGRAM_APP_ID` onun yerine geçer. WeChat bu makinenin IP'sini reddederse hata, anahtarın izin listesine eklenecek adresi söyler.

## Mini program ve mini oyun ana makine API'leri

`miniprogram` paketi, WeChat ve Douyin'in paylaşım, reklam, ödeme, abonelik mesajları, arkadaş sıralaması ve oyun kulübü düğmesi için sunduklarına ulaşır. Başka yerlerde çağrıları `miniprogram.ErrUnsupported` döndürür.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | WeChat mini oyunu | WeChat mini programı | Douyin mini oyunu | Douyin mini programı |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Paylaşım**: paylaşım menüsü `OnShareRequest`'in döndürdüğü kartı paylaşır ve kart, `LaunchOptions` ile `OnShow`'un okuduğu `Query` ile uygulamayı açar.
- **Ödemeler**: uygulamanın sunucusu `RequestPayment` alanlarını imzalar. Her siparişi teslim etmeden önce sunucuda onaylayın.
- **Arkadaş sıralaması**: [mini oyunlar](mini-games.md#arkadaş-sıralaması) bölümüne bakın.
- **Platformu denetlemek**: `miniprogram.Current()`, uygulamanın mini program mı mini oyun mu olarak ve hangi platformda çalıştığını söyler. İncelemenin reddettiklerini, örneğin uygulama dışına bağlantıları gizlemek için kullanın.
