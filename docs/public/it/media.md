---
title: Audio e voce
description: Riprodurre e ripetere suoni e stream, generare PCM, registrare dal microfono scelto, mostrare cosa è in riproduzione, riconoscere la voce e leggere testo ad alta voce.
group: Funzionalità di piattaforma
order: 69
---

## Audio

Il package `audio` riproduce brevi suoni decodificati una volta in memoria (`audio.LoadSound`) e audio lungo in streaming (`audio.NewPlayer`) dove `cx.Env().CanPlayAudio()` è true; altrove le chiamate falliscono con `audio.Unavailable`.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` imposta per ogni riproduzione `Volume` (da 0 a 1, 0 vale 1), `Rate` (da 0.5 a 2, 0 vale 1) e `Pan` (da -1 tutto a sinistra a 1 tutto a destra, 0 al centro); i valori fuori da questi intervalli vengono limitati e NaN assume il valore predefinito. `Sound.Stop` interrompe tutte le riproduzioni del suono e `Close` lo libera, come fa il suo scope proprietario quando viene eliminato. `Player` supporta `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` e `Close`. macOS, iOS, Windows, Linux, Android e il web riproducono audio già oggi. I backend Apple, Windows e browser supportano WAV, AAC e MP3. Linux usa i codec di GStreamer, e il suo player in streaming riproduce a 1×. Android mette in pausa un player quando la sua vista lascia lo schermo e limita ogni suono decodificato a 1 MiB. tvOS, watchOS, HarmonyOS e i mini programmi riportano ancora `CanPlayAudio` false.

I browser richiedono un gesto dell'utente per la riproduzione udibile. Carica in anticipo i suoni brevi, poi chiama `Sound.Play` dopo un clic, un tocco o la pressione di un tasto. Un suono riprodotto prima di un gesto è muto. Il callback di `Play` di un player riceve `audio.NotAllowed` se il browser blocca la riproduzione. Riprova a partire da un gesto dell'utente.

`Sound.Play` restituisce un `audio.Playback`, che su macOS, iOS, Windows, Linux e il web può impostare il proprio volume e la propria velocità o interrompersi in modo indipendente. `Ended()` è reattivo e diventa true quando quella riproduzione termina, si interrompe, viene sostituita a causa del limite di voci o non riesce ad avviarsi. I backend senza controlli individuali restituiscono un handle già terminato.

Su iOS, un motore audio proprio di una libreria che riproduce al di fuori di `audio` e `Video`, come una `AudioQueue`, detiene l'unica sessione audio dell'app con `audio.HoldSession(core.AudioSessionPlayback)` mentre riproduce e chiama la funzione di rilascio restituita quando si ferma. Accetta gli stessi livelli dell'`AudioSession` di un player, accanto ai video, ai player e alle registrazioni dell'app, quindi `AudioSessionPlayback` e `AudioSessionMixWithOthers` continuano a riprodurre con l'interruttore Suoneria/Silenzioso su silenzioso. Altrove non detiene nulla.

Usa `audio.Voice{Muted: true}` per avviare un effetto in silenzio e `playback.SetVolume(0)` per silenziare un effetto attivo. Per l'audio lungo, `audio.NewPlayer` trasmette una sorgente in streaming e `player.SetMuted(true)` silenzia l'output mentre la riproduzione continua. Riattivare l'audio ripristina il volume configurato del player. `Voice.Volume` e `Player.SetVolume` usano zero per il volume pieno predefinito.

## Audio in loop

Imposta `audio.Voice.Loop` per ripetere la riproduzione di un suono fino a `Stop` o `Close`. Per la musica in streaming, imposta `audio.PlayerOptions.LoopStart` e chiama `SetLoop(true)`. Il primo passaggio include l'introduzione. I passaggi successivi partono dall'offset. Un offset pari a zero ripete l'intera traccia.

Su macOS 14 e iOS 17 o versioni successive, una traccia finita usa la coda nativa per preparare ogni ripetizione prima che termini quella corrente. Le versioni Apple precedenti saltano all'inizio del loop quando termina il passaggio corrente, con una breve pausa. Su Linux e sul web, un player in loop decodifica in memoria una traccia fino a 32 MiB e 5 minuti, circa 23 MB al minuto, e la ripete senza pause. Su Linux una traccia più grande o più lunga viene trasmessa in streaming tramite il proprio decoder e si ripete anch'essa senza pause; sul web torna indietro alla fine, con una breve pausa. Su Windows e Android, un loop con un punto di inizio torna a quel punto alla fine, con una breve pausa. Sul web anche un player in loop a una velocità diversa da 1 torna indietro alla fine, poiché la riproduzione senza pause del browser sposterebbe l'intonazione con la velocità. Sul web un player in loop, come un suono, riproduce solo dopo che l'utente ha premuto qualcosa nella pagina, e prima di allora fallisce con `NotAllowed`.

## Temporizzazione audio

Usa `audio.Now(cx)` come orologio per la riproduzione temporizzata. Imposta `audio.Voice.StartAt` a un istante futuro quando `audio.CanSchedule(cx)` è true. Chiama `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` per il percorso di output attivo. macOS, iOS, Linux e il web supportano gli avvii temporizzati; su Windows e Android `CanSchedule` è false e uno `StartAt` riproduce subito. Il valore `known` del callback indica se il percorso ha riportato una latenza, cosa che Windows e Android non fanno.

## Limiti dei suoni

Usa `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` prima di caricare i suoni per cambiare i limiti del motore. Si possono impostare anche `MaxEncodedBytes`, `MaxDecodedBytes` e `MaxPlaybacks`. I campi a zero usano i valori predefiniti di 8 MiB codificati e 5 secondi per suono, 64 sorgenti, 16 MiB decodificati in totale tra i suoni, e 32 riproduzioni sovrapposte per output. I suoni esistenti restano caricati e contano per i nuovi limiti. Gli scope con restrizioni mantengono i limiti predefiniti entro il budget del motore. Il SoundPool di Android riproduce al massimo 32 suoni contemporaneamente e decodifica al massimo 1 MiB di ciascuno, qualunque siano i limiti.

## Audio PCM in modalità pull

Usa `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` per riprodurre PCM Float32 interleaved che la tua app decodifica o sintetizza. `Start` inizia a prelevare i campioni, `Pause` interrompe il prelievo e lo scope proprietario chiude l'output quando termina. macOS, iOS, Android, Windows, Linux e il web supportano questo flusso. Gli altri target restituiscono `audio.ErrUnsupported`.

`Render` restituisce il numero di frame che ha riempito. Viene eseguito sul thread audio e deve evitare blocchi, allocazioni e accessi al grafo. Un riempimento parziale riproduce silenzio per il resto e incrementa `Underruns`. `Position` restituisce il conteggio monotono dei frame e l'ora dell'host in quel frame. Usa `Flush` per scartare i frame in attesa e `Latency` per leggere la latenza del buffer. Cambi di instradamento e interruzioni mettono in pausa l'output e chiamano `OnInterrupt` sul motore. L'app può riprenderlo con `Start`.

## In riproduzione

Usa `cx.SetNowPlaying(core.NowPlaying{...})` per mostrare il contenuto multimediale corrente dell'app nel Centro di Controllo e nella barra dei menu di macOS. Fornisci `Title`, `Artist`, `Album` e un `Artwork` facoltativo come `*core.ImageSource`. Una `Duration` pari a zero indica uno stream dal vivo. Indica la `Position` corrente e il `Rate` di riproduzione (zero in pausa, uno a velocità normale). Pubblica di nuovo quando cambiano la traccia, la posizione o la velocità. Il sistema fa avanzare la posizione tra una chiamata e l'altra.

Elenca in `Commands` i controlli di trasporto supportati, come `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` e `core.MediaSeek`. Gestisci le richieste con `cx.OnMediaCommand`. Il callback riceve il `Kind` del comando e, per uno spostamento, la `Position` richiesta. L'handler attivo più recente riceve i comandi. Chiama `cx.ClearNowPlaying()` quando l'app ha finito di riprodurre. Mentre l'app pubblica manualmente, i video controllati su macOS sospendono la propria pubblicazione. Controlla `cx.Env().CanShowNowPlaying()` per il supporto della piattaforma.

## Riconoscimento vocale

`cx.StartSpeech` riconosce il parlato con il riconoscitore del sistema dove `cx.Env().CanRecognizeSpeech()` indica che esiste (macOS, iOS, Android, Windows e browser che espongono `SpeechRecognition` o `webkitSpeechRecognition`), e risponde con la trascrizione man mano che cambia. Sulle piattaforme Apple dichiara `NSMicrophoneUsageDescription` e `NSSpeechRecognitionUsageDescription` in `apple.info`; su Android aggiungi `RECORD_AUDIO` a `android.permissions`. In un test headless, `app.Speech` contiene una `nsgotest.SpeechSession` mentre il riconoscimento è attivo. Usa `app.HearSpeech` e `app.EndSpeech` per consegnare i risultati.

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

## Sintesi vocale

`cx.Speak` legge ad alta voce un testo con la voce di sistema per una lingua, dove `cx.Env().CanSpeak()` indica che la piattaforma parla: macOS, iOS, tvOS, Android, Windows, il web e Linux con speech-dispatcher. Viene pronunciato un enunciato alla volta: un altro `Speak` interrompe quello in corso, e lo stesso fanno `cx.StopSpeaking` e la fine dello scope che lo ha pronunciato. `done` riceve una sola volta come è terminato: concluso, interrotto, oppure fallito con un `core.SpeakError`, come `core.SpeakLanguageUnavailable` quando nessuna voce installata parla quella lingua.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` e `Pitch` vanno da 0.5 a 2, dove 1 è il valore proprio della voce. `cx.Voices("ja", ...)` elenca le voci installate per una lingua, così l'app può chiedere all'utente di installarne una che manca o lasciargliene scegliere una, il cui `ID` va in `core.Voice`. I browser parlano solo dopo che l'utente ha premuto qualcosa nella pagina, e prima di allora falliscono con `core.SpeakNotAllowed`.
