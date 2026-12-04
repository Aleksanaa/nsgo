---
title: システム統合
description: ログイン時起動、書類とリンクを開く、共有の受け取り、QuickLook でのプレビュー、App Clips。
group: ビルドとリリース
order: 32
---

## ログイン時起動

`desktop.SetLaunchAtLogin(cx, on)` はプラットフォームのログイン起動機構にアプリを登録し、`desktop.LaunchAtLogin(cx, done)` はその状態を読み取ります。現行ツールがビルドした MSIX には無効状態のスタートアップタスクが自動的に含まれており、有効化するとユーザーの「スタートアップ アプリ」スイッチおよび管理者ポリシーが尊重されます。通常の Windows と Linux のインストールでは Run レジストリ値と XDG autostart エントリが使われます。macOS はバンドルされたアプリのネイティブログインサービスを使用します。

Flatpak は Background ポータルを要求し（ユーザーに同意を求める場合があります）、ホスト設定ファイルへのアクセス権は付与されません。後続の読み取りはネイティブの応答を待ちます。このポータルには読み取り専用のスタートアップ照会機能がないため、Flatpak での読み取りはこの実行中に確認された最後の応答（それ以前は false）のみを返し、アプリ外での変更を検知したり次回の実行時に設定を復元したりすることはできません。

外部でパッケージ化された Snap では、アプリ定義上で autostart ファイル名を宣言します。

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo はそのファイル名を `$SNAP_USER_DATA/.config/autostart` 配下に書き出し、snapd がアプリのラッパー経由でそれを起動します。`desktop.LaunchedAtLogin(cx)` はアプリが構築される前に、MSIX StartupTask アクティベーションを含めてログイン起動かどうかを判別します。

## ファイル形式

`file_types` はアプリが開くドキュメント形式を登録します。macOS では Finder、Dock、「このアプリケーションで開く」、Windows では Windows インストーラーまたは MSIX を通じてエクスプローラーの「プログラムから開く」、Linux では Debian・Arch・AppImage・Flatpak パッケージのデスクトップエントリ、iOS では「次で開く」に対応します。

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

Windows インストーラーはユーザーの既定アプリを上書きせずに「プログラムから開く」へアプリを追加し、アップグレード時とアンインストール時に登録を削除します。Linux は一般的な拡張子の MIME タイプを固定テーブルから割り当て、アプリ独自の未知の拡張子には shared-mime-info 定義とともに `application/x-<type id>` を与えます。代わりに既存の MIME タイプを指定するには `mime` を使います（テーブルにない拡張子を持つインポート済みタイプには指定が必要です）。AppImage を単体で実行しただけでは何も登録されません。デスクトップ統合ツールがエントリと定義をインストールします。

アプリは `desktop.OnOpenFiles` でファイルを受け取ります（Windows や Linux で起動中に再度別のファイルから起動された場合や、iOS シーンのドキュメントオープンも含みます）。アプリを起動させたファイルは最初のハンドラーが登録されるまで待機します。

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

iOS では、通常のドキュメントは元のファイル名のままアプリ所有の一時ファイルへインポートされます。ファイルプロバイダーの読み取りは UI スレッド外で調整され、ハンドラーが実行される前にセキュリティスコープが終了します。保持したい場合は `cx.DataDir()` へ移動してください。編集はコピー側に対して行われます。iOS はアプリのドキュメントアイコンを使用し、`icon` は macOS で適用されます。App Clips と tvOS パッケージではドキュメント形式は登録されません。ファイルオープンは `OnOpenLinks` とは分離されています。

`desktop.AddRecentFile(cx, path)` はユーザーが開いたドキュメントを記録します。macOS では Dock メニューと「ファイル › 最近使った項目」、Windows ではジャンプリストの「最近使ったもの」カテゴリー、Linux ではデスクトップの最近使ったファイル一覧に表示され、選択すると同じハンドラーに届きます。`desktop.ClearRecentFiles` はアプリの登録を削除し、Linux では共有ファイルの他アプリ側の履歴を保持しつつ、GTK の履歴設定も尊重します。

`desktop.SetDockMenu(cx, items)` はアプリアイコン上のアクションを設定します。macOS の Dock メニュー、Windows のジャンプリストタスク、Linux の Ubuntu Dock・Plasma・Dash to Dock（クイックリスト対応環境）のクイックリストに反映されます。Linux ではアプリの `id` に一致するインストール済みデスクトップエントリが必要で、サブメニュー、セパレーター、チェック済み項目、無効化項目を保持します。メニューはその設定を行ったスコープに属し、アプリの複数ウィンドウの中で最後に設定したものが上書きします。

## リンク

`url_schemes` は `myapp://settings` のようなアプリ独自のリンクを設定し、ブラウザー、他のアプリ、`open`、`start`、`xdg-open` からアプリを開けるようにします。macOS、iOS、Android アプリに加え、Windows インストーラーと MSIX パッケージ、および Debian・Arch・AppImage・Flatpak パッケージが持つ Linux デスクトップエントリがこれらを登録します。アンインストールすると削除されます。

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

アプリは起動中も含めて `desktop.OnOpenLinks` でこれらを受け取ります。Windows と Linux では 2 回目の起動時に実行中のアプリへリンクを渡して終了します。アプリを起動させたリンクは最初のハンドラーが登録されるまで待機します。誰でもこのようなリンクを作成でき、Windows と Linux ではハンドラーはアプリの起動時に渡されたあらゆる URL を受け取るため、リンクによって何かを変更する前にスキームを確認し、ユーザーに確認を求めてください。

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

iOS と Android では、`mobile.OnOpenLinks` が起動時および実行中のリンクを受け取ります。iOS シミュレーターでは `xcrun simctl openurl booted myapp://settings`、Android では `adb shell am start -a android.intent.action.VIEW -d myapp://settings` で開けます。テストでは `app.OpenLinks("myapp://settings")` でリンクを配信できます。

iOS のユニバーサルリンクには、`app_links: [links.example.com]` で明示的な HTTPS ホストを宣言してください。各ホストはスキーム、パス、ポート、IP アドレス、ワイルドカードを含まない DNS 名で指定し、小文字化され重複は拒否されます。ツールは Xcode 管理の署名を含め、フルアプリの Associated Domains エンタイトルメントに `applinks:<host>` を書き込みます。IPA 用プロファイルでもそれを許可する必要があります。App Clips は引き続き `app_clip.domains` の独立した `appclips:` 宣言を保持します。

各ホストは `https://<host>/.well-known/apple-app-site-association` でフルアプリを記載した `apple-app-site-association` ファイルを配信する必要があります。パッケージのメタデータだけではユニバーサルリンクは有効になりません。サーバー設定については [Apple の関連付け要件](https://developer.apple.com/documentation/xcode/supporting-associated-domains)を参照してください。シミュレーターのアドホック署名では制限された開発者エンタイトルメントが省略されるため、デリゲートテストだけでサーバー関連付けの検証が完結するわけではありません。

iOS では、`mobile.OpenedURL(cx)` が直近の App Clip 起動 URL、ユニバーサルリンク、またはカスタムスキーム URL を追跡し、ルートがマウントされる前の初期値も含めて取得できます。カスタムスキームの配信は引き続き `mobile.OnOpenLinks` にも届き、そのハンドラー実行時点で起動 URL の値は最新になっています。ファイルオープンは `OnOpenFiles` に留まり、起動 URL を上書きしません。Android と Web の起動 URL 対応は #1475 で別途追跡されています。

## Android App Links

`app_links` には、リンクを開いたときにフル Android アプリを起動する明示的な HTTPS ホストを指定します。

```yaml
app_links: [example.com, shop.example.com]
```

APK と App Bundle は各ホストに対して `autoVerify` 付きの browsable `ACTION_VIEW` フィルターを宣言します。スキーム、パス、ポート、ワイルドカード、IP アドレスを含まない DNS ホストを指定してください。`https://<host>/.well-known/assetlinks.json` でアプリのパッケージ ID と署名証明書のフィンガープリントを配信すると、Android はアプリへリンクをルーティングする前にその関連付けを検証します。ツール自体は関連付けファイルを公開しません。設定方法は [Android の検証ガイド](https://developer.android.com/training/app-links/verify-applinks)を参照してください。組み込み Android ホストでは独自のインテントフィルターを宣言し、受け取ったリンクを `NsgoView` へ転送します。

`mobile.OpenedURL(cx)` は初回のルート描画前から受け付けた起動 URL を読み取れ、実行中のアプリを別のリンクが開いたときにも更新されます。`mobile.OnOpenLinks` も引き続き受け付けた各リンクを受け取ります。ページ全体を使う Web アプリはブラウザー履歴やハッシュ変更を含めて現在のページアドレスを `mobile.OpenedURL` から読み取りますが、別ページ内にマウントされたアプリは親ページのアドレスを読み取りません。アプリ側からアドレスを書き換える場合は [`cx.AppURL`](../addresses.md) を使用してください。

## Android での共有の受け取り

Android の共有シートからアプリが受け取る MIME タイプを選択します。

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK および App Bundle ビルドでは、単一アイテムと複数アイテムの両方に対してこれらのタイプを登録します。各共有を受け取るには [`mobile.OnShared`](../services.md#リンクとファイルを開く) を登録してください。

パスベースのアドレスを使う Web アプリでは、`web.base` にデプロイ先ディレクトリ（`/` または `/my-app/`）を設定し、本番サーバーがアプリケーションルートに対して `index.html` を返すように構成してください。開発サーバーは HTML ナビゲーションリクエストに対してすでにこのフォールバックを提供しています。ディープリンクがリロードされた際も、アセットはその固定された HTML `<base>` からの相対パスのまま解決されます。[アプリケーションアドレス](../addresses.md)を参照してください。

## iOS での共有の受け取り

Share 拡張機能が受け入れる Uniform Type Identifiers を、URL およびテキストタイプを広範なファイルタイプより前に並べて宣言します。

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` と `dev` は Go 製の Share 拡張 `<id>.share` をアプリに同梱します。Xcode は実機実行時にこれに署名し App Group を登録します。IPA の場合は、`<id>` と `<id>.share` の両方で同じ App Group を有効にする必要があり、`sign.profile` と `sign.share_profile` でそれが許可されている必要があります。App Clips、tvOS、watchOS には Share 拡張はありません。

拡張機能は最大 128 アイテムかつ合計 512 MiB までのファイルを App Group へコピーし、共有シートを完了します。`mobile.OnShared` はアプリがアクティブな間、またはユーザーが次にアプリを開いたときにこれらのバッチを受け取ります。データは配信前に拡張機能やアプリが終了しても失われません。iOS には Share 拡張から親アプリをフォアグラウンドにしたり起動したりするための公式 API がないため、この受け渡しによってアプリが自動的に開くことはありません。

## App Clips

App Clip は、アプリをインストールしなくてもリンク、コード、または NFC タグから起動できる iOS アプリの軽量な一部です。`app_clip` を設定すると、表示するものだけをリンクできるように専用の main パッケージから iOS パッケージ内へ組み込みます。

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

クリップは起動に使われたリンクを `mobile.OpenedURL` で読み取り（別のリンクで再度開かれると更新されます）、コードが App Clip として動いているかどうかは `mobile.IsAppClip` で判別できます。システムがダウンロードできるクリップの上限は 15 MB（リンクからのみ開く設定で iOS 17 以降を対象にする場合は 100 MB）であり、これを超えると `build` がエラーにします。`ui` をリンクするクリップは約 11 MB になります。`dev -target ios_simulator -clip https://example.com/order?table=12` はそのリンクから開いた状態でシミュレーター上にクリップ単体を起動し、`-target ios` は iPhone 上で実行してリンクの QR コードを表示します（[設定] > [デベロッパ] > [Local Experiences] にリンクを追加し、カメラでスキャンしてください）。開発用シンボルによってクリップが QR サイズ制限を超える場合は `-release` を使用してください。Apple が App Clip への署名を許可しているのは個人チームではなく Apple Developer Program のチームのみです。

`dev -target ios` と `build -run -target ios` では、フルアプリ内にもクリップを含められます。Xcode はクリップを別ターゲットとして署名し、アプリを署名する前に埋め込みます。自動署名には、アプリとクリップ双方のプロビジョニングを含む認証済みの有料チームアカウントが Xcode に必要です。App Store 向けには、`<id>` で App Clips を有効にし、`sign.clip_profile` でクリップに署名し、各ドメインで `apple-app-site-association` ファイルを配信してください。リポジトリの `examples/appclip` は、クリップがテーブルで注文を行うカフェのサンプルです。

注文情報などのローカルデータをフルアプリへ引き渡すには、`app_clip` と並べて明示的なグループを設定します。

```yaml
apple:
  app_group: group.dev.example.hello
```

これにより、クリップとフルアプリはグループのコンテナ内で `cx.DataDir()` と `cx.Storage()` を共有します。クリップが書き込んだデータディレクトリ配下のファイルや Key-Value エントリは、フルアプリ起動時に利用できます。`cx.LogsDir()` もそのディレクトリに追従しますが、キャッシュは各バンドルが個別に保持します。Xcode 署名では両ターゲットにそのグループを要求し、プロファイルを使用する場合は両方の App ID で同じグループを有効にして `sign.profile` と `sign.clip_profile` で付与する必要があります。付与が欠けていると署名が拒否され、アクセスできないグループを指定すると起動が停止します。ホストが明示的にデータディレクトリを指定している場合はそちらが優先されます。

`apple.app_group` を指定しない場合、各バンドルは独自のサンドボックスストレージを保持します。この設定を有効にしても以前それらのサンドボックスに保存されていたデータは移行されず、ウィジェットのみのアプリは従来のストレージ場所を維持します。共有シークレットは平文ストレージではなくキーチェーンに保存してください。カフェのサンプルではクリップ側の注文を永続化し、フルアプリ側で表示しています。

クリップ内の明示的なユーザー操作から `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` を呼ぶと、StoreKit に対して対応するフルアプリを推奨表示するよう要求できます。`AppClipOverlayBottomRaised` は下部バー用の余白を空けます。戻り値の関数はその要求を閉じ、スコープのクリーンアップ時にも閉じられます。また古い要求から新しい要求を閉じることはできません。ネイティブ iOS App Clip 以外での呼び出しは何も行いません。推奨を読み込んで表示できるかどうかは App Store 側が判断するため、この呼び出しはオファーが表示されたかやインストールされたかは報告しません。フルアプリをインストールしなくてもクリップのタスクを完了できるように設計してください。[Apple のオーバーレイガイダンス](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## ウィジェットとライブアクティビティ

`build` と `dev` は、アプリのウィジェットとライブアクティビティを描画する拡張機能を Xcode の Swift コンパイラで自動的にコンパイルし、追加手順なしで macOS と iOS パッケージに組み込みます。iOS ではアプリとそのウィジェットで App Group を共有します。iPhone での `-run` では Xcode が両方に署名してグループを登録し、IPA の場合は `<id>` と `<id>.widgets` の両方でグループを有効にした上で、`sign.widgets_profile` で拡張機能に署名してください。Android のスタンドアロン APK と AAB には `widgets` から生成された App Widget プロバイダーとリソースが含まれ、ビルド済みの Java ランタイムがアプリビルド時の SDK や Java コンパイラなしでタイムラインを描画します。Android 16 ではライブアクティビティを Live Updates として表示し、拡張機能は不要です。設定と API については[ウィジェット](../widgets.md)および[ライブアクティビティ](../live-activities.md)を参照してください。
