---
title: 音频与语音
description: 播放和循环音效与音频流，渲染 PCM，用选定的麦克风录音，显示正在播放的内容，识别语音并朗读文本。
group: 平台功能
order: 69
---

## 音频播放

短音效用 `audio.LoadSound` 加载，可多次重叠播放。需要暂停、跳转、调速或循环的流式音频用 `audio.NewPlayer`。`cx.Env().CanPlayAudio()` 报告平台是否支持。macOS、iOS、Windows、Linux、Android 和 Web 已能播放音频：Apple、Windows 和浏览器后端支持 WAV、AAC 和 MP3，Linux 使用 GStreamer 解码。Android 会在视图离开屏幕时暂停播放器，每个音效解码后最多 1 MiB。tvOS、watchOS、HarmonyOS 和小程序仍将 `CanPlayAudio` 报告为 false。

浏览器需要用户操作才能播放有声内容。可提前加载短音效，在点击、轻触或按键后调用 `Sound.Play`。用户操作之前播放的音效无声。如果浏览器拒绝播放，播放器的 `Play` 回调会收到 `audio.NotAllowed`。可在下一次用户操作中重试。

用 `audio.LoadSound` 加载短音效，再用 `sound.Play(audio.Voice{})` 播放。多次调用可以重叠播放。在 macOS、iOS、Windows、Linux、Android 和 Web 上，可以用返回的 `audio.Playback` 单独调整音量、倍速和声道位置，或停止本次播放。播放结束、停止、超过并发上限被淘汰，或无法启动时，响应式的 `Ended()` 变为 true。无法单独控制每次播放的后端会返回一个已结束的句柄。

在 iOS 上，库自带的、不经 `audio` 和 `Video` 播放的音频引擎（如 `AudioQueue`）在播放期间用 `audio.HoldSession(core.AudioSessionPlayback)` 持有应用唯一的音频会话，停止时调用返回的 release。它与播放器的 `AudioSession` 取相同的级别，和应用的视频、播放器与录音一同权衡，因此 `AudioSessionPlayback` 和 `AudioSessionMixWithOthers` 在响铃/静音开关拨到静音时仍会出声。其他平台上它什么也不持有。

用 `audio.Voice{Muted: true}` 静音启动音效，也可用 `playback.SetVolume(0)` 将正在播放的音效静音，用 `playback.SetPan(-1)` 或 `SetPan(1)` 将它移到左声道或右声道。长音频用 `audio.NewPlayer` 流式播放，`player.SetMuted(true)` 可在保持播放进度的同时静音。取消静音会恢复播放器设定的音量。`Voice.Volume` 和 `Player.SetVolume` 以零表示默认满音量。

## 循环播放音频

设置 `audio.Voice.Loop` 可让单次音效持续重复，直到调用 `Stop` 或 `Close`。音乐可设置 `audio.PlayerOptions.LoopStart`，再调用 `SetLoop(true)`。第一遍包含前奏，之后从指定位置重复。偏移量为零时重复整条音轨。

在 macOS 14 和 iOS 17 或更新版本上，时长已知的音轨使用原生队列，在当前一遍结束前准备下一遍。更早的 Apple 系统在当前一遍结束时跳到循环起点，会有短暂间隙。在 Linux 和 Web 上，循环播放的播放器会把不超过 32 MiB 且不超过 5 分钟的音轨解码到内存（每分钟约 23 MB），无间隙地重复。在 Linux 上，更大或更长的音轨改由播放器自己的解码器流式播放，同样没有间隙；在 Web 上则在结尾跳回起点，会有短暂间隙。在 Windows 和 Android 上，带起点的循环在结尾跳回起点，会有短暂间隙。在 Web 上，速率不为 1 的循环播放器同样在结尾跳回起点，因为浏览器的无间隙播放会让音高随速率变化。在 Web 上，循环播放的播放器和音效一样，要等用户在页面上按过某个控件后才会播放，在此之前会以 `NotAllowed` 失败。

## 音频时序

用 `audio.Now(cx)` 读取预约播放的时钟。`audio.CanSchedule(cx)` 为 true 时，可将 `audio.Voice.StartAt` 设置为将来的时刻。调用 `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` 可读取当前音频输出路径的延迟。macOS、iOS、Linux 和 Web 支持预约播放；在 Windows 和 Android 上 `CanSchedule` 为 false，设置了 `StartAt` 的声音会立即播放。回调中的 `known` 表示当前路径是否报告了延迟，Windows 和 Android 不报告延迟。

## 音效限制

加载音效前，可以调用 `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` 调整引擎的限制。也可以设置 `MaxEncodedBytes`、`MaxDecodedBytes` 和 `MaxPlaybacks`。零值使用默认限制：单个音效编码后最多 8 MiB、时长最多 5 秒，引擎最多 64 个音源、解码后总计最多 16 MiB，每个输出最多同时播放 32 路。已加载的音效会继续计入新的限制。受限作用域在引擎预算内继续使用默认限制，无论应用如何设置。无论限制如何设置，Android 的 SoundPool 最多同时播放 32 路，每个音效解码后最多 1 MiB。

## 拉取式 PCM 音频

用 `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` 播放应用解码或合成的交错 Float32 PCM。`Start` 开始拉取采样，`Pause` 停止拉取，所属作用域销毁时会关闭输出。macOS、iOS、Android、Windows、Linux、Web 和小游戏支持此输出，其他目标返回 `audio.ErrUnsupported`。

`Render` 返回填入的音频帧数。它在音频线程上运行，须避免阻塞、分配内存或访问响应式图。填入的帧数不足时，剩余部分播放静音并增加一次 `Underruns`。`Position` 返回单调递增的帧数及该帧对应的主机时间。`Flush` 丢弃待播放的帧，`Latency` 返回缓冲延迟。音频输出线路变化或会话被中断时，输出暂停并在引擎中调用 `OnInterrupt`。应用可调用 `Start` 恢复。

## 选择麦克风

`microphone.Devices()` 列出应用可以录音的输入设备，例如内置麦克风、耳机或 USB 音频接口，每个设备有 `ID`、`Name`，以及它是否为系统的 `Default`。把 `ID` 填进 `microphone.RecordOptions.Device`，或传给 `microphone.CaptureFrom(id, rate, samples)`，即可从该设备录音，系统默认输入保持不变；空 ID 从默认输入录音。没有设备对应的 ID（例如已拔下的耳机）返回 `microphone.ErrNoDevice`。

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

每当有输入设备接入或断开、或默认输入改变时，`WatchDevices` 会在该包自己的 goroutine 上调用传入的函数。列出设备不需要权限；录音仍会请求麦克风权限。macOS 会列出输入设备；其他目标暂时不列出任何设备，只从默认输入录音。在无界面测试中，`nsgotest.Microphone.Devices` 设定应用看到、`RecordWAV` 录音所用的设备，`SetDevices` 修改它，每个 `Recorded` 记录它来自哪个设备；`CaptureFrom` 没有模拟，仍按系统真实的输入设备核对 ID。

## 正在播放

用 `cx.SetNowPlaying(core.NowPlaying{...})` 在 macOS 的控制中心和菜单栏显示应用正在播放的媒体。可提供 `Title`、`Artist`、`Album` 和 `*core.ImageSource` 类型的可选封面 `Artwork`。`Duration` 为零表示直播。填写当前的 `Position` 和播放速率 `Rate`，暂停时填零，正常速度填一。曲目、位置或速率变化时再次发布，两次调用之间由系统推进播放位置。

用 `Commands` 列出支持的控制项，例如 `core.MediaPlay`、`core.MediaPause`、`core.MediaTogglePlayPause` 和 `core.MediaSeek`。用 `cx.OnMediaCommand` 处理请求，回调会收到命令的 `Kind`，跳转时还会收到目标 `Position`。仍然有效的处理函数中，最后注册的接收命令。应用结束播放时调用 `cx.ClearNowPlaying()`。应用主动发布期间，macOS 上带控制条的视频会暂停自动发布。用 `cx.Env().CanShowNowPlaying()` 查看平台是否支持。

## 语音识别

`cx.StartSpeech` 在 `cx.Env().CanRecognizeSpeech()` 为真时用系统识别器识别语音（支持 macOS、iOS、Android、Windows 以及提供 `SpeechRecognition` 或 `webkitSpeechRecognition` 的浏览器），并随着转写结果变化返回文本。在 Apple 平台上需在 `apple.info` 中声明 `NSMicrophoneUsageDescription` 和 `NSSpeechRecognitionUsageDescription`；在 Android 上需在 `android.permissions` 中添加 `RECORD_AUDIO`。在无头测试中，识别期间 `app.Speech` 保存一个 `nsgotest.SpeechSession`。使用 `app.HearSpeech` 和 `app.EndSpeech` 交付结果。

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

## 朗读文本

`cx.Speak` 在 `cx.Env().CanSpeak()` 为真时用系统中某种语言的语音朗读文本：macOS、iOS、tvOS、watchOS、Android、Windows、Web，以及装有 speech-dispatcher 的 Linux。同一时间只朗读一段：新的 `Speak` 会打断正在朗读的那段，`cx.StopSpeaking` 和发起朗读的作用域结束也会停止它。`done` 只会收到一次结束方式：读完、被停止，或因 `core.SpeakError` 失败，例如没有安装该语言的语音时返回 `core.SpeakLanguageUnavailable`。

```go
cx.Speak("おはようございます", core.Voice{Lang: "ja-JP", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` 和 `Pitch` 的范围是 0.5 到 2，1 为语音本身的语速和音高。`cx.Voices("ja", ...)` 列出某种语言已安装的语音，应用可以提示用户安装缺少的语音，或让用户挑选，把选中语音的 `ID` 填进 `core.Voice`。浏览器要等用户在页面上按过某个控件后才会朗读，在此之前返回 `core.SpeakNotAllowed`。

在小程序中，微信基础库（`wx`）、QQ（`qq`）、手机端支付宝（`my`）和抖音（`tt`）均未内置客户端文本转语音接口，因此 `cx.Env().CanSpeak()` 默认返回 false。在微信上，如果在微信公众平台后台添加了官方「微信同声传译」（`WechatSI`，`wx069ba97219f66d99`）插件，并在 `nsgo.yaml` 中设置 `miniprogram.wechat_speech_plugin`（例如 `"0.3.5"`），则可通过该插件与 `InnerAudioContext` 朗读 `zh-CN` 和 `en-US` 文本（支持 0.5 至 2 倍 `Rate`，忽略 `Pitch`）；仅当运行时成功加载插件时 `CanSpeak()` 才为 true。
