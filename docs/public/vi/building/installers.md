---
title: Trình cài đặt
description: Ảnh đĩa, trình cài đặt Windows và gói Linux cho máy tính, cùng các chương trình dòng lệnh đi kèm ứng dụng.
group: Xây dựng và phát hành
order: 33
---

Đối với các nền tảng đích máy tính để bàn, `build` xuất tệp cài đặt cho người dùng vào `dist/releases`, mỗi tệp kèm theo một tệp kiểm tra tổng `.sha256`:

| Nền tảng đích | Trình cài đặt |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, một ảnh đĩa hiển thị biểu tượng ứng dụng, mũi tên và liên kết tới Applications để kéo thả vào, được ký bằng `sign.identity` và [công chứng](signing.md#công-chứng) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, một trình cài đặt Windows gốc (native) cài cho người dùng hiện tại, tự dùng lại thư mục người dùng đã chọn trước đó, tự đóng ứng dụng nếu đang chạy, có lối tắt Start menu, tùy chọn lối tắt màn hình nền và trình gỡ cài đặt chỉ xóa những gì nó đã cài, được [ký bằng `sign.certificate`](signing.md#ký-các-gói-windows) khi ứng dụng có ký gói Windows; `windows.command_line` cài thêm tệp đồng hành `.com` và đưa thư mục ứng dụng vào `Path` của người dùng để cửa sổ dòng lệnh mở sau khi cài có thể chạy lệnh ứng dụng, trong khi Win+R (cũng tìm thấy tệp đồng hành này) khởi chạy ứng dụng và đóng cửa sổ console vừa mở; trình gỡ cài đặt chỉ gỡ thư mục khỏi `Path` nếu trình cài đặt từng thêm nó vào, không bao giờ xóa mục bạn tự thêm |
| Linux | `<name>-<version>-linux-<arch>.deb` cho Debian và Ubuntu, và `<name>-<version>-linux-<arch>.pkg.tar.gz` cho Arch Linux, cài ứng dụng vào `/opt/<slug>` kèm một lệnh, các liên kết tới các [lệnh](#lệnh-dòng-lệnh) của nó, desktop entry và biểu tượng (gói Arch bao gồm `.MTREE` cho `pacman -Qkk`), và `<name>-<version>-linux-<arch>.AppImage` chạy trực tiếp trên mọi bản phân phối mà không cần cài đặt |

Trình cài đặt (setup) và trình gỡ cài đặt Windows được xây dựng chỉ bằng Go, trên bất kỳ hệ thống nào, và dùng các hộp thoại gốc của Windows. Chúng hiển thị các ngôn ngữ trong danh mục của ứng dụng mà chúng có sẵn bản dịch — bao gồm cả tiếng Trung giản thể và phồn thể — chọn theo ngôn ngữ giao diện của hệ thống; `/LANG=<LCID>` chọn một ngôn ngữ cho một lần chạy, chẳng hạn `/LANG=2052` cho tiếng Trung giản thể. `/S` cài đặt hoặc gỡ cài đặt ở chế độ im lặng, `/D=<folder>` đặt ở cuối chọn thư mục cài đặt (được phép chứa dấu cách), và `/RELAUNCH` mở ứng dụng sau khi cập nhật. Khi không có `/D`, bản nâng cấp sẽ cài vào thư mục của bản cài đặt mà nó thay thế. `-installers=false` hoặc `build.installers: false` chỉ xây dựng các gói ứng dụng mà không tạo trình cài đặt.

Các trình cài đặt có thể nhận hình ảnh và biểu tượng riêng của ứng dụng; nếu không thiết lập, mỗi mục sẽ dùng biểu tượng của ứng dụng hoặc hình ảnh dựng sẵn:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

Một ảnh nền PNG có bản sao kích thước gấp đôi, như `DMGBackground@2x.png`, sẽ giữ được độ sắc nét trên màn hình Retina. Biểu tượng ứng dụng nằm cách cạnh trái một phần tư chiều rộng, Applications nằm cách cạnh phải một phần tư chiều rộng, mỗi biểu tượng kèm tên được căn giữa theo chiều dọc ngay tại vị trí ảnh dựng sẵn vẽ mũi tên; hãy chừa khoảng trống cho chúng nếu dùng ảnh nền tự thiết kế. Các gói Linux không có hình ảnh riêng; chúng chỉ cài đặt biểu tượng của ứng dụng.

Các gói Linux cũng cài đặt siêu dữ liệu AppStream của ứng dụng tại `/usr/share/metainfo/<id>.metainfo.xml` để các trung tâm phần mềm hiển thị thông tin, được tạo từ `linux.summary`, `linux.license` (nếu có) và tên ứng dụng theo các ngôn ngữ, với danh mục `Utility` nếu `linux.categories` không chỉ định gì; AppImage giữ tệp này trong thư mục `usr/share` của AppDir bên cạnh liên kết tới desktop entry tại `usr/share/applications` mà siêu dữ liệu trỏ tới. Các tệp hệ thống đọc từ `/usr/share` — như siêu dữ liệu chi tiết hơn, các desktop entry bổ sung, tệp tự động hoàn thành lệnh shell hoặc trang hướng dẫn man — được đặt trong thư mục khai báo tại `linux.share` (tương đối so với `nsgo.yaml`): gói `.deb` và gói Arch cài đặt cây thư mục đó dưới `/usr/share`, còn AppImage đặt dưới `usr/share` của AppDir. Tệp `metainfo/<id>.metainfo.xml` bên trong đó sẽ thay thế tệp do NSGo tự tạo, và mọi tệp trùng đường dẫn với tệp mà gói tự tạo (như desktop entry hoặc biểu tượng của ứng dụng) sẽ làm lỗi quá trình build. Các tệp trong `resources/`, bất kể tên gì, vẫn nằm cạnh tệp thực thi trong `/opt/<slug>`, và Flatpak của bản build kho ứng dụng chỉ lấy siêu dữ liệu của NSGo.

AppImage yêu cầu FUSE (vốn có sẵn trên hầu hết bản phân phối) và dùng GTK 4 từ hệ thống giống như các gói khác; runtime của nó được tải về một lần vào bộ nhớ đệm của người dùng.

AppImage nhúng sẵn bộ định vị `gh-releases-zsync` dùng `release.github` hoặc remote GitHub `origin`, trỏ tới bản phát hành ổn định mới nhất và đúng kiến trúc của ứng dụng này. Hãy tải lên từng `.AppImage` cùng với tệp `.AppImage.zsync` được sinh ra. Với máy chủ lưu trữ khác, hãy đặt `linux.appimage_update` thành `zsync|https://example.com/latest.AppImage.zsync`, một URL ổn định có hỗ trợ HTTP range; nó cũng chấp nhận `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` cho kênh phát hành thử nghiệm (prerelease). Truyền một chuỗi rỗng tường minh sẽ tắt tính năng tự động phát hiện nhúng sẵn; nếu thiếu kho GitHub và chưa cấu hình bộ định vị thì giá trị này cũng để trống. Tệp `.zsync` vẫn được sinh ra tách biệt với appcast đã ký.

## Lệnh dòng lệnh

Một ứng dụng có thể đóng gói kèm các chương trình dòng lệnh bên cạnh tệp thực thi máy tính để bàn, chẳng hạn một CLI thao tác trên dữ liệu của ứng dụng. Liệt kê chúng dưới mục `commands`, mỗi lệnh được xây dựng từ một gói Go `main`:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Tên lệnh chỉ gồm chữ cái, chữ số, `-` và `_`, và không được trùng (kể cả không phân biệt hoa thường) với tệp thực thi của ứng dụng, lệnh Linux của nó, `Uninstall`, `AppRun` hoặc một lệnh khác. `macos_universal` gộp hai bản build macOS của từng lệnh, tương tự như gộp bản build của ứng dụng.

Mỗi gói được liên kết với `build.ldflags` và `-ldflags`, sau đó là `ldflags` riêng của nó (giá trị `-X` của nó được ưu tiên), rồi đến danh tính của ứng dụng, nhờ đó `core.App()` cung cấp cho lệnh tên, ID, phiên bản và số bản dựng từ `nsgo.yaml` giống như cho ứng dụng. Một lệnh không import `core` sẽ nhận phiên bản qua `-X`, chẳng hạn `-ldflags "-X main.version=1.2.0"` truyền cho `build`, vốn được áp dụng cho cả ứng dụng lẫn các lệnh của nó.

| Gói | Lệnh |
| --- | --- |
| macOS | Nằm trong `Contents/MacOS`, được ký trước ứng dụng với cùng chế độ như ứng dụng, dưới tên `<id>.<command>`: ký ad hoc, hoặc với `sign.identity`, hardened runtime và dấu thời gian để ứng dụng vượt qua [công chứng](signing.md#công-chứng), nhưng không mang các entitlement của ứng dụng. Ảnh đĩa không thêm gì vào `PATH`; [Homebrew cask](publishing.md#kênh-phân-phối) tự động liên kết từng lệnh, và người dùng có thể tự tạo liên kết tới `/Applications/<name>.app/Contents/MacOS/<command>` |
| Windows | `<command>.exe` nằm cạnh `<name>.exe`, được [ký số](signing.md#ký-các-gói-windows) giống như ứng dụng, được trình cài đặt cài vào và trình gỡ cài đặt gỡ bỏ; với `windows.path`, trình cài đặt còn đưa thư mục của ứng dụng vào `Path` của người dùng, giống như `windows.command_line`, để các cửa sổ dòng lệnh mở sau khi cài tìm thấy các lệnh này. Một lệnh bị bản cập nhật đổi tên hoặc bỏ đi vẫn ở lại trong thư mục — giống như tệp ứng dụng không còn phát hành nữa — vì trình gỡ cài đặt chỉ xóa những gì phiên bản của nó đã cài |
| Linux | Nằm trong `/opt/<slug>` kèm một liên kết `/usr/bin/<command>` thuộc quyền sở hữu của gói `.deb` và gói Arch, nên khi gỡ gói liên kết cũng biến mất, và dpkg cùng pacman sẽ từ chối cài đè lên tệp của gói khác; AppImage giữ chúng bên cạnh ứng dụng và không thêm gì vào `PATH` |

Các trình cài đặt, tệp kiểm tra tổng của chúng và các nguồn cấp appcast [cập nhật](publishing.md#cập-nhật) đều mang theo các lệnh giống như mang theo các tệp khác của ứng dụng, nên bản cập nhật sẽ thay thế chúng cùng lúc với ứng dụng. [Gói kho ứng dụng](stores.md) loại bỏ các lệnh này, vì sandbox của Mac App Store, MSIX và Flatpak chỉ chạy duy nhất tệp thực thi của chính ứng dụng.
