---
title: 扩展命令与插件
description: 给 nsgo 添加命令，用插件参与构建，以及运行模块固定的 nsgo。
group: 工具链
order: 60
---

## 扩展命令

`X` 不是内置命令时，`nsgo X` 运行扩展命令，就像 git 和 cargo 那样：

1. 模块 `go.mod` 中名为 `X` 或 `nsgo-X` 的工具，使用模块要求的版本。
2. 否则，`PATH` 上的 `nsgo-X` 程序。

库以一个以命令命名的 Go main 包提供扩展。应用用 `go get -tool example.com/maps/cmd/maps@latest` 添加后，运行 `nsgo maps`。`nsgo help` 列出找到的扩展。

## 插件

插件参与 `nsgo build`、`dev`、`check` 和 `test`：它可以向构建添加文件、重新加载自己的文件，并添加检查和测试。[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) 就是一个插件。把它加入模块，并在 `nsgo.yaml` 中启用：

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` 为单次运行设置参数。用 `toolplugin` 包编写插件，它的 `Handle` 应答 `nsgo` 的 JSON 请求。

## 模块的 nsgo

`go.mod` 固定了项目的 NSGo。在项目里，已安装的其他版本 `nsgo` 会运行固定的版本，所以大家构建的结果一致。`nsgo version` 说明运行的是哪一个。`NSGO_NO_DELEGATE=1` 改为运行已安装的版本。
