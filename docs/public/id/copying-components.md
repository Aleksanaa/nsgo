---
title: Menyalin komponen
description: Salin komponen seperti chat dan file-picker ke aplikasi Anda dengan nsgo add, dan jaga tetap terbaru.
group: Komponen
order: 53
---

Saat perlu mengubah komponen alih-alih mengonfigurasinya, salin ke aplikasi Anda. Salinan itu lalu menjadi kode Go Anda sendiri.

## Menyalin satu komponen

```sh
nsgo add -list chat                              # find chat in NSGo's built-in index
nsgo add chat                                    # copy ui/chat into components/chat
nsgo add file-picker                             # copy ui/filepicker into components/filepicker
nsgo add -dir internal/components/chat chat      # place chat at another path in the module
nsgo add -tests=false file-picker                # omit _test.go files and testdata/
nsgo add -dry-run -diff chat                     # preview the plan and every copied file
```

Komponen NSGo yang bisa disalin adalah `chat`, `code-editor`, `commit-graph`, `diff-view`, `file-picker`, `flow-diagram`, `rich-editor`, dan `terminal`. Modul mana pun bisa mendeklarasikan miliknya di `nsgo-module.yaml`; salin dengan `nsgo add <module>#<component>`.

Salinan masuk ke `components/<package>` di samping `nsgo.yaml`. Ubah foldernya di `nsgo.yaml`:

```yaml
components:
  dir: ui/components
```

`nsgo add` menampilkan rencananya sebelum menulis. Ia memverifikasi unduhan, menolak kode berisiko, menulis ulang import ke path salinan, membuat terjemahannya, dan menambahkan yang dibutuhkan ke `go.mod`.

## Melihat yang Anda ubah

```sh
nsgo diff                              # list each copy, its version, and edited/unedited status
nsgo diff chat                         # unified diff of local edits against the recorded version
nsgo diff components/chat              # target a copy by directory path
nsgo diff chat@v0.5.0                  # unified diff from the recorded version to v0.5.0
nsgo diff chat@upgrade                 # unified diff from the recorded version to the newest release
nsgo diff -stat chat                   # changed lines per file (also lists modified files for Apache-2.0 §4(b))
nsgo diff -exit-code chat              # exit with status 1 when there are differences
```

Setiap salinan memuat `nsgo-copy.yaml` yang mencatat asalnya, yang dibandingkan oleh `nsgo diff`.

## Memperbarui salinan

```sh
nsgo add chat@v0.5.0                  # update by component name from nsgo-copy.yaml
nsgo add chat@upgrade                 # update to the newest release
nsgo add chat@v0.4.0                  # downgrade to an earlier version
nsgo add components/chat@v0.5.0       # disambiguate by directory when two copies share a name
nsgo add -dry-run chat@v0.5.0         # preview per-file actions without writing
```

`nsgo add` mempertahankan editan Anda: file yang hanya diubah penulis diperbarui, file yang hanya Anda ubah tetap. Bila keduanya mengubah file yang sama, ia berhenti tanpa menulis; bawa editan Anda secara manual:

1. `nsgo diff chat > chat.patch` menyimpan editan Anda.
2. Batalkan editan Anda pada file yang bentrok.
3. `nsgo add chat@v0.5.0` mengambil versi baru.
4. Terapkan `chat.patch` lagi, lalu jalankan `nsgo diff chat` dan `nsgo check`.

## Saat NSGo diperbarui

Salinan bisa berhenti terkompilasi setelah NSGo mengubah API-nya. `nsgo add` memperingatkan sebelum pembaruan yang akan merusak salinan. `nsgo check` memperingatkan saat versi salinan berbeda dari yang diminta `go.mod`, dan menyebut salinan yang gagal di-build, beserta perintah untuk memperbaruinya.

## Lisensi

File lisensi ikut bersama salinan, dan `nsgo build` mencantumkan salinan di `THIRD_PARTY_NOTICES.txt`. Untuk komponen Apache-2.0 seperti `chat`, tandai file yang Anda ubah; `nsgo diff -stat` mendaftarnya.
