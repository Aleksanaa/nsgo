---
title: Menerbitkan di web
description: Terbitkan aplikasi NSGo dengan judul sungguhan, metadata halaman, aset CDN, penyimpanan, dan dukungan offline.
group: Build dan rilis
order: 87
---

## Mem-build aplikasi

```sh
nsgo build -target web
```

Sajikan folder lewat HTTP. Nama file membawa hash konten, jadi cache selamanya; validasi ulang `index.html`, `nsgo.json`, dan `manifest.webmanifest`.

- Content Security Policy yang ketat berfungsi: `script-src 'self' 'wasm-unsafe-eval'`, tanpa gaya inline di browser modern.
- Sajikan `.wasm` sebagai `application/wasm`, dan `.br` serta `.gz` yang sudah dikompresi dengan `Content-Encoding` yang sesuai.

## Judul dan tautan

- View dengan `Role: core.RoleHeader` menjadi `h1` hingga `h6`, sesuai `AccessibilityLevel`-nya.
- `ui.Link` dan `base.Link` menjadi anchor sungguhan: klik tengah dan menu tautan browser berfungsi. `core.View.Web.Href` melakukan hal yang sama untuk view Anda sendiri.

## Metadata halaman

`web.Head` mengatur judul dan deskripsi halaman selama ditampilkan:

```go
core.Group{
	web.Head{Title: "Notes", Description: "Your saved notes"},
	pageContent,
}
```

Pra-render halaman saat deploy untuk pratinjau tautan.

## Menyajikan aset dari CDN

Setiap file dimuat relatif terhadap `nsgo.json`, sehingga origin lain bisa menampungnya:

```js
const url = new URL("https://cdn.example.com/notes/nsgo.json");
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url).href);
await mount(null, url.href, { config });
```

Izinkan CORS dari origin halaman. [Penyematan](embedding.md#web) memasang ke elemen sebagai gantinya.

## Penyimpanan web

Penyimpanan memakai `localStorage`, 5 MiB. Untuk hingga 64 MiB, gunakan IndexedDB:

```yaml
web:
  storage: indexeddb
```

Beralih tidak memindahkan data yang ada ([Penyimpanan](files.md#penyimpanan)).

## Paket web offline

Cache aplikasi pada kunjungan pertama, agar bisa dibuka offline:

```yaml
web:
  offline: true
```

Sajikan lewat HTTPS. Rilis baru mengambil alih setelah tab versi lama ditutup.
