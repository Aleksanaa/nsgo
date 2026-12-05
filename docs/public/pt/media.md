---
title: Áudio e fala
description: Toque sons e streams, renderize PCM, grave, mostre o que está tocando, reconheça fala e leia texto em voz alta.
group: Recursos de plataforma
order: 67
---

Para vídeo e câmera, veja [Visualizações web, vídeo e câmera](web-views.md).

## Áudio

`audio.LoadSound` carrega um som curto na memória, para tocá-lo muitas vezes ao mesmo tempo:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` define `Volume`, `Rate` e `Pan` de cada reprodução. `Play` retorna um handle para mudar ou parar essa reprodução.
- `audio.NewPlayer` transmite áudio longo, com `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` e `SetMuted`.
- WAV, AAC e MP3 tocam nas plataformas Apple, Windows, Android e na web; o Linux usa GStreamer. `cx.Env().CanPlayAudio()` diz se o áudio funciona.
- Navegadores só tocam depois que o usuário toca em algo: carregue antes e toque a partir de um toque.

## Áudio em loop

`audio.Voice.Loop` repete um som. Para música com introdução, defina `audio.PlayerOptions.LoopStart` e chame `SetLoop(true)`: as passagens seguintes começam ali. A maioria das plataformas faz o loop sem pausa.

## Sincronia de áudio

`audio.Now(cx)` é o relógio de áudio. Onde `audio.CanSchedule(cx)` é true (plataformas Apple, Linux, web), `Voice.StartAt` inicia um som em um instante exato. `audio.OutputLatency` informa o atraso da saída.

## Limites de som

Por padrão, um som guarda até 5 segundos e 8 MiB, com 64 sons e 32 reproduções sobrepostas. Aumente-os com `audio.SetSoundLimits` antes de carregar.

## Áudio PCM sob demanda

`audio.NewOutput` toca amostras Float32 que o seu app gera, como de um decodificador ou sintetizador. Sua função `Render` roda na thread de áudio: preencha o buffer rápido, sem bloquear nem alocar.

## Escolher um microfone

`microphone.Devices()` lista as entradas, e `RecordOptions.Device` grava de uma delas. `WatchDevices` ouve as conexões:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Por enquanto só o macOS lista entradas; nos demais, grava a padrão.

## Tocando agora

`cx.SetNowPlaying` mostra a faixa atual na Central de Controle do macOS, com título, capa, posição e velocidade. `cx.OnMediaCommand` trata tocar, pausar e avançar; `cx.ClearNowPlaying()` a remove.

## Reconhecimento de fala

`cx.StartSpeech` transforma fala em texto com o reconhecedor do sistema, no macOS, iOS, Android, Windows e alguns navegadores. Declare as permissões de microfone e de reconhecimento de fala.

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

## Ler texto em voz alta

`cx.Speak` lê um texto em voz alta. Outro `Speak` ou `cx.StopSpeaking` o interrompe.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` e `Pitch` vão de 0,5 a 2.
- `cx.Voices("ja", ...)` lista as vozes instaladas.
- `cx.Env().CanSpeak()` diz se a plataforma fala. Miniprogramas só falam no WeChat, com um [plugin](building/mini-programs.md#bom-saber).
