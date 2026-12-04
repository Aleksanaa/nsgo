---
title: Mini program và mini game
description: Xây dựng ứng dụng Go thành mini program và mini game của WeChat, QQ, Alipay và Douyin, xem trước, tải lên và dùng API của nền tảng chủ.
group: Xây dựng và phát hành
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Mỗi nền tảng đích xuất ra một dự án cho công cụ phát triển của nền tảng đó, đồng thời đặt trong `dist/releases/miniprogram/<platform>`, và `-run` cùng `dev` sẽ mở dự án đó lên; `dev` tự động build lại khi bạn lưu tệp, và công cụ sẽ tải lại:

| Đích | Nền tảng | Công cụ |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), với cổng dịch vụ đang bật (Settings, Security) |
| `miniprogram_qq` | QQ | [Công cụ phát triển của QQ](https://q.qq.com/wiki/tools/devtool/), trên macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio của Alipay](https://opendocs.alipay.com/mini/ide/download), trên macOS |
| `miniprogram_douyin` | Douyin và các ứng dụng khác của ByteDance | [Công cụ phát triển của Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), trên macOS |

`miniprogram.appid` cung cấp AppID của mini program trên từng nền tảng (`wechat`, `qq`, `alipay`, `douyin`); nếu không khai báo, WeChat DevTools xem trước bằng AppID khách (tourist AppID) còn các công cụ khác sẽ hỏi nhập AppID. Trên WeChat, `-run` và mỗi lần build lại của `dev` sẽ đóng và tự động mở lại dự án qua CLI, nhờ đó DevTools biên dịch các tệp mới nhất. Hành vi này đã được kiểm tra với DevTools 2.01.2510290. Thanh điều hướng của nền tảng hiển thị tiêu đề ứng dụng; khi bật `custom_navigation`, ứng dụng phủ kín trang và vùng an toàn (safe area) giúp giữ nội dung tránh khỏi nút menu. Ứng dụng đọc hệ điều hành của điện thoại với `Env.Simulated` bằng true, giống như trên web với `--nsgo-os`: các trang trong ngăn xếp tự hiển thị `Header` riêng vì không có tiêu đề hệ thống nào thay thế. QQ, Alipay và Douyin chưa được thử nghiệm trong các công cụ của chúng, và Alipay hiện chưa chuyển nút quay lại qua ứng dụng, chưa hỗ trợ keyframes hoặc đọc chiều cao bàn phím.

Mini program đang ở giai đoạn thử nghiệm. Mini program chỉ chạy các ứng dụng Go thuần túy, và các nền tảng giới hạn dung lượng module nén của ứng dụng ở mức 2 MB: một ứng dụng vài màn hình dùng `base` vẫn lọt ngưỡng này (như `examples/gallery-miniprogram`), còn ứng dụng dùng các điều khiển của `ui` hiện chưa vừa, và `build` sẽ báo rõ khi vượt ngưỡng. Shader không vẽ gì trên đó, còn web view, video, thành phần gốc và các tệp phông chữ của ứng dụng hiện chưa được hiển thị.
