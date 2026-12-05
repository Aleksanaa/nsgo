---
title: オーディオと音声
description: 音とストリームを再生し、PCM を出力し、録音し、再生中の内容を表示し、音声を認識し、テキストを読み上げる。
group: プラットフォーム機能
order: 67
---

動画とカメラは [Web ビュー、動画、カメラ](web-views.md)を参照してください。

## オーディオ

`audio.LoadSound` は短い音をメモリに読み込み、同時に何度も再生できます。

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` は再生ごとの `Volume`、`Rate`、`Pan` を設定します。`Play` は、その再生を変えたり止めたりするハンドルを返します。
- `audio.NewPlayer` は長い音声をストリーミングし、`Play`、`Pause`、`Seek`、`SetVolume`、`SetRate`、`SetMuted` を持ちます。
- Apple プラットフォーム、Windows、Android、Web は WAV、AAC、MP3 を再生し、Linux は GStreamer を使います。`cx.Env().CanPlayAudio()` で再生できるかがわかります。
- ブラウザはユーザーが何かを押すまで音を出しません。先に読み込み、押下時に再生してください。

## ループ再生

`audio.Voice.Loop` は音を繰り返します。イントロのある曲では `audio.PlayerOptions.LoopStart` を設定して `SetLoop(true)` を呼ぶと、2 周目以降はそこから始まります。ほとんどのプラットフォームは途切れずにループします。

## オーディオのタイミング

`audio.Now(cx)` はオーディオの時計です。`audio.CanSchedule(cx)` が true のプラットフォーム（Apple、Linux、Web）では、`Voice.StartAt` で正確な時刻に鳴らせます。`audio.OutputLatency` は出力の遅延を報告します。

## 音の上限

既定では、1 つの音は最大 5 秒・8 MiB、音は 64 個、同時再生は 32 個までです。読み込む前に `audio.SetSoundLimits` で引き上げます。

## PCM のプル出力

`audio.NewOutput` は、デコーダやシンセサイザーなどアプリが作る Float32 のサンプルを再生します。`Render` 関数はオーディオスレッドで動くので、ブロックやメモリ確保をせずにすばやくバッファを埋めてください。

## マイクの選択

`microphone.Devices()` は入力デバイスを一覧し、`RecordOptions.Device` で録音元を選びます。`WatchDevices` は接続を監視します。

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

入力を一覧できるのは今のところ macOS だけで、ほかでは既定のデバイスで録音します。

## 再生中の情報

`cx.SetNowPlaying` は macOS のコントロールセンターに、タイトル、アートワーク、位置、速度とともに現在の曲を表示します。`cx.OnMediaCommand` が再生、一時停止、シークを処理し、`cx.ClearNowPlaying()` で消します。

## 音声認識

`cx.StartSpeech` は macOS、iOS、Android、Windows、一部のブラウザで、システムの認識エンジンで音声を文字にします。マイクと音声認識の権限を宣言してください。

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

## テキストの読み上げ

`cx.Speak` はテキストを読み上げます。新しい `Speak` か `cx.StopSpeaking` で中断します。

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` と `Pitch` は 0.5〜2 です。
- `cx.Voices("ja", ...)` はインストール済みの音声を一覧します。
- `cx.Env().CanSpeak()` で読み上げられるかがわかります。ミニプログラムで読み上げられるのは WeChat だけで、[プラグイン](building/mini-programs.md#知っておくこと)が必要です。
