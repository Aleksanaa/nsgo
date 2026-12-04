---
title: Áudio e fala
description: Toque e repita sons e streams, gere PCM, grave do microfone escolhido, mostre o que está tocando, reconheça fala e leia texto em voz alta.
group: Recursos de plataforma
order: 69
---

## Áudio

O pacote `audio` reproduz sons curtos decodificados uma vez na memória (`audio.LoadSound`) e áudio longo transmitido (`audio.NewPlayer`) onde `cx.Env().CanPlayAudio()` é verdadeiro; em outros lugares, as chamadas falham com `audio.Unavailable`.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` define, por reprodução, `Volume` (0 a 1, 0 vale 1), `Rate` (0.5 a 2, 0 vale 1) e `Pan` (-1 totalmente à esquerda a 1 totalmente à direita, 0 centralizado); valores fora desses intervalos são limitados e NaN assume o padrão. `Sound.Stop` interrompe todas as reproduções do som e `Close` o libera, como faz seu escopo dono quando descartado. `Player` suporta `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` e `Close`. macOS, iOS, Windows, Linux, Android e a web reproduzem áudio hoje. Os backends da Apple, do Windows e dos navegadores suportam WAV, AAC e MP3. O Linux usa os codecs do GStreamer, e seu player de streaming reproduz em 1×. O Android pausa um player quando sua view sai da tela e limita cada som decodificado a 1 MiB. tvOS, watchOS, HarmonyOS e mini programas ainda relatam `CanPlayAudio` como falso.

Os navegadores exigem um gesto do usuário para reprodução audível. Carregue os sons curtos com antecedência e então chame `Sound.Play` após um clique, toque ou pressionamento de tecla. Um som reproduzido antes de um gesto fica em silêncio. O callback de `Play` de um player recebe `audio.NotAllowed` se o navegador bloquear a reprodução. Tente novamente a partir de um gesto do usuário.

`Sound.Play` retorna um `audio.Playback`, que no macOS, iOS, Windows, Linux e na web pode definir seu próprio volume e taxa ou parar de forma independente. `Ended()` é reativo e se torna verdadeiro quando essa reprodução termina, é interrompida, é deslocada pelo limite de vozes ou não consegue começar. Backends sem controles individuais retornam um handle já encerrado.

No iOS, um engine de áudio próprio de uma biblioteca que toca fora de `audio` e `Video`, como uma `AudioQueue`, mantém a única sessão de áudio do aplicativo com `audio.HoldSession(core.AudioSessionPlayback)` enquanto toca e chama a função de liberação retornada quando para. Ele aceita os níveis que o `AudioSession` de um player aceita, ao lado dos vídeos, players e gravações do aplicativo, então `AudioSessionPlayback` e `AudioSessionMixWithOthers` continuam tocando com a chave Toque/Silencioso em silencioso. Em outros lugares, não retém nada.

Use `audio.Voice{Muted: true}` para iniciar um efeito em silêncio e `playback.SetVolume(0)` para silenciar um efeito ativo. Para áudio longo, `audio.NewPlayer` transmite uma fonte e `player.SetMuted(true)` silencia a saída enquanto a reprodução continua. Desativar o mudo restaura o volume configurado do player. `Voice.Volume` e `Player.SetVolume` usam zero para o volume máximo padrão.

## Áudio em loop

Defina `audio.Voice.Loop` para repetir a reprodução de um som até `Stop` ou `Close`. Para música transmitida, defina `audio.PlayerOptions.LoopStart` e chame `SetLoop(true)`. A primeira passagem inclui a introdução. As passagens seguintes começam no deslocamento. Um deslocamento zero repete a faixa inteira.

No macOS 14 e no iOS 17 ou posteriores, uma faixa finita usa a fila nativa para preparar cada repetição antes que a atual termine. Versões anteriores da Apple fazem um seek até o início do loop quando a passagem atual termina, com uma pequena pausa. No Linux e na web, um player em loop decodifica na memória uma faixa de até 32 MiB e 5 minutos, cerca de 23 MB por minuto, e a repete sem pausa. No Linux, uma faixa maior ou mais longa é transmitida pelo próprio decodificador e também se repete sem pausa; na web, ela volta ao início no fim, com uma pequena pausa. No Windows e no Android, um loop com início volta até ele no fim, com uma pequena pausa. Na web, um player em loop com uma taxa diferente de 1 também volta no fim, já que a reprodução sem pausas do navegador alteraria o tom com a taxa. Na web, um player em loop, como um som, só toca depois que o usuário tocou em algo na página, e antes disso falha com `NotAllowed`.

## Sincronização de áudio

Use `audio.Now(cx)` como relógio para reprodução agendada. Defina `audio.Voice.StartAt` como um momento futuro quando `audio.CanSchedule(cx)` for verdadeiro. Chame `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` para a rota de saída ativa. macOS, iOS, Linux e a web suportam inícios agendados; no Windows e no Android, `CanSchedule` é falso e um `StartAt` toca imediatamente. O valor `known` do callback diz se a rota relatou uma latência, o que o Windows e o Android não fazem.

## Limites de som

Use `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` antes de carregar sons para alterar os limites do engine. `MaxEncodedBytes`, `MaxDecodedBytes` e `MaxPlaybacks` também podem ser definidos. Campos zerados usam os padrões de 8 MiB codificados e 5 segundos por som, 64 fontes, 16 MiB decodificados somando todos os sons e 32 reproduções sobrepostas por saída. Os sons existentes permanecem carregados e contam para os novos limites. Escopos restritos mantêm os limites padrão dentro do orçamento do engine. O SoundPool do Android reproduz no máximo 32 sons de uma vez e decodifica no máximo 1 MiB de cada, independentemente dos limites.

## Áudio PCM sob demanda

Use `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` para reproduzir PCM Float32 intercalado que seu aplicativo decodifica ou sintetiza. `Start` começa a puxar amostras, `Pause` interrompe as requisições e o escopo dono fecha a saída quando é encerrado. macOS, iOS, Android, Windows, Linux e a web suportam esse fluxo. Outros alvos retornam `audio.ErrUnsupported`.

`Render` retorna o número de quadros que preencheu. Ele roda na thread de áudio e deve evitar bloqueio, alocação e acesso ao grafo. Um preenchimento incompleto toca silêncio no restante e incrementa `Underruns`. `Position` retorna a contagem monotônica de quadros e o tempo do host naquele quadro. Use `Flush` para descartar quadros pendentes e `Latency` para ler a latência do buffer. Mudanças de rota e interrupções pausam a saída e chamam `OnInterrupt` no engine. O aplicativo pode retomá-la com `Start`.

## Reproduzindo agora

Use `cx.SetNowPlaying(core.NowPlaying{...})` para mostrar a mídia atual do aplicativo na Central de Controle e na barra de menus do macOS. Forneça `Title`, `Artist`, `Album` e, opcionalmente, `Artwork` como um `*core.ImageSource`. Uma `Duration` zero significa uma transmissão ao vivo. Informe a `Position` atual e a `Rate` de reprodução (zero enquanto pausado, um na velocidade normal). Publique novamente quando a faixa, a posição ou a taxa mudar. O sistema avança a posição entre as chamadas.

Liste os controles de transporte suportados em `Commands`, como `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` e `core.MediaSeek`. Trate as solicitações com `cx.OnMediaCommand`. O callback recebe o `Kind` do comando e, para um seek, a `Position` solicitada. O handler ativo mais recente recebe os comandos. Chame `cx.ClearNowPlaying()` quando o aplicativo terminar de reproduzir. Enquanto o aplicativo publica manualmente, os vídeos controlados no macOS suspendem a própria publicação. Verifique `cx.Env().CanShowNowPlaying()` para o suporte da plataforma.

## Reconhecimento de fala

`cx.StartSpeech` reconhece fala com o reconhecedor do sistema onde `cx.Env().CanRecognizeSpeech()` diz que ele existe (macOS, iOS, Android, Windows e navegadores que expõem `SpeechRecognition` ou `webkitSpeechRecognition`), e responde com a transcrição à medida que ela muda. Nas plataformas Apple, declare `NSMicrophoneUsageDescription` e `NSSpeechRecognitionUsageDescription` em `apple.info`; no Android, adicione `RECORD_AUDIO` a `android.permissions`. Em um teste headless, `app.Speech` contém uma `nsgotest.SpeechSession` enquanto o reconhecimento está ativo. Use `app.HearSpeech` e `app.EndSpeech` para entregar resultados.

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

## Lendo texto em voz alta

`cx.Speak` lê o texto em voz alta com a voz do sistema para um idioma onde `cx.Env().CanSpeak()` diz que a plataforma fala: macOS, iOS, tvOS, Android, Windows, a web e Linux com speech-dispatcher. Uma fala de cada vez: outro `Speak` interrompe a que está falando, assim como `cx.StopSpeaking` e o fim do escopo que a iniciou. `done` recebe uma vez como ela terminou: concluída, interrompida ou com falha, com um `core.SpeakError`, como `core.SpeakLanguageUnavailable` quando nenhuma voz instalada fala o idioma.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` e `Pitch` vão de 0.5 a 2, sendo 1 o valor da própria voz. `cx.Voices("ja", ...)` lista as vozes instaladas para um idioma, para que o aplicativo possa pedir ao usuário que instale uma que falta ou deixá-lo escolher uma, cujo `ID` vai em `core.Voice`. Os navegadores só falam depois que o usuário tocou em algo na página, e antes disso falham com `core.SpeakNotAllowed`.
