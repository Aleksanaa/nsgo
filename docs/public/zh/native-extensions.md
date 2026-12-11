---
title: 原生扩展
description: 通过 NSGo 的版本化 C ABI 在桌面应用中进程内加载已编译的原生扩展。
group: 工具链
order: 61
---

macOS、Windows 和 Linux 上的 NSGo 桌面应用可以通过 `nativeext` 包在运行时将已编译的原生扩展加载到宿主进程中。它与 [NSGo TSX](extensions.md#插件)（签名沙箱扩展包）和 [`nsgo-natives.yaml`](native-libraries.md)（构建时打包的原生库）互补，适用于无需 WebAssembly 或子进程的桌面原生插件场景。

在 iOS、tvOS、watchOS、Android、Web、HarmonyOS 和小程序上，`nativeext` 可以正常编译，`nativeext.Supported` 为 `false`，所有加载接口均返回 `nativeext.ErrUnsupported`。

## 支持的目标与模块格式

| 目标 | 动态库格式 | 宿主加载机制（`CGO_ENABLED=0`） |
| --- | --- | --- |
| `macos_arm64`、`macos_x64` | `.dylib`（`dylib`） | `purego.Dlopen`（`RTLD_NOW \| RTLD_LOCAL`） |
| `windows_x64`、`windows_arm64` | `.dll`（`dll`） | `LoadLibraryExW`（`LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR \| LOAD_LIBRARY_SEARCH_DEFAULT_DIRS`） |
| `linux_x64`、`linux_arm64` | `.so`（`so`） | `purego.Dlopen`（`RTLD_NOW \| RTLD_LOCAL`） |

## 安全与权限模型

原生扩展在宿主进程内运行，拥有与**宿主应用相同的操作系统权限**：

- 能力声明（`log`、`engine_post`、`host_service`、`resources`）只是 NSGo 宿主回调表的 **API 访问门控**，**不是**操作系统沙箱，无法限制原生代码直接调用系统 API 或访问进程内存。加载不受信任的第三方插件时，请使用进程外隔离或沙箱化的 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)。
- 在打开任何原生二进制文件前，`nativeext` 默认要求提供匹配的 SHA-256 摘要和/或自定义 `Verifier` 校验钩子（除非开发调试时显式设置 `LoadOptions.AllowUnverified: true`）。加载来自不可信来源的清单时，可设置 `HostOptions.RequireVerifier: true` 强制执行签名校验。
- 默认情况下，`Host` 会先将二进制文件单次复制到宿主私有的 `0700` 暂存目录（`HostOptions.StagingDir` 或临时私有目录，拒绝符号链接）并设为 `0500` 只读，对暂存副本计算 SHA-256 并运行 `Verifier`（`VerificationInfo.Path`），再仅从不可变暂存路径加载动态库，消除校验与加载之间的文件系统 TOCTOU 竞争窗口。
- 信任根、签名验证、用户授权与应用级权限策略均由宿主应用负责。

## 扩展清单（`nsgo-extension.yaml`）

扩展清单使用 YAML 编写，加载任何原生代码前都会严格校验并拒绝未知字段：

```yaml
schema_version: 1
id: com.example.wordcount
name: Word Count
version: 0.1.0
abi:
  major: 1
  minor: 0
entry: nsgo_nativeext_entry_v1   # 可选，默认值
unload_policy: resident          # "resident"（默认）或 "allow_unload"
capabilities:
  required: [host_service]
  optional: [log]
targets:
  macos_arm64:
    path: lib/macos-arm64/libwordcount.dylib
    format: dylib
    sha256: "<64 位小写十六进制摘要>"
    signature: "<传给 Verifier 的可选签名元数据>"
  windows_x64:
    path: lib/windows-x64/wordcount.dll
    sha256: "<64 位小写十六进制摘要>"
  linux_x64:
    path: lib/linux-x64/libwordcount.so
    sha256: "<64 位小写十六进制摘要>"
```

## 加载扩展与暴露宿主扩展点

将 `nativeext.Host` 绑定到应用的 `*core.Scope`。绑定引擎的服务和扩展回调都在 NSGo 引擎 goroutine 上执行，Scope 释放时会自动停用并关闭所有已加载的扩展：

```go
host := nativeext.NewHost(cx, nativeext.HostOptions{
	Verifier: verifyExtensionSignature,
})

// 暴露命令扩展点，通过不透明句柄管理扩展回调生命周期。
_ = host.RegisterService("app.commands", "register", nativeext.ServiceOptions{},
	func(sctx *nativeext.ServiceContext, req nativeext.ServiceRequest) ([]byte, error) {
		_, cb, err := sctx.BindHandle(func() {
			// 在 Deactivate 或 Close 时自动调用，用于移除命令注册。
		})
		if err != nil {
			return nil, err
		}
		registerCommand(req.Payload, cb)
		return nil, nil
	},
)

ext, err := host.LoadManifest(ctx, manifestPath, nativeext.LoadOptions{
	AllowedCapabilities: nativeext.CapLog | nativeext.CapHostService,
})
if err != nil {
	return err
}
if err := ext.Initialize(nil); err != nil {
	return err
}
if err := ext.Activate(); err != nil {
	return err
}
```

渲染和视图生命周期始终由宿主掌控：扩展通过宿主服务注册声明式 UI 贡献数据和命令回调，由宿主应用使用常规 `core` 与 `ui` 组件渲染。完整可运行的宿主与 C 扩展例子见 [`examples/nativeext`](https://github.com/nsgo-dev/nsgo/tree/main/examples/nativeext)。

## 生命周期与常驻重启语义

扩展状态流转为 `Loaded → Initialized → Active ↔ Deactivated → Closed`：

- `Deactivate()` 会调用扩展的 `deactivate` 回调，以 `NSGO_NATIVEEXT_ERR_CANCELLED` 清空尚未执行的 `post_engine` 任务，并按 LIFO 顺序释放所有绑定句柄。
- `Close()` 会先停用（若处于激活态）、调用 `destroy`，并永久失效扩展的不透明 `host_handle`。
- 默认情况下，已关闭的模块会**常驻**进程内存直至应用退出（`ext.Status().Resident == true`、`ext.Status().RestartRequired == true`、`host.RestartRequired() == true`），因为对 C++、Rust、Objective-C 或 Go `-buildmode=c-shared` 运行时执行 `dlclose`/`FreeLibrary` 往往不安全。可通过 `host.ResidentMetrics()` 读取常驻库数量、待重启 ID 与已升级 ID 以展示重启提示（或调用 `cx.Restart()`）。
- 仅当 `HostOptions.AllowUnload`、`LoadOptions.AllowUnload`、清单 `unload_policy: allow_unload` 与扩展描述符的 `NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD` 全部显式允许时，才会真正卸载动态库。

## 编写原生扩展

引入 `nativeext/include/nsgo_nativeext.h`（也可通过 `nativeext.CHeader()` 获取）并导出 `nsgo_nativeext_entry_v1`：

- 扩展可用 C、C++、Rust（`#[repr(C)]`）、Zig、Swift（`@_cdecl`）或 Go（`-buildmode=c-shared`，需使用 `unload_policy: resident`）编写。
- 绝不跨 ABI 边界传递或持有 Go 指针与 `core.Scope`；所有交互均通过 `nsgo_nativeext_host_v1` 和不透明 `uint64_t` 句柄完成。
- 后台 OS 线程可安全调用 `host->log`、`host->post_engine`、`host->cancel_task`、`host->invoke_host` 与 `host->release_handle`。后台线程建议优先使用 `host->post_engine`、`NSGO_NATIVEEXT_INVOKE_ASYNC` 或 `ServiceOptions{ThreadSafe: true}`；跨线程同步 `invoke_host` 受 `HostOptions.SyncInvokeTimeout`（默认 `5s`）约束，发生等待环时返回 `NSGO_NATIVEEXT_ERR_TIMEOUT` 而非永久死锁。
- NSGo 刻意不采用标准库 `plugin` 包：它不支持 Windows，要求宿主开启 `CGO_ENABLED=1`，且强制插件与宿主使用完全一致的 Go 工具链和依赖图。
