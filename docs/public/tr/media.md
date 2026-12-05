---
title: Ses ve konuşma
description: Sesler ve akışlar çalın, PCM üretin, kaydedin, çalanı gösterin, konuşmayı tanıyın ve metni seslendirin.
group: Platform özellikleri
order: 67
---

Video ve kamera için [Web görünümleri, video ve kamera](web-views.md) bölümüne bakın.

## Ses

`audio.LoadSound` kısa bir sesi aynı anda birçok kez çalmak için belleğe yükler:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` her çalmanın `Volume`, `Rate` ve `Pan` değerlerini ayarlar. `Play`, o çalmayı değiştirmek veya durdurmak için bir tanıtıcı döndürür.
- `audio.NewPlayer` uzun sesi `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` ve `SetMuted` ile akış olarak çalar.
- WAV, AAC ve MP3 Apple platformlarında, Windows'ta, Android'de ve web'de çalar; Linux GStreamer kullanır. `cx.Env().CanPlayAudio()` sesin çalışıp çalışmadığını söyler.
- Tarayıcılar yalnızca kullanıcı bir şeye bastıktan sonra çalar: önceden yükleyin, sonra bir basıştan çalın.

## Döngüdeki ses

`audio.Voice.Loop` bir sesi tekrarlar. Girişi olan müzik için `audio.PlayerOptions.LoopStart`'ı ayarlayın ve `SetLoop(true)` çağırın: sonraki turlar oradan başlar. Çoğu platform boşluksuz döngü yapar.

## Ses zamanlaması

`audio.Now(cx)` ses saatidir. `audio.CanSchedule(cx)` true olan yerlerde (Apple platformları, Linux, web) `Voice.StartAt` bir sesi tam bir anda başlatır. `audio.OutputLatency` çıkışın gecikmesini bildirir.

## Ses sınırları

Varsayılan olarak bir ses 5 saniyeye ve 8 MiB'a kadar tutar; 64 ses ve üst üste binen 32 çalma vardır. Yüklemeden önce `audio.SetSoundLimits` ile artırın.

## İsteğe bağlı PCM ses

`audio.NewOutput`, uygulamanızın ürettiği Float32 örnekleri, örneğin bir çözücüden veya sentezleyiciden çalar. `Render` fonksiyonu ses iş parçacığında çalışır: arabelleği engellemeden ve bellek ayırmadan hızlıca doldurun.

## Mikrofon seçmek

`microphone.Devices()` girişleri listeler ve `RecordOptions.Device` birinden kaydeder. `WatchDevices` bağlantıları dinler:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Şimdilik yalnızca macOS girişleri listeler; başka yerlerde varsayılan kaydeder.

## Şimdi çalıyor

`cx.SetNowPlaying`, geçerli parçayı başlığı, kapak görseli, konumu ve hızıyla macOS'un Denetim Merkezi'nde gösterir. `cx.OnMediaCommand` çalma, duraklatma ve sarma işlemlerini işler; `cx.ClearNowPlaying()` onu kaldırır.

## Konuşma tanıma

`cx.StartSpeech`, macOS, iOS, Android, Windows ve bazı tarayıcılarda sistemin tanıyıcısıyla konuşmayı metne dönüştürür. Mikrofon ve konuşma tanıma izinlerini bildirin.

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

## Metni seslendirmek

`cx.Speak` metni yüksek sesle okur. Başka bir `Speak` veya `cx.StopSpeaking` onu keser.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` ve `Pitch` 0,5 ile 2 arasındadır.
- `cx.Voices("ja", ...)` kurulu sesleri listeler.
- `cx.Env().CanSpeak()` platformun konuşup konuşmadığını söyler. Mini programlar yalnızca WeChat'te, bir [eklentiyle](building/mini-programs.md#bilmekte-fayda-var) konuşur.
