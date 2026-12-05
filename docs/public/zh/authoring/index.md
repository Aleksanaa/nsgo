---
title: 编写组件
description: 像 NSGo 自己的 base 和 ui 那样，编写给别人的应用使用的组件。
group: 编写组件
order: 100
---

这些页面写给组件库、设计系统或复杂视图的作者，供应用以 Go 包导入。请先阅读[组件与状态](../components.md)和[样式与主题](../styles.md)。

## 组件

组件是一个有 `Render` 方法的类型。应用通常不设置字段，所以让每个字段的零值就是常见情况：

```go
package chips

import "github.com/nsgo-dev/nsgo/core"

// Chip is a short label in a pill.
type Chip struct {
	Text string
}

// Render implements core.Node.
func (c Chip) Render(*core.Scope) core.Node {
	return core.View{Class: "self-start rounded-full px-3 py-1", Children: []core.Node{
		core.Text{Content: c.Text, Class: "text-sm"},
	}}
}
```

应用像使用其他元素一样使用它：`chips.Chip{Text: "New"}`。

## 行为与外观

NSGo 把每个控件分成两层，组件库也可以这样做：

- **无样式**组件负责按下、键盘、焦点和无障碍，每个部件的样式由应用提供，就像 `base.Switch`（[部件与状态](parts.md)）。
- **带样式**组件包装它，只负责从主题选择样式，就像 `ui.Switch`（[外观与主题](looks.md)）。

没有行为的组件（比如徽标）可以只做带样式的形式。

## 包

- 每个组件一个文件，以组件命名（`chip.go`）。
- 复杂组件有自己的包，API 中省去组件名，比如 `base/dock` 中的 `dock.Area`。
- 文案放在包的 `locales/` 中（[文案、测试与发布](shipping.md)）。
- 不要自行按设备改变任何东西：手机上的尺寸是应用设置的字段。
