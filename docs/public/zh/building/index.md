---
title: 构建
description: 为每个目标构建应用的发布包，并找到要分发的文件。
group: 构建与发布
order: 30
---

```sh
nsgo build
```

`build` 为 `nsgo.yaml` 列出的每个目标写出精简的发布包，放在 `dist/<name>-<version>-<target>`：`.app`、`.ipa`、`.apk`、Windows 和 Linux 的目录，或一个网站。`-target` 替换目标列表，`all` 表示所有只需 Go 和 Xcode 的目标；安装 Android NDK 后可再加上 `android_x64`；`miniprogram` 构建全部[小程序](../extensions.md)，也可单独指定 `miniprogram_wechat`、`miniprogram_qq`、`miniprogram_alipay` 或 `miniprogram_douyin`；`minigame` 构建全部[小游戏](../extensions.md)，也可单独指定 `minigame_wechat` 或 `minigame_douyin`；`harmonyos` 构建[鸿蒙](../extensions.md)版本，三者均为试验性。`-run` 启动为本机构建的包，或把它安装到 `-device` 选中的 iPhone、模拟器或 Android 设备上。

所有要交付出去的东西都在 `dist/releases`，只需看这一个目录：

| `dist/releases` 中 | 内容 |
| --- | --- |
| `*.dmg`、`*-setup.exe`、`*.deb`、`*.pkg.tar.gz`、`*.AppImage` | macOS、Windows 和 Linux 的[安装程序](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate 和兼容启动器使用的差量更新控制文件 |
| `*-ios.ipa`、`*-tvos.ipa`、`*-watchos.ipa`、`*.apk` | iOS、tvOS、watchOS 和 Android 的包，用于商店或设备 |
| `*.pkg`、`*.msix`、`*.aab`、`*.flatpak`、`*.tar.gz` 和 `flatpak/` | `store` 构建的[商店包](stores.md) |
| `install.sh`、`install.ps1` | 从 [GitHub Releases](publishing.md#发布到-github) 安装应用的脚本 |
| `appcast-<目标>.xml` | [自动更新](publishing.md#自动更新)的应用读取的更新源 |
| `homebrew/<name>.rb`、`winget/` | direct 发布的 [Homebrew cask 与 winget 清单](publishing.md#渠道) |
| `*-web.zip` | 网站，解压后原样部署即可 |
| `miniprogram/<平台>/` | 各小程序的项目，用对应开发者工具上传 |
| `minigame/<平台>/` | 各小游戏的项目，用对应开发者工具上传 |

每个文件都命名为 `<name>-<version>-<系统>-<架构>`，例如 `hello-1.2.0-windows-x64-setup.exe`，方便用户在 Release 页面找到自己系统的文件；每个文件旁都有 `.sha256`。构建其他版本时会先清空该目录；同一版本的构建（包括在其他机器上的）会往里追加。模拟器的包留在各自的 `dist/<name>-<version>-<target>` 目录中。

比原始模块更小时，网站会包含 `.wasm.br` 和 `.wasm.gz`。在支持预压缩的服务器上启用它，从原有的 `.wasm` URL 提供压缩模块，并设置 `Content-Type: application/wasm`、相应的 `Content-Encoding` 和 `Vary: Accept-Encoding`。原始模块可以部署到任何静态服务器。

## Terminal

在交互式终端中执行 `nsgo dev -target tui`，即可运行应用。`nsgo test -target tui` 通过 `nsgotest.Main` 在终端中运行测试，每个测试进程只打开一个应用。终端决定视口大小，每格对应 8×16 个布局点。应用显式选择自己的样式，组件保留通常的形态和尺寸。`examples/tui` 演示了输入框、按钮、快捷键和尺寸变化。

通过 `nsgo build -target tui_macos_arm64` 构建控制台程序，也可以选择 `tui_macos_x64`、`tui_windows_arm64`、`tui_windows_x64`、`tui_linux_arm64` 或 `tui_linux_x64`。构建和检查时，`tui` 组包含全部六个目标，`all` 也包含它们。各输出目录包含可执行文件和资源，不生成图形安装器；六个目标都只需要 Go；唯一的例外是链接了声明 macOS 库的包的 macOS 终端构建：在 Mac 上会对这些库做临时（ad hoc）签名，在其他主机上则按发布时的原样打包，因此 arm64 库必须已经签过名。

后端支持单元格文字、背景、实线边框、裁剪、滚动、焦点和文本编辑，使用终端的字体和颜色。在 Mac 上也以 Control 作为 `mod`。Ctrl+C 在编辑器中复制，在没有快捷键或编辑器接收时退出。带括号粘贴只插入文字，不触发快捷键；剪贴板只在进程内共享。画布、图像、媒体、原生托管组件、系统菜单和提示框、动画、缩放、双向文字塑形、头部或中部省略以及系统剪贴板桥接仍未实现。`base/terminal` 仍是图形应用中嵌入的终端控件。

`nsgo dev` 占用终端期间，工具和应用的诊断输出写入 `.nsgo/tui.log`。退出会恢复屏幕、光标和终端模式。终端测试截图使用固定字体栅格化单元格，不截取模拟器的实际字体；固定字体缺少的 Unicode 字形应通过文字断言验证。

## 许可证声明

`nsgo build` 将 `THIRD_PARTY_NOTICES.txt` 放入独立应用包的资源中，包含目标使用的 Go 模块、Go 运行时和 NSGo 随包提供的 Java 或 JavaScript 运行时的许可证文本。Web 构建按文件内容为其命名，与其他资源一致。应用可通过 `core.ThirdPartyNotices()` 在致谢页面显示相同的文本。开发构建、测试和嵌入库构建中此函数返回空字符串。

默认情况下，缺少第三方许可证或无法识别其许可证会使构建失败，检测到著佐权（copyleft）许可证时会发出警告。应用所在的 Go 工作区（`go.work`）中列出的模块与应用自身模块一样视为第一方代码：其中包含的许可证文件会被打包，不会触发第三方检查。两条规则均可设为 `error` 或 `warn`。`allow` 按完整的模块路径免除两条规则，构建找到的许可证文本仍会打包。

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 嵌入其他应用

`-embed` 把应用打包给你自己的 iOS 或 Android 应用使用：一个 XCFramework（加 `-dynamic` 时由动态框架组成）或 AAR，通过其中的 `NSGoView` 或 `NsgoView` 显示应用。Go 桌面程序用 `nsgo.NewView` 显示应用，网页则用站点的 `nsgo.js`，其主机为页面所在的主机，或 `nsgo.yaml` 中 `web.host` 指定的主机。仓库中的 `examples/embed-*` 分别给出了示例；宿主侧见[嵌入](../embedding.md)。
