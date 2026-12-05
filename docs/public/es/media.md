---
title: Audio y voz
description: Reproduce sonidos y streams, genera PCM, graba, muestra lo que suena, reconoce la voz y lee texto en voz alta.
group: Funciones de plataforma
order: 67
---

Para vídeo y la cámara, consulta [Vistas web, vídeo y cámara](web-views.md).

## Audio

`audio.LoadSound` carga un sonido corto en memoria, para reproducirlo muchas veces a la vez:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` fija el `Volume`, el `Rate` y el `Pan` de cada reproducción. `Play` devuelve un manejador para cambiar o detener esa reproducción.
- `audio.NewPlayer` reproduce audio largo en streaming, con `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` y `SetMuted`.
- WAV, AAC y MP3 se reproducen en plataformas Apple, Windows, Android y la web; Linux usa GStreamer. `cx.Env().CanPlayAudio()` dice si funciona el audio.
- Los navegadores solo reproducen después de que el usuario pulse algo: carga antes y reproduce desde una pulsación.

## Audio en bucle

`audio.Voice.Loop` repite un sonido. Para música con introducción, fija `audio.PlayerOptions.LoopStart` y llama a `SetLoop(true)`: las pasadas siguientes empiezan ahí. La mayoría de plataformas repiten sin cortes.

## Sincronía del audio

`audio.Now(cx)` es el reloj de audio. Donde `audio.CanSchedule(cx)` es true (plataformas Apple, Linux, la web), `Voice.StartAt` inicia un sonido en un momento exacto. `audio.OutputLatency` informa del retardo de la salida.

## Límites de sonido

Por defecto, un sonido dura hasta 5 segundos y 8 MiB, con 64 sonidos y 32 reproducciones simultáneas. Súbelos con `audio.SetSoundLimits` antes de cargar.

## Extraer audio PCM

`audio.NewOutput` reproduce las muestras Float32 que genera tu app, como las de un decodificador o sintetizador. Su función `Render` corre en el hilo de audio: llena el búfer rápido, sin bloquear ni reservar memoria.

## Elegir un micrófono

`microphone.Devices()` lista las entradas, y `RecordOptions.Device` graba desde una. `WatchDevices` oye las conexiones:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Por ahora solo macOS lista las entradas; en otros sitios graba la predeterminada.

## Reproduciendo ahora

`cx.SetNowPlaying` muestra la pista actual en el Centro de control de macOS, con su título, carátula, posición y velocidad. `cx.OnMediaCommand` gestiona reproducir, pausar y buscar; `cx.ClearNowPlaying()` la quita.

## Reconocimiento de voz

`cx.StartSpeech` convierte voz en texto con el reconocedor del sistema, en macOS, iOS, Android, Windows y algunos navegadores. Declara los permisos de micrófono y de voz.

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

## Leer texto en voz alta

`cx.Speak` lee un texto en voz alta. Otro `Speak` o `cx.StopSpeaking` lo interrumpen.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` y `Pitch` van de 0,5 a 2.
- `cx.Voices("ja", ...)` lista las voces instaladas.
- `cx.Env().CanSpeak()` dice si la plataforma habla. Los miniprogramas solo hablan en WeChat, con un [plugin](building/mini-programs.md#conviene-saber).
