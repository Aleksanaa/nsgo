---
title: Audio und Sprache
description: Sounds und Streams abspielen und wiederholen, PCM rendern, vom gewählten Mikrofon aufnehmen, das Abgespielte anzeigen, Sprache erkennen und Text vorlesen.
group: Plattformfunktionen
order: 69
---

## Audio

Das Paket `audio` spielt kurze Sounds, die einmal in den Speicher dekodiert werden (`audio.LoadSound`), und lange gestreamte Audioinhalte (`audio.NewPlayer`), wo `cx.Env().CanPlayAudio()` true ist; anderswo schlagen Aufrufe mit `audio.Unavailable` fehl.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` setzt pro Wiedergabe `Volume` (0 bis 1, 0 als 1), `Rate` (0,5 bis 2, 0 als 1) und `Pan` (-1 ganz links bis 1 ganz rechts, 0 mittig); Werte außerhalb dieser Bereiche werden begrenzt, und NaN nimmt den Standardwert. `Sound.Stop` stoppt alle Wiedergaben des Sounds, und `Close` gibt ihn frei, wie es sein besitzender Scope tut, wenn er verworfen wird. `Player` unterstützt `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` und `Close`. macOS, iOS, Windows, Linux, Android und das Web spielen heute Audio ab. Die Backends für Apple, Windows und Browser unterstützen WAV, AAC und MP3. Linux verwendet GStreamer-Codecs, und sein gestreamter Player spielt mit 1×. Android pausiert einen Player, wenn seine View den Bildschirm verlässt, und begrenzt jeden dekodierten Sound auf 1 MiB. tvOS, watchOS, HarmonyOS und Miniprogramme melden `CanPlayAudio` weiterhin als false.

Browser verlangen eine Benutzergeste für hörbare Wiedergabe. Laden Sie kurze Sounds vorab und rufen Sie dann `Sound.Play` nach einem Klick, einem Tippen oder einem Tastendruck auf. Ein vor einer Geste abgespielter Sound ist stumm. Der `Play`-Callback eines Players erhält `audio.NotAllowed`, wenn der Browser die Wiedergabe blockiert. Versuchen Sie es aus einer Benutzergeste heraus erneut.

`Sound.Play` gibt ein `audio.Playback` zurück, das unter macOS, iOS, Windows, Linux und im Web seine eigene Lautstärke und Rate setzen oder unabhängig stoppen kann. `Ended()` ist reaktiv und wird true, wenn diese Wiedergabe endet, gestoppt wird, durch die Stimmengrenze verdrängt wird oder nicht starten kann. Backends ohne individuelle Steuerung geben ein beendetes Handle zurück.

Unter iOS hält eine eigene Audio-Engine einer Bibliothek, die außerhalb von `audio` und `Video` abspielt, etwa eine `AudioQueue`, die eine Audiositzung der App mit `audio.HoldSession(core.AudioSessionPlayback)`, während sie abspielt, und ruft die zurückgegebene Freigabe auf, wenn sie stoppt. Sie nimmt die Stufen, die die `AudioSession` eines Players nimmt, neben den Videos, Playern und Aufnahmen der App, sodass `AudioSessionPlayback` und `AudioSessionMixWithOthers` weiterspielen, wenn der Klingel-/Stumm-Schalter auf stumm steht. Anderswo hält es nichts.

Verwenden Sie `audio.Voice{Muted: true}`, um einen Effekt stumm zu starten, und `playback.SetVolume(0)`, um einen aktiven Effekt stummzuschalten. Für lange Audioinhalte streamt `audio.NewPlayer` eine Quelle, und `player.SetMuted(true)` schaltet die Ausgabe stumm, während die Wiedergabe weiterläuft. Das Aufheben der Stummschaltung stellt die konfigurierte Lautstärke des Players wieder her. `Voice.Volume` und `Player.SetVolume` verwenden null für die standardmäßige volle Lautstärke.

## Audio in Schleife

Setzen Sie `audio.Voice.Loop`, um eine Sound-Wiedergabe bis zu `Stop` oder `Close` zu wiederholen. Für gestreamte Musik setzen Sie `audio.PlayerOptions.LoopStart` und rufen `SetLoop(true)` auf. Der erste Durchlauf schließt das Intro ein. Spätere Durchläufe beginnen am Offset. Ein Offset von null wiederholt den gesamten Titel.

Unter macOS 14 und iOS 17 oder später verwendet ein endlicher Titel die native Warteschlange, um jede Wiederholung vorzubereiten, bevor die aktuelle endet. Frühere Apple-Versionen springen am Ende des aktuellen Durchlaufs zum Schleifenstart, mit einer kurzen Lücke. Unter Linux und im Web dekodiert ein Player in Schleife einen Titel von bis zu 32 MiB und 5 Minuten in den Speicher, etwa 23 MB pro Minute, und wiederholt ihn ohne Lücke. Unter Linux wird ein größerer oder längerer Titel über einen eigenen Decoder gestreamt und ebenfalls ohne Lücke wiederholt; im Web springt er am Ende zurück, mit einer kurzen Lücke. Unter Windows und Android springt eine Schleife mit einem Startpunkt am Ende zu diesem zurück, mit einer kurzen Lücke. Im Web springt ein Player in Schleife mit einer anderen Rate als 1 am Ende ebenfalls zurück, da die lückenlose Wiedergabe des Browsers die Tonhöhe mit der Rate verschieben würde. Im Web spielt ein Player in Schleife, wie ein Sound, erst, nachdem der Benutzer etwas auf der Seite gedrückt hat, und schlägt vorher mit `NotAllowed` fehl.

## Audio-Timing

Verwenden Sie `audio.Now(cx)` als Uhr für zeitgesteuerte Wiedergabe. Setzen Sie `audio.Voice.StartAt` auf einen zukünftigen Zeitpunkt, wenn `audio.CanSchedule(cx)` true ist. Rufen Sie `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` für die aktive Ausgaberoute auf. macOS, iOS, Linux und das Web unterstützen zeitgesteuerte Starts; unter Windows und Android ist `CanSchedule` false, und ein `StartAt` spielt sofort. Der Wert `known` des Callbacks sagt, ob die Route eine Latenz gemeldet hat, was Windows und Android nicht tun.

## Sound-Grenzen

Verwenden Sie `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` vor dem Laden von Sounds, um die Grenzen der Engine zu ändern. `MaxEncodedBytes`, `MaxDecodedBytes` und `MaxPlaybacks` können ebenfalls gesetzt werden. Felder mit dem Wert null verwenden die Standardwerte von 8 MiB kodiert und 5 Sekunden pro Sound, 64 Quellen, 16 MiB dekodiert über alle Sounds hinweg und 32 sich überlappende Wiedergaben pro Ausgabe. Vorhandene Sounds bleiben geladen und zählen zu den neuen Grenzen. Eingeschränkte Scopes behalten die Standardgrenzen innerhalb des Budgets der Engine. Androids SoundPool spielt höchstens 32 Sounds gleichzeitig und dekodiert von jedem höchstens 1 MiB, unabhängig von den Grenzen.

## PCM-Audio abrufen

Verwenden Sie `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})`, um verschachteltes Float32-PCM abzuspielen, das Ihre App dekodiert oder synthetisiert. `Start` beginnt, Samples abzurufen, `Pause` stoppt das Abrufen, und der besitzende Scope schließt die Ausgabe, wenn er endet. macOS, iOS, Android, Windows, Linux und das Web unterstützen diesen Stream. Andere Ziele geben `audio.ErrUnsupported` zurück.

`Render` gibt die Anzahl der gefüllten Frames zurück. Es läuft auf dem Audio-Thread und muss Blockieren, Allokationen und Zugriffe auf den Graphen vermeiden. Eine unvollständige Füllung spielt für den Rest Stille und erhöht `Underruns`. `Position` gibt die monotone Frame-Anzahl und die Host-Zeit bei diesem Frame zurück. Verwenden Sie `Flush`, um ausstehende Frames zu verwerfen, und `Latency`, um die Pufferlatenz zu lesen. Routenwechsel und Unterbrechungen pausieren die Ausgabe und rufen `OnInterrupt` in der Engine auf. Die App kann sie mit `Start` fortsetzen.

## Now Playing

Verwenden Sie `cx.SetNowPlaying(core.NowPlaying{...})`, um die aktuellen Medien der App im Kontrollzentrum und in der Menüleiste von macOS anzuzeigen. Geben Sie `Title`, `Artist`, `Album` und optional `Artwork` als `*core.ImageSource` an. Eine `Duration` von null bedeutet einen Livestream. Geben Sie die aktuelle `Position` und die Wiedergabe-`Rate` an (null während der Pause, eins bei normaler Geschwindigkeit). Veröffentlichen Sie erneut, wenn sich Titel, Position oder Rate ändern. Das System lässt die Position zwischen den Aufrufen weiterlaufen.

Führen Sie die unterstützten Transportsteuerungen in `Commands` auf, etwa `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` und `core.MediaSeek`. Behandeln Sie Anfragen mit `cx.OnMediaCommand`. Der Callback erhält den `Kind` des Befehls und, bei einem Sprung, die angeforderte `Position`. Der neueste lebende Handler nimmt Befehle entgegen. Rufen Sie `cx.ClearNowPlaying()` auf, wenn die App mit der Wiedergabe fertig ist. Während die App manuell veröffentlicht, setzen gesteuerte Videos unter macOS ihre eigene Veröffentlichung aus. Prüfen Sie `cx.Env().CanShowNowPlaying()` auf Plattformunterstützung.

## Spracherkennung

`cx.StartSpeech` erkennt Sprache mit der Spracherkennung des Systems, wo `cx.Env().CanRecognizeSpeech()` sagt, dass es eine gibt (macOS, iOS, Android, Windows und Browser, die `SpeechRecognition` oder `webkitSpeechRecognition` bereitstellen), und antwortet mit dem Transkript, während es sich ändert. Auf Apple-Plattformen deklarieren Sie `NSMicrophoneUsageDescription` und `NSSpeechRecognitionUsageDescription` in `apple.info`; unter Android fügen Sie `RECORD_AUDIO` zu `android.permissions` hinzu. In einem Headless-Test hält `app.Speech` eine `nsgotest.SpeechSession`, solange die Erkennung aktiv ist. Verwenden Sie `app.HearSpeech` und `app.EndSpeech`, um Ergebnisse zu liefern.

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

## Text vorlesen

`cx.Speak` liest Text mit der Stimme des Systems für eine Sprache vor, wo `cx.Env().CanSpeak()` sagt, dass die Plattform spricht: macOS, iOS, tvOS, Android, Windows, das Web und Linux mit speech-dispatcher. Es wird jeweils eine Äußerung gesprochen: Ein weiteres `Speak` unterbricht die gerade gesprochene, ebenso `cx.StopSpeaking` und das Ende des Scopes, der sie gesprochen hat. `done` erfährt einmal, wie sie geendet hat: beendet, gestoppt oder fehlgeschlagen mit einem `core.SpeakError`, etwa `core.SpeakLanguageUnavailable`, wenn keine installierte Stimme die Sprache spricht.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` und `Pitch` reichen von 0,5 bis 2, wobei 1 der eigene Wert der Stimme ist. `cx.Voices("ja", ...)` listet die für eine Sprache installierten Stimmen auf, sodass die App den Benutzer bitten kann, eine fehlende zu installieren, oder ihn eine auswählen lassen kann, deren `ID` in `core.Voice` eingetragen wird. Browser sprechen erst, nachdem der Benutzer etwas auf der Seite gedrückt hat, und schlagen vorher mit `core.SpeakNotAllowed` fehl.
