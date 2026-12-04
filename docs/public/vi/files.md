---
title: Tệp và lưu trữ
description: Chọn và lưu ảnh, tệp, đọc tài nguyên đi kèm, lưu cài đặt và dữ liệu, đồng bộ qua đám mây và cất giữ bí mật.
group: Tính năng nền tảng
order: 67
---

## Ảnh và tệp

`cx.PickImages` hiển thị bộ chọn ảnh của hệ thống và trả lời bằng các `core.PickedFile`, mà ứng dụng đọc được byte, tên, kiểu và kích thước pixel của chúng. `cx.TakePhoto` hiển thị máy ảnh ở nơi nền tảng có; `cx.Env().CanTakePhoto` cho biết nền tảng có hay không. Trên macOS, Windows và Linux, nó hiển thị bản xem trước camera của trình quét cùng nút Take Photo. `cx.ScanCode` mở bản xem trước camera và trả lời bằng mã đầu tiên nó đọc được, là mã QR trừ khi `ScanOptions.Kinds` yêu cầu loại khác, hoặc nil khi người dùng đóng nó; `cx.Env().CanScanCode` cho biết nền tảng có trình quét hay không, trên các thiết bị macOS, iOS và Android có camera, máy Windows có camera, máy tính Linux có Camera portal và GStreamer `pipewiresrc`, và các trình duyệt có `getUserMedia` và `BarcodeDetector`. macOS trình bày một sheet khi cửa sổ yêu cầu đang hiển thị, Windows và Linux là một hộp modal phía trên cửa sổ, còn web là một lớp phủ trên trang. Đặt `NSCameraUsageDescription` trong `apple.info` cho macOS và iOS, và `CAMERA` trong `android.permissions` cho Android. Android, Windows và Linux đọc được mọi loại trừ PDF417. Hãy coi văn bản của mã là đầu vào không đáng tin cậy.

Trên tvOS, `PickImages` trả lời không có hình ảnh nào và `TakePhoto` trả về `core.ErrNoCamera`; NSGo không cung cấp bộ chọn Continuity Camera.

Trong kiểm thử, `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` và `nsgotest.App.ScanCode` nhận các bản ghi `nsgotest.ImagePick` cho việc chọn và chụp, các bản ghi `nsgotest.CodeScan` cho việc quét, và trả lời thay cho giao diện hệ thống. Các hook này hoạt động ở chế độ headless và trên các host `nsgo test -target` được hỗ trợ. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` cung cấp camera cho một target không có.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` chọn tệp thuộc bất kỳ kiểu nào, `cx.PickDirectories` chọn thư mục dưới dạng một `fs.FS`, và `cx.SaveFile` lưu một tệp hoặc các byte qua hộp thoại lưu của hệ thống. Cả hai bộ chọn đều nhận một `Title`, một nhãn `Button` và một thư mục `Start`, và `PickFilesOptions.TypesName` đặt tên cho menu kiểu, để ứng dụng có thể hiển thị chúng bằng ngôn ngữ của mình; đây là các gợi ý, mà macOS, Windows và Linux tuân theo, iOS chỉ tuân theo với `Start`, còn Android và web hoàn toàn không. `cx.PickScreenColor` chọn một màu ở bất kỳ đâu trên màn hình khi `cx.Env().CanPickScreenColor()` là true: macOS, Windows, Linux có desktop Screenshot portal và các trình duyệt có `EyeDropper`.

Đặt `core.SaveOptions.Start` thành một thư mục tuyệt đối đã tồn tại để mở hộp thoại lưu tại đó trên macOS, Windows, Linux và iOS. Với gợi ý rỗng hoặc không dùng được, hoặc trên các target khác, hệ thống sẽ chọn thư mục.

Đặt `core.SaveOptions.Accept` để kiểm tra đích đã chọn trước khi ghi. Nó chạy trên goroutine của engine. Trả về một lỗi sẽ để nguyên đích đó. Trên macOS, Windows và trong bộ chọn GTK chạy trong tiến trình trên Linux, hộp thoại hiển thị lý do và cho phép người dùng chọn đường dẫn khác. Hủy sau một lần từ chối sẽ báo `saved == false`, đường dẫn bị từ chối và lỗi. Trên Android và trong desktop portal của Linux, một lần từ chối sẽ hoàn tất việc lưu với kết quả đó. Android cho phép người dùng chọn một thư mục và cung cấp một tree URI với tên tệp được yêu cầu làm tham số truy vấn `name`. Nó tạo tài liệu sau khi được chấp thuận và báo URI của tài liệu mới khi thành công. Nền tảng sẽ bỏ việc ghi nếu bước kiểm tra không trả lời trong vòng năm giây. iOS và HarmonyOS báo lỗi cho các lần lưu cần kiểm tra. Web không có đường dẫn đích và dùng luồng lưu thông thường của nó.

Trong kiểm thử headless, `App.PickFiles`, `App.PickDirectories` và `App.SaveFile` nhận các bản ghi `nsgotest.FilePick`, `nsgotest.DirectoryPick` và `nsgotest.FileSave`. Các bản ghi tương tự có trong `app.FilePicks`, `app.DirectoryPicks` và `app.Saves`.

### Tài nguyên đóng gói

Đặt tệp dưới thư mục `resources/` của ứng dụng và dùng `cx.ReadAsset("asset:maps/level.bin", done)` để đọc chúng từ Go. Hàm gọi lại nhận `([]byte, error)` trên goroutine của engine sau khi đọc xong và bị bỏ qua nếu chủ sở hữu của nó biến mất hoặc chạy lại. Dùng `errors.Is(err, core.ErrAssetNotFound)` để nhận biết tệp bị thiếu. Việc đọc tải toàn bộ tệp vào bộ nhớ.

## Lưu trữ

`cx.Storage()` là bộ lưu trữ khóa-giá trị của ứng dụng, được giữ trên thiết bị và dùng chung bởi mọi đồ thị của ứng dụng. Việc đọc là đồng bộ, và đọc bên trong một phép tính sẽ đăng ký phép tính đó theo dõi thay đổi; `SetItem` trả về một `core.StorageFullError` khi vượt hạn mức (`core.StorageQuota`, mặc định 5 MiB). Đây là một tệp thông thường mà bất kỳ chương trình nào của người dùng cũng đọc được, vì vậy hãy giữ token và mật khẩu trong [bí mật](#bí-mật) thay vào đó.

`cx.Store()` trả về kho lưu trữ bên dưới, dành cho một host tạo một root khác bằng `core.RootOptions.Storage`, chẳng hạn host chạy một plugin trên goroutine riêng: khi đó cả hai root dùng chung các mục của ứng dụng và những gì được giữ trên thiết bị. Đó là toàn bộ kho, không phải phân vùng mà `cx.ProvideStorage` cấp cho mã không do ứng dụng viết.

Một host tự cung cấp cơ chế lưu trữ bền vững sẽ gọi `core.NewStore(backend)` với một `core.StorageBackend`: `Load() (map[string]string, error)` tải một lần, và `Write(core.StorageChange)` nhận các thay đổi theo thứ tự. Rẽ nhánh theo `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) và dùng `change.Key` cùng `change.Value`. Truyền `nil` cho bộ lưu trữ chỉ giữ trong bộ nhớ.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` liệt kê các khóa, `RemoveItem` xóa một khóa và `Clear` làm trống bộ lưu trữ. `cx.DataDir()` và `cx.CacheDir()` cho các thư mục của ứng dụng dành cho những tệp mà bộ lưu trữ khóa-giá trị quá nhỏ để chứa; `cx.LogsDir()` cho thư mục của nền tảng dành cho tệp nhật ký, và một `Scope.ProvideStorage` cấp cho một cây con một phân vùng riêng.

Một iOS App Clip và ứng dụng đầy đủ của nó dùng chung các vị trí dữ liệu và lưu trữ này khi `app_clip` và `apple.app_group` tường minh được cấu hình; bộ nhớ đệm của chúng vẫn tách biệt. Bật nhóm không di chuyển dữ liệu sandbox hiện có. [Lưu trữ App Clip](building/integration.md#app-clip) trình bày cấu hình và ký.

Trên HarmonyOS, các thao tác tệp của Go như `os.ReadFile`, `os.WriteFile` và `os.Rename` hoạt động trong các thư mục này và `os.TempDir()`. Đường dẫn tương đối bắt đầu từ thư mục files. Khóa tệp tư vấn (advisory lock) và liên kết tượng trưng không khả dụng.

### Các thư mục của người dùng

`desktop.UserDir(cx, desktop.DownloadsDir)` trả về đường dẫn của một trong các thư mục của người dùng: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` hoặc `VideosDir`. Hàm này hỏi hệ thống mỗi lần gọi, nên thư mục mà người dùng đã di chuyển vẫn được theo dõi: các thư mục trong thư mục chính (home) trên macOS (`Movies` cho video), các known folder trên Windows, kể cả của OneDrive, và các thư mục người dùng XDG trên Linux. Thư mục có thể chưa tồn tại. Điện thoại, web và HarmonyOS không có những thư mục như vậy mà ứng dụng truy cập được qua đường dẫn, Linux cũng vậy đối với thư mục mà `user-dirs.dirs` bỏ qua: `UserDir` trả về `core.ErrUserDirUnavailable`, và khi đó ứng dụng hỏi người dùng bằng `cx.PickDirectories` hoặc `cx.SaveFile`.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Bài kiểm thử không bao giờ nhận các thư mục thật của người dùng: mỗi thư mục là một thư mục trống bên trong thư mục tạm của bài kiểm thử, và `nsgotest.UserDirs(map[core.StandardDir]string{…})` cố định chúng, thư mục nào bị bỏ qua thì không khả dụng.

### Báo cáo sự cố

Các bản dựng phát hành gốc giữ vết sự cố của Go trong `cx.LogsDir()/crashes`. Apple ghi lại các ngoại lệ Objective-C không được bắt, Android ghi lại các ngoại lệ Java không được bắt, và Windows ghi lại các ngoại lệ SEH đi tới bộ lọc cấp cao nhất của nó. Liệt kê các báo cáo đang chờ ở lần khởi chạy tiếp theo bằng `cx.CrashReports()`. Mỗi báo cáo xác định phiên bản, bản dựng và nền tảng đã tạo ra nó. Gọi `Open()` để đọc văn bản chẩn đoán, đóng reader, rồi gọi `Acknowledge()` để xóa báo cáo khi ứng dụng đã xử lý xong. Hãy chạy các thao tác tệp này trên một goroutine.

## Dung lượng đĩa

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` truy vấn bất đồng bộ ổ đĩa chứa `cx.DataDir()` và gọi lại trên goroutine của engine. `Total` là dung lượng do hệ thống báo cáo, `Available` là phần ứng dụng có thể dùng cho một thao tác do người dùng yêu cầu, và `Opportunistic` là phần nó có thể dùng cho bộ nhớ đệm và tải trước. Cả ba đều tính bằng byte. `Available` bao gồm dung lượng mà hệ thống thu hồi theo nhu cầu ở nơi nó báo cáo con số đó. Các nền tảng chỉ có một con số dung lượng trống sẽ trả về nó ở cả hai trường. Trên web, `Total` là hạn mức lưu trữ ước tính của trình duyệt cho origin và `Available` là phần chưa dùng. Khi dịch vụ không khả dụng, nó trả về `core.ErrDiskSpaceUnavailable`.

Các bản dựng Apple yêu cầu `apple.privacy.accessed_apis` trong `nsgo.yaml` khai báo `NSPrivacyAccessedAPICategoryDiskSpace`. Khai báo `E174.1` để kiểm tra dung lượng trước khi ghi hoặc để giải phóng tệp khi dung lượng thấp, với một thay đổi mà người dùng có thể quan sát. Khai báo `85F4.1` để hiển thị dung lượng khả dụng cho người dùng. Ứng dụng phải tuân theo các hạn chế của Apple về việc dùng và chia sẻ các số đo này. Một bản dựng không có danh mục này trả về `core.ErrNotDeclared`. [Các lý do được Apple chấp thuận](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Đặt câu trả lời cho một bài kiểm thử bằng `nsgotest.DiskSpace(space, err)`.

## Lưu trữ đám mây

Gói `cloud` đồng bộ các mục khóa-giá trị nhỏ (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) và các tệp lớn hơn hoặc ảnh chụp bản lưu (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`) giữa các thiết bị: iCloud Key-Value Store và các container tài liệu ubiquity trên macOS và iOS, và Google Play Games Saved Games trên Android.

Mọi thao tác đều gửi hàm gọi lại trên goroutine của engine và bỏ qua nó nếu `cx` đã bị hủy. `cx.Env().CanUseCloudStorage()` báo cáo lưu trữ đám mây có khả dụng hay không; khi người dùng đã đăng xuất, thiếu entitlement, hoặc nền tảng không có backend đám mây gốc (Windows, Linux và web), mọi lời gọi đều trả về `cloud.ErrUnavailable` và không bao giờ âm thầm bỏ qua việc ghi.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges` và `cloud.OnConflict` gửi các thay đổi từ bên ngoài trên nhiều thiết bị và các xung đột phiên bản trên goroutine của engine, và tự động dọn dẹp khi `cx` bị hủy. Đọc một tệp bị xung đột trả về một `*cloud.ConflictError` (khớp với `errors.Is(err, cloud.ErrConflict)`).

Để bật entitlement iCloud của Apple trong `nsgo build`, thêm một mục `cloud:` (hoặc `icloud:`) vào `nsgo.yaml`:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

Hồ sơ ký phải cấp các khả năng iCloud mà bạn yêu cầu. Trên macOS, chỉ các bản dựng Mac App Store (`sign.macos_profile`) mới mang iCloud, vì macOS chỉ cấp nó kèm một provisioning profile; một bản dựng Developer ID sẽ bỏ nó ra kèm một cảnh báo. Trên Android, lưu trữ đám mây cần Play Games Services v2 SDK trong ứng dụng và một người chơi đã đăng nhập.

Trên các cửa hàng máy tính như Steam, Steam Auto-Cloud đồng bộ trực tiếp `cx.DataDir()` mà không cần thêm dòng mã nào — cứ tiếp tục ghi các tệp lưu cục bộ ở đó và để Steam đồng bộ thư mục.

Trong kiểm thử, `nsgotest` cấp cho mỗi ứng dụng một kho đám mây trong bộ nhớ được cô lập: bật tắt khả dụng bằng `nsgotest.CloudAvailable` hoặc `app.SetCloudAvailable`, mô phỏng các cập nhật từ bên ngoài trên nhiều thiết bị bằng `app.SimulateCloudChange`, và kiểm thử việc giải quyết xung đột bằng `app.SimulateCloudConflict`.

## Bí mật

`cx.Secrets()` là kho bảo mật của ứng dụng, dành cho refresh token, khóa API và mật khẩu: `Get`, `Set` và `Delete` một chuỗi theo tài khoản, được nền tảng bảo vệ. Một tài khoản không tồn tại được đọc là `("", false, nil)`, và ở nơi nền tảng không có kho bảo mật, như trên web, mọi lời gọi đều trả về `core.ErrSecretsUnavailable`; NSGo không bao giờ lùi về bộ lưu trữ thông thường. Hệ thống có thể khiến một lời gọi phải chờ, như khi keychain hỏi người dùng, vì vậy hãy gọi chúng ngoài goroutine của engine và trả kết quả về bằng `cx.Post`.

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

| Nền tảng | Nơi giữ bí mật |
| --- | --- |
| macOS | Một generic password của login keychain: `kSecAttrService` là service, `kSecAttrAccount` là account |
| iOS, tvOS, watchOS | Một generic password của keychain, theo cùng cách |
| Windows | Một generic credential của Credential Manager có target là `service/account`, tối đa 2560 byte |
| Linux | Một mục của Secret Service (GNOME Keyring, KWallet) với các thuộc tính `service` và `account`; không khả dụng ở nơi phiên làm việc không chạy dịch vụ nào |
| Android | Được mã hóa bằng một khóa AES của Android Keystore, trong các tệp riêng của ứng dụng, nằm ngoài bản sao lưu; việc đọc cũng lùi về các giá trị mà `expo-secure-store` đã mã hóa vào `SharedPreferences` `SecureStore` của nó |
| Mini program WeChat | Bộ lưu trữ được nền tảng mã hóa (`wx.setStorage` / `wx.getStorage` với `encrypt: true`, base library 2.21.3+); không khả dụng trên các base library cũ hơn |
| Web, các mini program khác | Không khả dụng (`core.ErrSecretsUnavailable`): trình duyệt không có kho bí mật phía client được hệ điều hành bảo vệ (hãy giữ phiên web trong cookie `HttpOnly` do máy chủ đặt), và các mini program QQ, Alipay và Douyin thiếu bộ lưu trữ mã hóa |

Theo mặc định, service là ID của ứng dụng (`core.App().ID`). Một ứng dụng chuyển từ framework khác sang sẽ giữ người dùng ở trạng thái đăng nhập bằng cách đặt tên cho các mục mà framework đó đã ghi: `Service`, và trên các nền tảng Apple là `AccessGroup` và `Accessible`. Trên Android, đặt `Service` thành `keychainService` của `expo-secure-store` (mặc định là `"key_v1"`) để đọc các giá trị mà nó đã mã hóa vào `SharedPreferences`; việc ghi hoặc xóa sẽ xóa mục đã di chuyển. Trên iOS, `core.SecretAfterFirstUnlock` cho phép công việc nền đọc một mục khi điện thoại đang khóa, và một mức truy cập `ThisDeviceOnly` giữ nó ngoài bản sao lưu. Trên macOS, một `AccessGroup` chuyển các mục sang data protection keychain, vốn cần một bản dựng được ký bởi một team có entitlement `keychain-access-groups` liệt kê nhóm đó, được cấu hình trong `macos.entitlements` của `nsgo.yaml` cho cả bản dựng Mac App Store lẫn Developer ID.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` giữ bí mật của ứng dụng trong bộ nhớ, trong `App.Secrets`, và `nsgotest.Secrets` khởi đầu một bài kiểm thử với một số bí mật, nhờ đó bài kiểm thử không bao giờ chạm vào keychain của máy.
