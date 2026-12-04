---
title: 發佈與更新
description: 發佈到 GitHub 和 itch.io，並讓應用透過發佈頻道與分階段推出自動更新。
group: 建置與發佈
order: 36
---

## 在 GitHub 上發佈

當建置包含 macOS、Windows 或 Linux 目標時，`dist/releases` 還會包含 `install.sh` 與 `install.ps1`，用於從 `release.github` 指定的 GitHub 儲存庫（若未設定則為應用程式 Git 遠端 `origin` 所在的儲存庫）下載並安裝應用程式；若兩者皆無，`build` 不會產生這些腳本並會提示說明。將除了 `miniprogram/` 以外的所有頂層檔案上傳至標籤為 `v<version>` 的發佈版本（`release.tag_prefix` 可替換 `v`；腳本會對該前綴中的保留網址字元進行編碼）：

```sh
gh release create v1.2.0 dist/releases/*.*
```

使用者接著只需執行建置時印出的一行指令即可安裝或更新應用程式：

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

在 macOS 上，腳本會將應用程式從磁碟映像檔複製至 `/Applications`（若無寫入權限則複製至 `~/Applications`）；在 Linux 上，會透過 `sudo` 以 `pacman` 安裝 Arch 套件，或以 `apt-get` / `dpkg` 安裝 Debian 套件；在 Windows 上，則會以靜默模式執行安裝程式，安裝至應用程式原先所在位置。每個腳本都會先依據檢查碼驗證檔案。將應用程式名稱大寫加上 `_VERSION`（例如 `HELLO_VERSION=1.1.0`）可安裝指定版本，而 `<NAME>_DOWNLOAD_URL` 則可改從鏡像站下載。

## 在 itch.io 上發佈

在 `nsgo.yaml` 中將 `itch.project` 設為你的 itch.io 遊戲的 `owner/game` 代稱。若要覆寫渠道名稱，可依建置目標設定 `itch.channels`。預設值分別為網頁版 `html5`、macOS `osx-<arch>`、Windows `windows-<arch>` 與 Linux `linux-<arch>`。

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

在 CI 環境中將 `BUTLER_API_KEY` 設為密鑰後，即可建置並上傳目標封裝。

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

若自訂了 `-output` 與 `-version`，請在兩個指令中傳入相同的參數。上傳作業會取得每個目標的套件目錄，並將其 itch.io 版本設為建置版本。NSGo 會使用 `PATH` 中的 `butler`，或自動從 itch.io 下載固定版本。首次上傳網頁版後，請將 itch.io 遊戲類型設為 HTML 並將上傳項目標記為可在瀏覽器中遊玩。[Butler 文件](https://itch.io/docs/butler/pushing.html)

## 更新

`updates` 可讓應用程式依照其平台與使用者取得來源的渠道方式自動保持最新狀態：

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` 會印出一組金鑰對且不會寫入任何檔案：將公鑰填入 `updates.key` 並提交至版本庫，私鑰則請勿放進版本庫，應存放在密碼管理器中，並在建置發佈的環境（如 GitHub Actions secret）設定為 `NSGO_UPDATES_KEY`。每次 `direct` 建置都會用私鑰簽署安裝程式，並在旁邊產生符合 [Sparkle](https://sparkle-project.org) 格式的 `appcast-<target>.xml`，供應用程式從 `feed` 路徑讀取：請將 appcast 與安裝程式一併上傳。若缺少私鑰，`build` 不會產生 macOS 與 Windows 的 appcast（因為它們僅安裝已簽署的安裝程式）；Linux 與 Android 應用程式讀到未簽署的 appcast 時，則會開啟該發佈版本的網頁而非直接安裝套件。

`-release-notes notes.md` 會將 Markdown 格式的發佈說明（例如變更日誌中的該版本章節）寫入每個 appcast，並轉譯為不含檔案原始 HTML 的 HTML。Sparkle 與 WinSparkle 會在更新對話框中顯示此說明，Linux 與 Android 的更新提示則會將其作為純文字顯示在版本號下方（最多 1,500 個字元）；應用程式可透過 `core.UpdateCheck.Notes` 讀取。

| 目標平台 | direct 建置的更新方式 |
| --- | --- |
| macOS | `build` 封裝於應用程式內的 Sparkle 會每天檢查更新、提示新版本、下載磁碟映像檔、驗證簽章、安裝並重啟應用程式；預設應用程式選單包含「檢查更新…」，自訂選單的應用程式可使用 `updater.Check` 加入此項目 |
| Windows | 位於執行檔旁的 WinSparkle 執行相同流程，在 WinSparkle 支援該語言時會以應用程式啟動時顯示的語言呈現，並以靜默模式執行安裝程式後啟動新版本 |
| Linux、Android | 應用程式會讀取其 appcast，當使用者選擇更新時，將已簽署的套件串流下載至磁碟並驗證（透過 `updater.Status` 與平台任務進度指示器回報進度），接著透過 `pkexec dpkg`、`pkexec pacman`（`.pkg.tar.gz`/`.pkg.tar.zst`）、原子替換 AppImage（於 Linux 上重啟），或 Android 套件安裝程式進行安裝；其他套件格式或未簽署的 appcast 則會改為開啟發佈頁面 |
| iOS | 應用程式向負責更新它的 App Store 查詢，並提供前往該商店頁面的選項 |

對於已發佈的獨立網頁應用程式，`updater.Check(cx)` 會比對目前執行中的版本與重新擷取的 `nsgo.json`，並在確認後提供重新載入選項。即使版本標籤相同但建置檔案有所變動，此機制也能偵測得到。此路徑不需要 appcast 金鑰；明確設為 `none`/`steam` 渠道仍會停用檢查，而嵌入式宿主則自行管理重新載入。小程式使用其平台的更新管理器，且僅在下載的更新就緒後才會重啟。這些目標會在應用程式呼叫更新器時進行檢查；小程式的檢查與下載時機則歸屬於宿主平台。它們不提供自動檢查偏好的設定函式。自訂 `cx.CheckForUpdates` 處理函式時，可使用 `UpdateCheck.Restart` 處理可能缺乏版本標籤的已就緒更新。

### 渠道

渠道決定由誰來更新應用程式。`-channel` 可在單次建置中覆寫 `updates.channel`，因此同一個專案可分別建置對應各種渠道的版本：

| 渠道 | 適用對象 | 建置出的封裝檔 |
| --- | --- | --- |
| `direct` | GitHub、官方網站，以及直接安裝發佈檔案的 Homebrew cask 與 winget | 如上表所述自行更新 |
| `store` | App Store、Mac App Store、Microsoft Store、Google Play、Flathub 與其他商店 | 屬於[商店封裝檔](stores.md)，不附帶自我更新器；iOS 與 macOS 無需金鑰即可查詢各自的 App Store，透過 Google Play 安裝的應用程式則可使用 Play 的原生更新流程 |
| `steam` | Steam | 產生交由 Steam 更新的 [depot 目錄](stores.md#steam-depot) |
| `none` | Linux 發行版以及任何重新打包應用程式的對象 | 不檢查更新 |

商店會拒絕包含自我更新機制的應用程式，因此請務必上傳 `store` 建置，切勿上傳 `direct` 建置。每次包含 macOS 或 Windows 安裝程式的 `direct` 發佈同時也會產生 Homebrew cask（`dist/releases/homebrew/<name>.rb`，宣告 `auto_updates true`、已建置磁碟映像檔的檢查碼與下載網址，以及每個應用程式[命令列程式](installers.md#命令列程式)的 `binary` 連結）與 winget 多檔案清單（對應已建置 NSIS 安裝程式的 `dist/releases/winget/<id>.yaml`、`<id>.installer.yaml` 與 `<id>.locale.en-US.yaml`）。只要系統能夠辨識應用程式的安裝來源，應用程式也會一併檢查：從其他商店安裝的 Android 應用程式、Flatpak 或 Snap，以及 TestFlight 建置皆會交由該商店管理更新。在透過 Google Play 安裝的應用程式中手動呼叫 `updater.Check` 時，會在允許的情況下請求 Play In-App Updates 提供即時更新流程；同意、下載、安裝與重啟均由 Play 處理。開發建置永遠不會進入該流程。獨立 Android 套件已內建 SDK；[嵌入式宿主](../embedding.md#android)則透過 Gradle 引入。

### 在應用程式內檢查

`updater.Check(cx)` 的行為如同「*檢查更新…*」選單項目，執行檢查並顯示結果；`updater.CheckInBackground(cx)` 僅在發現新版本時才顯示提示，而 `updater.CheckDaily(cx)` 則每天最多執行一次背景檢查。`updater.Status(cx)` 可在 Linux 與 Android 上讀取即時下載與安裝進度。當 `automatic` 開啟時，Linux、`direct` Android 建置與 Apple App Store 建置會在啟動時及每次使用者切回應用程式時依此方式檢查；若檢查失敗（例如處於離線狀態），則會在一小時後重試。開發建置永遠不會執行更新。在 Steam 建置中，這三個函式皆不執行任何動作。

`updater.CapabilityOf(cx)` 無需網路請求即可回報目前複本的更新方式：`ManagedSelf`、`ManagedPage`、`ManagedDevelopment`、`ManagedChannel`、`ManagedStore`（附帶 `Store` 名稱）或 `ManagedUnavailable`。開發建置、停用的渠道或商店安裝在檢查時會給出對應原因的說明；`core.UpdateCheck.Err` 僅保留給諸如訂閱源損毀或內建更新器無法載入等實際錯誤。

在繫結中讀取 `updater.Status(cx)` 可持續追蹤 `Capability`、`AutomaticChecks`、`AutomaticDownloads`、`Available`、`Notes` 與 `LastCheck`，而在 Linux 與 Android 上還能追蹤更新的 `Phase`、`Loaded` 與 `Total`（`Fraction()` 可直接供進度條使用）。`updater.SetAutomaticChecks(cx, on)` 會持久化儲存使用者的選擇，並在執行階段改變每日排程器的行為。Sparkle 與 WinSparkle 各自管理其偏好設定；Linux、Android 與 iOS 則將選擇保存在私有儲存分區中。`updater.SetAutomaticDownloads(cx, on)` 僅支援 macOS，預設值為 `updates.automatic_downloads`；其他平台會回報 false 並忽略該設定呼叫。不支援或由外部管理的建置會將兩項設定皆回報為 false。WinSparkle 會在找到更新的回呼觸發後讀取 appcast 以取得更新中繼資料；安裝流程仍由 WinSparkle 控制。Linux 會在啟動時檢查 Debian 或 Arch 套件所有權以及 AppImage 身分；這些複本會回報 `ManagedSelf`，而其他未經打包的複本在任何檢查執行前皆會回報 `ManagedPage`。
