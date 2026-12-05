---
title: Аудио и речь
description: Воспроизводите звуки и потоки, выводите PCM, записывайте, показывайте текущее воспроизведение, распознавайте речь и озвучивайте текст.
group: Возможности платформ
order: 67
---

Видео и камера описаны в разделе [Веб-представления, видео и камера](web-views.md).

## Аудио

`audio.LoadSound` загружает короткий звук в память, чтобы воспроизводить его много раз одновременно:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` задаёт `Volume`, `Rate` и `Pan` каждого воспроизведения. `Play` возвращает дескриптор, чтобы изменить или остановить это воспроизведение.
- `audio.NewPlayer` проигрывает длинное аудио потоком, с `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` и `SetMuted`.
- WAV, AAC и MP3 воспроизводятся на платформах Apple, Windows, Android и в вебе; Linux использует GStreamer. `cx.Env().CanPlayAudio()` сообщает, работает ли аудио.
- Браузеры воспроизводят только после нажатия пользователя: загрузите заранее, а воспроизводите по нажатию.

## Зацикленное аудио

`audio.Voice.Loop` повторяет звук. Для музыки со вступлением задайте `audio.PlayerOptions.LoopStart` и вызовите `SetLoop(true)`: последующие проходы начнутся оттуда. Большинство платформ зацикливают без паузы.

## Тайминг аудио

`audio.Now(cx)` — аудиочасы. Там, где `audio.CanSchedule(cx)` равно true (платформы Apple, Linux, веб), `Voice.StartAt` запускает звук в точный момент. `audio.OutputLatency` сообщает задержку вывода.

## Пределы звуков

По умолчанию звук вмещает до 5 секунд и 8 МиБ, всего 64 звука и 32 одновременных воспроизведения. Увеличьте пределы через `audio.SetSoundLimits` до загрузки.

## PCM-аудио по запросу

`audio.NewOutput` воспроизводит сэмплы Float32, которые создаёт приложение, например из декодера или синтезатора. Его функция `Render` работает в аудиопотоке: заполняйте буфер быстро, без блокировок и выделений памяти.

## Выбор микрофона

`microphone.Devices()` перечисляет входы, а `RecordOptions.Device` записывает с одного из них. `WatchDevices` слышит подключения:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Пока входы перечисляет только macOS; в других местах записывается вход по умолчанию.

## Сейчас играет

`cx.SetNowPlaying` показывает текущий трек в Пункте управления macOS, с названием, обложкой, позицией и скоростью. `cx.OnMediaCommand` обрабатывает воспроизведение, паузу и перемотку; `cx.ClearNowPlaying()` убирает его.

## Распознавание речи

`cx.StartSpeech` превращает речь в текст системным распознавателем на macOS, iOS, Android, Windows и в некоторых браузерах. Объявите разрешения на микрофон и распознавание речи.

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

## Озвучивание текста

`cx.Speak` читает текст вслух. Другой `Speak` или `cx.StopSpeaking` прерывают его.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` и `Pitch` — от 0,5 до 2.
- `cx.Voices("ja", ...)` перечисляет установленные голоса.
- `cx.Env().CanSpeak()` сообщает, говорит ли платформа. Мини-программы говорят только в WeChat, с [плагином](building/mini-programs.md#полезно-знать).
