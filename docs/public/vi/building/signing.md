---
title: Ký và công chứng
description: Ký gói cho mọi nền tảng, ký bản tải về cho Windows và công chứng ứng dụng Mac.
group: Xây dựng và phát hành
order: 84
---

## Ký

Nêu các tệp ký của bạn trong `nsgo.yaml`:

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

- Mật khẩu lấy từ môi trường: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` và `NSGO_CERTIFICATE_PASSWORD`.
- `-team` ký bản build iPhone; `-profile`, `-macos-profile` và các cờ `-…-profile` khác ghi đè profile.
- Ứng dụng Apple Watch build thành IPA chỉ cho đồng hồ; hãy cho ứng dụng đồng hồ profile riêng bằng `sign.watch_profile`, hoặc dùng profile wildcard.

## Ký gói Windows

`sign.certificate`, một tệp `.pfx`, ký tệp thực thi, thư viện của nó, trình cài đặt và MSIX. Việc ký chạy bằng Go, nên máy Mac ký được bản build Windows mà không cần Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Chứng chỉ trên token phần cứng hoặc dịch vụ đám mây ký qua lệnh của riêng bạn, trong đó `%1` là tệp:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Ký chứng minh nhà phát hành; [uy tín SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) được xây dựng riêng.

## Công chứng

Ứng dụng Mac đã công chứng mở mà không có cảnh báo của Gatekeeper. Lưu thông tin xác thực một lần:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Rồi ký bằng Developer ID và nêu tên chúng:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` ký với hardened runtime, nộp ảnh đĩa, chờ vài phút và gắn ticket. Trong CI, hãy đặt `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` và `NSGO_NOTARY_ISSUER` từ một khóa API của App Store Connect. Mô tả mục đích sử dụng trong `apple.info`, như của micro, thêm các entitlement mà hardened runtime cần.
