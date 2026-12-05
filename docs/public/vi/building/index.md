---
title: Build
description: Build gói phát hành cho mọi target và tìm những gì cần phân phối.
group: Xây dựng và phát hành
order: 80
---

## Build

```sh
nsgo build
```

`build` ghi một gói phát hành cho mỗi target trong `build.targets` của `nsgo.yaml`.

- `-target` chọn target khác; `all` nghĩa là mọi target chỉ cần Go và Xcode.
- Target thử nghiệm: `miniprogram` cho [mini program](mini-programs.md), `minigame` cho [mini game](mini-games.md), và `harmonyos` cho [HarmonyOS](harmonyos.md). `android_x64` cần Android NDK.
- `-run` khởi động bản build trên máy này, hoặc cài nó lên thiết bị mà `-device` chọn.

## Phân phối gì

Mọi thứ nằm trong `dist/releases`:

| Trong `dist/releases` | Là gì |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Trình cài đặt](installers.md) cho macOS, Windows và Linux |
| `*.AppImage.zsync` | Tệp điều khiển cập nhật delta cho AppImageUpdate và launcher tương thích |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Gói iOS, tvOS, watchOS và Android, cho cửa hàng hoặc thiết bị |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` và `flatpak/` | [Gói cửa hàng](stores.md) của bản build `store` |
| `install.sh`, `install.ps1` | Script cài ứng dụng từ [bản phát hành GitHub](publishing.md#phát-hành-trên-github) |
| `appcast-<target>.xml` | Feed mà ứng dụng đọc để [cập nhật](publishing.md#cập-nhật) |
| `homebrew/<name>.rb`, `winget/` | [Manifest Homebrew cask và winget](publishing.md#kênh) cho bản phát hành trực tiếp |
| `*-web.zip` | Trang web, để giải nén và phục vụ nguyên trạng |
| `miniprogram/<platform>/` | Dự án của từng mini program, để tải lên từ công cụ dành cho nhà phát triển |
| `minigame/<platform>/` | Dự án của từng mini game, để tải lên từ công cụ dành cho nhà phát triển |

Tệp được đặt tên `<name>-<version>-<system>-<arch>`, như `hello-1.2.0-windows-x64-setup.exe`, mỗi tệp có một `.sha256` bên cạnh. Bản build của phiên bản khác sẽ xóa thư mục trước.

Bản build web kèm `.wasm.br` và `.wasm.gz` nén sẵn; xem [Phát hành trên web](../web.md) để biết cách phục vụ chúng.

## Tệp tải xuống được ghim khi đóng gói

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` liệt kê các tệp mà `build` tải về để đóng gói, kèm URL và checksum. Với CI offline, đặt chúng vào một thư mục và trỏ `NSGO_DOWNLOADS_DIR` tới đó. Việc này không bao gồm module Go hay [tệp native của thư viện](../libraries.md#thư-viện-từ-package-go).

## Terminal

`nsgo dev -target tui` chạy ứng dụng trong terminal, và `nsgo build -target tui_macos_arm64` (hoặc target `tui_` khác) build tệp thực thi console. Một ô là 8 x 16 point. Văn bản, viền, cuộn, focus và chỉnh sửa hoạt động; canvas, ảnh, đa phương tiện và hoạt ảnh thì chưa. Khi `dev` chiếm terminal, log được ghi vào `.nsgo/tui.log`. Xem `examples/tui`.

## Ghi chú giấy phép

`build` đặt `THIRD_PARTY_NOTICES.txt` vào gói, với giấy phép của mọi thứ mà ứng dụng liên kết. `core.ThirdPartyNotices()` trả về nó, cho màn hình ghi công.

Giấy phép không rõ làm build thất bại và giấy phép copyleft gây cảnh báo. Hãy đổi quy tắc, hoặc cho phép module bạn đã xem xét:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Nhúng vào ứng dụng khác

`-embed` đóng gói ứng dụng cho ứng dụng iOS hoặc Android của bạn, dưới dạng XCFramework hoặc AAR. Xem [Nhúng](../embedding.md).
