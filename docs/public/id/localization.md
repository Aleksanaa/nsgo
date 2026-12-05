---
title: Lokalisasi
description: Terjemahkan pesan aplikasi dan ikuti bahasa yang ditampilkannya.
group: Konsep inti
order: 33
---

## Pesan

Taruh satu file YAML per bahasa di `locales/` di samping `nsgo.yaml`, dalam ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build`, dan `test` mengubah setiap pesan menjadi fungsi Go, seperti `locales.Greeting(cx, "Ada")`, yang mengikuti bahasa aplikasi saat berubah. `nsgo i18n` hanya melakukan langkah itu.

- Pesan memformat bentuk jamak, angka, dan tanggal: `{d, date, medium}`.
- `description` membantu penerjemah.
- `appName` menamai aplikasi di setiap bahasa; kunci seperti `NSCameraUsageDescription` menerjemahkan teks izin itu ([izin](permissions.md#deskripsi-penggunaan)).

## Bahasa

`cx.SetLocale("de")` memilih bahasa, dan bahasa kanan-ke-kiri membalik tata letak. `cx.SetLocale("")` kembali mengikuti sistem.

Untuk menemukan teks yang belum diterjemahkan atau terpotong, jalankan pseudo-locale:

```sh
nsgo dev -lang en-XA
```

Build apa pun juga menerima `--nsgo-lang=en-XA`.

## Minggu, waktu, dan satuan

`i18n.Regional(cx)` memberi hari pertama dalam seminggu pengguna, jam 12 atau 24 jam, dan satuan. Pemilih tanggal dan kolom waktu mengikutinya. `i18n.RegionalOf(lang)` memberi bawaan sebuah bahasa, dengan nama bulan dan hari untuk membangun kalender.

## Kata-kata NSGo

Komponen NSGo sudah diterjemahkan. Untuk bahasa lain, tambahkan kunci bernama paket, seperti `github.com/nsgo-dev/nsgo/base/locales`, dengan pesannya di file Anda. `nsgo` memperingatkan saat dependensi tidak punya salah satu bahasa Anda; `i18n: { coverage: off }` di `nsgo.yaml` mematikannya.
