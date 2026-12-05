---
title: Tampilan web, video, dan kamera
description: Tampilkan halaman web, putar video, dan pratinjau kamera di dalam aplikasi.
group: Konsep inti
order: 25
---

## Tampilan web

`core.WebView` menampilkan halaman web atau HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Pasang `core.Ref` untuk memanggil `Load`, `Reload`, `GoBack`, `GoForward`, dan `Evaluate`.
- `OnNavigationStateChange` melaporkan URL, judul, dan riwayat.
- `UserAgent` mengganti user agent; `UserAgentSuffix` menambahkan ke belakangnya.
- `InjectedJavaScriptBeforeContent` menjalankan skrip sebelum skrip halaman.

tvOS dan mini program tidak punya tampilan web: di sana `cx.Env().HasWebView()` bernilai false, dan view melaporkan galat lewat `OnError`. Tampilkan hal lain di target tersebut.

### Izin dan batasan

- **Kamera dan mikrofon**: atur `Media` ke `core.WebCamera`, `core.WebMicrophone`, atau keduanya, lalu deklarasikan izinnya di `nsgo.yaml` ([izin](permissions.md)).
- **Apa yang boleh dimuat halaman**: `Subresources` membatasi skrip, gambar, dan permintaan, seperti `&core.WebSubresources{Schemes: []string{"data"}}` untuk HTML yang tidak Anda tulis.
- **Popup**: `OnOpenWindow` menerima permintaan jendela baru; buka URL sendiri atau abaikan.
- **Unduhan**: `OnDownload` menyimpan file ke folder data aplikasi; tanpanya, unduhan dibatalkan.
- **Suara**: `Muted` membisukan halaman.
- **Tata letak ponsel**: `Mobile` menampilkan halaman seperti di ponsel, di desktop.

## Video

`core.Video` memutar file atau URL di pemutar platform.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate`, dan `Muted` mengendalikan pemutaran; bentuk `Func`-nya mengikuti sinyal. `OnPlay` dan `OnPause` melaporkan kontrol bawaan, jadi jaga state Anda tetap sinkron.
- `OnLoad` memberi `VideoInfo`, seperti apakah kecepatan bisa diubah.
- `Headers` mengirim header HTTP, seperti `Referer`, di Android, platform Apple, dan Linux.
- `AudioSource` memutar suara dari file terpisah di platform Apple.
- Video transparan berfungsi dengan HEVC alpha di platform Apple, WebM VP9 alpha di Linux dan browser yang mendukung. Bila alpha tidak bisa dipertahankan, `OnError` menerima `*core.MediaError` dengan `core.MediaErrorAlphaUnsupported`.

Di Linux, video butuh plug-in GStreamer, termasuk `scaletempo` untuk mengubah kecepatan dan `souphttpsrc` untuk HTTP.

## Pratinjau kamera

`core.CameraPreview` menampilkan kamera langsung di dalam tata letak Anda, di macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` memilih salah satu dari `cx.Env().Cameras()`; kosong berarti kamera bawaan.
- Ia meminta izin kamera pertama kali, yang butuh `NSCameraUsageDescription` di `apple.info`. Penolakan sampai ke `OnError` dengan `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` memberi tahu apakah platform mendukungnya.
