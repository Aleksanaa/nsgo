---
title: Audio y voz
description: Reproduce y repite sonidos y streams, genera PCM, graba desde el micrófono elegido, muestra lo que se reproduce, reconoce voz y lee texto en voz alta.
group: Funciones de plataforma
order: 69
---

## Audio

El paquete `audio` reproduce sonidos cortos decodificados una vez en memoria (`audio.LoadSound`) y audio largo en streaming (`audio.NewPlayer`) donde `cx.Env().CanPlayAudio()` es true; en otros lugares, las llamadas fallan con `audio.Unavailable`.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` establece por reproducción `Volume` (de 0 a 1, 0 como 1), `Rate` (de 0.5 a 2, 0 como 1) y `Pan` (de -1, totalmente a la izquierda, a 1, totalmente a la derecha, 0 centrado); los valores fuera de esos rangos se limitan y NaN toma el valor predeterminado. `Sound.Stop` detiene todas las reproducciones del sonido y `Close` lo libera, como hace su ámbito propietario cuando se desecha. `Player` admite `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` y `Close`. macOS, iOS, Windows, Linux, Android y la web reproducen audio hoy. Los backends de Apple, Windows y del navegador admiten WAV, AAC y MP3. Linux usa los códecs de GStreamer, y su reproductor en streaming reproduce a 1×. Android pausa un reproductor cuando su vista sale de la pantalla y limita cada sonido decodificado a 1 MiB. tvOS, watchOS, HarmonyOS y los miniprogramas siguen informando de `CanPlayAudio` como false.

Los navegadores requieren un gesto del usuario para la reproducción audible. Carga los sonidos cortos con antelación y luego llama a `Sound.Play` tras un clic, un toque o una pulsación de tecla. Un sonido reproducido antes de un gesto queda en silencio. La función de retorno de `Play` de un reproductor recibe `audio.NotAllowed` si el navegador bloquea la reproducción. Vuelve a intentarlo desde un gesto del usuario.

`Sound.Play` devuelve un `audio.Playback`, que en macOS, iOS, Windows, Linux y la web puede establecer su propio volumen y velocidad o detenerse de forma independiente. `Ended()` es reactivo y pasa a true cuando esa reproducción termina, se detiene, es desplazada por el límite de voces o no puede iniciarse. Los backends sin controles individuales devuelven un manejador ya terminado.

En iOS, un motor de audio propio de una biblioteca que reproduce fuera de `audio` y `Video`, como una `AudioQueue`, mantiene la única sesión de audio de la aplicación con `audio.HoldSession(core.AudioSessionPlayback)` mientras reproduce y llama a la función de liberación devuelta cuando se detiene. Acepta los niveles que acepta la `AudioSession` de un reproductor, junto a los vídeos, reproductores y grabaciones de la aplicación, de modo que `AudioSessionPlayback` y `AudioSessionMixWithOthers` siguen reproduciendo con el interruptor de timbre/silencio en silencio. En otros lugares no mantiene nada.

Usa `audio.Voice{Muted: true}` para iniciar un efecto en silencio y `playback.SetVolume(0)` para silenciar un efecto activo. Para el audio largo, `audio.NewPlayer` transmite una fuente y `player.SetMuted(true)` silencia la salida mientras la reproducción continúa. Reactivar el sonido restaura el volumen configurado del reproductor. `Voice.Volume` y `Player.SetVolume` usan cero para el volumen máximo predeterminado.

## Audio en bucle

Establece `audio.Voice.Loop` para repetir la reproducción de un sonido hasta `Stop` o `Close`. Para música en streaming, establece `audio.PlayerOptions.LoopStart` y llama a `SetLoop(true)`. La primera pasada incluye la introducción. Las pasadas posteriores empiezan en el desplazamiento. Un desplazamiento cero repite la pista completa.

En macOS 14 e iOS 17 o posterior, una pista finita usa la cola nativa para preparar cada repetición antes de que termine la actual. Las versiones anteriores de Apple saltan al inicio del bucle cuando termina la pasada actual, con una breve pausa. En Linux y la web, un reproductor en bucle decodifica en memoria una pista de hasta 32 MiB y 5 minutos, unos 23 MB por minuto, y la repite sin pausa. En Linux, una pista más grande o más larga se transmite a través de su propio decodificador y también se repite sin pausa; en la web salta hacia atrás al final, con una breve pausa. En Windows y Android, un bucle con inicio salta hacia atrás hasta él al final, con una breve pausa. En la web, un reproductor en bucle a una velocidad distinta de 1 también salta hacia atrás al final, ya que la reproducción sin pausas del navegador desplazaría el tono con la velocidad. En la web, un reproductor en bucle, como un sonido, solo reproduce después de que el usuario haya pulsado algo en la página, y antes falla con `NotAllowed`.

## Temporización del audio

Usa `audio.Now(cx)` como reloj para la reproducción temporizada. Establece `audio.Voice.StartAt` en un momento futuro cuando `audio.CanSchedule(cx)` sea true. Llama a `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` para la ruta de salida activa. macOS, iOS, Linux y la web admiten los inicios temporizados; en Windows y Android `CanSchedule` es false y un `StartAt` reproduce de inmediato. El valor `known` de la función de retorno indica si la ruta informó de una latencia, cosa que Windows y Android no hacen.

## Límites de sonido

Usa `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` antes de cargar sonidos para cambiar los límites del motor. También se pueden establecer `MaxEncodedBytes`, `MaxDecodedBytes` y `MaxPlaybacks`. Los campos a cero usan los valores predeterminados de 8 MiB codificados y 5 segundos por sonido, 64 fuentes, 16 MiB decodificados entre todos los sonidos y 32 reproducciones superpuestas por salida. Los sonidos existentes permanecen cargados y cuentan para los nuevos límites. Los ámbitos restringidos mantienen los límites predeterminados dentro del presupuesto del motor. El SoundPool de Android reproduce como máximo 32 sonidos a la vez y decodifica como máximo 1 MiB de cada uno, sean cuales sean los límites.

## Extraer audio PCM

Usa `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` para reproducir PCM Float32 entrelazado que tu aplicación decodifica o sintetiza. `Start` empieza a extraer muestras, `Pause` detiene las extracciones y el ámbito propietario cierra la salida cuando desaparece. macOS, iOS, Android, Windows, Linux y la web admiten este flujo. Los demás destinos devuelven `audio.ErrUnsupported`.

`Render` devuelve el número de fotogramas que ha llenado. Se ejecuta en el hilo de audio y debe evitar bloquearse, asignar memoria y acceder al grafo. Un llenado incompleto reproduce silencio en el resto e incrementa `Underruns`. `Position` devuelve el recuento monótono de fotogramas y la hora del anfitrión en ese fotograma. Usa `Flush` para descartar los fotogramas pendientes y `Latency` para leer la latencia del búfer. Los cambios de ruta y las interrupciones pausan la salida y llaman a `OnInterrupt` en el motor. La aplicación puede reanudarla con `Start`.

## Reproducción en curso

Usa `cx.SetNowPlaying(core.NowPlaying{...})` para mostrar el contenido multimedia actual de la aplicación en el Centro de control y la barra de menús de macOS. Proporciona `Title`, `Artist`, `Album` y, opcionalmente, `Artwork` como un `*core.ImageSource`. Una `Duration` cero significa una emisión en directo. Indica la `Position` actual y la `Rate` de reproducción (cero mientras está en pausa, uno a velocidad normal). Publica de nuevo cuando cambien la pista, la posición o la velocidad. El sistema avanza la posición entre llamadas.

Enumera los controles de transporte admitidos en `Commands`, como `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` y `core.MediaSeek`. Gestiona las solicitudes con `cx.OnMediaCommand`. La función de retorno recibe el `Kind` del comando y, para un salto, la `Position` solicitada. El manejador activo más reciente recibe los comandos. Llama a `cx.ClearNowPlaying()` cuando la aplicación termine de reproducir. Mientras la aplicación publica manualmente, los vídeos controlados en macOS suspenden su propia publicación. Comprueba `cx.Env().CanShowNowPlaying()` para saber si la plataforma lo admite.

## Reconocimiento de voz

`cx.StartSpeech` reconoce la voz con el reconocedor del sistema donde `cx.Env().CanRecognizeSpeech()` indica que existe (macOS, iOS, Android, Windows y navegadores que exponen `SpeechRecognition` o `webkitSpeechRecognition`), y responde con la transcripción a medida que cambia. En las plataformas de Apple, declara `NSMicrophoneUsageDescription` y `NSSpeechRecognitionUsageDescription` en `apple.info`; en Android, añade `RECORD_AUDIO` a `android.permissions`. En una prueba sin interfaz gráfica, `app.Speech` contiene una `nsgotest.SpeechSession` mientras el reconocimiento está activo. Usa `app.HearSpeech` y `app.EndSpeech` para entregar resultados.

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

`cx.Speak` lee texto en voz alta con la voz del sistema para un idioma donde `cx.Env().CanSpeak()` indica que la plataforma habla: macOS, iOS, tvOS, Android, Windows, la web y Linux con speech-dispatcher. Se pronuncia un enunciado a la vez: otro `Speak` corta el que se está pronunciando, igual que `cx.StopSpeaking` y el fin del ámbito que lo pronunció. `done` oye una vez cómo terminó: finalizado, detenido o fallido con un `core.SpeakError`, como `core.SpeakLanguageUnavailable` cuando ninguna voz instalada habla el idioma.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` y `Pitch` van de 0.5 a 2, siendo 1 el valor propio de la voz. `cx.Voices("ja", ...)` enumera las voces instaladas para un idioma, de modo que la aplicación puede pedir al usuario que instale una que falte o dejarle elegir una, cuyo `ID` va en `core.Voice`. Los navegadores solo hablan después de que el usuario haya pulsado algo en la página, y antes fallan con `core.SpeakNotAllowed`.
