---
title: 音訊與語音
description: 播放聲音和音訊流、輸出 PCM、錄音、顯示正在播放的內容、識別語音和朗讀文字。
group: 平台功能
order: 67
---

影片和相機見[網頁檢視、影片與相機](web-views.md)。

## 音訊

`audio.LoadSound` 把短音效載入到記憶體中，可以同時播放多次：

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` 設定每次播放的 `Volume`、`Rate` 和 `Pan`。`Play` 返回一個控制代碼，用來修改或停止這次播放。
- `audio.NewPlayer` 流式播放長音訊，支援 `Play`、`Pause`、`Seek`、`SetVolume`、`SetRate` 和 `SetMuted`。
- Apple 平台、Windows、Android 和 Web 能播放 WAV、AAC 和 MP3；Linux 使用 GStreamer。`cx.Env().CanPlayAudio()` 說明能否播放。
- 瀏覽器要等使用者按下某處後才能出聲：先載入，再在按下時播放。

## 迴圈播放

`audio.Voice.Loop` 讓音效迴圈。帶前奏的音樂，設定 `audio.PlayerOptions.LoopStart` 並呼叫 `SetLoop(true)`：之後每一遍從那裡開始。大多數平台無縫迴圈。

## 音訊定時

`audio.Now(cx)` 是音訊時鐘。在 `audio.CanSchedule(cx)` 為 true 的平台（Apple 平台、Linux、Web）上，`Voice.StartAt` 在精確的時間開始播放。`audio.OutputLatency` 報告輸出延遲。

## 音效限制

預設每個音效最長 5 秒、8 MiB，最多 64 個音效、32 個同時播放。載入前用 `audio.SetSoundLimits` 調高。

## 拉取 PCM 音訊

`audio.NewOutput` 播放應用程式生成的 Float32 取樣，比如來自解碼器或合成器。它的 `Render` 函式在音訊執行緒上執行：請儘快填滿緩衝區，不要阻塞或分配記憶體。

## 選擇麥克風

`microphone.Devices()` 列出輸入裝置，`RecordOptions.Device` 指定從哪個錄音。`WatchDevices` 監聽裝置連線：

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

目前只有 macOS 能列出輸入裝置；其他平台從預設裝置錄音。

## 正在播放

`cx.SetNowPlaying` 在 macOS 的控制中心顯示當前曲目，包括標題、封面、進度和速度。`cx.OnMediaCommand` 處理播放、暫停和跳轉；`cx.ClearNowPlaying()` 移除它。

## 語音識別

`cx.StartSpeech` 用系統的識別器把語音轉成文字，支援 macOS、iOS、Android、Windows 和部分瀏覽器。請宣告麥克風和語音識別權限。

```go
session, err := cx.StartSpeech(core.SpeechOptions{
	Lang:    "zh-CN",
	Interim: true,
	OnResult: func(text string, final bool) {
		transcript.Set(text)
	},
})
if err == nil {
	defer session.Stop()
}
```

## 朗讀文字

`cx.Speak` 朗讀文字。新的 `Speak` 或 `cx.StopSpeaking` 會打斷它。

```go
cx.Speak("おはようございます", core.Voice{Lang: "ja-JP", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` 和 `Pitch` 的範圍是 0.5 到 2。
- `cx.Voices("ja", ...)` 列出已安裝的語音。
- `cx.Env().CanSpeak()` 說明平台能否朗讀。小程式只有微信能朗讀，需要[外掛](building/mini-programs.md#須知)。
