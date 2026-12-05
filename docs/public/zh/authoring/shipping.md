---
title: 文案、测试与发布
description: 翻译组件的文案，像用户一样测试它，并提供给其他应用。
group: 编写组件
order: 104
---

## 文案

组件通过包的文案目录说出自己的文字（比如屏幕阅读器的标签），不要用字符串字面量：

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` 为每条文案生成一个函数：`locales.Clear(cx)` 以应用的语言说出它。请提交 `catalog_gen.go`，让应用只用 Go 就能构建，并为你翻译的每种语言添加一个文件。应用可以提供其他语言（[NSGo 自己的文案](../localization.md#nsgo-自己的文案)）。

## 测试

把组件挂在一个小小的根上，按角色和文字使用它：

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

在库的根目录运行 `nsgo test` 测试所有包；`-target macos` 在窗口中运行同样的测试。请测试两种外观和 `-lang en-XA`，找出写死的颜色和文字。

## 发布

组件库就是一个 Go 模块；应用用 `nsgo add <module>` 添加。无样式和带样式的形式请放在不同的包中，让有自己外观的应用不必导入样式。

要列入 NSGo 的索引，让 `nsgo add <name>` 能找到它，请提交拉取请求，把它加入 [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml)。它需要一个带标签的发布版本、不重定向的模块路径、让应用保持在 NSGo 正式版本上的依赖，以及 SPDX 许可证。每周有工作流检查每个条目。团队也可以运行自己的[索引](../libraries.md#自定义索引)。

### 模块清单

`go.mod` 旁可选的 `nsgo-module.yaml` 告诉 `nsgo add` 和 `nsgo check` 应用需要知道什么：

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`：应用导入的包；`nsgo add` 会打印它们的导入语句。
- `targets`：库支持的目标；`nsgo check` 对其他目标给出警告。
- `notes`：`nsgo add` 显示的纯文本，比如许可证义务。
- `components`：应用可以[复制](../copying-components.md)的包。

### 可复制的组件

`nsgo check` 按 `nsgo add` 复制时的规则检查每个声明的组件：

- **文件**：根目录和 `locales/` 中的 Go 文件、文案、图片、字体、声音、许可证和 README。不允许汇编、C、WebAssembly 或嵌套模块。
- **限制**：最多 256 个文件，每个 1 MiB，总共 4 MiB，文本使用 UTF-8。
- **Go**：不用 cgo，不导入副本无法访问的 `internal` 包，除 `locales/` 中的 `go tool nsgo i18n` 外没有 `//go:generate`。
- **会被标记**（`nsgo add -y` 会拒绝）：不可见的控制字符、非 ASCII 标识符，以及导入 `unsafe`、`syscall`、`purego`、`os/exec` 或 `plugin`。
