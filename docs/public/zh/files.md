---
title: 文件与存储
description: 选取和保存照片与文件，读取内置资源，存储设置和数据，通过云同步，并保存机密。
group: 平台功能
order: 67
---

## 照片与文件

`cx.PickImages` 显示系统照片选择器，返回 `core.PickedFile`，其中包含字节、名称、类型和像素尺寸。`cx.TakePhoto` 在平台有相机时打开相机；`cx.Env().CanTakePhoto` 说明是否有。在 macOS、Windows 和 Linux 上，它显示与扫码相同的相机预览，并带有“拍照”按钮。`cx.ScanCode` 打开相机预览，返回读到的第一个码，默认只读二维码，`ScanOptions.Kinds` 可以指定其他种类；用户关闭时返回 nil。`cx.Env().CanScanCode` 说明平台是否能扫码，支持带相机的 macOS、iOS、Android 和 Windows 设备、具备 Camera 门户和 GStreamer `pipewiresrc` 的 Linux 桌面，以及支持 `getUserMedia` 和 `BarcodeDetector` 的浏览器。macOS 在发起请求的可见窗口上展示附属面板，Windows 和 Linux 在窗口上展示模态预览，Web 在页面上展示浮层。macOS 和 iOS 需要在 `apple.info` 中设置 `NSCameraUsageDescription`，Android 需要在 `android.permissions` 中加入 `CAMERA`。Android、Windows 和 Linux 除 PDF417 外都能识别。码里的文本是不可信的输入。

在 tvOS 上，`PickImages` 返回空图片列表，`TakePhoto` 返回 `core.ErrNoCamera`；NSGo 尚未提供 Continuity Camera 选择器。

测试中，`nsgotest.App.PickImages`、`nsgotest.App.TakePhoto` 和 `nsgotest.App.ScanCode` 接收照片选择或拍摄记录 `nsgotest.ImagePick`，或扫码记录 `nsgotest.CodeScan`，并代替系统界面回答。它们可用于无头测试和支持这些钩子的 `nsgo test -target` 宿主。目标没有相机时，用 `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` 启动即可得到。

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` 选择任意类型的文件，`cx.PickDirectories` 把文件夹选成 `fs.FS`，`cx.SaveFile` 通过系统保存对话框保存文件或字节。两种选择器都可以设置 `Title`（标题）、`Button`（按钮文字）和 `Start`（起始文件夹），`PickFilesOptions.TypesName` 还能命名类型菜单，便于用应用自己的语言显示；这些只是提示，macOS、Windows 和 Linux 会遵循，iOS 只支持 `Start`，Android 和 Web 都会忽略。`cx.PickScreenColor` 在 `cx.Env().CanPickScreenColor()` 为真时从屏幕任意位置取色：macOS、Windows、提供桌面 Screenshot portal 的 Linux，以及支持 `EyeDropper` 的浏览器。

设置 `core.PickDirectoriesOptions.Persist` 可在支持持久化目录授权的平台上跨应用重启保留只读访问：返回的每个 `core.Directory` 会携带可序列化的不透明令牌 `Token`（Android 上为持久化 SAF 目录树权限，iOS 和 macOS 上为安全作用域书签，Windows 和 Linux 上为文件夹路径）。将该令牌保存（如存入 `cx.Storage()`），下次启动时用 `cx.OpenDirectory(token, done)` 重新打开目录——如果平台刷新了过期的书签，应保存返回的新 `dir.Token`——用户移除目录时调用 `cx.ReleaseDirectory(token, done)` 释放持久化授权与安全作用域。不支持持久化授权的平台（如 Web）会将 `Token` 留空，并对 `OpenDirectory` 和 `ReleaseDirectory` 返回 `core.CodeUnavailable`。

调用 `dir.MediaURI(name)` 可获取 `core.Directory` 中某个文件的只读 URI，供 `core.Video` 就地流式播放而无需复制到应用存储：Android 上返回 `content://` 文档 URI，macOS、iOS、Windows 和 Linux 上返回 `file://` URL；无法提供直接播放 URI 的目录（如 Web）返回 `core.ErrNoMediaURI`。对无路径目录（Android），应与 `Open`、`ReadDir` 一样在引擎 goroutine 之外调用 `MediaURI`。

在 macOS、Windows、Linux 和 iOS 上，将 `core.SaveOptions.Start` 设为现有文件夹的绝对路径，保存对话框就会从该文件夹打开。路径为空、不可用或在其他平台上时，由系统选择起始文件夹。

设置 `core.SaveOptions.Accept` 可以在写入前校验用户选定的目标。回调在引擎的 goroutine 上运行。返回错误时，所选目标保持原样。macOS、Windows 和 Linux 上进程内的 GTK 对话框会显示拒绝原因，并允许用户选择其他路径。如果用户在拒绝后取消，保存回调会收到 `saved == false`、被拒绝的路径和原始错误。在 Android 和 Linux 桌面门户中，拒绝时保存回调直接收到上述结果。Android 让用户选择文件夹，传给校验回调的是树 URI，其中 `name` 查询参数为应用请求的文件名。校验通过后才创建文件，成功时返回新文档的 URI。校验超过五秒未答复，平台会放弃写入。iOS 和 HarmonyOS 对要求校验的保存返回错误。Web 没有目标路径，沿用其常规保存流程。

在无头测试中，`App.PickFiles`、`App.PickDirectories` 和 `App.SaveFile` 分别接收 `nsgotest.FilePick`、`nsgotest.DirectoryPick` 和 `nsgotest.FileSave` 记录。`app.FilePicks`、`app.DirectoryPicks` 和 `app.Saves` 保存这些记录。持久化选择会自动保存在 `app.PersistedDirectories` 中，由 `app.OpenDirectory` 处理打开，由 `app.ReleaseDirectory` 清理并在 `app.ReleasedDirectories` 中记录已释放的令牌。

## 存储

`cx.Storage()` 是应用的字符串键值存储。首次使用时加载条目，之后从内存读取；在计算中读取也会订阅变化。`Storage.Err()` 会报告加载失败（例如沙盒 iframe 禁用了存储），此时该存储拒绝所有修改。超出应用配额（默认为 `core.StorageQuota`，即 5 MiB）时，`SetItem` 返回 `*core.StorageFullError`；如果浏览器拒绝写入，也会返回错误。设置失败时保留原值。

需要创建另一个 root 的宿主（例如在独立 goroutine 上运行插件）可以用 `cx.Store()` 获取底层 store，并将它传给 `core.RootOptions.Storage`，两个 root 会共享应用的条目和保存在设备上的数据。它是整个 store，而不是 `cx.ProvideStorage` 分给非应用自身代码的分区。

宿主可用 `core.NewStore(backend)` 接入自己的持久化，实现 `core.StorageBackend`：`Load() (map[string]string, error)` 只加载一次，`Write(core.StorageChange)` 按顺序接收变更。也可以实现 `core.StorageBackendWithErrors`，以 `WriteErr(core.StorageChange) error` 替代 `Write`，仅在变更持久化后报告成功。根据 `change.Op`（`core.StorageSet`、`core.StorageRemove`、`core.StorageClear`）处理 `change.Key` 和 `change.Value`；传入 `nil` 则只保存在内存中。

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
if err := store.SetItem("tab", "library"); err != nil {
	log.Printf("settings could not be saved: %v", err)
}
```

`store.Keys()` 列出键，`RemoveItem` 删除一个，`Clear` 清空存储。调用 `RemoveItem` 或 `Clear` 后立即检查 `store.Err()`，即可得知持久化是否失败。逐键清理时，若删除某个键失败则停止。`cx.DataDir()` 和 `cx.CacheDir()` 给出应用存放键值存储放不下的文件的目录；`cx.LogsDir()` 给出平台存放日志的目录；`Scope.ProvideStorage` 给子树一个独立分区。

Web 端默认使用 `localStorage`。需要存储较大的数据时，可配置 [`web.storage: indexeddb`](web.md#web-存储)。IndexedDB 写入仅在事务提交后返回成功，应在页面跳转前保存，不要依赖页面关闭时的回调。两种后端都不加密数据；在支持的目标平台上，请将令牌与密码存入[机密](#机密)。

配置 `app_clip` 和显式的 `apple.app_group` 后，iOS 轻 App 与完整应用共享这些数据目录和存储，缓存仍各自独立。启用应用组不会迁移已有沙盒数据。[轻 App 存储](building/integration.md#轻-appapp-clip)介绍配置与签名。

在 HarmonyOS 上，`os.ReadFile`、`os.WriteFile` 和 `os.Rename` 等 Go 文件操作可用于这些目录及系统的临时目录。相对路径从应用的文件目录开始解析。暂不支持建议性文件锁和符号链接。

### 用户的文件夹

`desktop.UserDir(cx, desktop.DownloadsDir)` 返回用户某个标准文件夹的路径：`DocumentsDir`、`DownloadsDir`、`DesktopDir`、`PicturesDir`、`MusicDir` 或 `VideosDir`。它每次都询问系统，所以用户移动过的文件夹也能跟上：macOS 上是主目录里的文件夹（视频是 `Movies`），Windows 上是已知文件夹（包括 OneDrive 重定向的），Linux 上是 XDG 用户目录。文件夹不一定已经存在。手机、Web 和 HarmonyOS 没有应用能按路径访问的这类文件夹，Linux 上 `user-dirs.dirs` 没有设置的文件夹也没有：`UserDir` 返回 `core.ErrUserDirUnavailable`，应用改用 `cx.PickDirectories` 或 `cx.SaveFile` 让用户选择。

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

测试从不拿到用户的文件夹：每个文件夹都是测试临时目录里的一个空目录，`nsgotest.UserDirs(map[core.StandardDir]string{…})` 可以指定它们，没列出的文件夹不可用。

### 崩溃报告

原生发布构建将 Go 崩溃堆栈保存在 `cx.LogsDir()/crashes` 下。Apple 平台记录未捕获的 Objective-C 异常，Android 记录未捕获的 Java 异常，Windows 记录到达顶层过滤器的 SEH 异常。下次启动时调用 `cx.CrashReports()` 列出待处理报告。报告含崩溃应用的版本、构建号和平台。调用 `Open()` 读取诊断文本并关闭读取器，处理完成后调用 `Acknowledge()` 删除报告。在 goroutine 中执行这些文件操作。

## 磁盘空间

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` 异步查询 `cx.DataDir()` 所在的卷，在引擎的 goroutine 上回调。`Total` 是系统报告的容量，`Available` 是应用可以用于用户请求操作的空间，`Opportunistic` 是可以用于缓存和预取的空间，单位都是字节。系统报告可按需回收的空间时，`Available` 也会计入它。平台只提供一个可用空间值时，两个字段取同一值。在 Web 上，`Total` 是浏览器估算的当前来源存储配额，`Available` 是剩余配额。服务不可用时返回 `core.ErrDiskSpaceUnavailable`。

Apple 构建需要在 `nsgo.yaml` 的 `apple.privacy.accessed_apis` 中声明 `NSPrivacyAccessedAPICategoryDiskSpace`。写入之前检查空间或在空间不足时清理文件，且用户可感知到这样的行为变化，使用 `E174.1`。向用户显示可用空间使用 `85F4.1`。应用必须遵守 Apple 对数据使用和共享的限制。未声明该类别的构建返回 `core.ErrNotDeclared`。[Apple 批准的用途](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

测试可以用 `nsgotest.DiskSpace(space, err)` 指定返回值。

## 机密

`cx.Secrets()` 是应用的安全存储，用来保存刷新令牌、API 密钥和密码：按账户 `Get`、`Set`、`Delete` 一个字符串，由平台保护。不存在的账户读出 `("", false, nil)`；平台没有安全存储时（例如 Web），每次调用都返回 `core.ErrSecretsUnavailable`，NSGo 不会退回明文存储。系统可能让调用等待，例如钥匙串向用户请求授权，所以请在引擎的 goroutine 之外调用，再用 `cx.Post` 把结果交回。

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| 平台 | 机密保存在 |
| --- | --- |
| macOS | 登录钥匙串中的通用密码：`kSecAttrService` 为服务，`kSecAttrAccount` 为账户 |
| iOS、tvOS、watchOS | 钥匙串中的通用密码，方式相同 |
| Windows | 凭据管理器中目标为 `service/account` 的普通凭据，最多 2560 字节 |
| Linux | Secret Service（GNOME Keyring、KWallet）中带 `service` 和 `account` 属性的条目；会话中没有运行 Secret Service 时不可用 |
| Android | 用 Android Keystore 中的 AES 密钥加密，保存在应用的私有文件中，不进入备份；读取时也会回退读取 `expo-secure-store` 加密保存在 `SecureStore` `SharedPreferences` 中的值 |
| 微信小程序 | 平台加密存储（`wx.setStorage` / `wx.getStorage` 的 `encrypt: true`，需基础库 2.21.3+）；旧版基础库不可用 |
| Web、其他小程序 | 不可用（`core.ErrSecretsUnavailable`）：浏览器没有受操作系统保护的客户端机密存储（Web 会话应保存在服务端下发的 `HttpOnly` Cookie 中），QQ、支付宝和抖音小程序也没有加密存储 |

服务默认是应用的 ID（`core.App().ID`）。从其他框架迁移来的应用，只要指定那个框架写入的条目，用户就不会被登出：`Service`，以及 Apple 平台上的 `AccessGroup` 和 `Accessible`。在 Android 上，将 `Service` 设为 `expo-secure-store` 使用的 `keychainService`（默认为 `"key_v1"`）即可读取它加密写入 `SharedPreferences` 的值；写入或删除会清理对应的迁移条目。在 iOS 上，`core.SecretAfterFirstUnlock` 让后台任务在手机锁定时也能读取条目，`ThisDeviceOnly` 类的可访问性让条目不进入备份。在 macOS 上，设置 `AccessGroup` 会把条目移到数据保护钥匙串，这需要由团队签名、且 `keychain-access-groups` 权利列出该组的构建；在 `nsgo.yaml` 的 `macos.entitlements` 中配置即可同时用于 Mac App Store 和 Developer ID 构建。

```go
s := cx.Secrets()
s.Service = "app:no-auth" // 早先版本使用的服务
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` 把应用的机密保存在内存中（`App.Secrets`），`nsgotest.Secrets` 让测试带着一些机密启动，所以测试不会碰到本机的钥匙串。
