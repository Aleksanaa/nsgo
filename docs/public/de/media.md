---
title: Audio und Sprache
description: Töne und Streams abspielen, PCM rendern, aufnehmen, die aktuelle Wiedergabe zeigen, Sprache erkennen und Text sprechen.
group: Plattformfunktionen
order: 67
---

Für Video und die Kamera siehe [Webansichten, Video und Kamera](web-views.md).

## Audio

`audio.LoadSound` lädt einen kurzen Ton in den Speicher, um ihn viele Male gleichzeitig abzuspielen:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` setzt `Volume`, `Rate` und `Pan` jeder Wiedergabe. `Play` gibt ein Handle zurück, um diese Wiedergabe zu ändern oder zu stoppen.
- `audio.NewPlayer` streamt langes Audio, mit `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` und `SetMuted`.
- WAV, AAC und MP3 spielen auf Apple-Plattformen, Windows, Android und im Web; Linux nutzt GStreamer. `cx.Env().CanPlayAudio()` sagt, ob Audio funktioniert.
- Browser spielen erst ab, nachdem der Nutzer etwas gedrückt hat: Lade vorab und spiele dann aus einem Druck.

## Audio in Schleife

`audio.Voice.Loop` wiederholt einen Ton. Für Musik mit Intro setze `audio.PlayerOptions.LoopStart` und rufe `SetLoop(true)` auf: Spätere Durchläufe beginnen dort. Die meisten Plattformen schleifen ohne Lücke.

## Audio-Timing

`audio.Now(cx)` ist die Audio-Uhr. Wo `audio.CanSchedule(cx)` true ist (Apple-Plattformen, Linux, Web), startet `Voice.StartAt` einen Ton zu einem genauen Zeitpunkt. `audio.OutputLatency` meldet die Verzögerung der Ausgabe.

## Ton-Grenzen

Standardmäßig fasst ein Ton bis zu 5 Sekunden und 8 MiB, mit 64 Tönen und 32 überlappenden Wiedergaben. Erhöhe sie vor dem Laden mit `audio.SetSoundLimits`.

## PCM-Audio auf Abruf

`audio.NewOutput` spielt Float32-Samples, die deine App erzeugt, etwa aus einem Decoder oder Synthesizer. Seine `Render`-Funktion läuft auf dem Audio-Thread: Fülle den Puffer schnell, ohne zu blockieren oder zu allokieren.

## Ein Mikrofon wählen

`microphone.Devices()` listet Eingänge, und `RecordOptions.Device` nimmt von einem auf. `WatchDevices` hört Verbindungen:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Bisher listet nur macOS Eingänge; anderswo nimmt der Standard auf.

## Aktuelle Wiedergabe

`cx.SetNowPlaying` zeigt den aktuellen Titel im Kontrollzentrum von macOS, mit Titel, Cover, Position und Geschwindigkeit. `cx.OnMediaCommand` verarbeitet Abspielen, Pause und Spulen; `cx.ClearNowPlaying()` entfernt ihn.

## Spracherkennung

`cx.StartSpeech` wandelt Sprache mit der Erkennung des Systems in Text, auf macOS, iOS, Android, Windows und einigen Browsern. Deklariere die Berechtigungen für Mikrofon und Spracherkennung.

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

## Text sprechen

`cx.Speak` liest Text vor. Ein weiteres `Speak` oder `cx.StopSpeaking` unterbricht es.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` und `Pitch` reichen von 0,5 bis 2.
- `cx.Voices("ja", ...)` listet installierte Stimmen.
- `cx.Env().CanSpeak()` sagt, ob die Plattform spricht. Miniprogramme sprechen nur auf WeChat, mit einem [Plugin](building/mini-programs.md#gut-zu-wissen).
