---
title: Âm thanh và giọng nói
description: Phát âm thanh và luồng, kết xuất PCM, ghi âm, hiện nội dung đang phát, nhận dạng giọng nói và đọc văn bản.
group: Tính năng nền tảng
order: 67
---

Với video và camera, xem [Web view, video và camera](web-views.md).

## Âm thanh

`audio.LoadSound` nạp một âm thanh ngắn vào bộ nhớ, để phát nhiều lần cùng lúc:

```go
audio.LoadSound(cx, audio.Source{URI: "asset:sounds/click.wav"}, func(click *audio.Sound, err error) {
	if err != nil {
		return
	}
	click.Play(audio.Voice{})                                  // center, full volume, normal rate
	click.Play(audio.Voice{Volume: 0.5, Rate: 1.2, Pan: -0.5}) // overlaps, panned left
})
```

- `audio.Voice` đặt `Volume`, `Rate` và `Pan` cho mỗi lần phát. `Play` trả về handle để đổi hoặc dừng lần phát đó.
- `audio.NewPlayer` phát luồng âm thanh dài, với `Play`, `Pause`, `Seek`, `SetVolume`, `SetRate` và `SetMuted`.
- WAV, AAC và MP3 phát trên nền tảng Apple, Windows, Android và web; Linux dùng GStreamer. `cx.Env().CanPlayAudio()` cho biết âm thanh có hoạt động không.
- Trình duyệt chỉ phát sau khi người dùng nhấn gì đó: hãy nạp trước, rồi phát từ một lần nhấn.

## Âm thanh lặp

`audio.Voice.Loop` lặp lại âm thanh. Với nhạc có đoạn dạo đầu, đặt `audio.PlayerOptions.LoopStart` và gọi `SetLoop(true)`: các lượt sau bắt đầu từ đó. Hầu hết nền tảng lặp không có khoảng ngắt.

## Định thời âm thanh

`audio.Now(cx)` là đồng hồ âm thanh. Ở nơi `audio.CanSchedule(cx)` là true (nền tảng Apple, Linux, web), `Voice.StartAt` bắt đầu âm thanh vào thời điểm chính xác. `audio.OutputLatency` báo độ trễ đầu ra.

## Giới hạn âm thanh

Mặc định một âm thanh chứa tối đa 5 giây và 8 MiB, với 64 âm thanh và 32 lượt phát chồng nhau. Nâng chúng bằng `audio.SetSoundLimits` trước khi nạp.

## Âm thanh PCM theo yêu cầu

`audio.NewOutput` phát mẫu Float32 do ứng dụng tạo, như từ bộ giải mã hoặc bộ tổng hợp. Hàm `Render` của nó chạy trên luồng âm thanh: hãy lấp buffer nhanh, không chặn và không cấp phát.

## Chọn micro

`microphone.Devices()` liệt kê đầu vào, và `RecordOptions.Device` ghi từ một đầu vào. `WatchDevices` nghe việc kết nối:

```go
stop := microphone.WatchDevices(func() {
	inputs := microphone.Devices()
	cx.Post(func() { setInputs(inputs) })
})
cx.Cleanup(stop)
```

Hiện chỉ macOS liệt kê đầu vào; ở nơi khác ghi bằng đầu vào mặc định.

## Đang phát

`cx.SetNowPlaying` hiện bài đang phát trong Trung tâm điều khiển của macOS, với tiêu đề, ảnh bìa, vị trí và tốc độ. `cx.OnMediaCommand` xử lý phát, tạm dừng và tua; `cx.ClearNowPlaying()` gỡ nó.

## Nhận dạng giọng nói

`cx.StartSpeech` chuyển giọng nói thành văn bản bằng bộ nhận dạng của hệ thống, trên macOS, iOS, Android, Windows và một số trình duyệt. Khai báo quyền micro và nhận dạng giọng nói.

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

`cx.Speak` đọc to văn bản. Một `Speak` khác hoặc `cx.StopSpeaking` ngắt nó.

```go
cx.Speak("Guten Morgen", core.Voice{Lang: "de-DE", Rate: 0.8}, func(stopped bool, err error) {
	speaking.Set(false)
})
```

- `Rate` và `Pitch` từ 0,5 đến 2.
- `cx.Voices("ja", ...)` liệt kê giọng đã cài.
- `cx.Env().CanSpeak()` cho biết nền tảng có đọc được không. Mini program chỉ đọc được trên WeChat, với một [plugin](building/mini-programs.md#nên-biết).
