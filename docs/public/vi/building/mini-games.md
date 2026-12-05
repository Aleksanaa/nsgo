---
title: Mini game
description: Chạy game Go dưới dạng mini game của WeChat và Douyin.
group: Xây dựng và phát hành
order: 90
---

Thử nghiệm. Mini game không có trang: Go vẽ toàn bộ ứng dụng lên một canvas, hợp với game thời gian thực. Chưa công cụ nào của các nền tảng chạy thử một mini game.

## Chạy

```sh
nsgo dev -target minigame_wechat
```

Dùng `minigame_douyin` cho Douyin, hoặc `minigame` để build cả hai. Lệnh này mở game trong công cụ dành cho nhà phát triển của nền tảng. Tải nó lên như [một mini program](mini-programs.md#xem-trước-và-tải-lên).

## Thiết lập

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # hoặc portrait, mặc định
  subpackages:                # tài nguyên nằm ngoài gói chính 4 MB
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Mini game có AppID riêng, không phải của mini program tương ứng. Công cụ của WeChat không mở game khi thiếu AppID; trong lúc chờ, dùng AppID thử nghiệm từ [sandbox](https://developers.weixin.qq.com/sandbox).

## Những gì hoạt động

- Chạm, nhấn giữ và cuộn có quán tính và độ nảy
- Canvas, ảnh, ô văn bản với bàn phím của nền tảng, âm thanh, phông chữ, phản hồi xúc giác, bộ nhớ tạm và liên kết
- `net/http`, `fetch` và `WebSocket`

Chưa có: chuyển tiếp, vốn đổi ngay lập tức; mặt nạ và bộ lọc; nút quay lại; đổi chủ đề; `core.Download`; và `Scope.Secrets` trên Douyin.

## Tránh viên nang

Nút menu và nút đóng của host che góc trên bên phải và nhận các lần chạm ở đó. Giữ nút của bạn ngoài `miniprogram.MenuButton(cx)`, khung của chúng.

## Kích thước

Gói chính chứa tối đa 4 MB, và cả game 30 MB trên WeChat hoặc 20 MB trên Douyin. `build` cho biết phần nào quá lớn.

Chuyển tài nguyên lớn vào `subpackages`, theo tệp, thư mục hoặc mẫu dưới `resources/`. Gói con tải khi game lần đầu đọc một tệp của nó, hoặc trước khi bắt đầu với `preload: true`.

## Shader

Game biên dịch shader hoặc dùng `gpu` sẽ vẽ bằng WebGL 2. Các game khác vẽ 2D và nhẹ hơn khoảng 0,5 MB. Đặt `webgl: false` hoặc `true` để tự chọn.

- WeChat trên iOS chỉ có WebGL 2 ở chế độ hiệu năng cao: bật nó cho game trong MP console, đặt `ios_high_performance: true` và thử trên iPhone.
- Nơi WebGL 2 thất bại, shader không vẽ gì và `Env.SupportsGPU()` là false.

## Mạng

`net/http`, `fetch` và `WebSocket` hoạt động không cần sửa. Thêm tên miền `https` và `wss` của bạn vào danh sách cho phép của game trong MP console. WeChat không gửi `PATCH` và giữ mở tối đa 5 socket.

## Bảng xếp hạng bạn bè

Đặt `minigame.friend_ranking: true`. Lưu điểm của mỗi người chơi bằng `SetCloudStorage` và vẽ điểm của bạn bè họ thành ảnh bằng `ShowRanking`:

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Nó tắt theo mặc định, vì nó ngăn game đọc canvas của chính mình. Douyin dùng `ttgame` thay cho `wxgame`. Các API host khác, như quảng cáo và thanh toán, có trong [Mini program](mini-programs.md#api-host-cho-mini-program-và-mini-game).
