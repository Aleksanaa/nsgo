---
title: 오디오와 음성
description: 소리와 스트림을 재생하고, PCM을 출력하고, 녹음하고, 재생 중인 정보를 보여 주고, 음성을 인식하고, 텍스트를 읽어 줍니다.
group: 플랫폼 기능
order: 67
---

비디오와 카메라는 [웹 뷰, 비디오, 카메라](web-views.md)를 보세요.

## 오디오

`audio.LoadSound`는 짧은 소리를 메모리에 불러와 여러 번 동시에 재생합니다.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice`는 재생마다 `Volume`, `Rate`, `Pan`을 정합니다. `Play`는 그 재생을 바꾸거나 멈추는 핸들을 반환합니다.
- `audio.NewPlayer`는 긴 오디오를 스트리밍하며 `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetMuted`가 있습니다.
- Apple 플랫폼, Windows, Android, 웹은 WAV, AAC, MP3를 재생하고, Linux는 GStreamer를 씁니다. `cx.Env().CanPlayAudio()`로 재생 가능 여부를 압니다.
- 브라우저는 사용자가 무언가를 누른 뒤에만 소리를 냅니다. 미리 불러 두고 누를 때 재생하세요.

## 반복 재생

`audio.Voice.Loop`는 소리를 반복합니다. 인트로가 있는 곡은 `audio.PlayerOptions.LoopStart`를 설정하고 `SetLoop(true)`를 호출하면 두 번째부터 거기서 시작합니다. 대부분의 플랫폼은 끊김 없이 반복합니다.

## 오디오 타이밍

`audio.Now(cx)`는 오디오 시계입니다. `audio.CanSchedule(cx)`가 true인 플랫폼(Apple, Linux, 웹)에서는 `Voice.StartAt`으로 정확한 시각에 소리를 냅니다. `audio.OutputLatency`는 출력 지연을 보고합니다.

## 소리 제한

기본적으로 소리 하나는 최대 5초·8 MiB, 소리 64개, 동시 재생 32개까지입니다. 불러오기 전에 `audio.SetSoundLimits`로 높입니다.

## PCM 끌어오기 출력

`audio.NewOutput`은 디코더나 신시사이저처럼 앱이 만드는 Float32 샘플을 재생합니다. `Render` 함수는 오디오 스레드에서 돌므로, 막거나 메모리를 할당하지 말고 빠르게 버퍼를 채우세요.

## 마이크 선택

`microphone.Devices()`는 입력을 나열하고, `RecordOptions.Device`로 녹음할 입력을 고릅니다. `WatchDevices`는 연결을 지켜봅니다.

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

입력을 나열하는 것은 아직 macOS뿐이며, 다른 곳에서는 기본 입력으로 녹음합니다.

## 재생 중 정보

`cx.SetNowPlaying`은 macOS 제어 센터에 제목, 아트워크, 위치, 속도와 함께 현재 곡을 보여 줍니다. `cx.OnMediaCommand`가 재생, 일시 정지, 탐색을 처리하고, `cx.ClearNowPlaying()`으로 지웁니다.

## 음성 인식

`cx.StartSpeech`는 macOS, iOS, Android, Windows와 일부 브라우저에서 시스템 인식기로 음성을 텍스트로 바꿉니다. 마이크와 음성 인식 권한을 선언하세요.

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

`cx.Speak`는 텍스트를 읽어 줍니다. 새 `Speak`나 `cx.StopSpeaking`이 끊습니다.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate`와 `Pitch`는 0.5~2입니다.
- `cx.Voices("ja", ...)`는 설치된 음성을 나열합니다.
- `cx.Env().CanSpeak()`로 읽어 줄 수 있는지 압니다. 미니 프로그램은 WeChat에서만 [플러그인](building/mini-programs.md#알아둘-점)으로 읽어 줍니다.
