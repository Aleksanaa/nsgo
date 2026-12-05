---
title: Audio e voce
description: Riproduci suoni e flussi, genera PCM, registra, mostra cosa è in riproduzione, riconosci la voce e leggi il testo ad alta voce.
group: Funzionalità di piattaforma
order: 67
---

Per video e fotocamera, vedi [Viste web, video e fotocamera](web-views.md).

## Audio

`audio.LoadSound` carica un suono breve in memoria, per riprodurlo molte volte contemporaneamente:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` imposta `Volume`, `Rate` e `Pan` di ogni riproduzione. `Play` restituisce un handle per cambiare o fermare quella riproduzione.
- `audio.NewPlayer` riproduce in streaming audio lungo, con `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` e `SetMuted`.
- WAV, AAC e MP3 si riproducono sulle piattaforme Apple, Windows, Android e web; Linux usa GStreamer. `cx.Env().CanPlayAudio()` dice se l'audio funziona.
- I browser riproducono solo dopo che l'utente ha premuto qualcosa: carica in anticipo, poi riproduci da una pressione.

## Audio in loop

`audio.Voice.Loop` ripete un suono. Per una musica con introduzione, imposta `audio.PlayerOptions.LoopStart` e chiama `SetLoop(true)`: i passaggi successivi partono da lì. La maggior parte delle piattaforme va in loop senza pause.

## Tempistica audio

`audio.Now(cx)` è l'orologio audio. Dove `audio.CanSchedule(cx)` è true (piattaforme Apple, Linux, web), `Voice.StartAt` avvia un suono in un istante preciso. `audio.OutputLatency` riporta il ritardo dell'uscita.

## Limiti dei suoni

Per impostazione predefinita un suono contiene fino a 5 secondi e 8 MiB, con 64 suoni e 32 riproduzioni sovrapposte. Aumentali con `audio.SetSoundLimits` prima di caricare.

## Audio PCM su richiesta

`audio.NewOutput` riproduce campioni Float32 generati dalla tua app, come da un decoder o un sintetizzatore. La sua funzione `Render` gira sul thread audio: riempi il buffer in fretta, senza bloccare né allocare.

## Scegliere un microfono

`microphone.Devices()` elenca gli ingressi, e `RecordOptions.Device` registra da uno di essi. `WatchDevices` ascolta le connessioni:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Per ora solo macOS elenca gli ingressi; altrove registra quello predefinito.

## In riproduzione

`cx.SetNowPlaying` mostra il brano corrente nel Centro di Controllo di macOS, con titolo, copertina, posizione e velocità. `cx.OnMediaCommand` gestisce riproduzione, pausa e spostamento; `cx.ClearNowPlaying()` lo rimuove.

## Riconoscimento vocale

`cx.StartSpeech` trasforma la voce in testo con il riconoscitore del sistema, su macOS, iOS, Android, Windows e alcuni browser. Dichiara i permessi di microfono e riconoscimento vocale.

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

## Leggere il testo ad alta voce

`cx.Speak` legge un testo ad alta voce. Un altro `Speak` o `cx.StopSpeaking` lo interrompe.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` e `Pitch` vanno da 0,5 a 2.
- `cx.Voices("ja", ...)` elenca le voci installate.
- `cx.Env().CanSpeak()` dice se la piattaforma parla. I miniprogrammi parlano solo su WeChat, con un [plugin](building/mini-programs.md#buono-a-sapersi).
