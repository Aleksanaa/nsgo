---
title: Mini game
description: Jalankan game Go sebagai mini game WeChat dan Douyin.
group: Build dan rilis
order: 90
---

Eksperimental. Mini game tidak punya halaman: Go melukis seluruh aplikasi di sebuah kanvas, cocok untuk game real-time. Belum ada alat platform yang menjalankannya.

## Menjalankan

```sh
nsgo dev -target minigame_wechat
```

Gunakan `minigame_douyin` untuk Douyin, atau `minigame` untuk mem-build keduanya. Perintah ini membuka game di alat developer platform. Unggah seperti [mini program](mini-programs.md#pratinjau-dan-unggah).

## Menyiapkan

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # atau portrait, bawaan
  subpackages:                # aset di luar paket utama 4 MB
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Mini game punya AppID sendiri, bukan milik mini programnya. Alat WeChat tidak membuka game tanpa AppID; sementara itu, AppID uji dari [sandbox](https://developers.weixin.qq.com/sandbox) bisa dipakai.

## Yang berfungsi

- Ketuk, tekan lama, dan gulir dengan inersia dan pantulan
- Kanvas, gambar, kolom teks dengan keyboard platform, suara, font, haptik, clipboard, dan tautan
- `net/http`, `fetch`, dan `WebSocket`

Belum: transisi, yang berpindah seketika; mask dan filter; tombol kembali; perubahan tema; `core.Download`; dan `Scope.Secrets` di Douyin.

## Hindari kapsul

Tombol menu dan tutup milik host menutupi pojok kanan atas dan menerima sentuhannya. Jauhkan tombol Anda dari `miniprogram.MenuButton(cx)`, bingkai tombol itu.

## Ukuran

Paket utama menampung paling banyak 4 MB, dan seluruh game 30 MB di WeChat atau 20 MB di Douyin. `build` memberi tahu apa yang terlalu besar.

Pindahkan aset besar ke `subpackages`, per file, folder, atau pola di bawah `resources/`. Subpaket dimuat saat game pertama kali membaca salah satu file-nya, atau sebelum mulai dengan `preload: true`.

## Shader

Game yang mengompilasi shader atau memakai `gpu` menggambar dengan WebGL 2. Lainnya menggambar 2D dan sekitar 0,5 MB lebih kecil. Atur `webgl: false` atau `true` untuk memilih sendiri.

- WeChat di iOS hanya punya WebGL 2 dalam mode kinerja tinggi: aktifkan untuk game di konsol MP, atur `ios_high_performance: true`, dan uji di iPhone.
- Di tempat WebGL 2 gagal, shader tidak menggambar apa pun dan `Env.SupportsGPU()` bernilai false.

## Jaringan

`net/http`, `fetch`, dan `WebSocket` berfungsi tanpa perubahan. Tambahkan domain `https` dan `wss` Anda ke daftar izin game di konsol MP. WeChat tidak mengirim `PATCH` dan membuka paling banyak 5 socket.

## Peringkat teman

Atur `minigame.friend_ranking: true`. Simpan skor setiap pemain dengan `SetCloudStorage` dan gambar skor teman-temannya ke dalam gambar dengan `ShowRanking`:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Fitur ini nonaktif secara bawaan, karena mencegah game membaca kanvasnya sendiri. Douyin memakai `ttgame` alih-alih `wxgame`. API host lainnya, seperti iklan dan pembayaran, ada di [Mini program](mini-programs.md#api-host-untuk-mini-program-dan-mini-game).
