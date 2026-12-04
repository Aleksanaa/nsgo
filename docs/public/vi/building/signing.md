---
title: Ký và công chứng
description: Ký gói cho mọi nền tảng, ký bản tải xuống Windows bằng Authenticode và công chứng ứng dụng Mac.
group: Xây dựng và phát hành
order: 34
---

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # signs the macOS app, else ad hoc
  profile: assets/AppStore.mobileprovision  # signs the IPA
  keystore: assets/release.p12              # signs APKs, with key_alias
  certificate: assets/codesign.pfx          # signs the Windows app and its installer
  # widgets_profile: assets/Widgets.mobileprovision  # the iOS extension's profile; use a macOS profile for a Mac App Store build
  # share_profile: assets/Share.mobileprovision      # signs the IPA's share extension
  # clip_profile: assets/Clip.mobileprovision        # signs the IPA's App Clip
```

Mật khẩu của keystore được lấy từ `NSGO_KEYSTORE_PASSWORD` và `NSGO_KEY_PASSWORD`. `-team` ký gói dành cho iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` và `-macos-profile` thay thế lần lượt hồ sơ cấp phép của ứng dụng, tiện ích mở rộng widget, tiện ích mở rộng chia sẻ, App Clip và Mac App Store ngay từ dòng lệnh. `-installer` thay thế danh tính Mac Installer Distribution.

## Ký các gói Windows

Authenticode xác định nhà xuất bản của một bản tải về trên Windows; [SmartScreen kiểm tra uy tín của nó riêng biệt](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate` (một tệp `.pfx`) ký tệp thực thi, tệp đồng hành dòng lệnh, các chương trình và thư viện đi kèm trong tài nguyên ứng dụng, trình cài đặt cùng trình gỡ cài đặt của nó, và tệp MSIX được build cho kênh Store; mật khẩu của chứng chỉ lấy từ `NSGO_CERTIFICATE_PASSWORD`. Chữ ký được tạo hoàn toàn bằng Go, giống hệt cách `signtool` tạo, nên máy Mac có thể ký chúng mà không cần Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` mặc định trỏ tới máy chủ của DigiCert, và giá trị `none` sẽ bỏ qua việc đóng dấu thời gian (khiến chữ ký mất hiệu lực khi chứng chỉ hết hạn). Chứng chỉ lưu trên token phần cứng hoặc dịch vụ đám mây có thể ký thông qua một lệnh riêng, trong đó `%1` là tệp cần ký và lệnh sẽ được chạy cho mọi tệp liệt kê ở trên:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` sẽ dừng lại nếu lệnh ký thành công nhưng lại để tệp thực thi ứng dụng, tệp đồng hành dòng lệnh, một tài nguyên PE hoặc tệp thực thi setup không có chữ ký Authenticode nhúng bên trong.

Trình gỡ cài đặt nằm bên trong trình cài đặt được ký trước khi nhúng vào, bằng cùng `sign.certificate` hoặc `sign.sign_command` như ứng dụng và trình cài đặt (setup). `-certificate`, `-sign-command` và `-timestamp-url` cho phép thiết lập các thông số này từ dòng lệnh.

## Công chứng

Các ứng dụng tải về trên máy Mac có thể mở lên mà không bị cảnh báo của Gatekeeper sau khi đã được Apple công chứng (notarize). Hãy ký bằng chứng chỉ Developer ID và chỉ định thông tin xác thực mà `notarytool` lưu trong keychain của bạn:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

Khi đó `build` sẽ ký kèm hardened runtime, gửi ảnh đĩa lên, chờ phán quyết của Apple (vài phút), rồi ghim ticket công chứng vào cả ảnh đĩa và ứng dụng; nếu bị từ chối, công cụ in ra nhật ký của Apple. Trong CI, `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` và `NSGO_NOTARY_ISSUER` (tệp `.p8`, ID và issuer của khóa App Store Connect API) sẽ thay thế cho hồ sơ keychain. Hardened runtime mặc định chặn quyền truy cập micro, camera, lịch và vị trí trừ khi ứng dụng khai báo sử dụng chúng — việc mà `build` tự động làm khi `apple.info` có `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, mô tả sử dụng lịch hoặc lời nhắc, hoặc mô tả sử dụng vị trí.
