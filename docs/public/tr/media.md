---
title: Ses ve konuşma
description: Sesleri ve akışları çalıp döngüye alın, PCM üretin, seçilen mikrofondan kaydedin, çalanı gösterin, konuşmayı tanıyın ve metni sesli okuyun.
group: Platform özellikleri
order: 69
---

## Ses

`audio` paketi, `cx.Env().CanPlayAudio()`'nun true olduğu yerde belleğe bir kez çözülen kısa sesleri (`audio.LoadSound`) ve akışla gelen uzun sesleri (`audio.NewPlayer`) çalar; başka yerlerde çağrılar `audio.Unavailable` ile başarısız olur.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` oynatma başına `Volume` (0'dan 1'e, 0 1 olarak), `Rate` (0.5'ten 2'ye, 0 1 olarak) ve `Pan` (tamamen sol için -1'den tamamen sağ için 1'e, 0 ortada) ayarlar; bu aralıkların dışındaki değerler sınırlanır ve NaN varsayılanı alır. `Sound.Stop` sesin tüm oynatmalarını durdurur ve `Close` onu serbest bırakır; sahip kapsamı atıldığında da aynısını yapar. `Player`; `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` ve `Close`'u destekler. Bugün macOS, iOS, Windows, Linux, Android ve web ses çalar. Apple, Windows ve tarayıcı arka uçları WAV, AAC ve MP3'ü destekler. Linux GStreamer kodeklerini kullanır ve akış oynatıcısı 1× hızda çalar. Android, görünümü ekrandan ayrıldığında bir oynatıcıyı duraklatır ve her çözülmüş sesi 1 MiB ile sınırlar. tvOS, watchOS, HarmonyOS ve mini programlar hâlâ `CanPlayAudio` için false bildirir.

Tarayıcılar duyulabilir oynatma için bir kullanıcı hareketi gerektirir. Kısa sesleri önceden yükleyin, ardından bir tıklama, dokunma veya tuş basışından sonra `Sound.Play`'i çağırın. Bir hareketten önce çalınan bir ses sessizdir. Tarayıcı oynatmayı engellerse bir oynatıcının `Play` geri çağırması `audio.NotAllowed` alır. Bir kullanıcı hareketinden yeniden deneyin.

`Sound.Play`, macOS, iOS, Windows, Linux ve web'de kendi ses düzeyini ve hızını ayarlayabilen veya bağımsız olarak durabilen bir `audio.Playback` döndürür. `Ended()` tepkiseldir ve o oynatma bittiğinde, durduğunda, ses sınırı tarafından yerinden edildiğinde veya başlayamadığında true olur. Tek tek denetimleri olmayan arka uçlar bitmiş bir tanıtıcı döndürür.

iOS'ta, `audio` ve `Video` dışında çalan, bir kitaplığın kendine ait ses motoru (örneğin bir `AudioQueue`), çalarken uygulamanın tek ses oturumunu `audio.HoldSession(core.AudioSessionPlayback)` ile tutar ve durduğunda döndürülen serbest bırakma işlevini çağırır. Bir oynatıcının `AudioSession`'ının aldığı düzeyleri, uygulamanın videoları, oynatıcıları ve kayıtlarının yanında alır; böylece `AudioSessionPlayback` ve `AudioSessionMixWithOthers`, Zil/Sessiz anahtarı sessizdeyken de çalmaya devam eder. Başka yerlerde hiçbir şey tutmaz.

Bir efekti sessiz başlatmak için `audio.Voice{Muted: true}`, etkin bir efekti susturmak için `playback.SetVolume(0)` kullanın. Uzun sesler için `audio.NewPlayer` bir kaynağı akış olarak iletir ve `player.SetMuted(true)` oynatma devam ederken çıkışı susturur. Sesi açmak oynatıcının yapılandırılmış ses düzeyini geri yükler. `Voice.Volume` ve `Player.SetVolume`, varsayılan tam ses düzeyi için sıfırı kullanır.

## Döngüdeki ses

Bir ses oynatmasını `Stop` veya `Close`'a kadar yinelemek için `audio.Voice.Loop`'u ayarlayın. Akışla gelen müzik için `audio.PlayerOptions.LoopStart`'ı ayarlayın ve `SetLoop(true)`'yu çağırın. İlk geçiş girişi içerir. Sonraki geçişler ofsette başlar. Sıfır bir ofset tüm parçayı yineler.

macOS 14 ve iOS 17 veya sonrasında sonlu bir parça, geçerli yineleme bitmeden her yinelemeyi hazırlamak için yerel kuyruğu kullanır. Daha eski Apple sürümleri, geçerli geçiş bittiğinde kısa bir boşlukla döngü başlangıcına sarar. Linux'ta ve web'de döngüdeki bir oynatıcı, 32 MiB ve 5 dakikaya kadar olan bir parçayı belleğe çözer (dakikada yaklaşık 23 MB) ve boşluksuz yineler. Linux'ta daha büyük veya daha uzun bir parça kendi çözücüsü üzerinden akar ve o da boşluksuz yinelenir; web'de ise sonunda kısa bir boşlukla geri sarar. Windows'ta ve Android'de başlangıcı olan bir döngü, sonunda kısa bir boşlukla ona geri sarar. Web'de 1 dışında bir hızdaki döngüdeki bir oynatıcı da sonunda geri sarar, çünkü tarayıcının boşluksuz oynatması perdeyi hızla birlikte kaydırırdı. Web'de döngüdeki bir oynatıcı, bir ses gibi, yalnızca kullanıcı sayfada bir şeye bastıktan sonra çalar ve öncesinde `NotAllowed` ile başarısız olur.

## Ses zamanlaması

Zamanlanmış oynatma için saat olarak `audio.Now(cx)`'i kullanın. `audio.CanSchedule(cx)` true olduğunda `audio.Voice.StartAt`'i gelecekteki bir zamana ayarlayın. Etkin çıkış rotası için `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })`'i çağırın. macOS, iOS, Linux ve web zamanlanmış başlatmaları destekler; Windows'ta ve Android'de `CanSchedule` false'tur ve bir `StartAt` hemen çalar. Geri çağırmanın `known` değeri, rotanın bir gecikme bildirip bildirmediğini söyler; Windows ve Android bildirmez.

## Ses sınırları

Motorun sınırlarını değiştirmek için sesleri yüklemeden önce `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` kullanın. `MaxEncodedBytes`, `MaxDecodedBytes` ve `MaxPlaybacks` de ayarlanabilir. Sıfır alanlar varsayılanları kullanır: ses başına 8 MiB kodlanmış ve 5 saniye, 64 kaynak, tüm seslerde toplam 16 MiB çözülmüş ve çıkış başına 32 örtüşen oynatma. Mevcut sesler yüklü kalır ve yeni sınırlara dahil edilir. Kısıtlı kapsamlar varsayılan sınırları motorun bütçesi içinde tutar. Android'in SoundPool'u, sınırlar ne olursa olsun aynı anda en fazla 32 ses çalar ve her birinin en fazla 1 MiB'ını çözer.

## PCM sesi çekme

Uygulamanızın çözdüğü veya sentezlediği iç içe geçmiş (interleaved) Float32 PCM'i çalmak için `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` kullanın. `Start` örnekleri çekmeye başlar, `Pause` çekmeleri durdurur ve sahip kapsam giderken çıkışı kapatır. macOS, iOS, Android, Windows, Linux ve web bu akışı destekler. Diğer hedefler `audio.ErrUnsupported` döndürür.

`Render` doldurduğu kare sayısını döndürür. Ses iş parçacığında çalışır ve engellemeden, bellek ayırmadan ve grafiğe erişmekten kaçınmalıdır. Eksik bir doldurma, kalan kısım için sessizlik çalar ve `Underruns` değerini artırır. `Position` monoton kare sayısını ve o karedeki ana makine zamanını döndürür. Bekleyen kareleri atmak için `Flush`, arabellek gecikmesini okumak için `Latency` kullanın. Yönlendirme değişiklikleri ve kesintiler çıkışı duraklatır ve motorda `OnInterrupt`'ı çağırır. Uygulama onu `Start` ile sürdürebilir.

## Şimdi Oynatılıyor

Uygulamanın geçerli medyasını macOS'un Denetim Merkezi'nde ve menü çubuğunda göstermek için `cx.SetNowPlaying(core.NowPlaying{...})` kullanın. `Title`, `Artist`, `Album` ve isteğe bağlı olarak `*core.ImageSource` biçiminde `Artwork` verin. Sıfır bir `Duration` canlı yayın anlamına gelir. Geçerli `Position`'ı ve oynatma `Rate`'ini (duraklatılmışken sıfır, normal hızda bir) verin. Parça, konum veya hız değiştiğinde yeniden yayımlayın. Sistem çağrılar arasında konumu ilerletir.

Desteklenen aktarım denetimlerini `Commands` içinde listeleyin; örneğin `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` ve `core.MediaSeek`. İstekleri `cx.OnMediaCommand` ile işleyin. Geri çağırma komutun `Kind` değerini ve bir sarma (seek) için istenen `Position`'ı alır. Komutları en yeni canlı işleyici alır. Uygulama oynatmayı bitirdiğinde `cx.ClearNowPlaying()`'i çağırın. Uygulama elle yayımlarken macOS'taki denetimli videolar kendi yayımlarını askıya alır. Platform desteği için `cx.Env().CanShowNowPlaying()`'i denetleyin.

## Konuşma tanıma

`cx.StartSpeech`, `cx.Env().CanRecognizeSpeech()`'in var olduğunu söylediği yerde (macOS, iOS, Android, Windows ve `SpeechRecognition` veya `webkitSpeechRecognition` sunan tarayıcılar) konuşmayı sistemin tanıyıcısıyla tanır ve döküm değiştikçe onunla yanıt verir. Apple platformlarında `apple.info` içinde `NSMicrophoneUsageDescription` ve `NSSpeechRecognitionUsageDescription` bildirin; Android'de `android.permissions`'a `RECORD_AUDIO` ekleyin. Başsız bir testte, tanıma etkinken `app.Speech` bir `nsgotest.SpeechSession` tutar. Sonuçları iletmek için `app.HearSpeech` ve `app.EndSpeech` kullanın.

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

## Metin seslendirme

`cx.Speak`, `cx.Env().CanSpeak()`'in platformun konuştuğunu söylediği yerde bir dil için metni sistemin sesiyle yüksek sesle okur: macOS, iOS, tvOS, Android, Windows, web ve speech-dispatcher bulunan Linux. Aynı anda tek bir söyleyiş konuşur: başka bir `Speak` konuşmakta olanı keser; `cx.StopSpeaking` ve onu söyleyen kapsamın sonu da keser. `done` nasıl bittiğini bir kez duyar: bitti, durduruldu veya bir `core.SpeakError` ile başarısız oldu; örneğin yüklü hiçbir ses dili konuşmadığında `core.SpeakLanguageUnavailable`.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` ve `Pitch` 0.5'ten 2'ye kadar gider; 1 sesin kendi değeridir. `cx.Voices("ja", ...)` bir dil için yüklü sesleri listeler; böylece uygulama kullanıcıdan eksik olan bir sesi yüklemesini isteyebilir veya `ID`'si `core.Voice` içine giden bir sesi seçmesine izin verebilir. Tarayıcılar yalnızca kullanıcı sayfada bir şeye bastıktan sonra konuşur ve öncesinde `core.SpeakNotAllowed` ile başarısız olur.
