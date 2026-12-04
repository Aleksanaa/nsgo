---
title: ネットワーク
description: ネットワークの状態を追い、メインの goroutine の外でデータを読み込み、ローカルサービスを探し、バックグラウンドでダウンロードする。
group: プラットフォーム機能
order: 68
---

`cx.Env().Network()` は、システムに使用可能な経路があるか（`Online`）、そしてシステムがその経路を従量制または高コストとみなしているか（`Expensive`）を報告します。バインディングは他の環境値と同様にこれに追従します。`cx.OnNetworkChange(func(core.Network))` は、スコープが生きている間、変化のたびにエンジンのゴルーチンでハンドラーを呼び出します。システムの経路は、特定のサーバーが応答するかどうかについては何も示しません。接続状態を報告できないターゲットではデフォルトでオンライン、コストが不明な場合はデフォルトで false になります。

オフライン時の動作をテストするには、`nsgotest.Environment` または `App.SetEnvironment` で `core.Environment{Network: &core.Network{Online: false}}` を設定します。

Go 自身の `net/http` は、システムの TLS とプロキシ設定を使って、すべてのターゲットでリクエストを行います。シグナルはエンジンのゴルーチンに属するため、別のゴルーチンからのレスポンスは `cx.Post` を通じてシグナルに届けます。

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

`cx.Post` は、シグナルを設定できるグラフのゴルーチンで関数を実行します。Android ではマニフェストがインターネット権限を要求し、画像のダウンロードは自動的にディスクにキャッシュされます。

`core.NewResource` は、ソースから読み込む値に対して同じことを行います。フェッチャーは独自のゴルーチンで実行され、ソースが変わると再度読み込みます。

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

`items.Get()`、`items.Err()`、`items.Loading()` はバインディングが追従するシグナルです。新しいクエリは `ctx` を通じて実行中のリクエストをキャンセルするので、遅れて届いた応答が新しい応答を置き換えることはありません。`items.Refetch()` は再試行し、読み込み中は直前のリストを保持します。`items.Mutate` は楽観的更新のために値をすぐに設定します。

`core.Suspense` は、コンテンツが読み取るリソースが最初の値を読み込んでいる間フォールバックを表示するので、画面ごとに読み込み中フラグを持つ必要はありません。

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

待機中もコンテンツはマウントされたまま非表示になっているので、値が届くとすぐに表示されます。再フェッチの間は、直前の値で表示されたままです。

## ローカルサービスの検出

macOS、iOS、Android、Windows、Linux では、`cx.AdvertiseService` が待ち受けポートと TXT 属性を公開します。`cx.BrowseServices` は、解決されたサービスをホスト、ポート、TXT 属性とともに報告します。`Host` は DNS ホスト名または IP アドレスです。サービスがいなくなると、コールバックは `Removed` が設定された状態でそのサービスを再び受け取ります。プラットフォームの対応状況は `cx.Env().CanDiscoverServices()` で確認します。どちらの呼び出しも停止関数を返し、スコープが破棄されると終了します。プラットフォームのエラーはエンジンのゴルーチンで非同期に報告されます。Linux は Avahi を使い、デーモンが利用できない場合はエラーを報告します。

Apple プラットフォームの Bonjour では、`nsgo.yaml` でサービスの種類を宣言し、ローカルネットワークへのアクセスの理由を説明します。権限の確認ダイアログはシステムが管理し、ユーザーの選択を記憶します。

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android は `NsdManager` を使います。Android 12 以前と、T Extensions 7 より前の Android 13 では、Wi-Fi での検出に `CHANGE_WIFI_MULTICAST_STATE` が必要です。スタンドアロンビルドはこの権限を宣言します。NSGo を Android ホストに埋め込む場合は、それらのデバイス向けにホストのマニフェストに追加してください。Android の生の TXT API（API 37 または T Extensions 22）がないデバイスでは、公開する TXT の値は有効な UTF-8 でなければなりません。ブラウズでは生の TXT 値が保持されます。Android ホストが API 37 以上をターゲットにする場合、Android 17 以降では `ACCESS_LOCAL_NETWORK` を宣言して要求する必要があります。

ヘッドレステストでブラウズ結果を与えるには `nsgotest.LocalServices` を使います。

## バックグラウンドダウンロード

`cx.Download` と `cx.OnDownloadUpdate` は、スタンドアロンの iOS アプリと macOS アプリ、および Android で使います。埋め込まれた Apple のビューには転送のホストがありません。Android アプリは `nsgo.yaml` で `android.background_downloads: true` を有効にします。ダウンロードは、アプリが表示されている間にユーザーの操作から開始してください。保存先には、アプリが書き込める既存の親ディレクトリを持つ絶対パスを使います。

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

転送は GET を使い、任意のリクエストヘッダーを受け付けます。`CertificatePEM` でサーバーのリーフ証明書をピン留めしない限り、通常の HTTPS 信頼ストアを使います。ピン留めした場合も、ホスト名の一致と有効な証明書が必要です。サービスはその URL からの成功レスポンスを必要とするため、最終的な URL を使ってください。

Apple では、公開ホスト名での自己署名証明書には、そのホストに対する App Transport Security の例外を `apple.info` に記述する必要があります。それでも転送では、ピン留めした証明書との完全一致、ホスト名、有効性が確認されます。ローカルの NAS への接続には、アクセスの理由を説明する `NSLocalNetworkUsageDescription` も必要で、修飾されていないホストや `.local` のホストには `NSAllowsLocalNetworking` を使います。[Apple の ATS 設定](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Android のフォアグラウンドサービスは、アクティビティが画面から離れた後も続きます。Android の通知権限に従って、進行状況の通知を表示します。進行状況はバイト数で表され、合計が分かるまで `Total` は -1 になります。成功すると保存先がアトミックに置き換えられます。`task.Pause()` は途中までのファイルを保持し、`task.Resume()` はサーバーがバリデーターを提供する場合に HTTP の範囲指定を使い、`task.Cancel()` は途中までのファイルを削除します。

iOS は、アプリがサスペンドされている間も転送を続けるシステムのバックグラウンド URLSession を使います。アプリは起動時にセッションに再接続し、バックグラウンドの完了を確認応答する前にファイルを公開します。macOS の転送はプロセス内で実行されます。Apple プラットフォームでは、一時停止したダウンロードにネイティブの再開データを使い、最終結果が保存されるまでリクエストのメタデータをアプリのプライベートストレージに保持します。再開できないサーバーの場合は、転送を最初からやり直します。

アクティブなタスクと保存された結果を確認するには、アプリの起動時に `OnDownloadUpdate` を再度登録します。最終結果を処理したら `p.Task.Forget()` を使います。Android は、例えばフォアグラウンドでの転送時間の上限に達したときなどに、サービスを停止することがあります。その場合アプリは `DownloadInterrupted` を受け取ります。Windows、Linux、tvOS、watchOS、Web では、`Download` は `ErrDownloadUnavailable` を返します。
