---
title: 库
description: 用 nsgo add 和 nsgo remove 添加和移除 Go 库，使用自定义注册表，并分发库的原生代码。
group: 工具链
order: 22
---

## 添加库

用 `nsgo add` 添加库，也就是一个 Go 模块。它是先展示计划的 `go get`：

```sh
nsgo add -list                           # 列出 NSGo 内置索引中的库和组件
nsgo add -list icons flags               # 不区分大小写地按词在名称、简介和标签中筛选
nsgo add media                           # 从 NSGo 内置索引解析短名称
nsgo add github.com/acme/chart           # 最新的正式版本，go.mod 已有它时保持不变
nsgo add github.com/acme/chart@v1.3.0    # 这个版本，即使低于 go.mod 中的版本
nsgo add -dry-run github.com/acme/chart  # 只打印计划，什么也不写
```

短名称（首段不含 `.`）只从 NSGo 的内置索引（嵌入 `nsgo` 的 `cmd/nsgo/registry.yaml`，不请求网络也不缓存）解析。短名称按与模块路径相同的方式规划：条目指定了 `version` 时用该版本，否则用 `@upgrade`，并拒绝解析到未打标签提交的模块（提示改用带版本的模块路径）。未知名称会提示运行 `nsgo add -list`。`nsgo add -list [words...]` 打印每个匹配条目的名称、类型（`library` 或 `component`）、模块路径和简介，在模块内外均可运行。类型为 `component` 的条目会在列表中显示，但在组件复制支持落地前 `nsgo add` 会拒绝添加它们。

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

对每个模块，计划列出它的版本和发布日期，以及它的所有者：主机，在 github.com 这类代码托管站点上还有账号；`go.mod` 里还没有来自这个所有者的模块时会注明。适用时，接着列出撤回和弃用通知、没有发布标签的版本、对该模块的 `replace`、引入的每个模块和原生库经分类器识别出的许可证（若注册表声明的许可证与识别结果不一致也会注明）、每个目标的原生库及其许可证和下载主机、在某目标上无法构建的包（例如构建约束排除了全部文件），以及其根包的 import 行。目标检查覆盖应用展开后的 `build.targets`，没有 `nsgo.yaml` 时检查本机目标。若模块带有 [`nsgo-module.yaml`](authoring/shipping.md#模块清单)，计划会改用它声明的 `import` 包、列出应用 `build.targets` 中其 `targets` 缺少的目标、连同 `nsgo add <module>#<name>` 命令列出它的 `components`，并在计划最后按行标记打印作者的 `notes`。然后是 `go.mod` 中改变的行（包括 `go` 和 `toolchain` 行）、此后会运行另一个版本的 `go tool` 命令、从模块自己的主机获取的模块，以及 `go.sum` 收下却未经校验和数据库检查的模块。`go get` 会把还没有包导入的模块标为 `// indirect`，有包导入它之后，`go mod tidy` 会去掉这个标记。

在终端中，`add` 写入前会先询问，`-y` 则不经询问直接应用计划；不在终端中又没有 `-y` 时，它什么也不写，并以状态 1 退出。以 Ctrl+C 等方式中断时，`go.mod` 和 `go.sum` 保持原样，并以状态 130 退出。`go.mod` 已经依赖的模块保持原样，只打印其版本，除非输入了版本。

规划只运行 go 命令，作用于 `go.mod` 和 `go.sum` 的副本：

- 使用模块已在用的工具链并设置 `GOTOOLCHAIN=local`，因此不会下载或运行其他工具链；
- 只经由 `GOPROXY` 中第一个 `direct` 之前列出的模块代理获取，`direct` 改为 `off`，因此只有 `GOPRIVATE` 或 `GONOPROXY` 标记的模块从它们自己的主机获取，`GONOSUMDB` 和 `GOAUTH` 保持不变；
- `go get` 设置 `GOWORK=off`，因此在工作区中，它只为这个模块本身规划 `go.mod`，与 `GOWORK=off go get` 写出的一致，并在计划中注明；按目标列出依赖包时通过 `-overlay` 和 `-mod=readonly` 读取规划中的 `go.mod` 与 `go.sum`，因此同样可在工作区中运行并忽略 `vendor` 目录。

无论是否给出 `-y`，`add` 都会拒绝：

- 把 NSGo 的依赖移到伪版本或预发布版本，依赖 NSGo 某个提交的库就会这样做；要有意这样做，先运行 `go get github.com/nsgo-dev/nsgo@<版本>`；
- 需要比模块的工具链更新的 Go 的模块；先用 `go get go@<版本>` 提高模块的 Go 版本；
- 经由 `@latest` 这样的查询降低模块的版本；输入具体版本才会降低，计划称之为降级；
- 模块或原生库的许可证不满足应用的 `licenses` 策略（默认拒绝未识别或缺失的许可证文本，`licenses.copyleft: error` 下拒绝著佐权许可证），并给出应在 `nsgo.yaml` 中添加的 `licenses.allow` 条目或 `warn` 设置；`add` 不会修改策略。

只有在规划之后 `go.mod` 和 `go.sum` 都没有改变时，它才写入这两个文件，各自先写入临时文件再改名覆盖；出错或被中断时，两个文件都恢复原样。有 `vendor` 目录的模块，计划会把 `go mod vendor` 列为下一步。

`add` 是 NSGo 0.3.4 之后新增的。在固定为 0.3.4 或更早正式版本的模块中，已安装的 `nsgo` 不会为它运行[模块的 nsgo](extensions.md#模块的-nsgo)，而是打印引入 `add` 的 `go get github.com/nsgo-dev/nsgo@<版本>`；在那里，`go tool nsgo add` 运行的是固定的 nsgo，它不认识 `add`。

### 自定义注册表

团队可以在 `nsgo.yaml` 的 `registries:` 下为自己的库和分支命名，同时不会覆盖 NSGo 自己的短名：

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

每个键都是 `@` 加上 1 到 64 个小写字母、数字或连字符（不能以 `-` 开头或结尾，`@nsgo` 为保留名）。每个值都是不带用户凭据、查询参数和片段的 `https` URL（仅回环主机允许 `http`），或相对于 `nsgo.yaml` 的路径。未知字段和非法条目都会带行号报错，`nsgo` 也绝不会自行把未配置的注册表写入 `nsgo.yaml`。

```sh
nsgo add @acme/chart                 # 通过 @acme 解析 chart；不带前缀的短名不会查找自定义注册表
nsgo add @acme/chart@v1.3.0          # 指定版本
nsgo add -list                       # 列出 NSGo 内置索引及所有已配置注册表的条目（自定义条目带 @前缀）
nsgo add -list @acme charts          # 按注册表前缀和关键词（名称、描述、标签）筛选
```

注册表文件是单个不超过 4 MiB 的严格 YAML 文档，包含 `version: 1` 和 `items` 列表（`name`、`module`、可选 `component`、可选标签 `version`、单行 `description`、SPDX `license`、可选 `https` `homepage` 以及可选小写 `tags`），禁止锚点、别名、合并键、控制字符和 Unicode 格式字符。远程注册表最多跟随 10 次重定向（拒绝重定向到明文 HTTP 或非回环 HTTP），连接超时 30 秒、总超时 5 分钟，并带 ETag 原子缓存到 `<用户缓存目录>/nsgo/registries/<sha256>.yaml`。离线时 `nsgo add` 会复用缓存副本，并在计划第一行与注册表和 URL 一起显示缓存时长；没有缓存副本时，错误信息会指明 URL。私有注册表可使用仓库内的文件或内网服务器，私有 Go 模块继续沿用 `GOPRIVATE` 和 `GOAUTH`。

`nsgo add` 也可以复制模块在 `nsgo-module.yaml` 中声明的组件（`nsgo add [-diff] [-dir D] [-tests=false] name|@registry/name|module[@version]#component`），重写其导入路径、生成多语言目录、检查许可证并在 `nsgo-copy.yaml` 中记录来源。详见[复制组件](copying-components.md)。

## 移除库

当模块中不再有任何包导入某个库时，用 `nsgo remove` 移除它。它接受 NSGo 内置索引中的短名、`nsgo.yaml` 的 `registries` 中的 `@注册表/名称` 或 Go 模块路径，写入前会在 `go.mod` 和 `go.sum` 的副本上预览 `go mod tidy`：

```sh
nsgo remove media                           # 从 NSGo 内置索引解析短名
nsgo remove @acme/chart                     # 通过已配置的自定义注册表解析名称
nsgo remove github.com/acme/chart           # 展示 go mod tidy 将移除的内容，询问后再写入
nsgo remove -dry-run github.com/acme/chart  # 只打印计划，什么也不写
nsgo remove -y github.com/acme/chart        # 不经询问直接应用计划
```

```text
github.com/acme/chart
  module     remove github.com/acme/chart v1.3.0

example.com/hello
  go.mod     - require github.com/acme/chart v1.3.0
             - require example.com/units v1.0.0
             - require example.com/stray v0.1.0, also tidied
  go.sum     - 6 lines
Apply these changes? [y/N]
```

在运行 `go mod tidy` 之前，`remove` 用 `go mod why -m`（覆盖所有构建标签，包括 `_ios.go` 和测试文件）检查导入；只要模块中还有包直接导入该库，就拒绝并指出该包。解析为已复制组件的名字也会在规划前被拒绝。使用自定义注册表时，计划第一行会与 `add` 一样显示 `registry @<名称> (<来源>)`。

`remove` 在与 `add` 相同的环境（`GOTOOLCHAIN=local`、`GOWORK=off` 和仅经由代理的 `GOPROXY`）中运行 `go mod tidy`，绝不降低其他模块的版本；添加该库时被提高的版本会保留，最终结果与 `go mod tidy` 写出的一致。计划中会标明：

- 与所移除库及其连带移除的依赖无关的行标为 `also tidied`；
- 因其他依赖仍需要或 `go.mod` 声明了其 `tool` 而保留的库会说明原因；
- `go.mod` 中针对该库的 `replace` 会注明原样保留。

确认提示、`-dry-run`、`-y`、无终端运行、中断恢复、原子写入以及 `go mod vendor` 提示均与 `add` 相同。`remove` 同样是 NSGo 0.3.4 之后新增的。

## 来自 Go 包的库

桌面应用构建和目标测试对应用代码使用 `CGO_ENABLED=0`，NSGo 自身也遵循这一规则。应用包若含有 cgo 文件，构建会列出这些文件并停止，不会静默丢弃它们。原生库请使用 purego 和 `nsgo-natives.yaml`。

导入 `base/terminal` 的应用也会附带 libghostty-vt：Windows 和 Linux 包将库放在可执行文件旁，macOS 和 iOS 则将其签入应用的框架目录。[嵌入](embedding.md)介绍了 iOS 宿主使用的配套 XCFramework。

依赖可以在 `nsgo-natives.yaml` 中声明预编译的桌面共享库，从该文件的版本 2 起还可以声明 iOS 和 tvOS 的框架。NSGo 会校验其 SHA-256，在签名前将其复制进应用，并将其纳入安装程序；应用作者无需执行额外步骤。从版本 2 起，依赖还可以声明 Linux 软件包，`.deb` 和 Arch 软件包会在应用自身的 `linux.depends` 和 `linux.recommends` 之后依赖或推荐它们。[原生库](native-libraries.md)介绍了包作者使用的格式和加载路径。
