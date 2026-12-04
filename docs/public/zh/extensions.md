---
title: 扩展命令与插件
description: 为 nsgo 添加命令，用插件加入它的构建，并运行模块固定的 nsgo 版本。
group: 工具链
order: 24
---

## 扩展命令

`nsgo` 自身不认识的命令会交给扩展执行，与 git 和 cargo 的做法相同，这样基于 NSGo 的库可以把自己的命令加到 `nsgo` 上：

1. 在模块中，从工作目录向上找到的 `go.mod` 声明了命令名为 `X` 或 `nsgo-X` 的工具时，`nsgo X args…` 运行 `go tool X args…`。命令名是工具包路径的最后一段，`/v2` 这样的主版本后缀之前的那一段。扩展的版本因此就是模块所依赖的版本。
2. 否则运行 `PATH` 上名为 `nsgo-X` 的程序，在模块之外同样可用，例如项目还不存在的时候。
3. 否则 `nsgo` 打印用法并以状态 2 退出，与任何未知命令相同。

内置命令总是优先，名字不是由字母、数字、`-` 和 `_` 组成的命令什么也不运行。扩展得到原样的参数、`nsgo` 的标准输入、输出和错误，以及加上 `NSGO_EXTENSION=1` 和 `NSGO_VERSION`（`nsgo` 模块的版本，从源码检出构建时为空）的环境变量；`nsgo` 以扩展的退出状态退出。`nsgo help` 打印的用法会列出找到的扩展及各自的来源。

库以一个 Go main 包提供扩展，包所在目录名就是命令名，例如 `nsgo maps` 对应 `example.com/maps/cmd/maps`。应用用 `go get -tool example.com/maps/cmd/maps@latest` 把它加入自己的模块；`go install example.com/maps/cmd/nsgo-maps@latest` 则在 `PATH` 上放一个 `nsgo-maps` 供模块之外使用，它可以运行与工具相同的代码。

## 插件

插件是加入 `nsgo build`、`nsgo dev`、`nsgo check` 和 `nsgo test` 的 Go 工具；扩展只能添加命令，插件则能往应用的 Go 构建和网站里加文件、在 `nsgo dev` 中重载自己的文件、检查自己负责的内容并添加测试。[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 的插件就是一个。应用把它加入自己的模块，由模块像钉住 `nsgo` 一样钉住它的版本，并在 `nsgo.yaml` 中按包路径启用它，值是它读取的设置：

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

插件的名字是它的命令名去掉开头的 `nsgo-`，例如 `tsx`，`nsgo` 的输出用它称呼插件。`nsgo build` 和 `nsgo dev` 的 `-plugin name.setting=value` 为一次运行设置插件的某项设置，例如 `-plugin tsx.limits=default`；插件的工具也作为扩展 `nsgo <name>` 运行。

`nsgo` 在每个环节运行插件时，用 `NSGO_PLUGIN` 指明环节，从标准输入传入 JSON 请求，从标准输出读取 JSON 响应，协议由 `github.com/nsgo-dev/nsgo/toolplugin` 包定义；插件的 `main` 用 `toolplugin.Handle` 应答，其余时候运行插件自己的命令。插件以非零状态退出表示这一步失败，`nsgo` 会显示它写到标准错误的内容。

## 模块的 nsgo

安装在 `PATH` 上的 `nsgo` 不会用与项目所固定版本不同的版本构建项目。在 `go.mod` 以另一个版本声明工具 `github.com/nsgo-dev/nsgo/cmd/nsgo` 的模块中，`nsgo` 先以相同参数运行模块的 `nsgo`，即 `go tool nsgo`，由它解析内置命令和扩展，并以它的退出状态退出。它的环境中的 `NSGO_DELEGATED=1` 防止它再这样做一次，`NSGO_NO_DELEGATE=1` 则改为运行被调用的那个 `nsgo`。在模块之外、在没有这个工具的模块中、在 NSGo 自己的模块中以及版本相同时，一切照旧。比固定版本更新的内置命令不会交出去，例如在固定 0.3.4 的模块中运行 `add`：`nsgo` 以状态 1 退出，并给出引入它的 `go get`（[添加库](libraries.md#添加库)）。`nsgo version` 会说明运行的是哪一个，例如 `nsgo v0.4.0 (the module's; called as v0.3.1)`。
