---
title: Web'de yayınlama
description: Bir NSGo uygulamasını gerçek başlıklar, sayfa meta verileri, CDN varlıkları, depolama ve çevrimdışı destekle yayınlayın.
group: Derleme ve yayınlama
order: 87
---

## Uygulamayı derlemek

```sh
nsgo build -target web
```

Klasörü HTTP üzerinden sunun. Dosya adları içerik karmaları taşır, bu yüzden onları sonsuza dek önbelleğe alın; `index.html`, `nsgo.json` ve `manifest.webmanifest`'i yeniden doğrulayın.

- Katı bir Content Security Policy çalışır: `script-src 'self' 'wasm-unsafe-eval'`; modern tarayıcılarda satır içi stil gerekmez.
- `.wasm`'ı `application/wasm` olarak, önceden sıkıştırılmış `.br` ve `.gz` dosyalarını eşleşen `Content-Encoding` ile sunun.

## Başlıklar ve bağlantılar

- `Role: core.RoleHeader` içeren bir görünüm, `AccessibilityLevel`'ine göre `h1` ile `h6` arası olur.
- `ui.Link` ve `base.Link` gerçek bağlantılara dönüşür: orta tık ve tarayıcının bağlantı menüsü çalışır. `core.View.Web.Href` kendi görünümünüz için aynısını yapar.

## Sayfa meta verileri

`web.Head`, sayfa gösterildiği sürece sayfanın başlığını ve açıklamasını ayarlar:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Bağlantı önizlemeleri için sayfaları dağıtım sırasında önceden işleyin.

## Varlıkları bir CDN'den sunmak

Her dosya `nsgo.json`'a göre yüklenir, bu yüzden başka bir köken onları barındırabilir:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Sayfanın kökeninden CORS'a izin verin. [Gömme](embedding.md#web) bunun yerine bir öğeye bağlar.

## Web depolama

Depolama `localStorage` kullanır, 5 MiB. 64 MiB'a kadar için IndexedDB kullanın:

```yaml
web:
  storage: indexeddb
```

Geçiş yapmak mevcut verileri taşımaz ([Depolama](files.md#depolama)).

## Çevrimdışı web paketleri

Uygulamayı ilk ziyarette önbelleğe alın; böylece çevrimdışı açılır:

```yaml
web:
  offline: true
```

HTTPS üzerinden sunun. Yeni bir sürüm, eskisinin sekmeleri kapandığında devralır.
