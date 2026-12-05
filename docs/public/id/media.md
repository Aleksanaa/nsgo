---
title: Audio dan suara
description: Putar suara dan stream, render PCM, rekam, tampilkan yang sedang diputar, kenali ucapan, dan bacakan teks.
group: Fitur platform
order: 67
---

Untuk video dan kamera, lihat [Tampilan web, video, dan kamera](web-views.md).

## Audio

`audio.LoadSound` memuat suara pendek ke memori, untuk diputar berkali-kali sekaligus:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` mengatur `Volume`, `Rate`, dan `Pan` setiap pemutaran. `Play` mengembalikan handle untuk mengubah atau menghentikan pemutaran itu.
- `audio.NewPlayer` men-stream audio panjang, dengan `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate`, dan `SetMuted`.
- WAV, AAC, dan MP3 diputar di platform Apple, Windows, Android, dan web; Linux memakai GStreamer. `cx.Env().CanPlayAudio()` memberi tahu apakah audio berfungsi.
- Browser hanya memutar setelah pengguna menekan sesuatu: muat lebih dulu, lalu putar dari sebuah tekanan.

## Audio berulang

`audio.Voice.Loop` mengulang suara. Untuk musik dengan intro, atur `audio.PlayerOptions.LoopStart` dan panggil `SetLoop(true)`: putaran berikutnya dimulai dari sana. Sebagian besar platform mengulang tanpa jeda.

## Timing audio

`audio.Now(cx)` adalah jam audio. Di mana `audio.CanSchedule(cx)` bernilai true (platform Apple, Linux, web), `Voice.StartAt` memulai suara pada waktu yang tepat. `audio.OutputLatency` melaporkan tunda keluaran.

## Batas suara

Secara bawaan satu suara memuat hingga 5 detik dan 8 MiB, dengan 64 suara dan 32 pemutaran yang tumpang tindih. Naikkan dengan `audio.SetSoundLimits` sebelum memuat.

## Audio PCM sesuai permintaan

`audio.NewOutput` memutar sampel Float32 yang dibuat aplikasi Anda, seperti dari dekoder atau synthesizer. Fungsi `Render`-nya berjalan di thread audio: isi buffer dengan cepat, tanpa memblokir atau mengalokasi.

## Memilih mikrofon

`microphone.Devices()` mendaftar input, dan `RecordOptions.Device` merekam dari salah satunya. `WatchDevices` mendengar koneksi:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Saat ini hanya macOS yang mendaftar input; di tempat lain input bawaan yang merekam.

## Sedang diputar

`cx.SetNowPlaying` menampilkan lagu saat ini di Control Center macOS, dengan judul, sampul, posisi, dan kecepatan. `cx.OnMediaCommand` menangani putar, jeda, dan geser; `cx.ClearNowPlaying()` menghapusnya.

## Pengenalan ucapan

`cx.StartSpeech` mengubah ucapan menjadi teks dengan pengenal sistem, di macOS, iOS, Android, Windows, dan beberapa browser. Deklarasikan izin mikrofon dan pengenalan ucapan.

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

`cx.Speak` membacakan teks. `Speak` lain atau `cx.StopSpeaking` memotongnya.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` dan `Pitch` berkisar dari 0,5 hingga 2.
- `cx.Voices("ja", ...)` mendaftar suara yang terpasang.
- `cx.Env().CanSpeak()` memberi tahu apakah platform bisa berbicara. Mini program hanya berbicara di WeChat, dengan sebuah [plugin](building/mini-programs.md#perlu-diketahui).
