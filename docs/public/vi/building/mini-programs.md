---
title: Mini program
description: Chạy ứng dụng Go dưới dạng mini program của WeChat, QQ, Alipay và Douyin, và tải chúng lên.
group: Xây dựng và phát hành
order: 89
---

Thử nghiệm. Ứng dụng Go, không phải ứng dụng TSX, chạy dưới dạng mini program. Với game thời gian thực, hãy build một [mini game](mini-games.md).

## Chạy

```sh
nsgo dev -target miniprogram_wechat
```

Lệnh này mở ứng dụng trong công cụ dành cho nhà phát triển của nền tảng và build lại khi lưu.

| Target | Công cụ dành cho nhà phát triển |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), bật cổng dịch vụ (Cài đặt → Bảo mật) |
| `miniprogram_qq` | [Công cụ của QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Công cụ của Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Đặt AppID của từng nền tảng trong `nsgo.yaml`. Không có nó, WeChat xem trước bằng AppID khách.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # tài nguyên tách khỏi gói chính 2 MB
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Giới hạn

- **2 MB mỗi gói.** Gói chính và từng subpackage đều phải vừa trong 2 MB. Khi một mô-đun vượt quá 2 MB sau khi nén, `nsgo build` tự động chia nhỏ nó sau bước liên kết sang các subpackage (`nsgo-app`, `nsgo-app-1`, … cùng các khối `nsgo-data-0` tùy chọn), trừ khi `wasm.split: off` được đặt trong `nsgo.yaml`. Dùng `wasm.mode` (mặc định là `shared`, `memregs` khi host không thể nhập biến toàn cục WebAssembly có thể thay đổi giữa các thực thể, hoặc `data` để giữ một tệp `.wasm` duy nhất với các subpackage dữ liệu tách ngoài) và `core.Deferred` / `wasm.chunks` để trì hoãn các màn hình nặng vào subpackage tải theo nhu cầu (có thể đặt chung với `miniprogram.subpackages` qua `subpackage:`). Chuyển tài nguyên lớn vào `miniprogram.subpackages` theo tệp, thư mục hoặc mẫu `path.Match` dưới `resources/`: subpackage sẽ tải lần đầu ứng dụng đọc một tệp trong đó (`Scope.ReadAsset`, ảnh, video hoặc phông chữ đi kèm), hoặc tải trước khi ứng dụng khởi chạy với `preload: true`.
- **Không khả dụng**: web view, thành phần native tùy chỉnh, shader và `gpu`.
- **Canvas**: QQ, Alipay và Douyin gửi canvas dưới dạng ảnh mỗi lần nó đổi, nên hoạt ảnh bị giật. WeChat vẽ canvas động trực tiếp.
- **Chỉ thử trên WeChat.** Trên Alipay, quay lại, keyframe và chiều cao bàn phím chưa hoạt động.

## Nên biết

- Thanh điều hướng của nền tảng hiển thị tiêu đề ứng dụng. `miniprogram.custom_navigation: true` để ứng dụng lấp cả trang.
- Alipay và các phiên bản Douyin cũ không có nguồn ngẫu nhiên an toàn, nên ở đó `Env.HasSecureRandom()` là false. Hãy tạo khóa và token trên server của bạn.
- Để dùng `Speak` trên WeChat, bật plugin WechatSI (`wx069ba97219f66d99`) trong MP console và đặt `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Xem trước và tải lên

Chỉ WeChat và Douyin, cho mini program và [mini game](mini-games.md). Build trước:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Cài công cụ của nền tảng và đăng nhập một lần:

| Nền tảng | Cài đặt | Đăng nhập |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Đặt `NSGO_MINIPROGRAM_UPLOAD_KEY` thành khóa tải mã lên (MP console → Cài đặt phát triển) |
| WeChat, không có khóa | — | Đăng nhập WeChat DevTools |
| Mini program Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Mini game Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID lấy từ `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` ghi đè nó. Nếu WeChat từ chối IP của máy này, lỗi sẽ nêu địa chỉ cần thêm vào danh sách cho phép của khóa.

## API host cho mini program và mini game

Package `miniprogram` truy cập những gì WeChat và Douyin cung cấp cho chia sẻ, quảng cáo, thanh toán, tin nhắn đăng ký, bảng xếp hạng bạn bè và nút câu lạc bộ game. Ở nơi khác, lời gọi của nó trả về `miniprogram.ErrUnsupported`.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | Mini game WeChat | Mini program WeChat | Mini game Douyin | Mini program Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Chia sẻ**: menu chia sẻ chia sẻ thẻ mà `OnShareRequest` trả về, và thẻ mở ứng dụng với `Query` của nó, được `LaunchOptions` và `OnShow` đọc.
- **Thanh toán**: server của ứng dụng ký các trường của `RequestPayment`. Hãy xác nhận từng đơn trên server trước khi giao.
- **Bảng xếp hạng bạn bè**: xem [mini game](mini-games.md#bảng-xếp-hạng-bạn-bè).
- **Kiểm tra nền tảng**: `miniprogram.Current()` cho biết ứng dụng chạy dưới dạng mini program hay mini game, và trên nền tảng nào. Dùng nó để ẩn những gì khâu duyệt từ chối, như liên kết ra ngoài ứng dụng.
