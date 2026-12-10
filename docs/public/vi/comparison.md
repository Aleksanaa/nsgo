---
title: So sánh với các framework khác
description: NSGo đứng ở đâu cạnh NSH, MyGo và các framework giao diện khác, và đánh đổi những gì.
order: 2
---

NSGo có ba lựa chọn: ứng dụng viết bằng Go, mỗi nền tảng vẽ bằng view của chính nó, và một mã nguồn phủ điện thoại, máy tính và web.

## Tổng quan

| Framework | Ngôn ngữ | Vẽ bằng | Target |
| --- | --- | --- | --- |
| NSGo | Go; TSX với NSGo TSX | View của từng nền tảng | iOS, App Clip, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, mini program và mini game ở dạng thử nghiệm |
| [NSH](https://nsh.dev) | Rust, TSX | View của từng nền tảng | iOS, Android, macOS, Windows, Linux, web, ứng dụng GPUI, terminal; HarmonyOS và mini program WeChat qua nền tảng cộng đồng |
| [MyGo](https://github.com/egoist/mygo) | Go, trang web | Trình kết xuất GPU riêng, hoặc webview hệ thống | macOS, Windows, Linux, iOS, Android, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Trình kết xuất riêng | Máy tính, điện thoại, web |
| [Wails](https://wails.io) | Go, trang web | Webview hệ thống | Máy tính; hỗ trợ thử nghiệm iOS, Android và bản dựng máy chủ web ở v3 |
| [Flutter](https://flutter.dev) | Dart | Trình kết xuất riêng | Điện thoại, máy tính, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Trình kết xuất riêng; Compose trên Android | Điện thoại, máy tính, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | View của từng nền tảng | iOS, Android; nền tảng khác qua cộng đồng |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Điều khiển của từng nền tảng | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Trình kết xuất riêng | Máy tính, điện thoại, web |
| [Qt](https://www.qt.io) | C++, QML | Trình kết xuất riêng | Máy tính, điện thoại, web (WebAssembly), thiết bị nhúng |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Trang web; Rust với Tauri | Chromium đi kèm; webview hệ thống với Tauri | Máy tính; điện thoại với Tauri |

## Điểm mạnh

- **View native.** Văn bản, nhập liệu, chọn, cuộn, trợ năng và menu đều là của nền tảng.
- **Nhỏ và nhanh.** Trong [benchmark](https://nsgo.dev/benchmarks/), ứng dụng đếm số chỉ khoảng 8 MB trên máy tính và khởi động nhanh nhất.
- **Chỉ Go.** Không C, không cgo, không engine JavaScript.
- **Mọi nền tảng từ một máy Mac.** Go và Xcode build mọi target, không cần Android SDK hay toolchain Windows.
- **Một lệnh cho mọi tệp phát hành**: trình cài đặt đã ký, gói cửa hàng và [cập nhật](building/publishing.md#cập-nhật) ([build](building/index.md)).
- **Nhúng được** vào ứng dụng iOS, Android, máy tính và web có sẵn ([nhúng](embedding.md)).
- **Vòng lặp nhanh.** Lưu là build lại và khởi động lại ứng dụng ([chạy và gỡ lỗi](debugging.md)).
- **Một bộ kiểm thử** thao tác như người dùng, không cửa sổ hoặc trên từng nền tảng ([kiểm thử](testing.md)).
- **Có sẵn**: [bản địa hóa](localization.md), [shader bằng Go](canvas.md#shader) và TSX qua [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
- **Game 2D và 3D.** [NSGo Game](https://nsgo.dev/game/) phát triển game 2D và 3D đa nền tảng bằng Go cho macOS, iOS, Windows, Linux, Android, web cùng [mini game](building/mini-games.md) WeChat và Douyin.
- **Mini program.** Build cho WeChat, QQ, Alipay và Douyin, tự động chia nhỏ các mô-đun WebAssembly lớn sang các subpackage để đáp ứng giới hạn gói chính 2 MB ([mini program](building/mini-programs.md)).

## Điểm yếu

- **Hệ sinh thái nhỏ** về thành phần, ví dụ và câu trả lời.
- **Các nền tảng hơi khác nhau**, như view native vẫn thế, nên hãy kiểm tra ứng dụng trên từng nền tảng.
- **TSX được thông dịch**, chậm hơn engine của React Native hay Electron.

## NSH

NSGo đưa thiết kế của NSH sang Go ([trạng thái](index.md#trạng-thái)).

- **Chọn NSGo** để dùng Go thay vì Rust hay TSX, build mọi thứ từ một máy Mac, hoặc vì những gì NSGo thêm vào: shader bằng Go, icon, terminal, cửa sổ, icon khay hệ thống và `ui` có kiểu dáng.
- **Chọn NSH** vì dự án trưởng thành hơn, backend GPUI hoặc Android 32-bit.

## MyGo

Cả hai đều là Go không cgo và phủ máy tính, điện thoại và web. MyGo tự vẽ giao diện trên GPU mỗi khung hình hoặc hiển thị trang web trong webview hệ thống; NSGo cập nhật view native của nền tảng.

- **Chọn MyGo** cho ứng dụng trông giống hệt nhau ở mọi nơi trên GPU, hoặc view trang web gọi Go.
- **Chọn NSGo** cho view native của nền tảng với văn bản, nhập liệu và trợ năng hệ thống, [mini program](building/mini-programs.md) và [mini game](building/mini-games.md), hoặc phát triển game 2D và 3D đa nền tảng với [NSGo Game](https://nsgo.dev/game/).

## Framework khác

- **Fyne và Gio** (Go) tự vẽ mọi thứ và trông không native.
- **Wails** (Go) hiển thị trang web trong webview hệ thống trên máy tính, với hỗ trợ thử nghiệm iOS, Android và bản dựng máy chủ web ở v3.
- **Flutter và Compose Multiplatform** vẽ từng pixel: trưởng thành và giống nhau ở mọi nơi, nhưng không native.
- **React Native** cũng điều khiển view native, với hệ sinh thái lớn nhất, tập trung vào điện thoại và JavaScript.
- **.NET MAUI** bọc điều khiển native bằng C#, không có Linux và web. **Avalonia** tự vẽ.
- **Qt** trưởng thành và phủ máy tính, điện thoại, web (WebAssembly) cùng thiết bị nhúng, bằng C++ hoặc QML.
- **Electron và Tauri** hiển thị trang web, đổi lại tốn bộ nhớ và mang cảm giác web.

## Cách chọn

Chọn NSGo cho ứng dụng native trên điện thoại, máy tính và web từ một mã nguồn Go, nếu bạn chấp nhận một dự án non trẻ. Để phát hành sớm trên API ổn định, hãy chọn framework trưởng thành: Flutter hoặc React Native cho điện thoại, Wails hoặc Tauri cho máy tính.
