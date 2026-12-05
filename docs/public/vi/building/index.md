---
title: Xây dựng
description: Xây dựng gói phát hành của ứng dụng cho mọi mục tiêu và tìm những gì cần phân phối.
group: Xây dựng và phát hành
order: 30
---

```sh
go tool nsgo build
```

`build` tạo gói phát hành đã lược bỏ thông tin gỡ lỗi (stripped) cho từng nền tảng đích được liệt kê trong `nsgo.yaml`, đặt vào `dist/<name>-<version>-<target>`: tệp `.app`, `.ipa`, `.apk`, thư mục cho Windows và Linux, hoặc một trang web. `-target` thay thế danh sách đích, và `all` có nghĩa là mọi nền tảng chỉ cần Go và Xcode; hãy thêm `android_x64` khi đã cài Android NDK, và `miniprogram`, hoặc riêng `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` hay `miniprogram_douyin`, cho [mini program](../extensions.md), `minigame`, hoặc riêng `minigame_wechat` hay `minigame_douyin`, cho [mini game](../extensions.md), cũng như `harmonyos` cho [HarmonyOS](../extensions.md), tất cả đều ở mức thử nghiệm. `-run` khởi chạy gói đã xây dựng cho máy hiện tại, hoặc cài đặt lên iPhone, trình giả lập hay thiết bị Android được chỉ định bởi `-device`.

Mọi tệp dùng để phân phối đều nằm trong `dist/releases`, thư mục duy nhất bạn cần quan tâm:

| Trong `dist/releases` | Nội dung |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Trình cài đặt](installers.md) cho macOS, Windows và Linux |
| `*.AppImage.zsync` | Tệp điều khiển cập nhật sai phân cho AppImageUpdate và các trình khởi chạy tương thích |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Gói iOS, tvOS và Android, dùng cho kho ứng dụng hoặc cài trực tiếp lên thiết bị |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` và `flatpak/` | Các [gói kho ứng dụng](stores.md) của bản build `store` |
| `install.sh`, `install.ps1` | Tập lệnh cài đặt ứng dụng từ [bản phát hành GitHub](publishing.md#phát-hành-trên-github) |
| `appcast-<target>.xml` | Nguồn cấp dữ liệu [cập nhật](publishing.md#cập-nhật) mà ứng dụng đọc |
| `homebrew/<name>.rb`, `winget/` | Các tệp kê khai [Homebrew cask và winget](publishing.md#kênh-phân-phối) cho kênh phát hành trực tiếp |
| `*-web.zip` | Trang web, chỉ cần giải nén và phục vụ nguyên trạng |
| `miniprogram/<platform>/` | Dự án cho từng mini program, để tải lên từ công cụ phát triển của nền tảng đó |

Mỗi tệp được đặt tên theo mẫu `<name>-<version>-<system>-<arch>`, chẳng hạn `hello-1.2.0-windows-x64-setup.exe`, để người dùng dễ tìm bản phù hợp trên trang phát hành, và có tệp `.sha256` đi kèm bên cạnh. Khi xây dựng một phiên bản khác, thư mục này sẽ được dọn sạch trước; các lần xây dựng cùng một phiên bản, kể cả trên các máy khác nhau, sẽ bổ sung vào thư mục đó. Gói của trình giả lập và watchOS vẫn nằm lại trong các thư mục `dist/<name>-<version>-<target>` của chúng.

Trang web bao gồm `.wasm.br` và `.wasm.gz` khi chúng nhỏ hơn module gốc. Hãy bật phục vụ tệp nén sẵn trên các máy chủ hỗ trợ tính năng này. Phục vụ chúng tại URL `.wasm` gốc với `Content-Type: application/wasm`, `Content-Encoding` tương ứng và `Vary: Accept-Encoding`. Module gốc hoạt động trên mọi máy chủ tĩnh. [Xuất bản trên web](../web.md) đề cập đến tiêu đề ngữ nghĩa, liên kết trình duyệt, siêu dữ liệu theo trang và tải qua CDN.

## Thiết bị đầu cuối

Chạy ứng dụng trong một thiết bị đầu cuối tương tác bằng `go tool nsgo dev -target tui`. `go tool nsgo test -target tui` chạy các bài kiểm thử tại đó thông qua `nsgotest.Main`, mỗi tiến trình kiểm thử chạy một ứng dụng. Thiết bị đầu cuối quyết định kích thước: một ô ký tự đại diện cho 8 nhân 16 điểm bố cục. Hãy chọn kiểu dáng cho ứng dụng một cách tường minh; các thành phần vẫn giữ nguyên hình thức và kích thước thông thường của chúng. `examples/tui` minh họa các trường nhập liệu, nút bấm, phím tắt và thay đổi kích thước.

Xây dựng tệp thực thi console với `go tool nsgo build -target tui_macos_arm64`, hoặc các đích tương ứng `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` hay `tui_linux_x64`. Nhóm xây dựng/kiểm tra `tui` bao gồm cả sáu đích này, và `all` cũng bao gồm chúng. Mỗi thư mục gói chứa tệp thực thi và tài nguyên; không có trình cài đặt GUI. Cả sáu đều xây dựng chỉ bằng Go, trừ trường hợp bản build terminal cho macOS liên kết một package khai báo thư viện macOS: trên Mac nó ký ad hoc các thư viện đó; trên hệ thống khác nó đóng gói chúng như được phát hành và yêu cầu thư viện arm64 đã được ký sẵn.

Backend hỗ trợ văn bản theo ô, màu nền, viền nét liền, cắt vùng (clipping), cuộn, tiêu điểm và chỉnh sửa văn bản. Nó dùng phông chữ và màu sắc của thiết bị đầu cuối; phím Control đóng vai trò `mod`, kể cả trên máy Mac. Ctrl+C sao chép khi đang trong trình soạn thảo và thoát ứng dụng khi không có phím tắt hoặc trình soạn thảo nào đón nhận. Thao tác dán có ngoặc (bracketed paste) chèn văn bản mà không kích hoạt phím tắt, và khay nhớ tạm dùng cục bộ trong tiến trình. Canvas, hình ảnh, phương tiện truyền thông, thành phần nhúng gốc, menu/cảnh báo hệ thống, hoạt ảnh, thu phóng, định hình văn bản hai chiều, rút gọn dấu ba chấm đầu/giữa và cầu nối với khay nhớ tạm hệ thống hiện chưa được triển khai. `base/terminal` vẫn là điều khiển thiết bị đầu cuối được nhúng bên trong một ứng dụng GUI.

Trong khi `nsgo dev` chiếm quyền điều khiển thiết bị đầu cuối, nhật ký chẩn đoán của công cụ và ứng dụng được ghi vào `.nsgo/tui.log`. Khi thoát, công cụ khôi phục lại màn hình, con trỏ và các chế độ thiết bị đầu cuối trước khi trả về shell. Ảnh chụp màn hình trong kiểm thử thiết bị đầu cuối kết xuất các ô bằng một phông chữ cố định mang tính di động thay vì chụp trình giả lập; hãy dùng các khẳng định bằng văn bản đối với những ký tự Unicode không có trong phông chữ đó.

## Thông báo giấy phép

`nsgo build` đặt tệp `THIRD_PARTY_NOTICES.txt` vào thư mục tài nguyên của gói độc lập. Tệp này chứa nội dung giấy phép của các Go module mà nền tảng đích đó sử dụng, Go runtime và Java hoặc JavaScript runtime được NSGo đóng gói kèm. Bản build web đặt tên tệp theo nội dung của nó giống như các tài nguyên khác. Hãy gọi `core.ThirdPartyNotices()` để hiển thị chính văn bản này trong màn hình ghi công trong ứng dụng. Hàm trả về chuỗi rỗng trong quá trình phát triển, kiểm thử và các bản build thư viện nhúng. [Khai báo thư viện gốc](../native-libraries.md) tự động nối văn bản giấy phép gốc của chúng vào cùng phần thông báo này.

Theo mặc định, một giấy phép bên thứ ba không xác định hoặc bị thiếu sẽ làm lỗi quá trình build, còn giấy phép copyleft phát hiện được sẽ đưa ra cảnh báo. Các module được liệt kê trong Go workspace (`go.work`) của ứng dụng được coi là mã nguồn bên thứ nhất cùng với module của ứng dụng: mọi tệp giấy phép chúng chứa đều được đưa vào, và chúng không kích hoạt kiểm tra bên thứ ba. Có thể đặt từng quy tắc thành `error` hoặc `warn`. Danh sách `allow` miễn trừ các đường dẫn module khớp chính xác khỏi cả hai quy tắc và vẫn giữ nguyên mọi văn bản giấy phép tìm được.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Nhúng vào ứng dụng khác

`-embed` đóng gói ứng dụng cho ứng dụng iOS hoặc Android riêng của bạn: một XCFramework (hoặc gồm các framework động khi kèm `-dynamic`), hoặc một tệp AAR với `NSGoView` hay `NsgoView` để hiển thị ứng dụng. Các chương trình Go trên máy tính để bàn hiển thị ứng dụng bằng `nsgo.NewView`, còn các trang web dùng tệp `nsgo.js` của trang với máy chủ là trang chứa hoặc địa chỉ được chỉ định qua `web.host` trong `nsgo.yaml`. Các ví dụ `examples/embed-*` trong kho mã nguồn minh họa từng trường hợp; [Nhúng](../embedding.md) trình bày chi tiết phía ứng dụng chủ.
