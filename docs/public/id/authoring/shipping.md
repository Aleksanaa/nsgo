---
title: Kata-kata, tes, dan penerbitan
description: Terjemahkan apa yang diucapkan komponen, uji seperti pengguna, dan tawarkan ke aplikasi lain.
group: Menulis komponen
order: 104
---

## Kata-kata

Komponen mengucapkan kata-katanya, seperti label pembaca layar, lewat katalog paketnya, tidak pernah dengan literal string:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` menulis satu fungsi per pesan: `locales.Clear(cx)` mengucapkannya dalam bahasa aplikasi. Commit `catalog_gen.go`, agar aplikasi bisa di-build dengan Go saja, dan tambahkan satu file per bahasa yang Anda terjemahkan. Aplikasi bisa menyediakan bahasa lain ([Kata-kata NSGo](../localization.md#kata-kata-nsgo)).

## Tes

Pasang komponen di akar kecil dan gunakan lewat peran dan teks:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` dari akar pustaka menguji setiap paket; `-target macos` melakukan hal yang sama di jendela. Uji kedua mode tampilan dan `-lang en-XA` untuk menemukan warna dan kata yang ditulis tetap.

## Penerbitan

Pustaka adalah modul Go; aplikasi menambahkannya dengan `nsgo add <module>`. Pisahkan bentuk tanpa gaya dan bergaya ke paket berbeda, agar aplikasi dengan tampilan sendiri tidak mengimpor gaya.

Untuk mencantumkannya di indeks NSGo, agar `nsgo add <name>` menemukannya, buka pull request yang menambahkannya ke [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Ia butuh rilis bertag, path modul tanpa pengalihan, dependensi yang menjaga aplikasi di NSGo yang dirilis, dan lisensi SPDX. Workflow mingguan memeriksa setiap entri. Tim bisa menjalankan [registry](../libraries.md#registry-sendiri) sendiri.

### Manifest modul

`nsgo-module.yaml` opsional di samping `go.mod` memberi tahu `nsgo add` dan `nsgo check` apa yang perlu diketahui aplikasi:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: paket yang diimpor aplikasi; `nsgo add` mencetak baris import-nya.
- `targets`: tempat pustaka berfungsi; `nsgo check` memperingatkan untuk target lain.
- `notes`: teks biasa yang ditampilkan `nsgo add`, seperti kewajiban lisensi.
- `components`: paket yang bisa [disalin](../copying-components.md) aplikasi.

### Komponen yang bisa disalin

`nsgo check` menerapkan pada setiap komponen yang dideklarasikan aturan yang dipakai `nsgo add` saat menyalin:

- **File**: Go di akar dan di `locales/`, katalog, gambar, font, suara, lisensi, dan README. Tanpa assembly, C, WebAssembly, atau modul bersarang.
- **Batas**: 256 file, masing-masing 1 MiB, total 4 MiB, teks UTF-8.
- **Go**: tanpa cgo, tanpa import `internal` yang tidak terjangkau salinan, dan tanpa `//go:generate` selain `go tool nsgo i18n` di `locales/`.
- **Ditandai**, yang ditolak `nsgo add -y`: karakter kontrol tak terlihat, identifier non-ASCII, dan import `unsafe`, `syscall`, `purego`, `os/exec`, atau `plugin`.
