---
title: 本地化
description: 翻译应用的文案，并跟随应用显示的语言。
group: 核心概念
order: 92
---

## 文案

`nsgo.yaml` 旁边的 `locales/` 保存应用的文案，每种语言一个 YAML 文件（`en.yaml`、`de.yaml`），采用 ICU MessageFormat：

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

一条文案可以是一个字符串，也可以是带有供译者参考的 `description` 和 `placeholders` 的 `message`。

应用的包会导入 `locales/`。`dev`、`build` 和 `test` 会检查这些文案，并在旁边为每条文案写出一个 Go 函数，例如 `locales.Greeting(cx, "Ada")`，它用应用当前显示的语言说出这条文案，并随语言变化而更新；`nsgo i18n` 只写出这些函数。文案可以格式化数字和日期（`{d, date, medium}`），`appName` 则是应用在各语言安装包中的名称，与 `apple.info` 同键的文案（例如 `NSCameraUsageDescription`）则翻译 Info.plist 中的那一项（[权限](permissions.md#用途说明)）。

## 语言

`cx.SetLocale("de")` 选择语言，布局会按该语言的书写方向排列。在独立应用中，系统自身显示的文案（例如文本选择菜单、文件对话框和 GTK 控件）也会跟随所选语言（在 Android 13+、Windows 和 Linux 上立即生效，在 macOS 和 iOS 上从下次启动起生效）；`cx.SetLocale("")` 恢复跟随用户语言。

```sh
nsgo dev -lang en-XA
```

会以伪语言运行应用，显示未翻译和被截断的文本。任何构建在启动时都接受这个参数：`--nsgo-lang=en-XA`。

## 周、时间与度量

`i18n.Regional(cx)` 说明用户在语言之外如何读周、时间和度量：每周从哪天开始、12 或 24 小时制、度量单位制和温度单位，取用户在系统里的设置，否则按所在地区的习惯。除非应用设置了 `FirstDayOfWeek` 或 `HourCycle`，日历和日期选择器会从这一天开始每周，时间字段按这种小时制显示，目录消息里写的时间也跟随用户的小时制。

要按语言而不是用户来取，`i18n.RegionalOf(lang)` 给出该语言所在地区每周的第一天和时制，`DatePattern`、`FormatDateToParts`、`MonthNames`、`WeekdayNames` 和 `DayPeriods` 给出它的日期模式、写出的日期按类型分好的各段，以及月份、星期和时段的名称，用来构建日历和日期输入。

## NSGo 自己的文案

NSGo 的组件以 NSGo 已翻译的语言显示自己的文案。对于其他语言，以包名为键（例如 `github.com/nsgo-dev/nsgo/base/locales`）即可用该文件的语言提供这个包的文案。平台菜单，以及 Android 和 Windows 的读屏软件在系统没有现成说法时播报的角色和状态（例如标签页、搜索框），使用 `github.com/nsgo-dev/nsgo/desktop/locales` 的文案。

应用的文案目录只能为 Go 允许其导入的包提供翻译。`nsgo` 会拒绝指向无法导入的 `internal` 包的键，也不会警告这些包缺少翻译。

对于可导入的文案目录，依赖缺少应用使用的语言时，`nsgo` 会发出警告；如果只翻译了部分文案，警告会列出缺少的文案键。若接受这些文案回退到依赖的源语言，可在 `nsgo.yaml` 中设置 `i18n: { coverage: off }`。其他文案警告和错误不受影响。
