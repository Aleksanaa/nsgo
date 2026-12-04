---
title: Âm thanh và giọng nói
description: Phát và lặp âm thanh, luồng, tạo PCM, ghi âm từ micro đã chọn, hiển thị nội dung đang phát, nhận dạng giọng nói và đọc văn bản.
group: Tính năng nền tảng
order: 69
---

## Âm thanh

Gói `audio` phát các âm thanh ngắn được giải mã một lần vào bộ nhớ (`audio.LoadSound`) và âm thanh dài được phát trực tuyến (`audio.NewPlayer`) ở nơi `cx.Env().CanPlayAudio()` là true; ở nơi khác, các lời gọi thất bại với `audio.Unavailable`.

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

`audio.Voice` đặt `Volume` cho mỗi lượt phát (0 đến 1, 0 được coi là 1), `Rate` (0.5 đến 2, 0 được coi là 1) và `Pan` (-1 hoàn toàn bên trái đến 1 hoàn toàn bên phải, 0 ở giữa); các giá trị ngoài phạm vi đó bị kẹp lại và NaN nhận giá trị mặc định. `Sound.Stop` dừng mọi lượt phát của âm thanh và `Close` giải phóng nó, như scope sở hữu của nó làm khi bị hủy. `Player` hỗ trợ `Play`, `Preload`, `Pause`, `Seek`, `SetVolume`, `SetRate`, `SetLoop` và `Close`. macOS, iOS, Windows, Linux, Android và web hiện phát được âm thanh. Các backend Apple, Windows và trình duyệt hỗ trợ WAV, AAC và MP3. Linux dùng các codec GStreamer, và trình phát trực tuyến của nó phát ở tốc độ 1×. Android tạm dừng một trình phát khi view của nó rời khỏi màn hình và giới hạn mỗi âm thanh đã giải mã ở 1 MiB. tvOS, watchOS, HarmonyOS và mini program vẫn báo `CanPlayAudio` là false.

Trình duyệt yêu cầu một cử chỉ của người dùng để phát có tiếng. Hãy tải trước các âm thanh ngắn, rồi gọi `Sound.Play` sau một lần nhấp, chạm hoặc nhấn phím. Một âm thanh được phát trước cử chỉ sẽ im lặng. Hàm gọi lại `Play` của một trình phát nhận `audio.NotAllowed` nếu trình duyệt chặn việc phát. Hãy thử lại từ một cử chỉ của người dùng.

`Sound.Play` trả về một `audio.Playback`, mà trên macOS, iOS, Windows, Linux và web có thể đặt âm lượng và tốc độ riêng hoặc dừng độc lập. `Ended()` có tính phản ứng và trở thành true khi lượt phát đó kết thúc, bị dừng, bị thay thế do giới hạn số giọng, hoặc không thể bắt đầu. Các backend không có điều khiển riêng lẻ trả về một handle đã kết thúc.

Trên iOS, một audio engine riêng của một thư viện phát bên ngoài `audio` và `Video`, chẳng hạn một `AudioQueue`, giữ phiên âm thanh duy nhất của ứng dụng bằng `audio.HoldSession(core.AudioSessionPlayback)` trong khi nó phát và gọi hàm giải phóng được trả về khi nó dừng. Nó nhận các mức mà `AudioSession` của một trình phát nhận, bên cạnh video, trình phát và bản ghi âm của ứng dụng, nên `AudioSessionPlayback` và `AudioSessionMixWithOthers` tiếp tục phát khi công tắc Ring/Silent ở chế độ im lặng. Ở nơi khác, nó không giữ gì.

Dùng `audio.Voice{Muted: true}` để bắt đầu một hiệu ứng ở trạng thái im lặng và `playback.SetVolume(0)` để làm im lặng một hiệu ứng đang phát. Với âm thanh dài, `audio.NewPlayer` phát trực tuyến một nguồn và `player.SetMuted(true)` làm im lặng đầu ra trong khi việc phát vẫn tiếp tục. Bỏ tắt tiếng sẽ khôi phục âm lượng đã cấu hình của trình phát. `Voice.Volume` và `Player.SetVolume` dùng 0 cho âm lượng tối đa mặc định.

## Phát âm thanh lặp lại

Đặt `audio.Voice.Loop` để lặp lại một lượt phát âm thanh cho đến khi `Stop` hoặc `Close`. Với nhạc phát trực tuyến, đặt `audio.PlayerOptions.LoopStart` và gọi `SetLoop(true)`. Lượt đầu tiên bao gồm phần mở đầu. Các lượt sau bắt đầu tại vị trí bù. Vị trí bù bằng 0 lặp lại toàn bộ bản nhạc.

Trên macOS 14 và iOS 17 trở lên, một bản nhạc hữu hạn dùng hàng đợi gốc để chuẩn bị mỗi lần lặp trước khi lần hiện tại kết thúc. Các phiên bản Apple cũ hơn tua về điểm bắt đầu vòng lặp khi lượt hiện tại kết thúc, với một khoảng ngắt ngắn. Trên Linux và web, một trình phát lặp giải mã một bản nhạc tối đa 32 MiB và 5 phút vào bộ nhớ, khoảng 23 MB mỗi phút, và lặp lại nó không có khoảng ngắt. Trên Linux, một bản nhạc lớn hơn hoặc dài hơn được phát trực tuyến qua bộ giải mã riêng và cũng lặp lại không có khoảng ngắt; trên web nó tua lại ở cuối, với một khoảng ngắt ngắn. Trên Windows và Android, một vòng lặp có điểm bắt đầu sẽ tua về đó ở cuối, với một khoảng ngắt ngắn. Trên web, một trình phát lặp ở tốc độ khác 1 cũng tua lại ở cuối, vì phát liền mạch của trình duyệt sẽ làm lệch cao độ theo tốc độ. Trên web, một trình phát lặp, giống như một âm thanh, chỉ phát sau khi người dùng đã nhấn vào thứ gì đó trên trang, và thất bại với `NotAllowed` trước đó.

## Định thời âm thanh

Dùng `audio.Now(cx)` làm đồng hồ cho việc phát có định thời. Đặt `audio.Voice.StartAt` thành một thời điểm trong tương lai khi `audio.CanSchedule(cx)` là true. Gọi `audio.OutputLatency(cx, func(latency time.Duration, known bool) { ... })` cho tuyến đầu ra đang hoạt động. macOS, iOS, Linux và web hỗ trợ bắt đầu có định thời; trên Windows và Android, `CanSchedule` là false và một `StartAt` sẽ phát ngay lập tức. Giá trị `known` của hàm gọi lại cho biết tuyến có báo cáo độ trễ hay không, điều mà Windows và Android không làm.

## Giới hạn âm thanh

Dùng `audio.SetSoundLimits(cx, audio.SoundLimits{MaxSounds: 200, MaxDuration: 20 * time.Second})` trước khi tải âm thanh để thay đổi giới hạn của engine. `MaxEncodedBytes`, `MaxDecodedBytes` và `MaxPlaybacks` cũng có thể được đặt. Các trường bằng 0 dùng giá trị mặc định là 8 MiB đã mã hóa và 5 giây cho mỗi âm thanh, 64 nguồn, 16 MiB đã giải mã trên tất cả âm thanh, và 32 lượt phát chồng nhau cho mỗi đầu ra. Các âm thanh hiện có vẫn được giữ và tính vào giới hạn mới. Các scope bị hạn chế giữ giới hạn mặc định trong phạm vi ngân sách của engine. SoundPool của Android phát tối đa 32 âm thanh cùng lúc và giải mã tối đa 1 MiB của mỗi âm thanh, bất kể giới hạn là gì.

## Kéo âm thanh PCM

Dùng `audio.NewOutput(cx, audio.OutputConfig{SampleRate: 48000, Channels: 2, Render: render})` để phát PCM Float32 xen kẽ mà ứng dụng của bạn giải mã hoặc tổng hợp. `Start` bắt đầu kéo mẫu, `Pause` dừng việc kéo và scope sở hữu sẽ đóng đầu ra khi nó kết thúc. macOS, iOS, Android, Windows, Linux và web hỗ trợ luồng này. Các target khác trả về `audio.ErrUnsupported`.

`Render` trả về số khung mà nó đã điền. Nó chạy trên luồng âm thanh và phải tránh chặn, cấp phát bộ nhớ và truy cập đồ thị. Một lần điền thiếu sẽ phát im lặng cho phần còn lại và tăng `Underruns`. `Position` trả về số khung đơn điệu và thời gian của host tại khung đó. Dùng `Flush` để bỏ các khung đang chờ và `Latency` để đọc độ trễ bộ đệm. Thay đổi tuyến âm thanh và gián đoạn sẽ tạm dừng đầu ra và gọi `OnInterrupt` trên engine. Ứng dụng có thể tiếp tục nó bằng `Start`.

## Đang phát

Dùng `cx.SetNowPlaying(core.NowPlaying{...})` để hiển thị nội dung đa phương tiện hiện tại của ứng dụng trong Control Center và thanh menu của macOS. Cung cấp `Title`, `Artist`, `Album` và `Artwork` tùy chọn dưới dạng một `*core.ImageSource`. `Duration` bằng 0 nghĩa là một luồng trực tiếp. Cung cấp `Position` hiện tại và `Rate` phát (0 khi tạm dừng, 1 ở tốc độ bình thường). Công bố lại khi bản nhạc, vị trí hoặc tốc độ thay đổi. Hệ thống tự tăng vị trí giữa các lần gọi.

Liệt kê các điều khiển phát được hỗ trợ trong `Commands`, chẳng hạn `core.MediaPlay`, `core.MediaPause`, `core.MediaTogglePlayPause` và `core.MediaSeek`. Xử lý các yêu cầu bằng `cx.OnMediaCommand`. Hàm gọi lại nhận `Kind` của lệnh và, với lệnh tua, `Position` được yêu cầu. Trình xử lý còn sống mới nhất sẽ nhận lệnh. Gọi `cx.ClearNowPlaying()` khi ứng dụng phát xong. Trong khi ứng dụng công bố thủ công, các video có điều khiển trên macOS tạm ngừng việc tự công bố của chúng. Kiểm tra `cx.Env().CanShowNowPlaying()` để biết nền tảng có hỗ trợ không.

## Nhận dạng giọng nói

`cx.StartSpeech` nhận dạng giọng nói bằng trình nhận dạng của hệ thống ở nơi `cx.Env().CanRecognizeSpeech()` cho biết nó tồn tại (macOS, iOS, Android, Windows và các trình duyệt cung cấp `SpeechRecognition` hoặc `webkitSpeechRecognition`), và trả lời bằng bản ghi khi nó thay đổi. Trên các nền tảng Apple, hãy khai báo `NSMicrophoneUsageDescription` và `NSSpeechRecognitionUsageDescription` trong `apple.info`; trên Android, thêm `RECORD_AUDIO` vào `android.permissions`. Trong một bài kiểm thử headless, `app.Speech` giữ một `nsgotest.SpeechSession` trong khi việc nhận dạng đang hoạt động. Dùng `app.HearSpeech` và `app.EndSpeech` để gửi kết quả.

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

## Đọc văn bản

`cx.Speak` đọc to văn bản bằng giọng của hệ thống cho một ngôn ngữ ở nơi `cx.Env().CanSpeak()` cho biết nền tảng có thể đọc: macOS, iOS, tvOS, Android, Windows, web và Linux có speech-dispatcher. Mỗi lần chỉ đọc một câu: một `Speak` khác sẽ cắt câu đang đọc, và `cx.StopSpeaking` cùng việc kết thúc scope đã đọc nó cũng vậy. `done` nghe một lần về cách nó kết thúc: hoàn tất, bị dừng, hoặc thất bại với một `core.SpeakError`, chẳng hạn `core.SpeakLanguageUnavailable` khi không có giọng nào được cài đặt nói ngôn ngữ đó.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

`Rate` và `Pitch` chạy từ 0.5 đến 2, với 1 là giá trị riêng của giọng. `cx.Voices("ja", ...)` liệt kê các giọng được cài đặt cho một ngôn ngữ, để ứng dụng có thể yêu cầu người dùng cài một giọng còn thiếu hoặc để họ chọn một giọng, mà `ID` của nó được đặt vào `core.Voice`. Trình duyệt chỉ đọc sau khi người dùng đã nhấn vào thứ gì đó trên trang, và thất bại với `core.SpeakNotAllowed` trước đó.
