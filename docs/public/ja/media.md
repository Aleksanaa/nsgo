---
title: オーディオと音声
description: 効果音とストリームの再生とループ、PCM のレンダリング、マイクを選んでの録音、再生中の情報の表示、音声認識と読み上げ。
group: プラットフォーム機能
order: 69
---

## オーディオ

`audio` パッケージは、`cx.Env().CanPlayAudio()` が true の環境で、一度メモリにデコードする短いサウンド（`audio.LoadSound`）と、ストリーミングする長いオーディオ（`audio.NewPlayer`）を再生します。それ以外の環境では、呼び出しは `audio.Unavailable` で失敗します。

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` は再生ごとの `Volume`（0 から 1、0 は 1 として扱う）、`Rate`（0.5 から 2、0 は 1 として扱う）、`Pan`（-1 が左いっぱい、1 が右いっぱい、0 が中央）を設定します。範囲外の値は範囲内に丸められ、NaN はデフォルト値になります。`Sound.Stop` はそのサウンドのすべての再生を停止し、`Close` はサウンドを解放します。所有するスコープが破棄されたときも同様に解放されます。`Player` は `Play`、`Preload`、`Pause`、`Seek`、`SetVolume`、`SetRate`、`SetLoop`、`Close` に対応しています。現在オーディオを再生できるのは macOS、iOS、Windows、Linux、Android、Web です。Apple、Windows、ブラウザーのバックエンドは WAV、AAC、MP3 に対応しています。Linux は GStreamer のコーデックを使い、ストリーミングのプレーヤーは 1× で再生します。Android は、ビューが画面から離れるとプレーヤーを一時停止し、デコードする各サウンドを 1 MiB に制限します。tvOS、watchOS、HarmonyOS、ミニプログラムは、現在も `CanPlayAudio` が false です。

ブラウザーでは、音の出る再生にユーザー操作が必要です。短いサウンドは事前に読み込んでおき、クリック、タップ、キー入力の後に `Sound.Play` を呼び出してください。操作の前に再生したサウンドは無音になります。ブラウザーが再生をブロックした場合、プレーヤーの `Play` のコールバックは `audio.NotAllowed` を受け取ります。ユーザー操作から再試行してください。

`Sound.Play` は `audio.Playback` を返します。macOS、iOS、Windows、Linux、Web では、これを使って個別に音量やレートを設定したり停止したりできます。`Ended()` はリアクティブで、その再生が終了した、停止した、ボイス数の上限で押し出された、または開始できなかった場合に true になります。個別の制御を持たないバックエンドは、終了済みのハンドルを返します。

iOS では、`AudioQueue` のように `audio` と `Video` の外で再生するライブラリ独自のオーディオエンジンは、再生中は `audio.HoldSession(core.AudioSessionPlayback)` でアプリの唯一のオーディオセッションを保持し、停止したら返された解放関数を呼び出します。これは、アプリのビデオ、プレーヤー、録音と並んで、プレーヤーの `AudioSession` と同じレベルを受け取るので、`AudioSessionPlayback` と `AudioSessionMixWithOthers` は着信／サイレントスイッチがサイレントでも再生を続けます。その他の環境では何も保持しません。

効果音を無音で開始するには `audio.Voice{Muted: true}` を、再生中の効果音を無音にするには `playback.SetVolume(0)` を使います。長いオーディオでは、`audio.NewPlayer` がソースをストリーミングし、`player.SetMuted(true)` は再生を続けたまま出力を無音にします。ミュートを解除すると、プレーヤーに設定された音量が戻ります。`Voice.Volume` と `Player.SetVolume` では、0 はデフォルトの最大音量を意味します。

## オーディオのループ再生

`audio.Voice.Loop` を設定すると、`Stop` または `Close` までサウンドの再生を繰り返します。ストリーミングされる音楽では、`audio.PlayerOptions.LoopStart` を設定して `SetLoop(true)` を呼び出します。1 周目にはイントロが含まれます。2 周目以降はそのオフセットから始まります。オフセットが 0 の場合はトラック全体を繰り返します。

macOS 14 と iOS 17 以降では、長さが有限のトラックはネイティブのキューを使い、現在の周が終わる前に次の繰り返しを準備します。それより前の Apple のバージョンでは、現在の周が終わったときにループの開始位置へシークするため、短い途切れが生じます。Linux と Web では、ループするプレーヤーは最大 32 MiB かつ 5 分までのトラックをメモリにデコードし（1 分あたり約 23 MB）、途切れなく繰り返します。Linux では、それより大きいか長いトラックは独自のデコーダーでストリーミングされ、やはり途切れなく繰り返します。Web では終わりで先頭側にシークするため、短い途切れが生じます。Windows と Android では、開始位置を持つループは終わりでそこへシークするため、短い途切れが生じます。Web では、ブラウザーの途切れのない再生はレートに応じてピッチを変えてしまうため、レートが 1 以外のループするプレーヤーも終わりでシークします。Web では、ループするプレーヤーはサウンドと同様に、ユーザーがページ上で何かを押した後でのみ再生され、それより前は `NotAllowed` で失敗します。

## オーディオのタイミング

時刻を指定した再生のクロックには `audio.Now(cx)` を使います。`audio.CanSchedule(cx)` が true の場合、`audio.Voice.StartAt` に未来の時刻を設定します。アクティブな出力経路について `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` を呼び出します。macOS、iOS、Linux、Web は時刻指定の開始に対応しています。Windows と Android では `CanSchedule` が false で、`StartAt` を指定してもすぐに再生されます。コールバックの `known` の値は、経路がレイテンシーを報告したかどうかを示します。Windows と Android は報告しません。

## サウンドの制限

エンジンの制限を変更するには、サウンドを読み込む前に `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` を使います。`MaxEncodedBytes`、`MaxDecodedBytes`、`MaxPlaybacks` も設定できます。0 のフィールドはデフォルト値を使います。デフォルトは、サウンドごとにエンコード済み 8 MiB と 5 秒、ソース 64 個、全サウンド合計でデコード済み 16 MiB、出力ごとに重なり合う再生 32 個です。既存のサウンドは読み込まれたまま残り、新しい制限に算入されます。制限付きのスコープは、エンジンの予算内でデフォルトの制限を保ちます。Android の SoundPool は、制限にかかわらず、同時に最大 32 個のサウンドを再生し、各サウンドの最大 1 MiB までをデコードします。

## PCM オーディオのプル再生

`audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` を使うと、アプリがデコードまたは合成したインターリーブ形式の Float32 PCM を再生できます。`Start` でサンプルのプルを開始し、`Pause` でプルを停止します。所有するスコープが終了すると出力も閉じられます。macOS、iOS、Android、Windows、Linux、Web がこのストリームに対応しています。その他のターゲットは `audio.ErrUnsupported` を返します。

`Render` は埋めたフレーム数を返します。オーディオスレッドで実行されるため、ブロッキング、メモリ割り当て、グラフへのアクセスを避ける必要があります。埋めた量が足りない場合、残りは無音で再生され、`Underruns` が増えます。`Position` は単調増加するフレーム数と、そのフレームでのホスト時刻を返します。保留中のフレームを破棄するには `Flush` を、バッファーのレイテンシーを読み取るには `Latency` を使います。経路の変更や割り込みが起きると出力が一時停止し、エンジン上で `OnInterrupt` が呼ばれます。アプリは `Start` で再開できます。

## 再生中の情報

`cx.SetNowPlaying(core.NowPlaying{...})` を使うと、macOS のコントロールセンターとメニューバーにアプリの現在のメディアを表示できます。`Title`、`Artist`、`Album`、そして任意で `*core.ImageSource` としての `Artwork` を指定します。`Duration` が 0 の場合はライブストリームを意味します。現在の `Position` と再生の `Rate`（一時停止中は 0、通常速度では 1）を渡します。トラック、位置、レートが変わったら再度公開します。呼び出しの間はシステムが位置を進めます。

対応するトランスポートコントロールを `Commands` に列挙します。例えば `core.MediaPlay`、`core.MediaPause`、`core.MediaTogglePlayPause`、`core.MediaSeek` です。要求は `cx.OnMediaCommand` で処理します。コールバックはコマンドの `Kind` を受け取り、シークの場合は要求された `Position` も受け取ります。コマンドを受け取るのは最も新しい有効なハンドラーです。アプリの再生が終わったら `cx.ClearNowPlaying()` を呼び出します。アプリが手動で公開している間、macOS の制御付きビデオは独自の公開を停止します。プラットフォームの対応状況は `cx.Env().CanShowNowPlaying()` で確認します。

## 音声認識

`cx.StartSpeech` は、`cx.Env().CanRecognizeSpeech()` が認識器の存在を示す環境（macOS、iOS、Android、Windows、および `SpeechRecognition` または `webkitSpeechRecognition` を公開するブラウザー）でシステムの認識器を使って音声を認識し、変化に応じて書き起こしを返します。Apple プラットフォームでは `apple.info` に `NSMicrophoneUsageDescription` と `NSSpeechRecognitionUsageDescription` を宣言し、Android では `android.permissions` に `RECORD_AUDIO` を追加します。ヘッドレステストでは、認識がアクティブな間 `app.Speech` が `nsgotest.SpeechSession` を保持します。結果を届けるには `app.HearSpeech` と `app.EndSpeech` を使います。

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

`cx.Speak` は、`cx.Env().CanSpeak()` がプラットフォームの読み上げ対応を示す環境（macOS、iOS、tvOS、Android、Windows、Web、speech-dispatcher のある Linux）で、言語に応じたシステムの音声でテキストを読み上げます。一度に読み上げる発話は 1 つです。別の `Speak` は読み上げ中の発話を中断し、`cx.StopSpeaking` や読み上げを開始したスコープの終了も同様です。`done` は終わり方を一度だけ受け取ります。完了、停止、または `core.SpeakError` による失敗です。例えば、その言語を話す音声がインストールされていない場合は `core.SpeakLanguageUnavailable` になります。

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` と `Pitch` は 0.5 から 2 の範囲で、1 が音声本来の値です。`cx.Voices("ja", ...)` はその言語用にインストールされている音声を一覧するので、アプリは足りない音声のインストールをユーザーに求めたり、ユーザーに音声を選ばせたりできます。選んだ音声の `ID` は `core.Voice` に入れます。ブラウザーは、ユーザーがページ上で何かを押した後でのみ読み上げ、それより前は `core.SpeakNotAllowed` で失敗します。
