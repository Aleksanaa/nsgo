---
title: Pustaka
description: Tambah dan hapus pustaka Go dengan nsgo add dan nsgo remove.
group: Perangkat bantu
order: 57
---

## Menambah pustaka

`nsgo add` adalah `go get` yang menampilkan rencananya lebih dulu:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

Rencana menampilkan versi, pemilik, dan lisensi setiap modul, pustaka native-nya, serta baris yang akan masuk ke `go.mod` dan `go.sum`:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- Ia bertanya sebelum menulis; `-y` menerapkan tanpa bertanya.
- Nama pendek, seperti `media`, berasal dari indeks bawaan NSGo.
- Ia menolak pustaka yang lisensinya melanggar kebijakan `licenses` aplikasi, pustaka yang butuh Go lebih baru, dan pemindahan NSGo dari rilisnya.
- Ia tidak menulis apa pun bila diinterupsi.

### Registry sendiri

Namai pustaka tim Anda di `nsgo.yaml`:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

Registry adalah file YAML berisi `items`, masing-masing dengan `name`, `module`, `description`, dan `license`. Registry jarak jauh di-cache untuk pemakaian offline.

## Menghapus pustaka

Begitu tidak ada lagi yang mengimpor pustaka, hapus:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Ia mempratinjau `go mod tidy` dan menolak selama masih ada paket yang mengimpor pustaka itu.

## Pustaka dari paket Go

Aplikasi di-build tanpa cgo. Pustaka yang butuh pustaka native mengirimkannya dalam bentuk siap pakai lewat `nsgo-natives.yaml`, dan NSGo menyalin, menandatangani, serta mengemasnya tanpa langkah bagi penulis aplikasi ([Pustaka native](native-libraries.md)).
