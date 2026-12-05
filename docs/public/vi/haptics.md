---
title: Phản hồi xúc giác
description: Phát phản hồi xúc giác dựng sẵn hoặc chuỗi xung theo thời gian.
group: Tính năng nền tảng
order: 73
---

## Phát một phản hồi

`mobile.PlayHaptic` phát phản hồi trên iOS và Android, và không làm gì ở nơi khác:

```go
mobile.PlayHaptic(cx, mobile.HapticSelection)
```

- `HapticSelection`: một giá trị thay đổi, như một nấc của bộ chọn.
- `HapticLight` đến `HapticRigid`: thứ gì đó chạm xuống, theo độ nặng.
- `HapticSuccess`, `HapticWarning` và `HapticError`: một tác vụ kết thúc.

Phát nó đúng lúc cử chỉ của người dùng diễn ra, không phải khi ứng dụng tự làm gì đó.

## Phát một chuỗi

`mobile.PlayHapticPattern` phát các xung theo thời gian, mỗi xung có `Intensity` và `Sharpness` từ 0 đến 1; `Duration` kéo dài một xung:

```go
mobile.PlayHapticPattern(cx, mobile.HapticPattern{
    {Intensity: 0.25, Sharpness: 0.4},
    {At: 100 * time.Millisecond, Intensity: 0.55, Sharpness: 0.6},
    {At: 200 * time.Millisecond, Intensity: 1, Sharpness: 0.8},
})
```

`cx.Env().CanPlayHapticPattern()` cho biết có hoạt động không: trên iOS, Android và trình duyệt Android. Chuỗi rỗng dừng việc phát. Kiểm thử đọc `app.HapticPatterns`.
