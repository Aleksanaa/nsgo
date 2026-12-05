---
title: 签名与公证
description: 为每个平台的包签名，为 Windows 下载签名，以及公证 Mac 应用。
group: 构建与发布
order: 84
---

## 签名

在 `nsgo.yaml` 中指定签名文件：

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # 为 macOS 应用签名，省略时为临时签名
  profile: assets/AppStore.mobileprovision  # 为 iOS、tvOS 或 watchOS 壳 IPA 签名
  keystore: assets/release.p12              # 与 key_alias 一起为 APK 签名
  certificate: assets/codesign.pfx          # 为 Windows 应用及其安装包签名
  # watch_profile: assets/Watch.mobileprovision      # 为独立手表 IPA 中的 <id>.watchkitapp 签名（通配符描述文件时可省略）
  # widgets_profile: assets/Widgets.mobileprovision  # iOS 扩展的描述文件；Mac App Store 构建使用 macOS 描述文件
  # share_profile: assets/Share.mobileprovision      # 为 IPA 中的分享扩展签名
  # clip_profile: assets/Clip.mobileprovision        # 为 IPA 中的轻 App 签名
```

- 密码来自环境变量：`NSGO_KEYSTORE_PASSWORD`、`NSGO_KEY_PASSWORD` 和 `NSGO_CERTIFICATE_PASSWORD`。
- `-team` 为 iPhone 构建签名；`-profile`、`-macos-profile` 等 `-…-profile` 参数覆盖描述文件。
- Apple Watch 应用构建为仅限手表的 IPA；用 `sign.watch_profile` 给手表应用单独的描述文件，或使用通配描述文件。

## 为 Windows 包签名

`sign.certificate`（一个 `.pfx`）为可执行文件、它的库、安装程序和 MSIX 签名。签名在 Go 中完成，所以 Mac 不需要 Windows SDK 就能为 Windows 构建签名：

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # 为签名加时间戳的 RFC 3161 服务器
```

硬件令牌或云服务中的证书通过你自己的命令签名，其中 `%1` 是要签名的文件：

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

签名证明发布者；[SmartScreen 信誉](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)另外积累。

## 公证

经过公证的 Mac 应用打开时不会出现 Gatekeeper 警告。先保存一次凭据：

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

然后用 Developer ID 签名并指定凭据：

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # 上面的钥匙串配置；也可用 -notarize hello
```

`build` 用强化运行时签名，提交磁盘映像，等待几分钟后装订票据。在 CI 中改为设置 App Store Connect API 密钥的 `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID` 和 `NSGO_NOTARY_ISSUER`。`apple.info` 中的使用说明（比如麦克风的）会添加强化运行时需要的权限。
