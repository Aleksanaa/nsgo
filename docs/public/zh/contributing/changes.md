---
title: 提交改动
description: 给 NSGo 提交拉取请求需要什么：每个后端、测试、文档和更新日志。
group: 参与项目
order: 112
---

## 开始之前

比修复更大的改动，请先开 issue 或讨论，事先就设计达成一致。待定问题在 [ARCHITECTURE.md](https://github.com/nsgo-dev/nsgo/blob/main/ARCHITECTURE.md#open-questions) 中决定。

## 每个后端

一个后端的改动通常也属于其他后端。请在每个目标上完成，或在[路线图](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md)中记录缺口。

## 检查

```sh
go tool nsgo check   # 检查所有包
go tool nsgo test    # 运行所有包的测试
```

为你的改动添加测试，并在涉及的平台上运行[在线体验应用](../contributing.md#在线体验应用)。用 `gofmt` 格式化；未格式化的文件会让 CI 失败。

## 拉取请求

1. 用 Conventional Commit 的格式写标题，比如 `fix(linux): keep the caret after a paste`；它会成为合并后的提交信息。
2. 填写模板：涉及的目标、改动前后的截图、运行过的检查。
3. 填写 `Local CI` 块：你推送的提交、它所基于的 `main` 提交、每条命令及其退出码（写作 `→ N`）、结果，以及本地运行覆盖不到的内容。

机器人会根据这个块给拉取请求打上 `local-ci-pass`、`local-ci-fail` 或 `local-ci-skipped` 标签。是否合并仍由必需的检查决定。

## 文档与更新日志

- 更新事实发生变化的文档：NSGo 的工作原理在 `docs/architecture/`，应用的用法在 `docs/public/`（[文档与网站](docs.md)）。
- 保持 `README.md` 和 `docs/readme/README.zh-CN.md` 内容一致。
- 用户能看到的改动写成一行，比如 `(#12 by @you)`，放在 `changelog.d/` 中单独的文件里，归到对应的标题下，比如 `### Fixed`（[格式](https://github.com/nsgo-dev/nsgo/blob/main/changelog.d/README.md)）。
- 需要应用修改代码的改动放在 `### Breaking` 下，并说明如何更新。
