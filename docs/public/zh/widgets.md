---
title: 小组件
description: 在主屏幕、锁定屏幕、Mac 桌面和 Android 启动器上显示应用的视图。
group: 平台功能
order: 74
---

无论应用是否在运行，小组件都能在 iPhone、iPad、Mac 和 Android 上显示应用的概览。

## 小组件种类

在 `nsgo.yaml` 中声明每种小组件：

```yaml
widgets:
  - kind: counter
    name: Counter                 # 显示在系统的小组件库中
    description: Shows the count.
    families: [small, medium, circular]  # 另有 large、extra_large、rectangular 和 inline
# apple: { app_group: group.dev.example.hello }  # 共享 App Group，默认为 group.<id>
```

`build` 用 Xcode 的 Swift 编译器编译 Apple 小组件扩展；Android 以应用小部件显示同样的内容。`name` 和 `description` 可以是文案键，用于翻译。

Mac App Store 构建需要 `apple.app_group`，以及 `sign.macos_profile` 和 `sign.widgets_profile` 描述文件（[应用商店](building/stores.md)）。

## 时间线

`widget.Update` 设置某种小组件显示的内容，它是一组条目，系统到时间就切换，不需要应用：

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- `Date` 为零值表示现在。
- `Entry.Families` 给某个尺寸单独的视图；`Entry.URL` 在点按时打开应用。
- 在后台时，iOS 每天只允许几十次更新。
- `widget.Available` 说明小组件是否可用；它可以在 `nsgo.Run` 之前运行。

## 视图

小组件的视图按 SwiftUI 的方式布局：`Text`、`Symbol`、`Image`、`Column`、`Row`、`Stack`、`Spacer`、`Divider`、`Rectangle`、`Progress`、`Gauge` 和 `Date`，`Date` 的 `Timer` 和 `Relative` 格式会自己计时：

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`、`Secondary` 和 `Accent` 跟随外观。

## 按钮

`widget.Button` 在 iOS 17、macOS 14 及以上运行 `widget.OnAction`，不打开应用。请在 `main` 中、`nsgo.Run` 之前注册处理函数，并在返回前调用 `widget.Update`：

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

启动器根据小组件的大小选择尺寸。链接通过 `url_schemes` 中的 scheme 打开应用。未来的条目在后台可能延迟。图片请用 `Image`，因为只绘制常见符号。嵌入的宿主没有小组件。
