---
title: 鸿蒙
description: 为鸿蒙构建 Go 应用并为 HAP 签名。
group: 构建与发布
order: 91
---

试验性支持。应用以 WebAssembly 运行，由 ArkUI 绘制视图，所以文本、输入框和滚动都是系统自己的。

## 运行

```sh
nsgo build -target harmonyos -run
```

它把 `.hap` 写入 `dist/releases`；`PATH` 上有 `hdc` 时，会安装到已连接的设备或模拟器上并启动。`nsgo test -target harmonyos` 在模拟器上运行测试。

- 要用应用自己的 `id` 作为包名，把 `hvigorw` 放到 `PATH` 上，并把 `OHOS_BASE_SDK_HOME` 设为 API 26 的 OpenHarmony SDK。没有 SDK 时，`build.harmonyos_bundles` 会填充 id。
- `harmonyos.permissions` 列出应用请求的权限，比如 `MICROPHONE`。
- [架构说明](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)列出 ArkUI 能绘制的内容。

## 签名的 HAP

模拟器可以安装未签名的 HAP；手机需要用 AppGallery Connect 的材料签名（[华为的指南](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)）：

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

设置 `NSGO_HARMONY_KEYSTORE_PASSWORD` 和 `NSGO_HARMONY_KEY_PASSWORD`。签名需要 SDK、`hvigorw` 和 Java。`nsgo doctor` 会检查配置。
