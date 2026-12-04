---
title: 檔案與儲存
description: 選取與儲存照片和檔案，讀取內建資源，儲存設定與資料，透過雲端同步，並保存機密。
group: 平台功能
order: 67
---

## 照片與檔案

`cx.PickImages` 會顯示系統的照片選擇器，並以 `core.PickedFile` 回應，應用程式可讀取其位元組、名稱、類型與像素尺寸。`cx.TakePhoto` 會在平台具備相機時顯示相機；`cx.Env().CanTakePhoto` 會說明是否具備。在 macOS、Windows 與 Linux 上，它會顯示掃描器的相機預覽與「拍照」按鈕。`cx.ScanCode` 會開啟相機預覽，並以它讀到的第一個條碼回應——除非 `ScanOptions.Kinds` 要求其他類型，否則為 QR 碼——或在使用者關閉時回應 nil；`cx.Env().CanScanCode` 會說明平台是否有掃描器，支援具備相機的 macOS、iOS 與 Android 裝置、具備相機的 Windows 電腦、具備 Camera portal 與 GStreamer `pipewiresrc` 的 Linux 桌面，以及具備 `getUserMedia` 與 `BarcodeDetector` 的瀏覽器。當發出請求的視窗可見時，macOS 會呈現工作表，Windows 與 Linux 會在視窗上方呈現強制回應視窗，而網頁則在頁面上方呈現覆蓋層。在 macOS 與 iOS 上請將 `NSCameraUsageDescription` 放入 `apple.info`，在 Android 上則將 `CAMERA` 放入 `android.permissions`。Android、Windows 與 Linux 可讀取 PDF417 以外的所有類型。請將條碼的文字視為不可信任的輸入。

在 tvOS 上，`PickImages` 會以沒有圖片的結果回應，而 `TakePhoto` 會回傳 `core.ErrNoCamera`；NSGo 不提供接續互通相機（Continuity Camera）選擇器。

在測試中，`nsgotest.App.PickImages`、`nsgotest.App.TakePhoto` 與 `nsgotest.App.ScanCode` 會接收挑選與拍攝的 `nsgotest.ImagePick` 紀錄，以及掃描的 `nsgotest.CodeScan` 紀錄，並代替系統 UI 回應。這些掛鉤可在無頭模式下運作，也可在支援的 `nsgo test -target` 主機上運作。`nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` 可讓沒有相機的目標擁有相機。

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` 可挑選任何類型的檔案，`cx.PickDirectories` 可將資料夾挑選為 `fs.FS`，而 `cx.SaveFile` 會透過系統的儲存對話框儲存檔案或位元組。這兩個選擇器都接受 `Title`、`Button` 標籤與 `Start` 資料夾，而 `PickFilesOptions.TypesName` 用於命名類型選單，讓應用程式能以自己的語言顯示它們；這些只是提示，macOS、Windows 與 Linux 會遵循，iOS 只遵循 `Start`，Android 與網頁則完全不遵循。`cx.PickScreenColor` 可在 `cx.Env().CanPickScreenColor()` 為 true 的地方挑選螢幕上任意位置的顏色：macOS、Windows、具備桌面 Screenshot portal 的 Linux，以及具備 `EyeDropper` 的瀏覽器。

將 `core.SaveOptions.Start` 設為一個已存在的絕對路徑資料夾，即可在 macOS、Windows、Linux 與 iOS 上讓儲存對話框從該處開啟。若提示為空或無法使用，或是在其他目標上，則由系統選擇資料夾。

設定 `core.SaveOptions.Accept` 可在寫入前驗證所選的目的地。它會在引擎的 goroutine 上執行。回傳錯誤會讓目的地維持不變。在 macOS、Windows 以及 Linux 的同行程 GTK 選擇器中，對話框會顯示原因並讓使用者選擇其他路徑。在拒絕後取消會回報 `saved == false`、被拒絕的路徑與該錯誤。在 Android 與 Linux 桌面 portal 中，拒絕會以該結果完成儲存。Android 讓使用者選擇資料夾，並提供一個 tree URI，以請求的檔名作為其 `name` 查詢參數。它會在核准後建立文件，並在成功時回報新文件的 URI。若檢查未在五秒內回應，平台會放棄寫入。iOS 與 HarmonyOS 對需要檢查的儲存會回報錯誤。網頁沒有目的地路徑，會使用其一般的儲存流程。

在無頭測試中，`App.PickFiles`、`App.PickDirectories` 與 `App.SaveFile` 會接收 `nsgotest.FilePick`、`nsgotest.DirectoryPick` 與 `nsgotest.FileSave` 紀錄。相同的紀錄也存放在 `app.FilePicks`、`app.DirectoryPicks` 與 `app.Saves` 中。

### 內建資源

將檔案放在應用程式的 `resources/` 目錄下，並使用 `cx.ReadAsset("asset:maps/level.bin", done)` 從 Go 讀取。回呼函式會在讀取完成後於引擎的 goroutine 上收到 `([]byte, error)`，若其擁有者已消失或再次執行，則會被捨棄。使用 `errors.Is(err, core.ErrAssetNotFound)` 來辨識不存在的檔案。讀取會將整個檔案載入記憶體。

## 儲存空間

`cx.Storage()` 是應用程式的鍵值儲存空間，保存在裝置上，並由應用程式的所有圖共用。讀取為同步操作，在計算中讀取會使該計算訂閱其變更；超過配額（`core.StorageQuota`，預設 5 MiB）時，`SetItem` 會回傳 `core.StorageFullError`。它是一個使用者的任何程式都能讀取的一般檔案，因此請將權杖與密碼改存在[機密資料](#機密資料)中。

`cx.Store()` 會回傳底層的存放區，供以 `core.RootOptions.Storage` 建立另一個根的主機使用，例如在自己的 goroutine 上執行外掛程式的主機：兩個根此時會共用應用程式的項目以及保存在裝置上的內容。它是整個存放區，而不是 `cx.ProvideStorage` 提供給非應用程式自行撰寫之程式碼的分割區。

自行提供持久化機制的主機會以 `core.StorageBackend` 呼叫 `core.NewStore(backend)`：`Load() (map[string]string, error)` 會載入一次，而 `Write(core.StorageChange)` 會依序接收變更。請依 `change.Op`（`core.StorageSet`、`core.StorageRemove`、`core.StorageClear`）分支處理，並使用 `change.Key` 與 `change.Value`。若儲存空間只保存在記憶體中，請傳入 `nil`。

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` 會列出鍵，`RemoveItem` 刪除一個鍵，而 `Clear` 會清空儲存空間。`cx.DataDir()` 與 `cx.CacheDir()` 提供應用程式的資料夾，用於存放鍵值儲存空間容納不下的檔案；`cx.LogsDir()` 提供平台用於記錄檔的目錄，而 `Scope.ProvideStorage` 可給予子樹一個專屬的分割區。

當設定了 `app_clip` 與明確的 `apple.app_group` 時，iOS App Clip 與其完整應用程式會共用這些資料與儲存位置；它們的快取則保持分開。啟用群組不會遷移既有的沙盒資料。[App Clip 儲存空間](building/integration.md#app-clip)說明了設定與簽署方式。

在 HarmonyOS 上，`os.ReadFile`、`os.WriteFile` 與 `os.Rename` 等 Go 檔案操作可在這些目錄與 `os.TempDir()` 下運作。相對路徑從 files 目錄開始。建議性檔案鎖與符號連結無法使用。

### 使用者資料夾

`desktop.UserDir(cx, desktop.DownloadsDir)` 會傳回使用者某個資料夾的路徑：`DocumentsDir`、`DownloadsDir`、`DesktopDir`、`PicturesDir`、`MusicDir` 或 `VideosDir`。它每次都會向系統查詢，因此使用者搬移過的資料夾也能正確對應：macOS 上為家目錄中的資料夾（影片對應 `Movies`），Windows 上為已知資料夾（包含 OneDrive 的資料夾），Linux 上則為 XDG 使用者目錄。該資料夾可能尚未存在。手機、網頁與 HarmonyOS 沒有應用程式能以路徑存取的此類資料夾，Linux 上 `user-dirs.dirs` 未列出的資料夾亦同：此時 `UserDir` 會傳回 `core.ErrUserDirUnavailable`，應用程式應改以 `cx.PickDirectories` 或 `cx.SaveFile` 詢問使用者。

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

測試永遠不會取得使用者的資料夾：每個資料夾都是測試暫存目錄中的一個空目錄，而 `nsgotest.UserDirs(map[core.StandardDir]string{…})` 可固定這些資料夾，未列出的資料夾則視為無法使用。

### 當機報告

原生發行版建置會將 Go 當機追蹤保存在 `cx.LogsDir()/crashes` 下。Apple 會記錄未捕捉的 Objective-C 例外，Android 會記錄未捕捉的 Java 例外，而 Windows 會記錄到達其頂層篩選器的 SEH 例外。在下次啟動時以 `cx.CrashReports()` 列出待處理的報告。每份報告都會標明產生它的版本、建置編號與平台。呼叫 `Open()` 讀取診斷文字，關閉讀取器，然後在應用程式處理完報告後呼叫 `Acknowledge()` 將其刪除。請在 goroutine 上執行這些檔案操作。

## 磁碟空間

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` 會以非同步方式查詢包含 `cx.DataDir()` 的磁碟區，並在引擎 goroutine 上呼叫回呼函式。`Total` 是系統回報的容量，`Available` 是應用程式可用於使用者要求之操作的空間，而 `Opportunistic` 是它可用於快取與預先擷取的空間。三者皆以位元組為單位。在系統會回報該數值的平台上，`Available` 包含系統會依需求回收的空間。只有單一可用空間數值的平台會在兩個欄位中都回傳該數值。在網頁上，`Total` 是瀏覽器為該來源估算的儲存配額，而 `Available` 是未使用的部分。當服務無法使用時，它會回傳 `core.ErrDiskSpaceUnavailable`。

Apple 建置要求在 `nsgo.yaml` 的 `apple.privacy.accessed_apis` 中宣告 `NSPrivacyAccessedAPICategoryDiskSpace`。宣告 `E174.1` 以便在寫入前檢查空間，或在空間不足時釋放檔案，且該變更須能被使用者察覺。宣告 `85F4.1` 以便向使用者顯示可用空間。應用程式必須遵守 Apple 對使用與分享這些讀數的限制。未宣告該類別的建置會回傳 `core.ErrNotDeclared`。[Apple 核准的理由](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

使用 `nsgotest.DiskSpace(space, err)` 設定測試的回應。

## 雲端儲存空間

`cloud` 套件可在裝置間同步小型鍵值項目（`cloud.Get`、`cloud.Set`、`cloud.Delete`、`cloud.Keys`），以及較大的檔案或存檔快照（`cloud.ReadFile`、`cloud.WriteFile`、`cloud.DeleteFile`、`cloud.ListFiles`）：在 macOS 與 iOS 上使用 iCloud Key-Value Store 與 ubiquity 文件容器，在 Android 上使用 Google Play 遊戲服務的 Saved Games。

每項操作都會在引擎 goroutine 上傳遞其回呼函式，若 `cx` 已被釋放則略過。`cx.Env().CanUseCloudStorage()` 會回報雲端儲存空間是否可用；當使用者已登出、缺少權利（entitlement），或平台沒有原生雲端後端（Windows、Linux 與網頁）時，每次呼叫都會回傳 `cloud.ErrUnavailable`，絕不會默默捨棄寫入。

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

`cloud.WatchChanges` 與 `cloud.OnConflict` 會在引擎 goroutine 上傳遞來自外部多裝置的變更與版本衝突，並在 `cx` 被釋放時自動清理。讀取有衝突的檔案會回傳 `*cloud.ConflictError`（符合 `errors.Is(err, cloud.ErrConflict)`）。

若要在 `nsgo build` 中啟用 Apple iCloud 權利，請在 `nsgo.yaml` 中加入 `cloud:`（或 `icloud:`）區段：

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

簽署描述檔必須授予你所要求的 iCloud 功能。在 macOS 上，只有 Mac App Store 建置（`sign.macos_profile`）會帶有 iCloud，因為 macOS 只在有佈建描述檔時才會授予；Developer ID 建置會將其略過並發出警告。在 Android 上，雲端儲存空間需要應用程式中包含 Play Games Services v2 SDK，以及已登入的玩家。

在 Steam 等桌面商店上，Steam Auto-Cloud 會直接同步 `cx.DataDir()`，無需任何額外程式碼——只要持續將本機存檔寫入該處，讓 Steam 同步該目錄即可。

在測試中，`nsgotest` 會為每個應用程式提供一個隔離的記憶體內雲端存放區：以 `nsgotest.CloudAvailable` 或 `app.SetCloudAvailable` 切換可用性，以 `app.SimulateCloudChange` 模擬外部多裝置更新，並以 `app.SimulateCloudConflict` 測試衝突解決。

## 機密資料

`cx.Secrets()` 是應用程式的安全存放區，用於存放重新整理權杖、API 金鑰與密碼：依帳戶 `Get`、`Set` 與 `Delete` 一個字串，並由平台加以保護。不存在的帳戶會讀為 `("", false, nil)`，而在平台沒有安全存放區的地方（例如網頁），每次呼叫都會回傳 `core.ErrSecretsUnavailable`；NSGo 絕不會退回使用一般儲存空間。系統可能會讓呼叫等待，例如鑰匙圈詢問使用者時，因此請在引擎的 goroutine 之外呼叫它們，並以 `cx.Post` 將結果傳回。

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

| 平台 | 機密資料的保存位置 |
| --- | --- |
| macOS | 登入鑰匙圈中的一般密碼：`kSecAttrService` 為服務，`kSecAttrAccount` 為帳戶 |
| iOS、tvOS、watchOS | 鑰匙圈中的一般密碼，方式相同 |
| Windows | 認證管理員中的一般認證，其目標為 `service/account`，最多 2560 位元組 |
| Linux | Secret Service（GNOME Keyring、KWallet）中帶有 `service` 與 `account` 屬性的項目；若工作階段未執行任何 Secret Service 則無法使用 |
| Android | 以 Android Keystore 的 AES 金鑰加密，存放在應用程式的私有檔案中，不納入備份；讀取時也會退回讀取 `expo-secure-store` 加密存入其 `SecureStore` `SharedPreferences` 的值 |
| 微信小程式 | 平台加密儲存空間（`wx.setStorage` / `wx.getStorage` 搭配 `encrypt: true`，基礎函式庫 2.21.3 以上）；較舊的基礎函式庫無法使用 |
| 網頁、其他小程式 | 無法使用（`core.ErrSecretsUnavailable`）：瀏覽器沒有受作業系統保護的用戶端機密存放區（請將網頁工作階段保存在由伺服器設定的 `HttpOnly` cookie 中），而 QQ、支付寶與抖音小程式缺少加密儲存空間 |

服務預設為應用程式的 ID（`core.App().ID`）。從其他框架遷移過來的應用程式，可藉由指定該框架寫入之項目的名稱，讓使用者保持登入：`Service`，以及在 Apple 平台上的 `AccessGroup` 與 `Accessible`。在 Android 上，將 `Service` 設為 `expo-secure-store` 的 `keychainService`（預設為 `"key_v1"`），即可讀取它加密存入 `SharedPreferences` 的值；寫入或刪除會清除已遷移的項目。在 iOS 上，`core.SecretAfterFirstUnlock` 讓背景工作能在手機鎖定時讀取項目，而 `ThisDeviceOnly` 的存取性設定會讓項目不納入備份。在 macOS 上，`AccessGroup` 會將項目移至資料保護鑰匙圈，這需要由團隊簽署、且其 `keychain-access-groups` 權利列出該群組的建置，並在 `nsgo.yaml` 的 `macos.entitlements` 下為 Mac App Store 與 Developer ID 建置進行設定。

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` 會將應用程式的機密資料保存在記憶體中的 `App.Secrets`，而 `nsgotest.Secrets` 可讓測試一開始就帶有一些機密資料，因此測試絕不會碰到機器的鑰匙圈。
