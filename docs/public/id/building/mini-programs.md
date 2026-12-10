---
title: Mini program
description: Jalankan aplikasi Go sebagai mini program WeChat, QQ, Alipay, dan Douyin, lalu unggah.
group: Build dan rilis
order: 89
---

Eksperimental. Aplikasi Go, bukan aplikasi TSX, berjalan sebagai mini program. Untuk game real-time, build [mini game](mini-games.md).

## Menjalankan

```sh
nsgo dev -target miniprogram_wechat
```

Perintah ini membuka aplikasi di alat developer platform dan mem-build ulang saat disimpan.

| Target | Alat developer |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), dengan port layanan aktif (Pengaturan → Keamanan) |
| `miniprogram_qq` | [Alat QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Alat Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Isi AppID setiap platform di `nsgo.yaml`. Tanpanya, WeChat mempratinjau dengan AppID tamu.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # sumber daya di luar paket utama 2 MB
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Batasan

- **2 MB per paket.** Paket utama dan setiap subpaket masing-masing harus muat dalam 2 MB. Saat sebuah modul melebihi 2 MB setelah dikompresi, `nsgo build` otomatis memecahnya setelah linking ke beberapa subpaket (`nsgo-app`, `nsgo-app-1`, … dan blob `nsgo-data-0` opsional) kecuali `wasm.split: off` diatur di `nsgo.yaml`. Gunakan `wasm.mode` (`shared` secara default, `memregs` saat host tidak dapat mengimpor global WebAssembly yang dapat diubah antar-instance, atau `data` untuk mempertahankan satu `.wasm` dengan subpaket data eksternal) dan `core.Deferred` / `wasm.chunks` untuk menunda layar berat ke subpaket sesuai permintaan (opsional ditempatkan bersama `miniprogram.subpackages` lewat `subpackage:`). Pindahkan sumber daya besar ke `miniprogram.subpackages` berdasarkan file, folder, atau pola `path.Match` di bawah `resources/`: subpaket dimuat pertama kali aplikasi membaca salah satu filenya (`Scope.ReadAsset`, gambar, video, atau font bawaan), atau sebelum aplikasi mulai dengan `preload: true`.
- **Tidak tersedia**: tampilan web, komponen native buatan sendiri, shader, dan `gpu`.
- **Kanvas**: QQ, Alipay, dan Douyin mengirim kanvas sebagai gambar setiap kali berubah, sehingga animasi tersendat. WeChat menggambar kanvas animasi secara langsung.
- **Hanya diuji di WeChat.** Di Alipay, kembali, keyframe, dan tinggi keyboard belum berfungsi.

## Perlu diketahui

- Bilah navigasi platform menampilkan judul aplikasi. `miniprogram.custom_navigation: true` membiarkan aplikasi mengisi seluruh halaman.
- Alipay dan Douyin versi lama tidak punya sumber acak yang aman, sehingga di sana `Env.HasSecureRandom()` bernilai false. Buat kunci dan token di server Anda.
- Untuk `Speak` di WeChat, aktifkan plugin WechatSI (`wx069ba97219f66d99`) di konsol MP dan atur `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Pratinjau dan unggah

Hanya WeChat dan Douyin, untuk mini program dan [mini game](mini-games.md). Build lebih dulu:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Pasang alat platform dan masuk sekali:

| Platform | Pasang | Masuk |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Atur `NSGO_MINIPROGRAM_UPLOAD_KEY` ke kunci unggah kode (konsol MP → Pengaturan pengembangan) |
| WeChat, tanpa kunci | — | Masuk ke WeChat DevTools |
| Mini program Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Mini game Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID diambil dari `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` menimpanya. Jika WeChat menolak IP mesin ini, galat menyebut alamat yang harus ditambahkan ke daftar izin kunci.

## API host untuk mini program dan mini game

Paket `miniprogram` menjangkau apa yang ditawarkan WeChat dan Douyin untuk berbagi, iklan, pembayaran, pesan langganan, peringkat teman, dan tombol klub game. Di tempat lain, panggilannya mengembalikan `miniprogram.ErrUnsupported`.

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

| API | Mini game WeChat | Mini program WeChat | Mini game Douyin | Mini program Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Berbagi**: menu berbagi membagikan kartu yang dikembalikan `OnShareRequest`, dan kartu membuka aplikasi dengan `Query`-nya, yang dibaca `LaunchOptions` dan `OnShow`.
- **Pembayaran**: server aplikasi menandatangani field `RequestPayment`. Konfirmasi setiap pesanan di server sebelum menyerahkannya.
- **Peringkat teman**: lihat [mini game](mini-games.md#peringkat-teman).
- **Memeriksa platform**: `miniprogram.Current()` memberi tahu apakah aplikasi berjalan sebagai mini program atau mini game, dan di platform mana. Gunakan untuk menyembunyikan yang ditolak peninjauan, seperti tautan keluar aplikasi.
