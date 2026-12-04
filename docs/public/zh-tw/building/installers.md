---
title: 安裝程式
description: 桌面平台的磁碟映像檔、Windows 安裝程式與 Linux 套件，以及隨應用一同發佈的命令列程式。
group: 建置與發佈
order: 33
---

針對桌面目標平台，`build` 會在 `dist/releases` 中產生供使用者安裝應用程式的檔案，每個檔案皆附帶 `.sha256` 檢查碼：

| 目標平台 | 安裝程式 |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`，這是一個顯示應用程式、箭頭與 Applications 連結的磁碟映像檔，方便使用者拖曳安裝，並使用 `sign.identity` 簽署及進行[公證](signing.md#公證) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`，為原生 Windows 安裝程式，會為使用者安裝應用程式（若先前已安裝則安裝於原本選定的資料夾，並關閉執行中的應用程式），附帶「開始」功能表捷徑、可選的桌面捷徑以及僅移除其所安裝檔案的解除安裝程式，並於設定了 [`sign.certificate`](signing.md#簽署-windows-封裝檔) 時隨應用程式一併簽署；`windows.command_line` 亦會安裝 `.com` 輔助程式並將應用程式資料夾加入使用者的 `Path`，使安裝後開啟的主控台能直接執行應用程式命令，而同樣能找到該輔助程式的 Win+R 則會在啟動應用程式後自動關閉開啟的主控台；解除安裝程式僅在該資料夾是由安裝程式加入時才會將其從 `Path` 移除，絕不會動到使用者原本自訂的路徑項目 |
| Linux | 適用於 Debian 與 Ubuntu 的 `<name>-<version>-linux-<arch>.deb`，以及適用於 Arch Linux 的 `<name>-<version>-linux-<arch>.pkg.tar.gz`，兩者皆會將應用程式安裝於 `/opt/<slug>` 並包含命令、其[命令列程式](#命令列程式)連結、桌面項目與圖示（Arch 套件包含供 `pacman -Qkk` 驗證的 `.MTREE`）；另有 `<name>-<version>-linux-<arch>.AppImage`，無需安裝即可在任何發行版上執行 |

Windows 安裝程式與解除安裝程式僅需 Go 即可在任何系統上建置，並使用原生 Windows 對話框。它們會支援應用程式語系目錄中已有對應翻譯的語言（包含簡體中文與繁體中文），並自動選用系統的介面語言；`/LANG=<LCID>` 可為單次執行指定語言，例如以 `/LANG=2052` 指定簡體中文。`/S` 會以靜默方式安裝或解除安裝，置於最後的 `/D=<folder>` 可指定安裝資料夾（路徑可包含空格），而 `/RELAUNCH` 會在更新後開啟應用程式。若未指定 `/D`，升級時會安裝於所取代之既有安裝的資料夾。傳入 `-installers=false` 或設定 `build.installers: false` 則只建置封裝檔而不製作安裝程式。

安裝程式可採用應用程式自訂的圖片與圖示；若未設定則使用應用程式圖示或內建預設圖片：

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

若為背景 PNG 提供兩倍尺寸的雙生檔案（例如 `DMGBackground@2x.png`），在 Retina 螢幕上便能保持清晰銳利。應用程式圖示位於左側四分之一處，Applications 位於右側四分之一處，各自連同名稱在垂直方向置中（內建背景圖在此處繪有箭頭）；使用自訂背景圖時請為它們預留空間。Linux 套件沒有專屬安裝圖片，它們會直接使用應用程式的圖示。

Linux 套件亦會安裝應用程式的 AppStream 中繼資料 `/usr/share/metainfo/<id>.metainfo.xml`，供軟體中心列出應用程式；其內容由 `linux.summary`、`linux.license`（若有設定）以及應用程式名稱寫成，若 `linux.categories` 未指定分類則預設為 `Utility`。AppImage 會將其置於 AppDir 的 `usr/share` 中，並附帶指向 `usr/share/applications` 內桌面項目的連結。其他系統從 `/usr/share` 讀取的檔案（例如更豐富的 AppStream 中繼資料、額外桌面項目、shell 自動補全或 man 手冊頁）可放在 `linux.share` 指定的目錄中（相對於 `nsgo.yaml`）：`.deb` 與 Arch 套件會將其目錄樹安裝至 `/usr/share`，AppImage 則置於其 AppDir 的 `usr/share`。其中的 `metainfo/<id>.metainfo.xml` 會取代 NSGo 自動產生的檔案；但若包含套件本身會寫入的路徑（例如應用程式的桌面項目或圖示），建置將會失敗。無論如何命名，`resources/` 中的檔案皆會留在 `/opt/<slug>` 內的執行檔旁，而商店建置的 Flatpak 僅採用 NSGo 產生的中繼資料。

AppImage 需要 FUSE（大多數發行版皆已內建），且如同其他套件一樣使用系統的 GTK 4；其執行時期會在首次使用時下載並快取於使用者快取目錄中。

AppImage 會使用 `release.github` 或 GitHub 遠端 `origin` 內嵌一個 `gh-releases-zsync` 定位器，以選取最新穩定版及此應用程式對應的架構。請將每個 `.AppImage` 連同產生的 `.AppImage.zsync` 檔案一併上傳。若託管於其他主機，請將 `linux.appimage_update` 設為 `zsync|https://example.com/latest.AppImage.zsync`（一個支援 HTTP Range 請求的固定網址）；它也接受 `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` 以指向預先發佈（prerelease）渠道。明確設為空字串可停用內嵌探索；若沒有 GitHub 儲存庫或未設定定位器，此欄位亦為空。`.zsync` 檔案仍會照常產生，並獨立於已簽署的 appcast 之外。

## 命令列程式

應用程式可以在桌面執行檔旁隨附命令列程式，例如用來處理應用程式資料的 CLI 工具。將它們列於 `commands` 下，每個皆從一個 Go main 套件建置：

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

名稱僅限英文字母、數字、`-` 與 `_`，且在任何大小寫下皆不得與應用程式執行檔、其 Linux 命令、`Uninstall`、`AppRun` 或其他命令名稱重複。`macos_universal` 會像合併應用程式一樣，將每個命令的兩種 macOS 架構建置合併為單一檔案。

套件連結時會先套用 `build.ldflags` 與 `-ldflags`，接著套用命令自身的 `ldflags`（其 `-X` 值優先），最後套用應用程式身分資訊，因此 `core.App()` 會像在應用程式中一樣，為命令提供 `nsgo.yaml` 裡的名稱、ID、版本與組建編號。未匯入 `core` 的命令則可透過 `-X` 取得版本號，例如在 `build` 時傳入 `-ldflags "-X main.version=1.2.0"`，應用程式與其命令皆會接收該旗標。

| 封裝 | 命令列程式處理方式 |
| --- | --- |
| macOS | 置於 `Contents/MacOS` 中，在簽署主應用程式前照原樣以 `<id>.<command>` 進行簽署：採 ad hoc 簽署，或使用 `sign.identity` 搭配強化執行階段（hardened runtime）與時間戳記以讓應用程式通過[公證](signing.md#公證)，但不帶主應用程式的權限宣告。磁碟映像檔不會設定 `PATH`；[Homebrew cask](publishing.md#渠道) 會建立每個命令的符號連結，使用者也可自行連結 `/Applications/<name>.app/Contents/MacOS/<command>` |
| Windows | `<command>.exe` 置於 `<name>.exe` 旁，並依[簽署 Windows 封裝檔](signing.md#簽署-windows-封裝檔)的方式照原樣簽署，安裝程式會安裝它並在解除安裝時將其移除；搭配 `windows.path` 時，安裝程式也會將應用程式資料夾加入使用者的 `Path`（如同 `windows.command_line`），使安裝後開啟的主控台能直接找到這些命令。若更新時重新命名或移除了某個命令，該檔案會像其他應用程式不再隨附的檔案一樣留在資料夾中，因為解除安裝程式只會移除該版本安裝時所寫入的檔案 |
| Linux | 置於 `/opt/<slug>` 中並於 `/usr/bin/<command>` 建立由 `.deb` 與 Arch 套件擁有的連結，因此移除套件時會一併移除該連結，且 dpkg 與 pacman 會拒絕覆寫其他套件的檔案；AppImage 則將其保存在應用程式旁，不會更動 `PATH` |

安裝程式、檢查碼以及[更新](publishing.md#更新) appcast 皆會像處理應用程式其他檔案一樣包含這些命令，因此在更新時會隨應用程式一併替換。[商店封裝檔](stores.md)則不會包含它們，因為 Mac App Store 的沙盒、MSIX 與 Flatpak 僅允許執行應用程式自身的主執行檔。
