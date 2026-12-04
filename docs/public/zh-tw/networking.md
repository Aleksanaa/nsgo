---
title: 網路
description: 追蹤網路狀態，在主 goroutine 之外載入資料，探索區域網路服務，以及背景下載。
group: 平台功能
order: 68
---

`cx.Env().Network()` 會回報系統是否有可用的路由（`Online`），以及系統是否將該路由視為計量或昂貴的連線（`Expensive`）。繫結會像追蹤其他環境值一樣追蹤它。`cx.OnNetworkChange(func(core.Network))` 會在其作用域存續期間，針對每次變更在引擎的 goroutine 上呼叫處理常式。系統的路由並不代表某個特定伺服器是否會回應。無法回報連線狀態的目標預設為上線，而未知的費用預設為 false。

透過 `nsgotest.Environment` 或 `App.SetEnvironment` 設定 `core.Environment{Network: &core.Network{Online: false}}`，即可測試離線行為。

Go 本身的 `net/http` 可在每個目標上發出請求，並使用系統的 TLS 與代理伺服器設定。信號屬於引擎的 goroutine，因此來自其他 goroutine 的回應需透過 `cx.Post` 傳給它們。

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`cx.Post` 會在圖的 goroutine 上執行其函式，在那裡可以設定信號。在 Android 上，資訊清單會要求網際網路權限，而圖片下載會自行快取到磁碟上。

`core.NewResource` 對從來源載入的值也做同樣的事。它的擷取函式會在自己的 goroutine 上執行，並在來源變更時重新載入：

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

`items.Get()`、`items.Err()` 與 `items.Loading()` 是繫結會追蹤的信號。新的查詢會透過 `ctx` 取消仍在執行中的請求，因此較晚抵達的回應絕不會取代較新的回應。`items.Refetch()` 會重試，並在載入期間保留上一份清單，而 `items.Mutate` 可立即設定一個值，用於樂觀更新。

`core.Suspense` 會在其內容所讀取的資源載入第一個值期間顯示後備內容，因此畫面不需要自己的載入旗標：

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

內容在等待期間會保持掛載但隱藏，因此值一抵達就能立即顯示。重新擷取時會保持顯示上一個值。

## 探索區域網路服務

在 macOS、iOS、Android、Windows 與 Linux 上，`cx.AdvertiseService` 會發布一個監聽中的連接埠與 TXT 屬性。`cx.BrowseServices` 會回報已解析的服務，以及其主機、連接埠與 TXT 屬性。`Host` 可能是 DNS 主機名稱或 IP 位址。當服務離開時，回呼函式會再次收到它，並設定 `Removed`。請檢查 `cx.Env().CanDiscoverServices()` 以確認平台支援。兩個呼叫都會回傳一個停止函式，並在其作用域被釋放時結束。平台錯誤會以非同步方式在引擎 goroutine 上回報。Linux 使用 Avahi，若該常駐程式無法使用則會回報錯誤。

若要在 Apple 平台上使用 Bonjour，請在 `nsgo.yaml` 中宣告服務類型並說明區域網路存取的用途。系統會管理權限提示並記住使用者的選擇。

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android 使用 `NsdManager`。Android 12 及更早版本，以及 T Extensions 7 之前的 Android 13，需要 `CHANGE_WIFI_MULTICAST_STATE` 才能進行 Wi-Fi 探索。獨立建置會宣告該權限。若你將 NSGo 嵌入 Android 主機中，請為這些裝置將它加入主機的資訊清單。在沒有 Android 原始 TXT API（API 37 或 T Extensions 22）的裝置上，發布的 TXT 值必須是有效的 UTF-8。瀏覽時會保留原始 TXT 值。若 Android 主機以 API 37 或更高版本為目標，則必須在 Android 17 或更新版本上宣告並請求 `ACCESS_LOCAL_NETWORK`。

在無頭測試中，使用 `nsgotest.LocalServices` 提供瀏覽結果。

## 背景下載

在獨立的 iOS 與 macOS 應用程式以及 Android 上使用 `cx.Download` 與 `cx.OnDownloadUpdate`。嵌入式 Apple 檢視沒有傳輸主機。Android 應用程式需在 `nsgo.yaml` 中啟用 `android.background_downloads: true`。請在應用程式可見時，由使用者操作啟動下載。使用絕對路徑作為目的地，且其父目錄必須已存在並可供應用程式寫入。

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

傳輸使用 GET，並接受可選的請求標頭。除非 `CertificatePEM` 釘選了伺服器的葉憑證，否則它使用一般的 HTTPS 信任存放區。釘選同時要求主機名稱相符且憑證有效。請使用最終的 URL，因為服務要求該 URL 回傳成功的回應。

在 Apple 上，位於公開主機名稱的自簽憑證需要在 `apple.info` 中為該主機設定 App Transport Security 例外。傳輸仍會檢查其精確的憑證釘選、主機名稱與有效性。本機 NAS 連線還需要說明存取用途的 `NSLocalNetworkUsageDescription`，而未限定網域或 `.local` 的主機則使用 `NSAllowsLocalNetworking`。[Apple 的 ATS 設定](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Android 前景服務在活動離開畫面後仍會繼續執行。它會發布進度通知，但受 Android 通知權限的限制。進度以位元組數表示，在得知總量前會將 `Total` 設為 -1。成功時會以不可分割的方式取代目的地檔案。`task.Pause()` 會保留部分檔案，當伺服器提供驗證器時 `task.Resume()` 會使用 HTTP 範圍請求，而 `task.Cancel()` 會移除部分檔案。

iOS 使用系統的背景 URLSession，在應用程式暫停時仍會繼續傳輸。應用程式會在啟動時重新連接其工作階段，並在確認背景完成前發布檔案。macOS 的傳輸在行程內執行。Apple 平台對暫停的下載使用原生的續傳資料，並將請求中繼資料保存在應用程式的私有儲存空間，直到最終結果儲存為止。無法續傳的伺服器會讓傳輸從頭開始。

在應用程式啟動時再次註冊 `OnDownloadUpdate`，即可看到進行中的工作與已儲存的結果。處理完最終結果後使用 `p.Task.Forget()`。Android 可能會停止服務，例如其前景傳輸時間到期時。應用程式隨後會收到 `DownloadInterrupted`。在 Windows、Linux、tvOS、watchOS 與網頁上，`Download` 會回傳 `ErrDownloadUnavailable`。
