---
title: 原生库
description: 随 Go 包附带预编译的共享库和 Apple framework。
group: 工具链
order: 59
---

通过 purego 加载原生库的 Go 包，在自己的目录里放一个 `nsgo-natives.yaml` 来附带它。应用导入这个包时，NSGo 会校验、签名并打包这些文件，应用作者无需任何额外步骤。

## 声明库

```yaml
version: 2
libraries:
  macos_arm64:
    - name: libexample.dylib
      path: lib/macos-arm64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  macos_x64:
    - name: libexample.dylib
      url: https://downloads.example.org/v1.0/macos-x64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  windows_arm64: []
  windows_x64: []
  linux_arm64: []
  linux_x64: []
  ios:
    - name: Example.framework
      url: https://downloads.example.org/v1.0/ios/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  ios_simulator:
    - name: Example.framework
      path: lib/ios-simulator/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  tvos: []
  tvos_simulator: []
```

- 列出这个包能构建的每个目标；`[]` 表示该目标不需要库。
- 每个库有 `name`、包内的 `path` 或 https 的 `url`（二选一）、`sha256` 和 `licenses`，许可证会写入应用的声明文件。
- `macos_universal` 用 `lipo` 合并两个 macOS 条目。
- Android、鸿蒙、watchOS、Web 和小程序不会从这个文件打包任何内容。

## 打包与加载

| 目标 | 库的位置 |
| --- | --- |
| macOS | `<app>.app/Contents/Frameworks` |
| Windows、Linux、终端 | 可执行文件旁边 |
| iOS 和 tvOS | `<app>.app/Frameworks/<Name>.framework/<Name>` |

从这个目录加载库，路径相对于可执行文件。它依赖的其他库也要一并声明。

## iOS 与 tvOS framework

framework 必须是对应平台的 arm64 动态库，最低系统版本不高于应用的，install name 为 `@rpath/<Name>.framework/<Name>`。NSGo 会写出它的 `Info.plist`，并与应用一起签名。`nsgo build -embed` 暂时不能携带 framework。

## Linux 软件包

`linux` 指定应用的 `.deb` 和 Arch 包应依赖或推荐的系统软件包：

```yaml
version: 2
libraries:
  # ...
linux:
  linux_x64:
    depends:
      deb: [libva2, libva-drm2, libpulse0]
      arch: [libva, libpulse]
    recommends:
      deb: [va-driver-all]
      arch: ["intel-media-driver: hardware decoding on Intel GPUs"]
  linux_arm64:
    depends:
      deb: [libavcodec61, libavformat61, libpulse0]
      arch: [ffmpeg, libpulse]
```

## vendor 时保留文件

嵌入清单和许可证，让 `go mod vendor` 保留它们：

```go
import "embed"

//go:embed nsgo-natives.yaml licenses/*
var _ embed.FS
```
