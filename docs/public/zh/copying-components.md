---
title: 复制组件
description: 用 nsgo add 把 chat、file-picker 等组件复制到应用中，并保持更新。
group: 组件
order: 53
---

当你需要修改组件而不只是配置它时，把它复制到应用里。复制后它就是你自己的 Go 代码。

## 复制组件

```sh
nsgo add -list chat                              # 在 NSGo 内置索引中查找 chat
nsgo add chat                                    # 将 ui/chat 复制到 components/chat
nsgo add file-picker                             # 将 ui/filepicker 复制到 components/filepicker
nsgo add -dir internal/components/chat chat      # 将 chat 复制到模块内的其他路径
nsgo add -tests=false file-picker                # 跳过 _test.go 与 testdata/
nsgo add -dry-run -diff chat                     # 预览计划及每个文件的完整内容
```

NSGo 可复制的组件有 `chat`、`code-editor`、`commit-graph`、`diff-view`、`file-picker`、`flow-diagram`、`rich-editor` 和 `terminal`。任何模块都可以在 `nsgo-module.yaml` 中声明自己的组件，用 `nsgo add <module>#<component>` 复制。

副本放在 `nsgo.yaml` 旁的 `components/<package>`。在 `nsgo.yaml` 中修改目录：

```yaml
components:
  dir: ui/components
```

`nsgo add` 写入前会先显示计划。它会校验下载内容、拒绝有风险的代码、把导入改写为副本的路径、生成翻译，并把需要的依赖加入 `go.mod`。

## 查看你的改动

```sh
nsgo diff                              # 列出每个副本、版本以及是否被修改
nsgo diff chat                         # 输出本地修改相对记录版本的统一 diff
nsgo diff components/chat              # 按目录路径指定副本
nsgo diff chat@v0.5.0                  # 输出从记录版本到 v0.5.0 的统一 diff
nsgo diff chat@upgrade                 # 输出从记录版本到最新正式版的统一 diff
nsgo diff -stat chat                   # 按文件输出增删行数（也用于 Apache-2.0 第 4(b) 条标明修改文件）
nsgo diff -exit-code chat              # 存在差异时以状态码 1 退出
```

每个副本都有一个 `nsgo-copy.yaml`，记录来源，`nsgo diff` 用它比较。

## 更新副本

```sh
nsgo add chat@v0.5.0                  # 按 nsgo-copy.yaml 中的组件名更新
nsgo add chat@upgrade                 # 更新到最新正式版
nsgo add chat@v0.4.0                  # 降级到更早版本（计划中标为 downgrade）
nsgo add components/chat@v0.5.0       # 当模块内存在同名副本时按目录指定
nsgo add -dry-run chat@v0.5.0         # 预览逐文件变更计划而不写入磁盘
```

`nsgo add` 会保留你的修改：只有作者改动的文件会更新，只有你改动的文件保持不变。双方都改了同一个文件时，它会停下而不写入任何内容；这时手动迁移你的修改：

1. `nsgo diff chat > chat.patch` 保存你的修改。
2. 撤销你对冲突文件的修改。
3. `nsgo add chat@v0.5.0` 获取新版本。
4. 重新应用 `chat.patch`，然后运行 `nsgo diff chat` 和 `nsgo check`。

## 升级 NSGo 时

NSGo 修改 API 后，副本可能无法编译。升级会破坏副本时，`nsgo add` 会事先警告。副本版本与 `go.mod` 要求的版本不同时，`nsgo check` 会警告；副本编译失败时，它会指出是哪个副本，并给出更新命令。

## 许可证

许可证文件随副本一起复制，`nsgo build` 会在 `THIRD_PARTY_NOTICES.txt` 中列出副本。对于 `chat` 等 Apache-2.0 组件，请标注你修改过的文件；`nsgo diff -stat` 会列出它们。
