---
title: HarmonyOS
description: Build ứng dụng Go cho HarmonyOS và ký HAP của nó.
group: Xây dựng và phát hành
order: 91
---

Thử nghiệm. Ứng dụng chạy dưới dạng WebAssembly và ArkUI vẽ view của nó, nên văn bản, ô nhập và cuộn đều là của hệ thống.

## Chạy

```sh
nsgo build -target harmonyos -run
```

Lệnh này ghi một `.hap` vào `dist/releases` và, khi có `hdc` trong `PATH`, cài và chạy nó trên thiết bị hoặc trình giả lập đang kết nối. `nsgo test -target harmonyos` chạy kiểm thử trong trình giả lập.

- Để dùng `id` của ứng dụng làm tên bundle, đặt `hvigorw` vào `PATH` và trỏ `OHOS_BASE_SDK_HOME` tới SDK OpenHarmony API 26. Không có nó, `build.harmonyos_bundles` bổ sung id mà không cần SDK.
- `harmonyos.permissions` liệt kê những gì ứng dụng xin, như `MICROPHONE`.
- [Ghi chú kiến trúc](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) liệt kê những gì ArkUI vẽ.

## HAP đã ký

Trình giả lập cài HAP chưa ký; điện thoại cần HAP được ký bằng tài liệu từ AppGallery Connect ([hướng dẫn của Huawei](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)):

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Đặt `NSGO_HARMONY_KEYSTORE_PASSWORD` và `NSGO_HARMONY_KEY_PASSWORD`. Việc ký cần SDK, `hvigorw` và Java. `nsgo doctor` kiểm tra thiết lập.
