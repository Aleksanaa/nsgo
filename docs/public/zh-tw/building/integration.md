---
title: 系統整合
description: 登入時啟動、開啟文件與連結、接收分享、在快速查看中預覽檔案，以及輕 App（App Clip）。
group: 建置與發佈
order: 32
---

## 登入時啟動

`desktop.SetLaunchAtLogin(cx, on)` 會透過平台的登入機制註冊應用程式，`desktop.LaunchAtLogin(cx, done)` 則用於讀取其狀態。目前工具建置的 MSIX 會自動包含一個預設停用的啟動任務；啟用時會遵守使用者的「啟動應用程式」開關與系統管理員原則。一般 Windows 與 Linux 安裝則使用 Run 登錄檔機碼與 XDG 自動啟動項目。macOS 會使用應用程式套件的原生登入服務。

Flatpak 會請求 Background portal（可能會跳出授權詢問），而無需開放宿主組態檔案的存取權限。後續讀取會等待原生回應。該 portal 沒有唯讀的啟動狀態查詢介面：Flatpak 讀取只能回傳本次執行階段中最後一次確認的回應（收到回應前為 false），無法偵測應用程式外部的變更，也無法在下次執行時復原設定狀態。

由外部工具打包的 Snap 需要在其應用程式區段宣告自動啟動檔案名稱：

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo 會將該檔案寫入 `$SNAP_USER_DATA/.config/autostart`，讓 snapd 透過應用程式的包裝腳本啟動它。`desktop.LaunchedAtLogin(cx)` 可在應用程式建置畫面之前辨識此次是否為登入啟動（包含 MSIX 的 StartupTask 啟用）。

## 檔案類型

`file_types` 用於註冊應用程式可開啟的文件類型：支援從 macOS 的 Finder、Dock 與「打開檔案的應用程式」、Windows 透過 Windows 安裝程式或 MSIX 註冊的檔案總管「開啟檔案」、Linux 上 Debian、Arch、AppImage 與 Flatpak 套件的桌面項目，以及 iOS 的「打開方式」：

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

Windows 安裝程式會將應用程式加入「開啟檔案」清單而不會覆蓋使用者原有的預設應用程式，並在升級與解除安裝時移除其登錄項目。Linux 會從固定對照表中尋找常見副檔名的 MIME 類型，若為應用程式自訂類型的未知副檔名，則賦予 `application/x-<type id>` 並搭配共用的 MIME-info 定義。`mime` 可改為指定現有的 MIME 類型；若匯入其他應用程式的類型且對照表中缺乏其副檔名，則必須設定此欄位。直接執行 AppImage 不會註冊任何關聯：必須透過桌面整合工具安裝其桌面項目與類型定義。

應用程式透過 `desktop.OnOpenFiles` 接收開啟的檔案，包含在 Windows 與 Linux 執行期間的後續啟動，以及 iOS 場景的文件開啟事件。啟動應用程式時帶入的檔案會等待第一個處理函式註冊完成：

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

在 iOS 上，一般文件會以原始檔名匯入至應用程式擁有的暫存檔案中。檔案提供者（file-provider）的讀取會在非 UI 執行緒上協調進行，其安全性存取作用域（security scope）會在處理函式執行前結束。若需永久保存，請將匯入的檔案移至 `cx.DataDir()`；編輯操作僅會影響該複本。iOS 會使用應用程式的文件圖示；`icon` 設定僅適用於 macOS。App Clip 與 tvOS 套件不會註冊文件類型。檔案開啟事件與 `OnOpenLinks` 保持分離。

`desktop.AddRecentFile(cx, path)` 會記錄使用者曾開啟的文件：於 macOS 上出現在 Dock 選單與「檔案 › 打開最近使用過的檔案」、於 Windows 上出現在跳躍清單（Jump List）的「最近」類別，於 Linux 上則寫入桌面的最近使用檔案清單。使用者點選項目時會傳遞給同一個處理函式。`desktop.ClearRecentFiles` 會清除應用程式自身的記錄，在 Linux 上會保留其他應用程式對共用檔案的歷史記錄，且 Linux 同時也會尊重 GTK 的歷史記錄設定。

`desktop.SetDockMenu(cx, items)` 用於設定應用程式圖示上的動作選單：包含 macOS 的 Dock 選單、Windows 的跳躍清單任務，以及 Linux 上支援快速清單的 Ubuntu Dock、Plasma 與 Dash to Dock。Linux 需要已安裝且符合應用程式 `id` 的桌面項目，並支援子選單、分隔線、勾選與停用項目。該選單歸屬於設定它的作用域，跨視窗最後一次呼叫的設定者會覆寫先前設定。

## 連結

`url_schemes` 為應用程式註冊專屬的連結協定（例如 `myapp://settings`），可從瀏覽器、其他應用程式、`open`、`start` 或 `xdg-open` 開啟應用程式。macOS、iOS 與 Android 應用程式皆會註冊它們，Windows 安裝程式與 MSIX 封裝檔以及 Linux 桌面項目（包含 Debian、Arch、AppImage 與 Flatpak 套件）亦同。解除安裝時會一併移除。

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

應用程式透過 `desktop.OnOpenLinks` 接收連結，執行期間同樣有效：在 Windows 與 Linux 上，第二次啟動應用程式會將連結傳遞給已執行中的執行個體並隨即結束。啟動應用程式時帶入的連結會等待第一個處理函式。任何人都能構造這類連結，且在 Windows 與 Linux 上處理函式會收到應用程式啟動時傳入的任意 URL，因此請務必驗證協定（scheme）並在連結變更任何資料前先詢問使用者：

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

在 iOS 與 Android 上，`mobile.OnOpenLinks` 會在啟動時與執行期間接收連結。在 iOS 模擬器上可使用 `xcrun simctl openurl booted myapp://settings` 開啟，在 Android 上則可使用 `adb shell am start -a android.intent.action.VIEW -d myapp://settings` 開啟。在測試中則可使用 `app.OpenLinks("myapp://settings")` 傳遞連結。

若要使用 iOS 通用連結（Universal Links），請透過 `app_links: [links.example.com]` 宣告明確的 HTTPS 主機。每個主機必須是不含協定、路徑、連接埠、IP 位址或萬用字元的 DNS 名稱；名稱會自動轉為小寫且不允許重複。工具會將 `applinks:<host>` 寫入完整應用程式的 Associated Domains 權限宣告中，包含 Xcode 管理的自動簽署；IPA 的描述檔則必須已授權該權限。App Clip 仍保留來自 `app_clip.domains` 的獨立 `appclips:` 宣告。

每個主機都必須在 `https://<host>/.well-known/apple-app-site-association` 提供指名完整應用程式的 `apple-app-site-association` 檔案；僅靠封裝中繼資料無法授權通用連結。[Apple 的網域關聯需求文件](https://developer.apple.com/documentation/xcode/supporting-associated-domains)說明了伺服器端的設定方式。Ad hoc 模擬器簽署會省略受限的開發者權限宣告，因此代理測試並不能驗證伺服器網域關聯是否正確。

在 iOS 上，`mobile.OpenedURL(cx)` 會追蹤最近的 App Clip 叫用連結、通用連結或自訂協定網址，包含在根元件掛載前的初始值。自訂協定連結仍會送達 `mobile.OnOpenLinks`；當該處理函式執行時，叫用網址已是最新值。檔案開啟事件仍保留於 `OnOpenFiles`，不會取代叫用網址。Android/Web 的叫用支援則於 #1475 中另行追蹤。

## Android App Links

`app_links` 列出點擊其連結時應開啟完整 Android 應用程式的明確 HTTPS 主機：

```yaml
app_links: [example.com, shop.example.com]
```

APK 與 App Bundle 會為每個主機宣告一個帶有 `autoVerify` 的可瀏覽 `ACTION_VIEW` intent filter。請使用不含協定、路徑、連接埠、萬用字元或 IP 位址的 DNS 主機名稱。請在 `https://<host>/.well-known/assetlinks.json` 提供包含應用程式套件 ID 與簽署憑證指紋的檔案；Android 會在將連結導向應用程式前驗證該關聯。工具不會代為發佈關聯檔案；[Android 驗證指南](https://developer.android.com/training/app-links/verify-applinks)說明了其設定方式。嵌入式的 Android 宿主須自行宣告 intent filter，並將接受的連結轉發給其 `NsgoView`。

`mobile.OpenedURL(cx)` 會在首次根元件算繪前讀取已接受的叫用連結，並在另一個連結開啟執行中的應用程式時更新。`mobile.OnOpenLinks` 仍會接收每一個已接受的連結。佔滿整個頁面的網頁應用程式會透過 `mobile.OpenedURL` 讀取目前的頁面網址，包含瀏覽器歷史記錄與 hash 變更；嵌入在其他頁面中的應用程式則不會讀取外層頁面的網址。當應用程式同時需要寫入網址時，請改用 [`cx.AppURL`](../addresses.md)。

## Android 接收分享

選擇應用程式透過 Android 分享工作表處理的 MIME 類型：

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK 與 App Bundle 建置會同時為單一與多個分享項目註冊這些類型。註冊 [`mobile.OnShared`](../services.md#開啟連結與檔案) 即可接收每次分享的內容。

針對使用路徑式網址的網頁應用程式，請將 `web.base` 設為其部署目錄（`/` 或 `/my-app/`），並設定生產環境伺服器為應用程式路由提供 `index.html`。開發伺服器已內建針對 HTML 導覽請求的此項後備處理。重新載入深層連結時，資源路徑仍會相對於該固定的 HTML base 解析。詳見[應用程式網址](../addresses.md)。

## iOS 接收分享

宣告分享擴充功能所接受的統一類型識別碼（UTI），請將網址與文字類型置於較寬泛的檔案類型之前：

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` 與 `dev` 會將一個 Go 分享擴充功能 `<id>.share` 一併打包進應用程式。Xcode 會在實機執行時簽署它並註冊其 App Group。若建置 IPA，請為 `<id>` 與 `<id>.share` 啟用相同的 App Group；`sign.profile` 與 `sign.share_profile` 皆須授予該權限。App Clip、tvOS 與 watchOS 不支援分享擴充功能。

該擴充功能會將最多 128 個項目與 512 MiB 的檔案複製到 App Group 中，接著完成分享工作表。當應用程式處於活躍狀態或使用者下次開啟應用程式時，`mobile.OnShared` 會收到這些批次資料；即使在傳遞前擴充功能與主應用程式已結束，資料依然會保留。iOS 並未提供任何受支援的 API 讓分享擴充功能將宿主應用程式切換至前景或啟動它。因此，此交接過程不會自動開啟主應用程式。

## App Clip

App Clip 是 iOS 應用程式的輕量部分，無需安裝完整應用程式即可透過連結、行動條碼或 NFC 標籤啟動。`app_clip` 會將一個 App Clip 建置進 iOS 套件中，並採用獨立的 main 套件以確保僅連結實際需要顯示的程式碼：

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

App Clip 可透過 `mobile.OpenedURL` 讀取開啟它的連結（當另一個連結再次開啟它時該值會更新），並可透過 `mobile.IsAppClip` 判斷目前程式碼是否以 App Clip 身分執行。系統允許下載的 App Clip 大小上限為 15 MB（從 iOS 17 起，若僅透過連結開啟則放寬至 100 MB），超過時 `build` 會拒絕建置；連結 `ui` 套件的 App Clip 約佔 11 MB。執行 `dev -target ios_simulator -clip https://example.com/order?table=12` 可在模擬器中單獨執行該 App Clip 並從指定連結開啟；`-target ios` 則會在 iPhone 上執行並印出該連結的 QR Code：在「設定 > 開發者 > 本機體驗」中加入該連結後，即可用相機掃描開啟。若開發除錯符號使 App Clip 超過大小限制，請加上 `-release`。Apple 僅允許 Apple Developer Program 的付費團隊簽署 App Clip，個人開發者團隊無法簽署。

`dev -target ios` 與 `build -run -target ios` 也會將 App Clip 保留在完整應用程式內部：Xcode 會將其作為獨立目標簽署，並在簽署主應用程式前將其嵌入。自動簽署需要在 Xcode 中登入已驗證的付費團隊帳號，並具備主應用程式與 App Clip 兩者的描述檔。若要上架 App Store，請為 `<id>` 啟用 App Clips 功能、使用 `sign.clip_profile` 簽署 App Clip，並在對應網域提供 `apple-app-site-association` 檔案。版本庫中的 `examples/appclip` 是一個咖啡廳範例，其 App Clip 可直接於餐桌點餐。

若要將訂單或其他本機資料交接給完整應用程式，請在 `app_clip` 旁設定明確的 App Group：

```yaml
apple:
  app_group: group.dev.example.hello
```

如此一來，App Clip 與完整應用程式便會在該群組的容器中共享 `cx.DataDir()` 與 `cx.Storage()`。App Clip 在資料目錄下寫入的檔案與鍵值儲存項目，在完整應用程式啟動時皆可讀取；`cx.LogsDir()` 亦跟隨該目錄，而兩個套件各自保有獨立的快取目錄。Xcode 簽署時會為兩個目標宣告該群組；使用手動描述檔時，請為兩個 App ID 啟用相同群組並在 `sign.profile` 與 `sign.clip_profile` 中授予權限。缺少授權將無法完成簽署，而若無法存取該群組則會使啟動中止。宿主明確指定的資料目錄仍保有較高優先權。

若未設定 `apple.app_group`，兩個套件會各自保留獨立的沙盒儲存空間。開啟此設定並不會自動遷移先前儲存於各別沙盒中的資料，而僅包含小工具的應用程式則會維持原有的儲存位置。共用的機密資料請存放在鑰匙圈中，切勿存放在一般儲存空間。上述咖啡廳範例會持久化保存 App Clip 的訂單，並在完整應用程式中顯示出來。

在 App Clip 內由明確的使用者動作觸發時，可呼叫 `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` 請求 StoreKit 推薦對應的完整應用程式。`AppClipOverlayBottomRaised` 則會為底部列預留空間。回傳的函式可用於關閉該推薦請求；作用域清理時也會自動關閉，且舊的請求無法關閉較新的請求。在原生 iOS App Clip 以外的環境呼叫此函式不會有任何效果。是否能夠載入並顯示推薦橫幅由 App Store 決定，因此該呼叫不會回報是否已顯示推薦或使用者是否已安裝。請確保 App Clip 的核心任務無需安裝完整應用程式即可正常完成。[Apple 推薦覆蓋層指南](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## 小工具與即時動態

`build` 與 `dev` 會直接呼叫 Xcode 的 Swift 編譯器，將繪製應用程式小工具與即時動態的擴充功能編譯進 macOS 與 iOS 套件中，無需額外步驟。在 iOS 上，主應用程式與其小工具共用一個 App Group：在 iPhone 上使用 `-run` 時 Xcode 會簽署兩者並註冊該群組；若建置 IPA，請為 `<id>` 與 `<id>.widgets` 啟用該群組，並以 `sign.widgets_profile` 簽署擴充功能。Android 獨立 APK 與 AAB 會從 `widgets` 納入 App Widget 提供者與資源；預先建置的 Java 執行階段會負責繪製其時間軸，應用程式建置無需安裝 Android SDK 或 Java 編譯器。Android 16 會將即時動態顯示為 Live Updates，且無需額外的擴充功能。詳情請參閱[小工具](../widgets.md)與[即時動態](../live-activities.md)。
