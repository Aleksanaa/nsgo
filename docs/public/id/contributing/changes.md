---
title: Membuat perubahan
description: "Yang dibutuhkan pull request ke NSGo: setiap backend, tes, dokumentasi, dan satu baris changelog."
group: Berkontribusi
order: 112
---

## Sebelum mulai

Buka issue atau diskusi untuk apa pun yang lebih besar dari perbaikan, agar desainnya disepakati lebih dulu. Pertanyaan terbuka diputuskan di [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions).

## Setiap backend

Perubahan di satu backend biasanya juga berlaku di backend lain. Lakukan di setiap target, atau catat kekurangannya di [roadmap](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md).

## Pemeriksaan

```sh
go tool nsgo check   # vet every package
go tool nsgo test    # every package's tests
```

Tambahkan tes untuk yang Anda ubah, dan jalankan [galeri](../contributing.md#galeri) di platform yang Anda sentuh. Format dengan `gofmt`; CI gagal pada file yang belum diformat.

## Pull request

1. Beri judul berformat Conventional Commit, seperti `fix(linux): keep the caret after a paste`; judul ini menjadi commit squash.
2. Isi template: target yang disentuh, tangkapan layar sebelum dan sesudah, pemeriksaan yang dijalankan.
3. Isi blok `Local CI`: commit yang Anda push, basis `main`-nya, setiap perintah dengan kode keluarnya sebagai `→ N`, hasilnya, dan apa yang tidak tercakup run lokal.

Bot memberi label pull request `local-ci-pass`, `local-ci-fail`, atau `local-ci-skipped` dari blok itu. Pemeriksaan wajib tetap yang menentukan penggabungan.

## Dokumentasi dan changelog

- Perbarui dokumen yang faktanya berubah: `docs/architecture/` untuk cara kerja NSGo, `docs/public/` untuk cara aplikasi memakainya ([Dokumentasi dan situs web](docs.md)).
- Jaga `README.md` dan `docs/readme/README.zh-CN.md` tetap setara.
- Catat yang terlihat pengguna dalam satu baris, seperti `(#12 by @you)`, di file tersendiri di `changelog.d/` di bawah judulnya, seperti `### Fixed` ([format](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)).
- Taruh perubahan yang memaksa aplikasi mengubah kodenya di bawah `### Breaking`, beserta cara memperbarui.
