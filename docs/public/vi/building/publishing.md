---
title: Phát hành và cập nhật
description: Phát hành trên GitHub và itch.io, và để ứng dụng tự cập nhật qua kênh phát hành và triển khai theo giai đoạn.
group: Xây dựng và phát hành
order: 36
---

## Phát hành trên GitHub

Khi bản build có nền tảng đích macOS, Windows hoặc Linux, `dist/releases` cũng chứa `install.sh` và `install.ps1` dùng để cài đặt ứng dụng từ các bản phát hành của kho GitHub do `release.github` chỉ định (hoặc kho của Git remote `origin` nếu không khai báo); nếu không có cả hai, `build` sẽ không tạo các tập lệnh này và thông báo rõ. Hãy tải các tệp ở tầng cao nhất của thư mục đó (trừ `miniprogram/`) lên bản phát hành gắn thẻ `v<version>` (`release.tag_prefix` thay thế cho `v`; các tập lệnh tự mã hóa các ký tự URL dành riêng trong tiền tố đó):

```sh
gh release create v1.2.0 dist/releases/*.*
```

Khi đó người dùng có thể cài đặt hoặc cập nhật ứng dụng chỉ bằng một dòng lệnh do quá trình build in ra:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Trên macOS, tập lệnh sao chép ứng dụng từ ảnh đĩa vào `/Applications`, hoặc `~/Applications` nếu không có quyền ghi vào đó; trên Linux, nó cài gói Arch bằng `pacman`, hoặc gói Debian bằng `apt-get` hay `dpkg` thông qua `sudo`; trên Windows, nó chạy trình cài đặt ở chế độ im lặng và tự cài đè vào nơi ứng dụng đã nằm sẵn. Mỗi bước đều đối chiếu tệp với mã kiểm tra tổng trước tiên. Biến môi trường `<NAME>_VERSION` (với tên ứng dụng viết hoa, như `HELLO_VERSION=1.1.0`) cài một phiên bản phát hành khác, và `<NAME>_DOWNLOAD_URL` tải xuống từ một máy chủ gương (mirror).

## Xuất bản lên itch.io

Đặt `itch.project` thành slug `owner/game` của trò chơi itch.io của bạn trong `nsgo.yaml`. Để ghi đè tên kênh, hãy thiết lập `itch.channels` theo từng nền tảng đích build. Mặc định là `html5` cho web, `osx-<arch>` cho macOS, `windows-<arch>` cho Windows và `linux-<arch>` cho Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Sau khi thiết lập bí mật `BUTLER_API_KEY` trong CI, hãy build và tải lên các nền tảng đích.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Hãy dùng cùng giá trị `-output` và `-version` trên cả hai lệnh nếu bạn ghi đè chúng. Quá trình tải lên lấy thư mục gói của từng nền tảng đích và đặt phiên bản trên itch.io bằng phiên bản của bản build. NSGo dùng `butler` có sẵn trên `PATH` hoặc tự tải xuống một bản cố định từ itch.io. Sau lần tải bản web đầu tiên, hãy đặt loại trò chơi trên itch.io thành HTML và đánh dấu bản tải lên có thể chơi trực tiếp trên trình duyệt. [Tài liệu Butler](https://itch.io/docs/butler/pushing.html)

## Cập nhật

`updates` giúp ứng dụng tự động cập nhật theo đúng cách của nền tảng và kênh phân phối mà người dùng cài đặt nó:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` in ra một cặp khóa mà không ghi tệp nào: hãy đưa khóa công khai vào `updates.key` và commit nó, còn khóa bí mật giữ bên ngoài kho mã nguồn — trong trình quản lý mật khẩu và trong biến `NSGO_UPDATES_KEY` tại nơi build bản phát hành, chẳng hạn một secret của GitHub Actions. Mỗi bản build trực tiếp sẽ ký các trình cài đặt bằng khóa bí mật và ghi `appcast-<target>.xml` bên cạnh chúng, theo định dạng nguồn cấp dữ liệu của [Sparkle](https://sparkle-project.org) mà ứng dụng đọc tại `feed`: hãy tải lên các tệp appcast cùng với các trình cài đặt. Nếu thiếu khóa bí mật, `build` sẽ không ghi appcast cho macOS hay Windows vì hai nền tảng này chỉ cài đặt các trình cài đặt đã ký, còn ứng dụng Linux và Android khi đọc một appcast chưa ký sẽ mở trang phát hành thay vì tự cài gói.

`-release-notes notes.md` đưa một tệp Markdown chứa ghi chú phát hành (như mục tương ứng trong changelog) vào mỗi appcast, được kết xuất thành HTML nhưng loại bỏ HTML thô có sẵn trong tệp. Sparkle và WinSparkle hiển thị nội dung này trong hộp thoại cập nhật của chúng, còn thông báo trên Linux và Android hiển thị nó dưới dạng văn bản bên dưới số phiên bản, tối đa 1.500 ký tự; ứng dụng đọc nội dung này qua `core.UpdateCheck.Notes`.

| Nền tảng đích | Cách bản build trực tiếp cập nhật |
| --- | --- |
| macOS | Sparkle (do `build` nhúng vào ứng dụng) kiểm tra hằng ngày, đề xuất phiên bản mới, tải về ảnh đĩa, kiểm tra chữ ký, cài đặt và khởi động lại ứng dụng; menu ứng dụng mặc định có sẵn mục Check for Updates…, và ứng dụng tự định nghĩa menu có thể thêm mục này qua `updater.Check` |
| Windows | WinSparkle (nằm cạnh tệp thực thi) thực hiện quy trình tương tự bằng ngôn ngữ ứng dụng đang hiển thị lúc khởi chạy nếu WinSparkle hỗ trợ, rồi chạy trình cài đặt ở chế độ im lặng và khởi động phiên bản mới |
| Linux, Android | Ứng dụng đọc appcast của mình, và khi người dùng chọn Update, ứng dụng tải trực tiếp và xác minh gói đã ký xuống đĩa kèm báo cáo tiến trình (`updater.Status` và thanh tiến trình tác vụ của nền tảng), rồi cài đặt qua `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), thay thế nguyên tử AppImage (tự khởi động lại trên Linux), hoặc trình cài đặt gói của Android; các định dạng nằm ngoài danh sách đó hoặc appcast chưa ký sẽ mở trang phát hành thay thế |
| iOS | Ứng dụng truy vấn App Store (nơi đảm nhiệm cập nhật) và mở trang ứng dụng tại đó |

Với ứng dụng web độc lập đã xuất bản, `updater.Check(cx)` so sánh bản phát hành đang chạy với tệp `nsgo.json` mới và đề xuất tải lại trang sau khi người dùng xác nhận. Nó cũng nhận biết được các tệp build đã thay đổi dưới cùng một nhãn phiên bản. Tính năng này không cần khóa appcast; các kênh `none`/`steam` tường minh vẫn vô hiệu hóa việc kiểm tra, còn các máy chủ nhúng tự quản lý việc tải lại của chúng. Các mini program dùng trình quản lý cập nhật của chính nền tảng và chỉ khởi động lại sau khi bản cập nhật đã tải xong. Các nền tảng đích này kiểm tra khi ứng dụng gọi bộ cập nhật; thời điểm tải/kiểm tra của mini program thuộc quyền của ứng dụng chủ. Chúng không cung cấp các hàm thiết lập tự động kiểm tra. Một trình xử lý `cx.CheckForUpdates` tùy chỉnh sử dụng `UpdateCheck.Restart` cho bản cập nhật đã sẵn sàng mà nhãn phiên bản có thể bị khuyết.

### Kênh phân phối

Kênh phân phối quyết định bên nào chịu trách nhiệm cập nhật ứng dụng. `-channel` thay thế `updates.channel` cho một lần build, nhờ đó một dự án có thể build cho từng kênh:

| Kênh | Dành cho | Các gói |
| --- | --- | --- |
| `direct` | GitHub, trang web, Homebrew cask và winget — những nơi cài trực tiếp các tệp của bản phát hành | Tự cập nhật như mô tả ở trên |
| `store` | App Store, Mac App Store, Microsoft Store, Google Play, Flathub và các kho ứng dụng khác | Là các [gói kho ứng dụng](stores.md) và không mang theo bộ tự cập nhật; iOS và macOS hỏi App Store của chúng mà không cần khóa, còn bản cài đặt từ Google Play có thể dùng luồng cập nhật gốc của Play |
| `steam` | Steam | Tạo ra các [thư mục depot](stores.md#kho-lưu-trữ-steam) để Steam cập nhật |
| `none` | Các bản phân phối Linux và bất kỳ ai đóng gói lại ứng dụng | Không kiểm tra gì cả |

Các kho ứng dụng từ chối những ứng dụng tự cập nhật, vì vậy hãy tải lên bản build `store`, tuyệt đối không dùng bản `direct`. Mỗi bản phát hành trực tiếp có trình cài đặt macOS hoặc Windows cũng tạo ra một Homebrew cask (`dist/releases/homebrew/<name>.rb`, khai báo `auto_updates true`, mã kiểm tra tổng và URL tải xuống cho các ảnh đĩa đã build, cùng một liên kết `binary` cho từng [lệnh](installers.md#lệnh-dòng-lệnh) của ứng dụng) và một tệp kê khai nhiều tệp cho winget (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml` và `<id>.locale.en-US.yaml` cho các trình cài đặt NSIS đã build). Bất cứ khi nào hệ thống cho biết nguồn đã cài đặt ứng dụng, ứng dụng đều kiểm tra thông tin đó: ứng dụng Android cài từ một kho khác, gói Flatpak hay Snap, và bản build TestFlight đều nhường quyền cập nhật lại cho kho đó. Lệnh `updater.Check` gọi thủ công trong bản cài đặt Google Play sẽ yêu cầu Play In-App Updates mở luồng cập nhật tức thì khi được phép; Play lo phần xin chấp thuận, tải xuống, cài đặt và khởi động lại. Các bản build phát triển không bao giờ đi vào luồng đó. Gói Android độc lập đóng gói sẵn SDK; [ứng dụng chủ nhúng](../embedding.md#android) cung cấp SDK qua Gradle.

### Kiểm tra từ trong ứng dụng

`updater.Check(cx)` kiểm tra giống như mục menu *Check for Updates…* và hiển thị kết quả tìm được; `updater.CheckInBackground(cx)` chỉ hiển thị khi có phiên bản mới hơn, và `updater.CheckDaily(cx)` thực hiện việc kiểm tra đó tối đa mỗi ngày một lần. `updater.Status(cx)` đọc tiến trình tải xuống và cài đặt trực tiếp trên Linux và Android. Khi `automatic` đang bật, ứng dụng tự động kiểm tra theo cách đó trên Linux, bản build Android trực tiếp và bản build Apple App Store mỗi khi khởi chạy và bất cứ khi nào người dùng quay trở lại ứng dụng; nếu một lần kiểm tra thất bại (ví dụ khi ngoại tuyến), nó sẽ thử lại sau một giờ. Bản build phát triển không bao giờ cập nhật. Trong bản build Steam, ba hàm này không làm gì cả.

`updater.CapabilityOf(cx)` báo cáo cách bản sao hiện tại cập nhật mà không cần gửi yêu cầu mạng: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (kèm tên `Store` của nó), hoặc `ManagedUnavailable`. Bản build phát triển, kênh bị vô hiệu hóa hoặc bản cài đặt từ kho ứng dụng sẽ trả về giải thích theo đúng nguyên nhân khi kiểm tra; `core.UpdateCheck.Err` chỉ dành riêng cho các lỗi thực sự như nguồn cấp hỏng hoặc bộ cập nhật đi kèm không thể nạp.

Đọc `updater.Status(cx)` bên trong một binding để theo dõi `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` và `LastCheck`, và trên Linux cùng Android là `Phase`, `Loaded` và `Total` của bản cập nhật (`Fraction()` dùng cho thanh tiến trình). `updater.SetAutomaticChecks(cx, on)` lưu lựa chọn của người dùng và thay đổi bộ lập lịch hằng ngày ngay khi đang chạy. Sparkle và WinSparkle tự nắm giữ tùy chọn của chúng; Linux, Android và iOS lưu lựa chọn trong một phân vùng lưu trữ riêng tư. `updater.SetAutomaticDownloads(cx, on)` chỉ được hỗ trợ trên macOS, mặc định lấy theo `updates.automatic_downloads`; các nền tảng khác trả về false và bỏ qua hàm thiết lập này. Các bản build không hỗ trợ và được quản lý từ bên ngoài đều báo cả hai thiết lập là false. WinSparkle báo siêu dữ liệu bản cập nhật tìm thấy bằng cách đọc appcast sau callback tìm thấy bản mới; nó vẫn kiểm soát quá trình cài đặt. Linux xác định quyền sở hữu gói Debian hoặc Arch và danh tính AppImage lúc khởi chạy; những bản sao đó báo `ManagedSelf`, trong khi các bản sao chưa đóng gói khác báo `ManagedPage` trước khi có bất kỳ lần kiểm tra nào.
