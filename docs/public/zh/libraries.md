---
title: 库
description: 用 nsgo add 和 nsgo remove 添加和移除 Go 库。
group: 工具链
order: 57
---

## 添加库

`nsgo add` 就是先显示计划的 `go get`：

```sh
nsgo add -list                           # 列出 NSGo 内置索引中的库和组件
nsgo add -list icons flags               # 不区分大小写地按词在名称、简介和标签中筛选
nsgo add media                           # 从 NSGo 内置索引解析短名称
nsgo add github.com/acme/chart           # 最新的正式版本，go.mod 已有它时保持不变
nsgo add github.com/acme/chart@v1.3.0    # 这个版本，即使低于 go.mod 中的版本
nsgo add -dry-run github.com/acme/chart  # 只打印计划，什么也不写
```

计划会显示每个模块的版本、所有者和许可证、它的原生库，以及 `go.mod` 和 `go.sum` 将要写入的内容：

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- 写入前会询问；`-y` 直接应用。
- `media` 这样的短名称来自 NSGo 的内置索引。
- 它会拒绝许可证不符合应用 `licenses` 策略的库、需要更新 Go 版本的库，以及把 NSGo 移到正式版本之外的操作。
- 中断时不写入任何内容。

### 自定义索引

在 `nsgo.yaml` 中为团队的库命名：

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # 通过 @acme 解析 chart；不带前缀的短名不会查找自定义注册表
nsgo add @acme/chart@v1.3.0          # 指定版本
nsgo add -list                       # 列出 NSGo 内置索引及所有已配置注册表的条目（自定义条目带 @前缀）
nsgo add -list @acme charts          # 按注册表前缀和关键词（名称、描述、标签）筛选
```

索引是一个包含 `items` 的 YAML 文件，每项有 `name`、`module`、`description` 和 `license`。远程索引会缓存，供离线使用。

## 移除库

不再有代码导入某个库时，移除它：

```sh
nsgo remove media                           # 从 NSGo 内置索引解析短名
nsgo remove @acme/chart                     # 通过已配置的自定义注册表解析名称
nsgo remove github.com/acme/chart           # 展示 go mod tidy 将移除的内容，询问后再写入
nsgo remove -dry-run github.com/acme/chart  # 只打印计划，什么也不写
nsgo remove -y github.com/acme/chart        # 不经询问直接应用计划
```

它会预览 `go mod tidy` 的结果，只要还有包导入这个库就会拒绝。

## Go 包中的原生库

应用构建不使用 cgo。需要原生库的库通过 `nsgo-natives.yaml` 附带预编译文件，NSGo 会复制、签名并打包，应用作者无需任何额外步骤（[原生库](native-libraries.md)）。
