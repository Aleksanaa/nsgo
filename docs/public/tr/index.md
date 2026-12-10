---
title: Giriş
description: NSGo nedir, nerede çalışır ve nereden başlanır.
order: 1
---

NSGo, Go ile yazılmış, platformlar arası bir yerel arayüz çerçevesidir. Uygulamayı bir kez, Go ile yazarsınız; her platform onu kendi görünümleriyle çizer.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Bir uygulama, bir Go main paketidir. Bileşenler görünümler, metin ve `ui` denetimleri gibi öğeler döndürür. Durum sinyallerde tutulur ve bir sinyal değiştiğinde yalnızca onu okuyan kısım güncellenir. Aynı uygulama [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) ile Tailwind sınıflarıyla TSX olarak da yazılabilir.

## Nerede çalışır

| Platform | Şununla çizer |
| --- | --- |
| iOS ve App Clip | UIKit ve Core Text |
| tvOS | UIKit, kumandanın odağıyla yönetilir |
| watchOS | SwiftUI ve Core Graphics |
| Android | Android görünümleri |
| macOS | AppKit ve Core Text |
| Windows | Direct2D ve DirectWrite |
| Linux | GTK 4, Pango ve Cairo |
| Web | WebAssembly'den DOM öğeleri |
| HarmonyOS, deneysel | ArkUI |
| [Mini programlar](building/mini-programs.md), deneysel | WeChat, QQ, Alipay ve Douyin görünümleri |
| [Mini oyunlar](building/mini-games.md), deneysel | Go'nun görünümlerini boyadığı bir tuval |

Her hedef, Go yüklü bir Mac'te derlenir; Apple hedefleri ayrıca Xcode gerektirir. `nsgo` aracı uygulamaları oluşturur, çalıştırır, test eder ve paketler. Mini programlarda `nsgo build`, 2 MB ana paket sınırında kalmak için büyük WebAssembly modüllerini otomatik olarak alt paketlere böler.

2B ve 3B oyunlar için [NSGo Game](https://nsgo.dev/game/), macOS, iOS, Windows, Linux, Android, web ile WeChat ve Douyin [mini oyunları](building/mini-games.md) için Go ile çok platformlu oyunlar geliştirir.

Uygulamanın sahibi bir Go motorudur: durumu, stilleri, yerleşimi ve metni. Her güncelleme bir grup değişiklik üretir; ince bir arka uç bunları platformun görünümlerine uygular.

## Durum

Sıradaki planlar [yol haritasında](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md) yer alır. NSGo, [Native Shell](https://github.com/longbridge/nsh) tasarımını Go'ya taşır.

## Nereden başlanır

Bu sırayla okuyun; her adım yalnızca öncekilere dayanır.

1. **[Kurulum](getting-started.md)**: `nsgo`'yu kurun, bir uygulama oluşturun ve çalıştırın.
2. **[Yapılacaklar uygulaması](tutorials/todo.md)**: durum, liste ve test, yaklaşık on dakikada. Ardından [not uygulaması](tutorials/notes.md) ve [ağdan yüklenen bir liste](tutorials/repos.md).
3. **Temel kavramlar**: önce [bileşenler ve durum](components.md), [yerleşim](layout.md) ve [stiller](styles.md), gerisi gerektikçe.
4. **[Bileşenler](ui.md)**: `ui` denetimleri, canlı demolarla. `base`, aynı denetimleri görünümsüz olarak bileşen yazarları için içerir.
5. **[Çalıştırma ve hata ayıklama](debugging.md)** ile **[test](testing.md)**.
6. **Platform özellikleri**: [dosyalar](files.md), [ağ](networking.md) ve [bildirimler](notifications.md) gibi, uygulamanız ihtiyaç duyduğunda.
7. **[Derleme ve yayınlama](building/index.md)**: paketler, imzalama, mağazalar ve web.

Başkalarının uygulamaları için bileşen yazmak [Bileşen yazma](authoring/index.md) bölümünde, NSGo'nun kendisi üzerinde çalışmak [Katkıda bulunma](contributing.md) bölümündedir. [Canlı demo](https://nsgo.dev/gallery/) her bileşeni tarayıcıda gösterir.

Kod örneklerinde `cx`, bir bileşenin aldığı `*core.Scope`'tur; bir blok, sayfa aksini söylemedikçe bir bileşen parçasıdır.
