---
title: Dokumentasi dan situs web
description: Tulis halaman dokumentasi ini, terjemahkan, jalankan situs web, dan jaga skill agen tetap terbaru.
group: Berkontribusi
order: 113
---

## Sebuah halaman

Dokumentasi ini adalah Markdown di `docs/public/`, yang bisa dibaca apa adanya di GitHub. Folder setiap bahasa mencerminkan `en/` path demi path; halaman yang tidak ada dalam suatu bahasa menampilkan versi bahasa Inggris dengan pemberitahuan. Setiap halaman dimulai dengan front matter:

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` adalah grup halaman di sidebar, dalam bahasa halaman itu, dan `order` menentukan posisinya. Grup mengikuti jalur pembaca: tutorial, konsep inti, komponen, perangkat bantu, fitur platform, build dan rilis, lalu menulis komponen dan berkontribusi. Halaman tanpa grup, seperti pengantar, berada di depan.
- Tata letak menampilkan judul dan deskripsi, jadi isi dimulai dari `##`.

Tautkan halaman dengan tautan `.md` relatif (`[Pengujian](testing.md#menjalankan-di-platform)`); situs mengubahnya menjadi URL-nya. Setiap halaman menjawab satu pertanyaan; cara kerja internal NSGo tetap di `docs/architecture/`.

## Menulis halaman

Pembaca memindai untuk mencari tugas yang sedang mereka hadapi, jadi halaman dimulai dengan yang dibutuhkan kebanyakan orang dan menyisakan sisanya untuk nanti:

1. **Kasus umum lebih dulu.** Buka dengan perintah atau kode terpendek yang berfungsi, dengan satu atau dua kalimat konteks; yang eksperimental atau wajib disebut di sini.
2. **Satu tugas per bagian.** Namai setiap `##` sesuai yang ingin dilakukan pembaca ("Pratinjau dan unggah"), dengan satu kalimat tentang fungsinya, kodenya, lalu poin-poin singkat.
3. **Tabel dan daftar alih-alih prosa** untuk opsi, platform, batasan, dan apa yang berfungsi di mana. Satu paragraf memuat satu gagasan, dalam beberapa kalimat.
4. **Singkat dan sederhana.** Kalimat pendek dengan kata sehari-hari; buang yang tidak akan dirindukan pembaca. Cara alat memutuskan, batas waktu, dan kasus tepi yang jarang tetap di `docs/architecture/`, komentar kode, dan skill.

Pecah halaman yang membahas dua hal yang dicari pembaca secara terpisah, seperti mini program dan mini game. Pertahankan judul yang ditautkan halaman lain, skill, atau README.

## Situs web

Kode sumber nsgo.dev ada di [nsgo-website](https://github.com/nsgo-dev/nsgo-website), yang build-nya membaca `docs/public/`, `benchmark/results/`, `examples/gallery`, dan `examples/previews` dari repositori ini. Menggabungkan perubahan di sini tidak menerbitkannya: pengelola menjalankan [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml) secara manual. Untuk menjalankan situs sendiri, dengan [Bun](https://bun.com) 1.4 atau lebih baru:

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Atur `NSGO_WEBSITE_REPOS` ke folder yang memuat checkout Anda sebagai `<folder>/nsgo-dev/nsgo` untuk melihat perubahan Anda sendiri, bukan `main`. [README](https://github.com/nsgo-dev/nsgo-website#readme) situs menjelaskan cara situs di-build dan diterbitkan.

## Untuk agen

Situs web juga menerbitkan halaman bahasa Inggris untuk model bahasa: `/llms.txt` mendaftarnya, `/llms-full.txt` memuat semuanya, dan `/docs/<page>.md` memuat satu halaman, dengan tautan absolut dan tanpa tanda blok kode ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). Semuanya mengikuti halaman tanpa langkah sendiri.

`skills/nsgo/` adalah skill yang dipasang agen dengan `bunx skills add nsgo-dev/nsgo`: `SKILL.md` berisi aturan yang diikuti aplikasi, dan `references/` yang dibaca bila tugas membutuhkannya. Ubah dalam perubahan yang sama dengan dokumentasi saat yang ditulis aplikasi, perintah alat, pengujian, atau pengemasan berubah; batasi pada yang harus diikuti agen dan tautkan dokumentasi untuk sisanya. `go tool nsgo test -run TestSkills .` memeriksa front matter-nya, tautannya, dan setiap nama NSGo yang disebutnya.
