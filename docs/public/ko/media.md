---
title: 오디오와 음성
description: 사운드와 스트림 재생과 반복, PCM 렌더링, 선택한 마이크로 녹음, 재생 중 정보 표시, 음성 인식과 텍스트 읽기.
group: 플랫폼 기능
order: 69
---

## 오디오

`audio` 패키지는 `cx.Env().CanPlayAudio()`가 true인 곳에서 메모리로 한 번 디코딩되는 짧은 사운드(`audio.LoadSound`)와 스트리밍되는 긴 오디오(`audio.NewPlayer`)를 재생합니다. 그 밖의 곳에서는 호출이 `audio.Unavailable`로 실패합니다.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice`는 재생별 `Volume`(0에서 1, 0은 1로 취급), `Rate`(0.5에서 2, 0은 1로 취급), `Pan`(-1은 완전히 왼쪽, 1은 완전히 오른쪽, 0은 가운데)을 설정합니다. 이 범위를 벗어난 값은 범위 안으로 고정되고 NaN은 기본값을 사용합니다. `Sound.Stop`은 사운드의 모든 재생을 중지하고, `Close`는 사운드를 해제하며, 소유 스코프가 해제될 때도 마찬가지입니다. `Player`는 `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop`, `Close`를 지원합니다. 현재 macOS, iOS, Windows, Linux, Android, 웹이 오디오를 재생합니다. Apple, Windows, 브라우저 백엔드는 WAV, AAC, MP3를 지원합니다. Linux는 GStreamer 코덱을 사용하며, 스트리밍 플레이어는 1× 속도로 재생합니다. Android는 뷰가 화면을 벗어나면 플레이어를 일시 정지하고, 디코딩된 각 사운드를 1 MiB로 제한합니다. tvOS, watchOS, HarmonyOS, 미니 프로그램은 여전히 `CanPlayAudio`를 false로 보고합니다.

브라우저는 소리가 나는 재생에 사용자 제스처를 요구합니다. 짧은 사운드는 미리 로드한 다음, 클릭, 탭 또는 키 입력 후에 `Sound.Play`를 호출하세요. 제스처 전에 재생한 사운드는 소리가 나지 않습니다. 브라우저가 재생을 막으면 플레이어의 `Play` 콜백은 `audio.NotAllowed`를 받습니다. 사용자 제스처에서 다시 시도하세요.

`Sound.Play`는 `audio.Playback`을 반환하며, macOS, iOS, Windows, Linux, 웹에서는 이것으로 자체 볼륨과 속도를 설정하거나 독립적으로 중지할 수 있습니다. `Ended()`는 반응형이며, 그 재생이 끝나거나, 중지되거나, 음성 수 제한으로 밀려나거나, 시작할 수 없으면 true가 됩니다. 개별 제어가 없는 백엔드는 이미 끝난 핸들을 반환합니다.

iOS에서 `AudioQueue`처럼 `audio`와 `Video` 밖에서 재생하는 라이브러리 자체의 오디오 엔진은 재생하는 동안 `audio.HoldSession(core.AudioSessionPlayback)`으로 앱의 단일 오디오 세션을 유지하고, 재생을 멈추면 반환된 해제 함수를 호출합니다. 이는 앱의 비디오, 플레이어, 녹음과 함께 플레이어의 `AudioSession`이 사용하는 수준을 받으므로, `AudioSessionPlayback`과 `AudioSessionMixWithOthers`는 벨/무음 스위치가 무음일 때도 계속 재생합니다. 다른 곳에서는 아무것도 유지하지 않습니다.

효과음을 소리 없이 시작하려면 `audio.Voice{Muted: true}`를, 재생 중인 효과음을 무음으로 만들려면 `playback.SetVolume(0)`을 사용하세요. 긴 오디오의 경우 `audio.NewPlayer`가 소스를 스트리밍하고, `player.SetMuted(true)`는 재생을 계속하면서 출력을 무음으로 만듭니다. 음소거를 해제하면 플레이어에 설정된 볼륨이 복원됩니다. `Voice.Volume`과 `Player.SetVolume`에서 0은 기본 최대 볼륨을 뜻합니다.

## 오디오 반복 재생

`audio.Voice.Loop`를 설정하면 `Stop` 또는 `Close`까지 사운드 재생을 반복합니다. 스트리밍 음악의 경우 `audio.PlayerOptions.LoopStart`를 설정하고 `SetLoop(true)`를 호출하세요. 첫 재생에는 인트로가 포함됩니다. 이후 재생은 오프셋에서 시작합니다. 오프셋이 0이면 트랙 전체를 반복합니다.

macOS 14 및 iOS 17 이상에서 길이가 유한한 트랙은 네이티브 큐를 사용해 현재 재생이 끝나기 전에 다음 반복을 준비합니다. 이전 Apple 버전은 현재 재생이 끝날 때 루프 시작 지점으로 탐색하므로 짧은 공백이 생깁니다. Linux와 웹에서 반복 재생 플레이어는 최대 32 MiB, 5분 길이의 트랙을 메모리로 디코딩하고(분당 약 23 MB) 공백 없이 반복합니다. Linux에서는 더 크거나 긴 트랙도 자체 디코더를 통해 스트리밍되며 마찬가지로 공백 없이 반복합니다. 웹에서는 끝에서 다시 탐색하므로 짧은 공백이 생깁니다. Windows와 Android에서 시작 지점이 있는 루프는 끝에서 그 지점으로 다시 탐색하므로 짧은 공백이 생깁니다. 웹에서 재생 속도가 1이 아닌 반복 재생 플레이어도 끝에서 다시 탐색합니다. 브라우저의 공백 없는 재생은 속도에 따라 음높이를 바꾸기 때문입니다. 웹에서 반복 재생 플레이어는 사운드와 마찬가지로 사용자가 페이지에서 무언가를 누른 뒤에만 재생되며, 그 전에는 `NotAllowed`로 실패합니다.

## 오디오 타이밍

시간이 정해진 재생에는 `audio.Now(cx)`를 시계로 사용하세요. `audio.CanSchedule(cx)`가 true이면 `audio.Voice.StartAt`을 미래 시각으로 설정하세요. 활성 출력 경로에 대해서는 `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })`를 호출하세요. macOS, iOS, Linux, 웹은 시간 지정 시작을 지원합니다. Windows와 Android에서는 `CanSchedule`이 false이며 `StartAt`이 즉시 재생됩니다. 콜백의 `known` 값은 경로가 지연 시간을 보고했는지 알려 주며, Windows와 Android는 보고하지 않습니다.

## 사운드 제한

엔진의 제한을 변경하려면 사운드를 로드하기 전에 `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})`를 사용하세요. `MaxEncodedBytes`, `MaxDecodedBytes`, `MaxPlaybacks`도 설정할 수 있습니다. 0인 필드는 기본값을 사용합니다. 기본값은 사운드당 인코딩 8 MiB와 5초, 소스 64개, 전체 사운드 합계 디코딩 16 MiB, 출력당 겹쳐 재생 32개입니다. 기존 사운드는 로드된 상태로 남으며 새 제한에 포함됩니다. 제한된 스코프는 엔진 예산 내에서 기본 제한을 유지합니다. Android의 SoundPool은 제한과 관계없이 한 번에 최대 32개의 사운드를 재생하며 각 사운드에서 최대 1 MiB를 디코딩합니다.

## PCM 오디오 풀(pull) 재생

앱이 디코딩하거나 합성한 인터리브 Float32 PCM을 재생하려면 `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})`를 사용하세요. `Start`는 샘플 가져오기를 시작하고, `Pause`는 가져오기를 멈추며, 소유 스코프가 사라질 때 출력이 닫힙니다. macOS, iOS, Android, Windows, Linux, 웹이 이 스트림을 지원합니다. 다른 타깃은 `audio.ErrUnsupported`를 반환합니다.

`Render`는 채운 프레임 수를 반환합니다. 오디오 스레드에서 실행되므로 블로킹, 메모리 할당, 그래프 접근을 피해야 합니다. 덜 채우면 나머지 부분은 무음으로 재생되고 `Underruns`가 증가합니다. `Position`은 단조 증가하는 프레임 수와 그 프레임의 호스트 시간을 반환합니다. 대기 중인 프레임을 버리려면 `Flush`를, 버퍼 지연 시간을 읽으려면 `Latency`를 사용하세요. 경로 변경과 중단이 일어나면 출력이 일시 정지되고 엔진에서 `OnInterrupt`가 호출됩니다. 앱은 `Start`로 출력을 재개할 수 있습니다.

## 지금 재생 중

macOS의 제어 센터와 메뉴 막대에 앱의 현재 미디어를 표시하려면 `cx.SetNowPlaying(core.NowPlaying{...})`을 사용하세요. `Title`, `Artist`, `Album`과 선택 사항인 `Artwork`를 `*core.ImageSource`로 제공합니다. `Duration`이 0이면 라이브 스트림을 뜻합니다. 현재 `Position`과 재생 `Rate`(일시 정지 중에는 0, 일반 속도에서는 1)를 제공하세요. 트랙, 위치 또는 속도가 바뀌면 다시 게시하세요. 호출 사이에는 시스템이 위치를 진행시킵니다.

지원하는 전송 컨트롤을 `Commands`에 나열하세요. 예를 들어 `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause`, `core.MediaSeek` 등이 있습니다. 요청은 `cx.OnMediaCommand`로 처리합니다. 콜백은 명령의 `Kind`와, 탐색(seek)인 경우 요청된 `Position`을 받습니다. 살아 있는 가장 최근의 핸들러가 명령을 받습니다. 앱의 재생이 끝나면 `cx.ClearNowPlaying()`을 호출하세요. 앱이 수동으로 게시하는 동안 macOS의 제어되는 비디오는 자체 게시를 중단합니다. 플랫폼 지원 여부는 `cx.Env().CanShowNowPlaying()`으로 확인하세요.

## 음성 인식

`cx.StartSpeech`는 `cx.Env().CanRecognizeSpeech()`가 인식기가 있다고 알려 주는 곳(macOS, iOS, Android, Windows, 그리고 `SpeechRecognition` 또는 `webkitSpeechRecognition`을 제공하는 브라우저)에서 시스템 인식기로 음성을 인식하고, 변경될 때마다 받아쓴 텍스트로 응답합니다. Apple 플랫폼에서는 `apple.info`에 `NSMicrophoneUsageDescription`과 `NSSpeechRecognitionUsageDescription`을 선언하고, Android에서는 `android.permissions`에 `RECORD_AUDIO`를 추가하세요. 헤드리스 테스트에서는 인식이 활성화되어 있는 동안 `app.Speech`가 `nsgotest.SpeechSession`을 가집니다. 결과를 전달하려면 `app.HearSpeech`와 `app.EndSpeech`를 사용하세요.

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

## 텍스트 읽어 주기

`cx.Speak`는 `cx.Env().CanSpeak()`가 플랫폼이 말할 수 있다고 알려 주는 곳, 즉 macOS, iOS, tvOS, Android, Windows, 웹, 그리고 speech-dispatcher가 있는 Linux에서 해당 언어의 시스템 음성으로 텍스트를 소리 내어 읽습니다. 한 번에 하나의 발화만 말합니다. 다른 `Speak`는 말하고 있던 발화를 끊으며, `cx.StopSpeaking`과 그 발화를 말한 스코프의 종료도 마찬가지입니다. `done`은 발화가 어떻게 끝났는지 한 번 받습니다. 완료, 중지, 또는 `core.SpeakError`로 인한 실패이며, 예를 들어 해당 언어를 말하는 음성이 설치되어 있지 않으면 `core.SpeakLanguageUnavailable`입니다.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate`와 `Pitch`는 0.5부터 2까지이며, 1은 음성 고유의 값입니다. `cx.Voices("ja", ...)`는 언어에 대해 설치된 음성을 나열하므로, 앱은 사용자에게 없는 음성을 설치하도록 요청하거나 음성을 고르게 할 수 있으며, 고른 음성의 `ID`를 `core.Voice`에 넣습니다. 브라우저는 사용자가 페이지에서 무언가를 누른 뒤에만 말하며, 그 전에는 `core.SpeakNotAllowed`로 실패합니다.
