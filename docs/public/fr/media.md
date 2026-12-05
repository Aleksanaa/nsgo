---
title: Audio et parole
description: Jouer des sons et des flux, rendre du PCM, enregistrer, afficher la lecture en cours, reconnaître la parole et lire du texte.
group: Fonctionnalités plateforme
order: 67
---

Pour la vidéo et la caméra, voir [Vues web, vidéo et caméra](web-views.md).

## Audio

`audio.LoadSound` charge un son court en mémoire, pour le jouer de nombreuses fois à la fois :

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` fixe le `Volume`, le `Rate` et le `Pan` de chaque lecture. `Play` renvoie un handle pour modifier ou arrêter cette lecture.
- `audio.NewPlayer` diffuse un audio long, avec `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` et `SetMuted`.
- WAV, AAC et MP3 se jouent sur les plateformes Apple, Windows, Android et le web ; Linux utilise GStreamer. `cx.Env().CanPlayAudio()` dit si l'audio fonctionne.
- Les navigateurs ne jouent qu'après un appui de l'utilisateur : chargez à l'avance, puis jouez depuis un appui.

## Audio en boucle

`audio.Voice.Loop` répète un son. Pour une musique avec introduction, fixez `audio.PlayerOptions.LoopStart` et appelez `SetLoop(true)` : les passages suivants commencent là. La plupart des plateformes bouclent sans blanc.

## Synchronisation audio

`audio.Now(cx)` est l'horloge audio. Là où `audio.CanSchedule(cx)` vaut true (plateformes Apple, Linux, web), `Voice.StartAt` démarre un son à un instant exact. `audio.OutputLatency` rapporte le délai de sortie.

## Limites des sons

Par défaut, un son contient jusqu'à 5 secondes et 8 Mio, avec 64 sons et 32 lectures simultanées. Augmentez-les avec `audio.SetSoundLimits` avant de charger.

## Audio PCM à la demande

`audio.NewOutput` joue des échantillons Float32 que crée votre application, comme ceux d'un décodeur ou d'un synthétiseur. Sa fonction `Render` tourne sur le thread audio : remplissez le tampon vite, sans bloquer ni allouer.

## Choisir un micro

`microphone.Devices()` liste les entrées, et `RecordOptions.Device` enregistre depuis l'une d'elles. `WatchDevices` entend les connexions :

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Seul macOS liste les entrées pour l'instant ; ailleurs, l'entrée par défaut enregistre.

## À l'écoute

`cx.SetNowPlaying` affiche la piste en cours dans le Centre de contrôle de macOS, avec titre, illustration, position et vitesse. `cx.OnMediaCommand` gère lecture, pause et déplacement ; `cx.ClearNowPlaying()` la retire.

## Reconnaissance vocale

`cx.StartSpeech` transforme la parole en texte avec le moteur du système, sur macOS, iOS, Android, Windows et certains navigateurs. Déclarez les autorisations micro et reconnaissance vocale.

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

## Lire du texte à voix haute

`cx.Speak` lit un texte à voix haute. Un autre `Speak` ou `cx.StopSpeaking` l'interrompt.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` et `Pitch` vont de 0,5 à 2.
- `cx.Voices("ja", ...)` liste les voix installées.
- `cx.Env().CanSpeak()` dit si la plateforme parle. Les mini-programmes ne parlent que sur WeChat, avec un [plugin](building/mini-programs.md#bon-à-savoir).
