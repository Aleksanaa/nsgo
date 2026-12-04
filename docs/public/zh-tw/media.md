---
title: 音訊與語音
description: 播放與循環音效和音訊串流，渲染 PCM，以選定的麥克風錄音，顯示正在播放的內容，辨識語音並朗讀文字。
group: 平台功能
order: 69
---

## 音訊

`audio` 套件可在 `cx.Env().CanPlayAudio()` 為 true 的地方播放一次解碼至記憶體的短音效（`audio.LoadSound`）與串流播放的長音訊（`audio.NewPlayer`）；在其他地方，呼叫會以 `audio.Unavailable` 失敗。

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` 可為每次播放設定 `Volume`（0 到 1，0 視為 1）、`Rate`（0.5 到 2，0 視為 1）與 `Pan`（-1 為完全偏左，1 為完全偏右，0 為置中）；超出這些範圍的值會被限制在範圍內，而 NaN 會採用預設值。`Sound.Stop` 會停止該音效的所有播放，而 `Close` 會釋放它，擁有它的作用域在被釋放時也會如此。`Player` 支援 `Play`、`Preload`、`Pause`、`Seek`、`SetVolume`、`SetRate`、`SetLoop` 與 `Close`。目前 macOS、iOS、Windows、Linux、Android 與網頁都能播放音訊。Apple、Windows 與瀏覽器後端支援 WAV、AAC 與 MP3。Linux 使用 GStreamer 編解碼器，其串流播放器以 1× 速度播放。Android 會在播放器的檢視離開畫面時暫停播放器，並將每個解碼後的音效限制為 1 MiB。tvOS、watchOS、HarmonyOS 與小程式仍回報 `CanPlayAudio` 為 false。

瀏覽器要求使用者手勢才能發出聲音播放。請預先載入短音效，然後在點擊、輕點或按鍵之後呼叫 `Sound.Play`。在手勢之前播放的音效是無聲的。若瀏覽器封鎖播放，播放器的 `Play` 回呼函式會收到 `audio.NotAllowed`。請從使用者手勢中重試。

`Sound.Play` 會回傳一個 `audio.Playback`，在 macOS、iOS、Windows、Linux 與網頁上，它可以獨立設定自己的音量與速率或停止。`Ended()` 是反應式的，當該次播放完成、停止、因語音數上限被取代或無法開始時會變為 true。沒有個別控制的後端會回傳一個已結束的控制代碼。

在 iOS 上，函式庫自有、在 `audio` 與 `Video` 之外播放的音訊引擎（例如 `AudioQueue`），會在播放期間以 `audio.HoldSession(core.AudioSessionPlayback)` 持有應用程式唯一的音訊工作階段，並在停止時呼叫回傳的釋放函式。它採用與播放器的 `AudioSession` 相同的層級，與應用程式的影片、播放器與錄音並列，因此 `AudioSessionPlayback` 與 `AudioSessionMixWithOthers` 在響鈴／靜音切換開關設為靜音時仍會繼續播放。在其他地方，它不會持有任何東西。

使用 `audio.Voice{Muted: true}` 以靜音方式開始一個音效，使用 `playback.SetVolume(0)` 讓進行中的音效靜音。對於長音訊，`audio.NewPlayer` 會串流一個來源，而 `player.SetMuted(true)` 會在播放繼續的同時讓輸出靜音。取消靜音會還原播放器設定的音量。`Voice.Volume` 與 `Player.SetVolume` 以零表示預設的最大音量。

## 循環播放音訊

設定 `audio.Voice.Loop` 可重複播放音效，直到 `Stop` 或 `Close`。對於串流音樂，請設定 `audio.PlayerOptions.LoopStart` 並呼叫 `SetLoop(true)`。第一輪包含前奏。之後的每一輪從該偏移位置開始。偏移為零時會重複整首曲目。

在 macOS 14 與 iOS 17 或更新版本上，有限長度的曲目會使用原生佇列，在目前這一輪結束前準備好下一次重複。較早的 Apple 版本會在目前這一輪結束時跳轉到循環起點，中間會有短暫的間隙。在 Linux 與網頁上，循環播放器會將最多 32 MiB、5 分鐘的曲目解碼至記憶體中（約每分鐘 23 MB），並無間隙地重複播放。在 Linux 上，更大或更長的曲目會透過其自己的解碼器串流播放，同樣無間隙地重複；在網頁上則會在結尾時跳回，中間有短暫的間隙。在 Windows 與 Android 上，設有起點的循環會在結尾時跳回該起點，中間有短暫的間隙。在網頁上，速率不為 1 的循環播放器也會在結尾時跳回，因為瀏覽器的無間隙播放會讓音高隨速率改變。在網頁上，循環播放器與音效一樣，只有在使用者於頁面上按過某個東西後才會播放，在此之前會以 `NotAllowed` 失敗。

## 音訊時序

使用 `audio.Now(cx)` 作為定時播放的時鐘。當 `audio.CanSchedule(cx)` 為 true 時，將 `audio.Voice.StartAt` 設為未來的時間。針對目前的輸出路由呼叫 `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })`。macOS、iOS、Linux 與網頁支援定時開始；在 Windows 與 Android 上，`CanSchedule` 為 false，設定了 `StartAt` 的播放會立即開始。回呼函式的 `known` 值會說明路由是否回報了延遲，Windows 與 Android 不會回報。

## 音效限制

在載入音效前使用 `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` 變更引擎的限制。也可以設定 `MaxEncodedBytes`、`MaxDecodedBytes` 與 `MaxPlaybacks`。零值欄位會使用預設值：每個音效編碼後 8 MiB 與 5 秒、64 個來源、所有音效合計解碼後 16 MiB，以及每個輸出 32 個重疊播放。既有的音效會保持載入，並計入新的限制。受限的作用域會在引擎預算內保留預設限制，無論應用程式設定為何。無論限制為何，Android 的 SoundPool 最多同時播放 32 個音效，且每個音效最多只解碼 1 MiB。

## 拉取式 PCM 音訊

使用 `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` 播放應用程式自行解碼或合成的交錯式 Float32 PCM。`Start` 開始拉取樣本，`Pause` 停止拉取，而擁有它的作用域在結束時會關閉輸出。macOS、iOS、Android、Windows、Linux 與網頁支援此串流。其他目標會回傳 `audio.ErrUnsupported`。

`Render` 會回傳它填入的影格數。它在音訊執行緒上執行，必須避免阻塞、記憶體配置與存取圖（graph）。填入不足時，其餘部分會播放靜音並遞增 `Underruns`。`Position` 會回傳單調遞增的影格計數，以及該影格的主機時間。使用 `Flush` 捨棄待處理的影格，使用 `Latency` 讀取緩衝區延遲。路由變更與中斷會暫停輸出，並在引擎上呼叫 `OnInterrupt`。應用程式可以用 `Start` 恢復播放。

## 正在播放

使用 `cx.SetNowPlaying(core.NowPlaying{...})` 在 macOS 的控制中心與選單列中顯示應用程式目前的媒體。提供 `Title`、`Artist`、`Album`，以及可選的 `Artwork`（型別為 `*core.ImageSource`）。`Duration` 為零表示直播串流。提供目前的 `Position` 與播放 `Rate`（暫停時為零，正常速度時為一）。當曲目、位置或速率變更時再次發布。系統會在兩次呼叫之間推進位置。

在 `Commands` 中列出支援的傳輸控制，例如 `core.MediaPlay`、`core.MediaPause`、`core.MediaTogglePlayPause` 與 `core.MediaSeek`。以 `cx.OnMediaCommand` 處理請求。回呼函式會收到命令的 `Kind`，若為搜尋（seek）則還會收到請求的 `Position`。最新的存續處理常式會接收命令。應用程式播放結束時，請呼叫 `cx.ClearNowPlaying()`。當應用程式手動發布時，macOS 上受控制的影片會暫停自己的發布。請檢查 `cx.Env().CanShowNowPlaying()` 以確認平台支援。

## 語音辨識

`cx.StartSpeech` 會在 `cx.Env().CanRecognizeSpeech()` 表示可用的地方（macOS、iOS、Android、Windows，以及提供 `SpeechRecognition` 或 `webkitSpeechRecognition` 的瀏覽器）使用系統的辨識器辨識語音，並隨著轉錄文字變化而回應。在 Apple 平台上請在 `apple.info` 中宣告 `NSMicrophoneUsageDescription` 與 `NSSpeechRecognitionUsageDescription`；在 Android 上請將 `RECORD_AUDIO` 加入 `android.permissions`。在無頭測試中，辨識進行期間 `app.Speech` 會持有一個 `nsgotest.SpeechSession`。使用 `app.HearSpeech` 與 `app.EndSpeech` 傳遞結果。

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

## 文字朗讀

`cx.Speak` 會在 `cx.Env().CanSpeak()` 表示平台支援朗讀的地方，以系統的語音用某種語言大聲讀出文字：macOS、iOS、tvOS、Android、Windows、網頁，以及具備 speech-dispatcher 的 Linux。一次只朗讀一段話語：另一個 `Speak` 會中斷正在朗讀的那段，`cx.StopSpeaking` 以及發出朗讀之作用域的結束也會如此。`done` 會收到一次結束方式的通知：完成、停止，或以 `core.SpeakError` 失敗，例如沒有已安裝的語音能說該語言時的 `core.SpeakLanguageUnavailable`。

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` 與 `Pitch` 的範圍為 0.5 到 2，1 為該語音本身的值。`cx.Voices("ja", ...)` 會列出為某種語言安裝的語音，讓應用程式能請使用者安裝缺少的語音，或讓他們挑選一個，並將其 `ID` 放入 `core.Voice`。瀏覽器只有在使用者於頁面上按過某個東西後才會朗讀，在此之前會以 `core.SpeakNotAllowed` 失敗。
