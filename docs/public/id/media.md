---
title: Audio dan suara
description: Putar dan ulangi suara serta stream, render PCM, rekam dari mikrofon pilihan, tampilkan yang sedang diputar, kenali ucapan, dan bacakan teks.
group: Fitur platform
order: 69
---

## Audio

Paket `audio` memutar suara pendek yang didekode sekali ke memori (`audio.LoadSound`) dan audio panjang yang di-stream (`audio.NewPlayer`) jika `cx.Env().CanPlayAudio()` bernilai true; di tempat lain panggilan gagal dengan `audio.Unavailable`.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` mengatur `Volume` per pemutaran (0 hingga 1, 0 dianggap 1), `Rate` (0.5 hingga 2, 0 dianggap 1), dan `Pan` (-1 penuh ke kiri hingga 1 penuh ke kanan, 0 di tengah); nilai di luar rentang tersebut dijepit dan NaN memakai nilai default. `Sound.Stop` menghentikan semua pemutaran suara tersebut dan `Close` membebaskannya, sebagaimana dilakukan cakupan pemiliknya saat dibuang. `Player` mendukung `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop`, dan `Close`. macOS, iOS, Windows, Linux, Android, dan web sudah memutar audio saat ini. Backend Apple, Windows, dan peramban mendukung WAV, AAC, dan MP3. Linux menggunakan codec GStreamer, dan pemutar stream-nya memutar pada 1×. Android menjeda pemutar saat tampilannya meninggalkan layar dan membatasi setiap suara terdekode hingga 1 MiB. tvOS, watchOS, HarmonyOS, dan mini program masih melaporkan `CanPlayAudio` false.

Peramban memerlukan gestur pengguna untuk pemutaran yang terdengar. Muat suara pendek lebih awal, lalu panggil `Sound.Play` setelah klik, ketukan, atau penekanan tombol. Suara yang diputar sebelum gestur akan senyap. Callback `Play` milik pemutar menerima `audio.NotAllowed` jika peramban memblokir pemutaran. Coba lagi dari gestur pengguna.

`Sound.Play` mengembalikan `audio.Playback`, yang di macOS, iOS, Windows, Linux, dan web dapat mengatur volume dan lajunya sendiri atau berhenti secara independen. `Ended()` bersifat reaktif dan menjadi true saat pemutaran itu selesai, berhenti, tergeser oleh batas suara, atau tidak dapat dimulai. Backend tanpa kontrol individual mengembalikan handle yang sudah berakhir.

Di iOS, engine audio milik pustaka sendiri yang memutar di luar `audio` dan `Video`, seperti `AudioQueue`, memegang satu-satunya sesi audio aplikasi dengan `audio.HoldSession(core.AudioSessionPlayback)` selama memutar dan memanggil pelepas yang dikembalikan saat berhenti. Fungsi ini menerima tingkat yang sama dengan `AudioSession` milik pemutar, di samping video, pemutar, dan rekaman aplikasi, sehingga `AudioSessionPlayback` dan `AudioSessionMixWithOthers` tetap memutar dengan sakelar Ring/Silent dalam posisi senyap. Di tempat lain, fungsi ini tidak memegang apa pun.

Gunakan `audio.Voice{Muted: true}` untuk memulai efek tanpa suara dan `playback.SetVolume(0)` untuk membisukan efek yang sedang aktif. Untuk audio panjang, `audio.NewPlayer` men-stream sebuah sumber dan `player.SetMuted(true)` membisukan output selama pemutaran berlanjut. Membatalkan bisu memulihkan volume yang dikonfigurasi pada pemutar. `Voice.Volume` dan `Player.SetVolume` menggunakan nol untuk volume penuh default.

## Audio berulang

Atur `audio.Voice.Loop` untuk mengulang pemutaran suara hingga `Stop` atau `Close`. Untuk musik yang di-stream, atur `audio.PlayerOptions.LoopStart` dan panggil `SetLoop(true)`. Putaran pertama mencakup intro. Putaran berikutnya dimulai dari offset. Offset nol mengulang seluruh trek.

Di macOS 14 dan iOS 17 atau lebih baru, trek terbatas menggunakan antrean native untuk menyiapkan setiap pengulangan sebelum pengulangan saat ini berakhir. Versi Apple sebelumnya melakukan seek ke awal loop saat putaran saat ini berakhir, dengan jeda singkat. Di Linux dan web, pemutar yang mengulang mendekode trek hingga 32 MiB dan 5 menit ke memori, sekitar 23 MB per menit, dan mengulangnya tanpa jeda. Di Linux, trek yang lebih besar atau lebih panjang di-stream melalui dekodernya sendiri dan juga diulang tanpa jeda; di web pemutar melakukan seek kembali di akhir, dengan jeda singkat. Di Windows dan Android, loop dengan titik awal melakukan seek kembali ke titik tersebut di akhir, dengan jeda singkat. Di web, pemutar yang mengulang pada laju selain 1 juga melakukan seek kembali di akhir, karena pemutaran tanpa jeda milik peramban akan menggeser nada mengikuti laju. Di web, pemutar yang mengulang, seperti suara, hanya diputar setelah pengguna menekan sesuatu di halaman, dan gagal dengan `NotAllowed` sebelum itu.

## Pengaturan waktu audio

Gunakan `audio.Now(cx)` sebagai jam untuk pemutaran berwaktu. Atur `audio.Voice.StartAt` ke waktu di masa depan saat `audio.CanSchedule(cx)` bernilai true. Panggil `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` untuk rute output yang aktif. macOS, iOS, Linux, dan web mendukung awal berwaktu; di Windows dan Android `CanSchedule` bernilai false dan `StartAt` langsung diputar. Nilai `known` pada callback menyatakan apakah rute melaporkan latensi, yang tidak dilakukan oleh Windows dan Android.

## Batas suara

Gunakan `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` sebelum memuat suara untuk mengubah batas engine. `MaxEncodedBytes`, `MaxDecodedBytes`, dan `MaxPlaybacks` juga dapat diatur. Kolom bernilai nol menggunakan default 8 MiB terenkode dan 5 detik per suara, 64 sumber, 16 MiB terdekode untuk semua suara, dan 32 pemutaran yang tumpang tindih per output. Suara yang sudah ada tetap dimuat dan dihitung terhadap batas baru. Cakupan yang dibatasi mempertahankan batas default dalam anggaran engine. SoundPool Android memutar paling banyak 32 suara sekaligus dan mendekode paling banyak 1 MiB dari masing-masing, apa pun batasnya.

## Menarik audio PCM

Gunakan `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` untuk memutar PCM Float32 berselang-seling (*interleaved*) yang didekode atau disintesis oleh aplikasi Anda. `Start` mulai menarik sampel, `Pause` menghentikan penarikan, dan cakupan pemilik menutup output saat cakupan itu berakhir. macOS, iOS, Android, Windows, Linux, dan web mendukung stream ini. Target lain mengembalikan `audio.ErrUnsupported`.

`Render` mengembalikan jumlah frame yang diisinya. Fungsi ini berjalan di thread audio dan harus menghindari pemblokiran, alokasi, dan akses graf. Pengisian yang kurang memutar keheningan untuk sisanya dan menambah `Underruns`. `Position` mengembalikan hitungan frame monoton dan waktu host pada frame tersebut. Gunakan `Flush` untuk membuang frame yang tertunda dan `Latency` untuk membaca latensi buffer. Perubahan rute dan interupsi menjeda output dan memanggil `OnInterrupt` di engine. Aplikasi dapat melanjutkannya dengan `Start`.

## Now Playing

Gunakan `cx.SetNowPlaying(core.NowPlaying{...})` untuk menampilkan media aplikasi saat ini di Control Center dan bilah menu macOS. Sediakan `Title`, `Artist`, `Album`, dan `Artwork` opsional sebagai `*core.ImageSource`. `Duration` nol berarti siaran langsung. Berikan `Position` saat ini dan `Rate` pemutaran (nol saat dijeda, satu pada kecepatan normal). Publikasikan lagi saat trek, posisi, atau laju berubah. Sistem memajukan posisi di antara panggilan.

Cantumkan kontrol transport yang didukung di `Commands`, seperti `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause`, dan `core.MediaSeek`. Tangani permintaan dengan `cx.OnMediaCommand`. Callback menerima `Kind` perintah dan, untuk seek, `Position` yang diminta. Handler hidup yang terbaru menerima perintah. Panggil `cx.ClearNowPlaying()` saat aplikasi selesai memutar. Selama aplikasi memublikasikan secara manual, video terkontrol di macOS menangguhkan publikasinya sendiri. Periksa `cx.Env().CanShowNowPlaying()` untuk dukungan platform.

## Pengenalan ucapan

`cx.StartSpeech` mengenali ucapan dengan pengenal (*recognizer*) sistem jika `cx.Env().CanRecognizeSpeech()` menyatakan pengenal itu ada (macOS, iOS, Android, Windows, dan peramban yang menyediakan `SpeechRecognition` atau `webkitSpeechRecognition`), dan menjawab dengan transkrip saat transkrip itu berubah. Di platform Apple, deklarasikan `NSMicrophoneUsageDescription` dan `NSSpeechRecognitionUsageDescription` di `apple.info`; di Android tambahkan `RECORD_AUDIO` ke `android.permissions`. Dalam pengujian headless, `app.Speech` menyimpan `nsgotest.SpeechSession` selama pengenalan aktif. Gunakan `app.HearSpeech` dan `app.EndSpeech` untuk mengirimkan hasil.

```go
session, err := cx.StartSpeech(core.SpeechOptions{
	Lang:    "en-US",
	Interim: true,
	OnResult: func(text string, final bool) {
		transcript.Set(text)
	},
})
if err == nil {
	defer session.Stop()
}
```

## Membacakan teks

`cx.Speak` membacakan teks dengan suara sistem untuk sebuah bahasa jika `cx.Env().CanSpeak()` menyatakan platform dapat berbicara: macOS, iOS, tvOS, Android, Windows, web, dan Linux dengan speech-dispatcher. Hanya satu ujaran yang diucapkan pada satu waktu: `Speak` lain memotong ujaran yang sedang diucapkan, begitu pula `cx.StopSpeaking` dan berakhirnya cakupan yang mengucapkannya. `done` mendengar sekali bagaimana ujaran itu berakhir: selesai, dihentikan, atau gagal dengan `core.SpeakError`, seperti `core.SpeakLanguageUnavailable` saat tidak ada suara terpasang yang mengucapkan bahasa tersebut.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` dan `Pitch` berkisar dari 0.5 hingga 2, dengan 1 sebagai nilai asli suara. `cx.Voices("ja", ...)` mencantumkan suara yang terpasang untuk sebuah bahasa, sehingga aplikasi dapat meminta pengguna memasang suara yang belum ada atau membiarkan mereka memilih salah satunya, yang `ID`-nya dimasukkan ke `core.Voice`. Peramban hanya berbicara setelah pengguna menekan sesuatu di halaman, dan gagal dengan `core.SpeakNotAllowed` sebelum itu.
