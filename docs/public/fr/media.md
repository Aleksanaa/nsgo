---
title: Audio et parole
description: Lire et boucler des sons et des flux, produire du PCM, enregistrer depuis le micro choisi, afficher ce qui est en lecture, reconnaître la parole et lire du texte à voix haute.
group: Fonctionnalités plateforme
order: 69
---

## Audio

Le paquet `audio` lit des sons courts décodés une fois en mémoire (`audio.LoadSound`) et de l’audio long en streaming (`audio.NewPlayer`) là où `cx.Env().CanPlayAudio()` est vrai ; ailleurs, les appels échouent avec `audio.Unavailable`.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` définit pour chaque lecture `Volume` (de 0 à 1, 0 valant 1), `Rate` (de 0,5 à 2, 0 valant 1) et `Pan` (de -1, entièrement à gauche, à 1, entièrement à droite, 0 étant centré) ; les valeurs hors de ces plages sont bornées et NaN prend la valeur par défaut. `Sound.Stop` arrête toutes les lectures du son et `Close` le libère, comme le fait sa portée propriétaire lorsqu’elle est libérée. `Player` prend en charge `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` et `Close`. macOS, iOS, Windows, Linux, Android et le web lisent de l’audio aujourd’hui. Les backends Apple, Windows et navigateur prennent en charge WAV, AAC et MP3. Linux utilise les codecs de GStreamer, et son lecteur en streaming lit à 1×. Android met un lecteur en pause lorsque sa vue quitte l’écran et limite chaque son décodé à 1 Mio. tvOS, watchOS, HarmonyOS et les mini-programmes signalent encore `CanPlayAudio` à false.

Les navigateurs exigent un geste de l’utilisateur pour une lecture audible. Chargez les sons courts à l’avance, puis appelez `Sound.Play` après un clic, un toucher ou l’appui sur une touche. Un son lu avant un geste est muet. Le rappel `Play` d’un lecteur reçoit `audio.NotAllowed` si le navigateur bloque la lecture. Réessayez depuis un geste de l’utilisateur.

`Sound.Play` renvoie une `audio.Playback`, qui, sur macOS, iOS, Windows, Linux et le web, peut définir son propre volume et sa propre vitesse ou s’arrêter indépendamment. `Ended()` est réactif et devient vrai lorsque cette lecture se termine, s’arrête, est évincée par la limite de voix ou ne peut pas démarrer. Les backends sans commandes individuelles renvoient un handle terminé.

Sur iOS, un moteur audio propre à une bibliothèque qui joue en dehors d’`audio` et de `Video`, comme une `AudioQueue`, détient l’unique session audio de l’application avec `audio.HoldSession(core.AudioSessionPlayback)` pendant qu’il joue, et appelle la fonction de libération renvoyée lorsqu’il s’arrête. Il prend les niveaux que prend l’`AudioSession` d’un lecteur, aux côtés des vidéos, lecteurs et enregistrements de l’application, de sorte qu’`AudioSessionPlayback` et `AudioSessionMixWithOthers` continuent de jouer lorsque le commutateur Sonnerie/Silence est sur silence. Ailleurs, il ne détient rien.

Utilisez `audio.Voice{Muted: true}` pour démarrer un effet en silence et `playback.SetVolume(0)` pour rendre muet un effet actif. Pour l’audio long, `audio.NewPlayer` diffuse une source et `player.SetMuted(true)` rend la sortie muette pendant que la lecture continue. Réactiver le son restaure le volume configuré du lecteur. `Voice.Volume` et `Player.SetVolume` utilisent zéro pour le plein volume par défaut.

## Audio en boucle

Définissez `audio.Voice.Loop` pour répéter la lecture d’un son jusqu’à `Stop` ou `Close`. Pour la musique en streaming, définissez `audio.PlayerOptions.LoopStart` et appelez `SetLoop(true)`. Le premier passage inclut l’introduction. Les passages suivants commencent au décalage. Un décalage nul répète la piste entière.

Sur macOS 14 et iOS 17 ou versions ultérieures, une piste finie utilise la file d’attente native pour préparer chaque répétition avant la fin de la précédente. Les versions antérieures d’Apple se déplacent au début de la boucle à la fin du passage en cours, avec un court blanc. Sur Linux et le web, un lecteur en boucle décode en mémoire une piste d’au plus 32 Mio et 5 minutes, environ 23 Mo par minute, et la répète sans blanc. Sur Linux, une piste plus volumineuse ou plus longue est lue en streaming par son propre décodeur et se répète aussi sans blanc ; sur le web, elle revient en arrière à la fin, avec un court blanc. Sur Windows et Android, une boucle avec un début revient à celui-ci à la fin, avec un court blanc. Sur le web, un lecteur en boucle à une vitesse autre que 1 revient aussi en arrière à la fin, car la lecture sans blanc du navigateur décalerait la hauteur avec la vitesse. Sur le web, un lecteur en boucle, comme un son, ne joue qu’après que l’utilisateur a appuyé sur quelque chose dans la page, et échoue avec `NotAllowed` auparavant.

## Synchronisation audio

Utilisez `audio.Now(cx)` comme horloge pour la lecture programmée. Définissez `audio.Voice.StartAt` à un instant futur lorsque `audio.CanSchedule(cx)` est vrai. Appelez `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` pour la sortie audio active. macOS, iOS, Linux et le web prennent en charge les démarrages programmés ; sur Windows et Android, `CanSchedule` vaut false et un `StartAt` joue immédiatement. La valeur `known` du rappel indique si la sortie a signalé une latence, ce que ne font pas Windows et Android.

## Limites des sons

Utilisez `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` avant de charger des sons pour changer les limites du moteur. `MaxEncodedBytes`, `MaxDecodedBytes` et `MaxPlaybacks` peuvent aussi être définis. Les champs nuls utilisent les valeurs par défaut : 8 Mio encodés et 5 secondes par son, 64 sources, 16 Mio décodés pour l’ensemble des sons, et 32 lectures superposées par sortie. Les sons existants restent chargés et comptent dans les nouvelles limites. Les portées restreintes conservent les limites par défaut dans le budget du moteur . Le SoundPool d’Android lit au plus 32 sons à la fois et décode au plus 1 Mio de chacun, quelles que soient les limites.

## Audio PCM tiré

Utilisez `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` pour lire du PCM Float32 entrelacé que votre application décode ou synthétise. `Start` commence à tirer des échantillons, `Pause` arrête les tirages et la portée propriétaire ferme la sortie en disparaissant. macOS, iOS, Android, Windows, Linux et le web prennent en charge ce flux. Les autres cibles renvoient `audio.ErrUnsupported`.

`Render` renvoie le nombre de trames qu’il a remplies. Il s’exécute sur le thread audio et doit éviter les blocages, les allocations et l’accès au graphe. Un remplissage incomplet joue du silence pour le reste et incrémente `Underruns`. `Position` renvoie le nombre monotone de trames et l’heure de l’hôte à cette trame. Utilisez `Flush` pour abandonner les trames en attente et `Latency` pour lire la latence du tampon. Les changements de sortie audio et les interruptions mettent la sortie en pause et appellent `OnInterrupt` sur le moteur. L’application peut la reprendre avec `Start`.

## À l’écoute

Utilisez `cx.SetNowPlaying(core.NowPlaying{...})` pour afficher le média en cours de l’application dans le Centre de contrôle et la barre des menus de macOS. Fournissez `Title`, `Artist`, `Album` et, facultativement, `Artwork` sous forme de `*core.ImageSource`. Une `Duration` nulle signifie un flux en direct. Donnez la `Position` actuelle et le `Rate` de lecture (zéro en pause, un à vitesse normale). Publiez à nouveau lorsque la piste, la position ou la vitesse change. Le système fait avancer la position entre les appels.

Listez les commandes de transport prises en charge dans `Commands`, telles que `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` et `core.MediaSeek`. Traitez les demandes avec `cx.OnMediaCommand`. Le rappel reçoit le `Kind` de la commande et, pour un déplacement, la `Position` demandée. Le gestionnaire actif le plus récent reçoit les commandes. Appelez `cx.ClearNowPlaying()` lorsque l’application a fini de lire. Tant que l’application publie manuellement, les vidéos contrôlées sur macOS suspendent leur propre publication. Vérifiez `cx.Env().CanShowNowPlaying()` pour la prise en charge par la plateforme.

## Reconnaissance vocale

`cx.StartSpeech` reconnaît la parole avec le moteur de reconnaissance du système, là où `cx.Env().CanRecognizeSpeech()` indique qu’il existe (macOS, iOS, Android, Windows et les navigateurs exposant `SpeechRecognition` ou `webkitSpeechRecognition`), et répond avec la transcription au fil de ses changements. Sur les plateformes Apple, déclarez `NSMicrophoneUsageDescription` et `NSSpeechRecognitionUsageDescription` dans `apple.info` ; sur Android, ajoutez `RECORD_AUDIO` à `android.permissions`. Dans un test sans interface, `app.Speech` contient une `nsgotest.SpeechSession` tant que la reconnaissance est active. Utilisez `app.HearSpeech` et `app.EndSpeech` pour livrer des résultats.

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

## Synthèse vocale

`cx.Speak` lit un texte à voix haute avec la voix du système pour une langue, là où `cx.Env().CanSpeak()` indique que la plateforme parle : macOS, iOS, tvOS, Android, Windows, le web et Linux avec speech-dispatcher. Un seul énoncé est prononcé à la fois : un autre `Speak` interrompt celui en cours, tout comme `cx.StopSpeaking` et la fin de la portée qui l’a prononcé. `done` apprend une seule fois comment il s’est terminé : achevé, arrêté, ou en échec avec une `core.SpeakError`, comme `core.SpeakLanguageUnavailable` lorsqu’aucune voix installée ne parle la langue.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` et `Pitch` vont de 0,5 à 2, 1 étant la valeur propre de la voix. `cx.Voices("ja", ...)` liste les voix installées pour une langue, afin que l’application puisse demander à l’utilisateur d’en installer une qui manque ou le laisser en choisir une, dont l’`ID` va dans `core.Voice`. Les navigateurs ne parlent qu’après que l’utilisateur a appuyé sur quelque chose dans la page, et échouent avec `core.SpeakNotAllowed` auparavant.
