---
title: Pengujian
description: Uji aplikasi seperti pengguna memakainya, tanpa jendela atau di jendela native.
group: Perangkat bantu
order: 56
---

## Sebuah tes

`nsgotest` memulai aplikasi tanpa jendela. Tes menemukan kontrol lewat teks, peran, atau test ID dan memakainya seperti manusia:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` harus memanggil `nsgotest.Main`, yang memungkinkan tes yang sama berjalan di platform nyata. Untuk persiapan dan pembersihan di sekitar tes, gunakan `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Aplikasi yang dimulai dengan fungsi, `nsgo.Run(func(app *core.Scope) {...})`, diuji dengan `nsgotest.StartApp`. Agen juga bisa [merekam tes](debugging.md#merekam-tes) untuk Anda.

## Menemukan view

| Selektor | Menemukan |
| --- | --- |
| `text:Save` | View yang menampilkan teks itu |
| `id:save` | `TestID` sebuah view |
| `role:header Inbox` | Sebuah peran, dengan nama |
| `label:Delete` | Label aksesibel |
| `id:list >> text:Milk` | Kecocokan di dalam kecocokan lain |

`app.Find` mengembalikan satu-satunya kecocokan, `app.Exists` memeriksa, dan `app.Texts` mendaftar teks.

## Langkah

- **Tekan dan ketik**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Penunjuk**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Fokus**: `Focus`, lalu `Key("Return")`.
- **Menu dan peringatan**: `ChooseMenu`, `ChoosePopup`; `Alerts()` mendaftar peringatan dan `Answer` memilih aksi. Peringatan yang tidak dijawab mendapat aksi batalnya.
- **Jendela**: `Surfaces()` mendaftar jendela, panel, dan ikon tray; `Surface("title:Settings")` bertindak pada salah satunya. `CloseWindow` dan `RequestQuit` menguji penutupan.
- **Sistem**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut`, dan permintaan yang dibuat aplikasi, seperti `app.Shares`.
- **Pengendali game**: `ConnectGamepad`, `SetGamepadButton`, dan `SetGamepadAxis`.
- **Dari sisi aplikasi**: `app.Post(fn)` menjalankan kode di goroutine aplikasi.

Setiap langkah menunggu sampai aplikasi tenang dan animasinya selesai.

### Tiruan

- `nsgotest.NewHTTPTransport` menjawab permintaan HTTP di dalam proses, tanpa jendela dan di web.
- `nsgotest.Storage` mulai dengan data tersimpan; `nsgotest.Environment` mengatur platform, mode tampilan, idiom, dan lainnya; `nsgotest.Locale` dan `nsgotest.Idiom` mengatur satu hal.
- Run tanpa jendela memakai idiom ponsel; berikan `nsgotest.Idiom(core.IdiomDesktop)` untuk tata letak desktop.

## Waktu

Aplikasi berjalan pada jam tes yang dimulai 2026-01-01 dan hanya maju saat tes memajukannya. `app.Advance(d)` menjalankan timer saat jatuh tempo. `app.FastForward(d)` melompat maju.

- Ambil waktu di aplikasi dengan `cx.Now()` dan `cx.WallTime()`, bukan `time.Now()`, agar tes bisa menggesernya.
- Tunggu pekerjaan dari goroutine lain dengan `app.WaitFor`, `WaitForGone`, atau `WaitUntil`; timeout-nya dalam waktu nyata.
- `nsgotest.WallTime(t0)` mengatur tanggal hari ini, untuk layar yang bergantung padanya.
- `nsgotest.ManualFrames()` menghentikan animasi agar Anda bisa memeriksanya di tengah jalan dengan `Advance`.

## Menjalankan tes

```sh
nsgo test
```

- `-run` memilih tes; `-failfast` berhenti di kegagalan pertama.
- `-junit report.xml` menulis laporan; `-trace` mencetak pembaruan setiap langkah.
- `-bench` menjalankan benchmark; `-json` meneruskan keluaran `go test`.
- `nsgo test . ./cmd/...` menerima pola paket; tanpa pola, ia menguji semua di bawahnya.
- Flag setelah `--` diteruskan ke `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` sebelum path mengatur batas waktu Go untuk tiap paket; `-timeout 0` menonaktifkannya. Jika tidak diatur, Go memakai nilai bawaannya. `-- -timeout=30m` setelah path mengesampingkan nilai tersebut.
- Fuzz dengan `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Sentuh sinyal dan scope hanya dari goroutine aplikasi; dari worker gunakan `cx.Post`. Tes menangkap pelanggaran.

## Menjalankan di platform

Tes yang sama berjalan di jendela nyata, dengan input milik platform:

```sh
nsgo test -target macos
```

Target: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android`, atau `all`.

- `app.Screenshot("en/library")` menyimpan PNG di `.nsgo/test/screenshots/<target>/`. `app.Capture()` mengembalikan gambarnya.
- Jendela tes tidak merebut fokus dari aplikasi yang sedang Anda pakai. `-activate` mengizinkannya, bila tes membutuhkannya.
- Di ponsel, tes dipasang di samping aplikasi Anda dan dihapus setelahnya.
- `-timeout` mengatur tenggat setiap tes, bawaan tiga menit.
- `-env KEY=VALUE` meneruskan variabel ke tes, bahkan di ponsel.
- `nsgotest.Measure()` berjalan pada jam nyata, untuk mengukur kecepatan; `app.Mark` melabeli hasil ukur dan `nsgotest.ProcessMemory()` membaca memori.
- Di dalam tampilan web, `page.SendInput(core.WebClick(...))` mengirim klik dan tombol nyata; `Env.CanSendWebInput` memberi tahu apa yang didukung platform.

Taruh flag NSGo sebelum direktori: `nsgo test -target web ./app`.

## Gambar tanpa jendela

`nsgotest.Render` mengubah gambar kanvas yang direkam menjadi gambar, tanpa jendela, untuk membandingkan piksel:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` memakai metrik teks nyata sistem di desktop.
- `GPUReadPixels` membaca piksel view GPU; GPU perangkat lunak tepat pada satu arsitektur, jadi beri toleransi kecil antar-mesin.
- `nsgotest.NoGPU()` menguji jalur cadangan tanpa GPU.
- `nsgotest.TranslateShader` memeriksa shader terkompilasi untuk setiap backend.

## Widget dan Live Activity

`nsgotest.Widgets(true)` merekam apa yang diterbitkan aplikasi; `app.Widgets()` membaca linimasanya. `nsgotest.LiveActivities(true)` merekam Live Activity; `app.LiveActivities()` membacanya. Memberikan `false` menguji kasus tidak tersedia.

## Laporan media

`app.Play(selector, core.VideoInfo{Duration: time.Second})` melaporkan video telah dimuat. `app.NowPlaying()` membaca apa yang diterbitkan aplikasi ke kontrol media sistem, dan `app.MediaCommand` mengirimkannya perintah.

## Tes TSX

File `*.test.tsx` aplikasi NSGo TSX berjalan bersama tes Go-nya; lihat [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
