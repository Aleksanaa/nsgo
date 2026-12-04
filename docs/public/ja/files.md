---
title: ファイルとストレージ
description: 写真やファイルを選んで保存し、同梱アセットを読み、設定とデータを保存し、クラウドで同期し、シークレットを保管する。
group: プラットフォーム機能
order: 67
---

## 写真とファイル

`cx.PickImages` はシステムの写真ピッカーを表示し、`core.PickedFile` で応答します。アプリはそのバイト、名前、種類、ピクセルサイズを読み取れます。`cx.TakePhoto` はプラットフォームにカメラがある場合にカメラを表示し、`cx.Env().CanTakePhoto` はカメラがあるかどうかを示します。macOS、Windows、Linux では、「写真を撮る」ボタン付きのスキャナーのカメラプレビューを表示します。`cx.ScanCode` はカメラプレビューを開き、最初に読み取ったコードで応答します。`ScanOptions.Kinds` で他の種類を指定しない限り QR コードを読み取り、ユーザーが閉じた場合は nil を返します。`cx.Env().CanScanCode` はプラットフォームにスキャナーがあるかどうかを示します。対象は、カメラ付きの macOS、iOS、Android デバイス、カメラ付きの Windows マシン、Camera ポータルと GStreamer の `pipewiresrc` がある Linux デスクトップ、`getUserMedia` と `BarcodeDetector` を持つブラウザーです。要求元のウィンドウが表示されている場合、macOS はシートを、Windows と Linux はウィンドウ上のモーダルを、Web はページ上のオーバーレイを表示します。macOS と iOS では `apple.info` に `NSCameraUsageDescription` を、Android では `android.permissions` に `CAMERA` を記述してください。Android、Windows、Linux は PDF417 以外のすべての種類を読み取ります。コードのテキストは信頼できない入力として扱ってください。

tvOS では、`PickImages` は画像なしで応答し、`TakePhoto` は `core.ErrNoCamera` を返します。NSGo は連係カメラのピッカーを提供しません。

テストでは、`nsgotest.App.PickImages`、`nsgotest.App.TakePhoto`、`nsgotest.App.ScanCode` が、選択と撮影については `nsgotest.ImagePick` レコードを、スキャンについては `nsgotest.CodeScan` レコードを受け取り、システム UI の代わりに応答します。これらのフックはヘッドレスでも、サポートされている `nsgo test -target` のホストでも動作します。`nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` を使うと、カメラのないターゲットにもカメラを持たせられます。

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` は任意の種類のファイルを選び、`cx.PickDirectories` はフォルダーを `fs.FS` として選び、`cx.SaveFile` はシステムの保存ダイアログを通じてファイルやバイトを保存します。どちらのピッカーも `Title`、`Button` のラベル、`Start` フォルダーを受け取り、`PickFilesOptions.TypesName` は種類メニューの名前を指定するので、アプリは自分の言語でピッカーを表示できます。これらはヒントであり、macOS、Windows、Linux は従いますが、iOS は `Start` のみに従い、Android と Web はまったく従いません。`cx.PickScreenColor` は、`cx.Env().CanPickScreenColor()` が true の環境で画面上の任意の位置の色を取得します。対象は macOS、Windows、デスクトップの Screenshot ポータルがある Linux、`EyeDropper` を持つブラウザーです。

`core.SaveOptions.Start` に既存の絶対パスのフォルダーを設定すると、macOS、Windows、Linux、iOS ではそこで保存ダイアログが開きます。ヒントが空または使用できない場合や、その他のターゲットでは、システムがフォルダーを選びます。

`core.SaveOptions.Accept` を設定すると、書き込みの前に選ばれた保存先を検証します。これはエンジンのゴルーチンで実行されます。エラーを返すと保存先には手を付けません。macOS、Windows、Linux のプロセス内 GTK チューザーでは、ダイアログが理由を表示し、ユーザーは別のパスを選べます。拒否の後にキャンセルすると、`saved == false`、拒否されたパス、エラーが報告されます。Android と Linux のデスクトップポータルでは、拒否するとその結果で保存が完了します。Android ではユーザーがフォルダーを選び、要求したファイル名を `name` クエリパラメーターに持つツリー URI が渡されます。承認後にドキュメントを作成し、成功時には新しいドキュメントの URI を報告します。チェックが 5 秒以内に応答しない場合、プラットフォームは書き込みを中止します。iOS と HarmonyOS は、チェックが必要な保存に対してエラーを報告します。Web には保存先のパスがなく、通常の保存フローを使います。

ヘッドレステストでは、`App.PickFiles`、`App.PickDirectories`、`App.SaveFile` が `nsgotest.FilePick`、`nsgotest.DirectoryPick`、`nsgotest.FileSave` レコードを受け取ります。同じレコードが `app.FilePicks`、`app.DirectoryPicks`、`app.Saves` にも入ります。

### 同梱アセット

ファイルをアプリの `resources/` ディレクトリに置き、Go から `cx.ReadAsset("asset:maps/level.bin", done)` で読み取ります。コールバックは読み取り後にエンジンのゴルーチンで `([]byte, error)` を受け取り、所有者がなくなるか再実行された場合は破棄されます。ファイルが見つからないことは `errors.Is(err, core.ErrAssetNotFound)` で判別します。読み取りはファイル全体をメモリに読み込みます。

## ストレージ

`cx.Storage()` はアプリのキーバリューストレージで、デバイス上に保持され、アプリのすべてのグラフで共有されます。読み取りは同期的で、計算の内側で読み取るとその計算が変更を購読します。`SetItem` はクォータ（`core.StorageQuota`、デフォルトは 5 MiB）を超えると `core.StorageFullError` を返します。これはユーザーのどのプログラムからでも読めるただのファイルなので、トークンやパスワードは代わりに [シークレット](#シークレット) に保存してください。

`cx.Store()` は基盤となるストアを返します。これは、プラグインを独自のゴルーチンで実行するホストのように、`core.RootOptions.Storage` で別のルートを作成するホスト向けです。そうすると両方のルートがアプリのエントリとデバイス上に保持される内容を共有します。これはストア全体であり、アプリが書いていないコードに `cx.ProvideStorage` が与えるパーティションではありません。

独自の永続化を提供するホストは、`core.StorageBackend` を渡して `core.NewStore(backend)` を呼び出します。`Load() (map[string]string, error)` は一度だけ読み込み、`Write(core.StorageChange)` は変更を順番に受け取ります。`change.Op`（`core.StorageSet`、`core.StorageRemove`、`core.StorageClear`）で分岐し、`change.Key` と `change.Value` を使います。メモリ内だけに保持するストレージには `nil` を渡します。

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` はキーを一覧し、`RemoveItem` は 1 つを削除し、`Clear` はストレージを空にします。`cx.DataDir()` と `cx.CacheDir()` は、キーバリューストレージでは小さすぎるファイル用のアプリのフォルダーを返します。`cx.LogsDir()` はログファイル用のプラットフォームのディレクトリを返し、`Scope.ProvideStorage` はサブツリーに独自のパーティションを与えます。

`app_clip` と明示的な `apple.app_group` が設定されている場合、iOS の App Clip とそのフルアプリはこれらのデータとストレージの場所を共有します。キャッシュは別々のままです。グループを有効にしても既存のサンドボックスデータは移行されません。設定と署名については [App Clip のストレージ](building/integration.md#app-clips) を参照してください。

HarmonyOS では、`os.ReadFile`、`os.WriteFile`、`os.Rename` などの Go のファイル操作は、これらのディレクトリと `os.TempDir()` の下で動作します。相対パスは files ディレクトリを起点とします。アドバイザリファイルロックとシンボリックリンクは利用できません。

### ユーザーのフォルダー

`desktop.UserDir(cx, desktop.DownloadsDir)` はユーザーのフォルダーの 1 つ（`DocumentsDir`、`DownloadsDir`、`DesktopDir`、`PicturesDir`、`MusicDir`、`VideosDir`）のパスを返します。毎回システムに問い合わせるため、ユーザーが移動したフォルダーにも追従します。macOS ではホームディレクトリ内のフォルダー（ビデオは `Movies`）、Windows では OneDrive のものを含む既知のフォルダー、Linux では XDG ユーザーディレクトリです。フォルダーがまだ存在しない場合もあります。スマートフォン、Web、HarmonyOS にはアプリがパスで到達できるそうしたフォルダーがなく、Linux でも `user-dirs.dirs` に記載のないフォルダーは同様です。その場合 `UserDir` は `core.ErrUserDirUnavailable` を返すので、アプリは代わりに `cx.PickDirectories` や `cx.SaveFile` でユーザーに尋ねます。

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

テストがユーザーのフォルダーを受け取ることはありません。各フォルダーはテストの一時ディレクトリ内の空のディレクトリになり、`nsgotest.UserDirs(map[core.StandardDir]string{…})` で固定でき、指定しなかったフォルダーは利用不可になります。

### クラッシュレポート

ネイティブのリリースビルドは、Go のクラッシュトレースを `cx.LogsDir()/crashes` の下に保存します。Apple はキャッチされなかった Objective-C 例外を、Android はキャッチされなかった Java 例外を、Windows はトップレベルフィルターに到達した SEH 例外を記録します。次回起動時に `cx.CrashReports()` で保留中のレポートを一覧します。各レポートは、それを生成したバージョン、ビルド、プラットフォームを示します。`Open()` を呼び出して診断テキストを読み、リーダーを閉じてから、アプリが処理を終えたら `Acknowledge()` を呼び出してレポートを削除します。これらのファイル操作はゴルーチン上で実行してください。

## ディスク容量

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` は `cx.DataDir()` を含むボリュームを非同期に問い合わせ、エンジンのゴルーチンでコールバックします。`Total` はシステムが報告する容量、`Available` はユーザーが要求した操作にアプリが使える容量、`Opportunistic` はキャッシュやプリフェッチに使える容量です。3 つともバイト単位です。システムがその値を報告する場合、`Available` には必要に応じてシステムが回収する領域も含まれます。空き容量の値が 1 つしかないプラットフォームでは、その値を両方のフィールドに返します。Web では、`Total` はブラウザーが推定したそのオリジンのストレージクォータで、`Available` はその未使用分です。サービスが利用できない場合は `core.ErrDiskSpaceUnavailable` を返します。

Apple のビルドでは、`nsgo.yaml` の `apple.privacy.accessed_apis` で `NSPrivacyAccessedAPICategoryDiskSpace` を宣言する必要があります。書き込み前に空き容量を確認したり、容量が少ないときにユーザーが観察できる変更としてファイルを解放したりするには `E174.1` を宣言します。ユーザーに空き容量を表示するには `85F4.1` を宣言します。アプリは、取得した値の使用と共有に関する Apple の制限に従う必要があります。このカテゴリーのないビルドは `core.ErrNotDeclared` を返します。[Apple が承認している理由](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

テストでの応答は `nsgotest.DiskSpace(space, err)` で設定します。

## クラウドストレージ

`cloud` パッケージは、小さなキーバリューのエントリ（`cloud.Get`、`cloud.Set`、`cloud.Delete`、`cloud.Keys`）と、より大きなファイルやセーブのスナップショット（`cloud.ReadFile`、`cloud.WriteFile`、`cloud.DeleteFile`、`cloud.ListFiles`）をデバイス間で同期します。macOS と iOS では iCloud Key-Value Store と ubiquity ドキュメントコンテナ、Android では Google Play Games の Saved Games を使います。

すべての操作はエンジンのゴルーチンでコールバックを呼び出し、`cx` が破棄されている場合はスキップします。`cx.Env().CanUseCloudStorage()` はクラウドストレージが利用可能かどうかを報告します。ユーザーがサインアウトしている場合、エンタイトルメントがない場合、またはプラットフォームにネイティブのクラウドバックエンドがない場合（Windows、Linux、Web）、すべての呼び出しは `cloud.ErrUnavailable` を返し、書き込みを黙って捨てることはありません。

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

`cloud.WatchChanges` と `cloud.OnConflict` は、他のデバイスからの外部変更とバージョンの競合をエンジンのゴルーチンで届け、`cx` が破棄されると自動的に後始末します。競合しているファイルを読み取ると `*cloud.ConflictError`（`errors.Is(err, cloud.ErrConflict)` に一致）が返ります。

`nsgo build` で Apple の iCloud エンタイトルメントを有効にするには、`nsgo.yaml` に `cloud:`（または `icloud:`）セクションを追加します。

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

署名プロファイルは、要求する iCloud の機能を許可している必要があります。macOS ではプロビジョニングプロファイルがある場合にのみ iCloud が許可されるため、iCloud を含むのは Mac App Store ビルド（`sign.macos_profile`）だけです。Developer ID ビルドでは警告とともに省かれます。Android では、クラウドストレージにはアプリ内の Play Games Services v2 SDK と、サインイン済みのプレイヤーが必要です。

Steam のようなデスクトップストアでは、Steam Auto-Cloud が追加のコードなしで `cx.DataDir()` を直接同期します。ローカルのセーブファイルはそこに書き続け、ディレクトリの同期は Steam に任せてください。

テストでは、`nsgotest` が各アプリに独立したメモリ内のクラウドストアを与えます。`nsgotest.CloudAvailable` または `app.SetCloudAvailable` で利用可否を切り替え、`app.SimulateCloudChange` で他のデバイスからの外部更新をシミュレートし、`app.SimulateCloudConflict` で競合の解決をテストします。

## シークレット

`cx.Secrets()` はアプリのセキュアストアで、リフレッシュトークン、API キー、パスワード用です。アカウントごとに文字列を `Get`、`Set`、`Delete` し、プラットフォームがそれを保護します。存在しないアカウントは `("", false, nil)` として読み取られます。Web のようにプラットフォームにセキュアストアがない場合、すべての呼び出しが `core.ErrSecretsUnavailable` を返します。NSGo が通常のストレージにフォールバックすることはありません。キーチェーンがユーザーに確認する場合のように、システムが呼び出しを待たせることがあるので、エンジンのゴルーチンの外で呼び出し、結果は `cx.Post` で戻してください。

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

| プラットフォーム | シークレットの保存場所 |
| --- | --- |
| macOS | ログインキーチェーンの汎用パスワード。`kSecAttrService` がサービス、`kSecAttrAccount` がアカウント |
| iOS、tvOS、watchOS | キーチェーンの汎用パスワード。方式は同じ |
| Windows | 資格情報マネージャーの汎用資格情報で、ターゲットは `service/account`、最大 2560 バイト |
| Linux | `service` と `account` 属性を持つ Secret Service（GNOME Keyring、KWallet）のアイテム。セッションで何も動いていない場合は利用不可 |
| Android | Android Keystore の AES キーで暗号化し、アプリのプライベートファイル内、バックアップ対象外に保存。読み取りでは、`expo-secure-store` が `SecureStore` の `SharedPreferences` に暗号化して保存した値にもフォールバック |
| WeChat ミニプログラム | プラットフォームによる暗号化ストレージ（`encrypt: true` を付けた `wx.setStorage` / `wx.getStorage`、基礎ライブラリ 2.21.3 以上）。それより古い基礎ライブラリでは利用不可 |
| Web、その他のミニプログラム | 利用不可（`core.ErrSecretsUnavailable`）。ブラウザーには OS が保護するクライアント側のシークレットストアがなく（Web のセッションはサーバーが設定する `HttpOnly` Cookie に保持してください）、QQ、Alipay、Douyin のミニプログラムには暗号化ストレージがありません |

サービスはデフォルトでアプリの ID（`core.App().ID`）です。他のフレームワークから移行するアプリは、そのフレームワークが書いたアイテムを `Service`、Apple プラットフォームでは `AccessGroup` と `Accessible` で指定することで、ユーザーのサインイン状態を維持できます。Android では、`Service` に `expo-secure-store` の `keychainService`（デフォルトは `"key_v1"`）を設定すると、それが `SharedPreferences` に暗号化した値を読み取れます。書き込みまたは削除すると、移行元のエントリはクリアされます。iOS では、`core.SecretAfterFirstUnlock` によってバックグラウンド処理が端末のロック中でもアイテムを読み取れるようになり、`ThisDeviceOnly` のアクセシビリティを指定するとバックアップから除外されます。macOS では、`AccessGroup` を指定するとアイテムがデータ保護キーチェーンに移動します。これには、`keychain-access-groups` エンタイトルメントにそのグループを列挙したチームによって署名されたビルドが必要で、Mac App Store ビルドと Developer ID ビルドの両方について `nsgo.yaml` の `macos.entitlements` で設定します。

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` はアプリのシークレットをメモリ内の `App.Secrets` に保持し、`nsgotest.Secrets` でいくつかのシークレットを持った状態からテストを始められるので、テストがマシンのキーチェーンに触れることはありません。
