---
title: Ekstensi dan plugin
description: Tambahkan perintah ke nsgo, ikut dalam build-nya dengan plugin, dan jalankan nsgo yang dipatok modul.
group: Perangkat bantu
order: 60
---

## Ekstensi

`nsgo X` menjalankan ekstensi saat `X` bukan perintah bawaan, seperti git dan cargo:

1. Tool bernama `X` atau `nsgo-X` di `go.mod` modul, pada versi yang dimintanya.
2. Jika tidak ada, program `nsgo-X` di `PATH`.

Pustaka mengirim ekstensi sebagai paket main Go yang dinamai sesuai perintahnya. Aplikasi menambahkannya dengan `go get -tool example.com/maps/cmd/maps@latest`, lalu menjalankan `nsgo maps`. `nsgo help` mendaftar ekstensi yang ditemukan.

## Plugin

Plugin ikut dalam `nsgo build`, `dev`, `check`, dan `test`: ia bisa menambahkan file ke build, memuat ulang file-nya sendiri, dan menambahkan pemeriksaan dan tes. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) adalah salah satunya. Tambahkan ke modul dan aktifkan di `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` mengatur satu pengaturan untuk satu run. Tulis plugin dengan paket `toolplugin`, yang `Handle`-nya menjawab permintaan JSON dari `nsgo`.

## nsgo milik modul

`go.mod` mematok NSGo proyek. Di dalam proyek, `nsgo` terpasang dengan versi lain akan menjalankan versi yang dipatok, sehingga semua orang mem-build dengan cara yang sama. `nsgo version` memberi tahu mana yang berjalan. `NSGO_NO_DELEGATE=1` menjalankan versi terpasang.
