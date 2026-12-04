---
title: Mini program dan mini game
description: Build aplikasi Go sebagai mini program dan mini game WeChat, QQ, Alipay, dan Douyin, pratinjau, unggah, dan gunakan API host-nya.
group: Build dan rilis
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Setiap target menulis proyek untuk alat pengembang platformnya, juga di `dist/releases/miniprogram/<platform>`, yang dibuka oleh `-run` dan `dev`; `dev` membangun ulang saat Anda menyimpan, dan alat tersebut memuat ulang:

| Target | Platform | Alat |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), dengan port layanannya aktif (Settings, Security) |
| `miniprogram_qq` | QQ | [Alat pengembang QQ](https://q.qq.com/wiki/tools/devtool/), di macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio Alipay](https://opendocs.alipay.com/mini/ide/download), di macOS |
| `miniprogram_douyin` | Douyin dan aplikasi ByteDance lainnya | [Alat pengembang Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), di macOS |

`miniprogram.appid` memberikan AppID program mini di setiap platform (`wechat`, `qq`, `alipay`, `douyin`); tanpanya, WeChat DevTools mempratinjaunya dengan tourist AppID dan alat lain akan memintanya. Di WeChat, `-run` dan setiap build ulang `dev` menutup lalu membuka ulang proyek secara otomatis melalui CLI, sehingga DevTools mengompilasi file-file baru. Ini telah diuji dengan DevTools 2.01.2510290. Bilah navigasi platform menampilkan judul aplikasi; dengan `custom_navigation`, aplikasi mengisi seluruh halaman dan safe area-nya menjaganya tetap bersih dari tombol menu. Aplikasi membaca OS ponsel dengan `Env.Simulated` bernilai true, seperti di web dengan `--nsgo-os`: halaman-halaman tumpukan (*stack*) menampilkan `Header`-nya sendiri, karena tidak ada tajuk sistem yang menggantikannya. QQ, Alipay, dan Douyin belum dicoba di alat masing-masing, dan Alipay belum mendukung tombol kembali melalui aplikasi, keyframe, atau tinggi papan ketik.

Program mini masih bersifat eksperimental. Program mini hanya menjalankan aplikasi Go, dan platform membatasi modul terkompresi aplikasi hingga 2 MB: aplikasi beberapa layar di atas `base` muat, seperti `examples/gallery-miniprogram`, sedangkan kontrol `ui` belum muat, dan `build` akan memberi tahu jika melebihi batas. Shader tidak menggambar apa pun di sana, dan tampilan web, video, komponen native, serta file font aplikasi belum ditampilkan.
