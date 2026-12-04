---
title: Mini programlar ve mini oyunlar
description: Go uygulamalarını WeChat, QQ, Alipay ve Douyin mini programları ve mini oyunları olarak derleyin, önizleyin, yükleyin ve barındıran uygulamanın API’lerini kullanın.
group: Derleme ve yayınlama
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Her hedef `dist/releases/miniprogram/<platform>` içinde kendi platformunun geliştirici aracı için bir proje yazar; `-run` ve `dev` bunu açar; siz kaydettikçe `dev` yeniden derler ve araç yeniden yükler:

| Hedef | Platform | Araç |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | Hizmet bağlantı noktası açık (Ayarlar, Güvenlik) [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html) |
| `miniprogram_qq` | QQ | macOS üzerinde [QQ geliştirici aracı](https://q.qq.com/wiki/tools/devtool/) |
| `miniprogram_alipay` | Alipay | macOS üzerinde [Alipay Mini Program Studio](https://opendocs.alipay.com/mini/ide/download) |
| `miniprogram_douyin` | Douyin ve ByteDance'ın diğer uygulamaları | macOS üzerinde [Douyin geliştirici aracı](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download) |

`miniprogram.appid` her platformda (`wechat`, `qq`, `alipay`, `douyin`) mini programın AppID'sini verir; onsuz WeChat DevTools bunu turist AppID'siyle önizler ve diğer araçlar bir AppID ister. WeChat'te `-run` ve her `dev` yeniden derlemesi CLI üzerinden projeyi kapatıp otomatik açar; böylece DevTools taze dosyaları derler. Bu davranış DevTools 2.01.2510290 ile doğrulanmıştır. Platformun gezinme çubuğu uygulamanın başlığını gösterir; `custom_navigation` ile uygulama sayfayı doldurur ve güvenli alanı onu menü düğmesinden uzak tutar. Uygulama `Env.Simulated` true olarak telefonun işletim sistemini okur, tıpkı web'de `--nsgo-os` ile olduğu gibi: sistem başlığı yerini almadığı için bir yığının sayfaları kendi `Header` bileşenlerini gösterir. QQ, Alipay ve Douyin henüz kendi araçlarında denenmemiştir ve Alipay henüz uygulama üzerinden geriyi, anahtar kareleri veya klavye yüksekliğini almamaktadır.

Mini programlar deneyseldir. Bir mini program yalnızca Go uygulamalarını çalıştırır ve platformlar uygulamanın sıkıştırılmış modülünü 2 MB ile sınırlar: `base` üzerinde birkaç ekranlık bir uygulama tıpkı `examples/gallery-miniprogram` gibi sığar, `ui` denetimlerinden oluşan bir uygulama ise henüz sığmaz ve sığmadığında `build` bunu bildirir. Gölgelendiriciler orada hiçbir şey çizmez; web görünümleri, videolar, yerel bileşenler ve uygulamanın yazı tipi dosyaları henüz gösterilmez.
