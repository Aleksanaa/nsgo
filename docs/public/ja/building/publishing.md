---
title: 公開とアップデート
description: GitHub と itch.io で公開し、リリースチャンネルと段階的ロールアウトでアプリを自動更新する。
group: ビルドとリリース
order: 36
---

## GitHub での公開

ビルドに macOS、Windows、Linux ターゲットが含まれる場合、`dist/releases` には `install.sh` と `install.ps1` も出力されます。これらは `release.github` で指定された GitHub リポジトリ（未指定時はアプリの Git リモート `origin`）のリリースからアプリをインストールします。どちらも存在しない場合、`build` はこれらを出力せず、その旨を表示します。`miniprogram/` を除くトップレベルのファイルを `v<version>` タグのリリースにアップロードしてください（`release.tag_prefix` で `v` を変更でき、スクリプトはそのプレフィックス内の URL 予約文字をエンコードします）。

```sh
gh release create v1.2.0 dist/releases/*.*
```

ユーザーはビルド時に出力される次の 1 行のコマンドでアプリをインストールまたはアップデートできます。

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

macOS ではスクリプトがディスクイメージから `/Applications`（書き込めない場合は `~/Applications`）へアプリをコピーします。Linux では `sudo` 経由で `pacman` により Arch パッケージを、なければ `apt-get` または `dpkg` により Debian パッケージをインストールします。Windows ではインストーラーをサイレント実行し、既存のアプリがある場所へインストールします。いずれも事前にチェックサムでファイルを検証します。`HELLO_VERSION=1.1.0` のように大文字のアプリ名を使った `<NAME>_VERSION` で別バージョンをインストールでき、`<NAME>_DOWNLOAD_URL` でミラーからダウンロードできます。

## itch.io での公開

`nsgo.yaml` で `itch.project` に itch.io ゲームの `owner/game` スラッグを設定します。チャンネル名を上書きするには、`itch.channels` をビルドターゲットごとに指定します。デフォルトは Web が `html5`、macOS が `osx-<arch>`、Windows が `windows-<arch>`、Linux が `linux-<arch>` です。

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

CI のシークレットとして `BUTLER_API_KEY` を設定した状態で、ターゲットをビルドしてアップロードします。

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

`-output` や `-version` を上書きする場合は両方のコマンドで同じ値を指定してください。アップロードは各ターゲットのパッケージディレクトリを対象とし、itch.io のバージョンをビルドのバージョンに設定します。NSGo は `PATH` 上の `butler` を使用するか、バージョン固定のコピーを itch.io からダウンロードします。最初の Web アップロード後、itch.io のゲーム種別を HTML に設定し、アップロードをブラウザーでプレイ可能としてマークしてください。[Butler ドキュメント](https://itch.io/docs/butler/pushing.html)

## アップデート

`updates` はプラットフォームおよびユーザーがアプリを入手したチャンネルに応じた方法でアプリ自身を最新に保ちます。

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` はファイルを書き出さずに鍵ペアを標準出力へ出力します。公開鍵は `updates.key` に設定してコミットし、秘密鍵はリポジトリに含めずパスワードマネージャーとリリースビルド環境の `NSGO_UPDATES_KEY`（GitHub Actions シークレットなど）に保管してください。各 direct ビルドは秘密鍵でインストーラーに署名し、その隣に [Sparkle](https://sparkle-project.org) 形式のフィード `appcast-<target>.xml` を書き出します（アプリはこれを `feed` 配下から読み取ります）。appcast はインストーラーと一緒にアップロードしてください。秘密鍵がない場合、macOS と Windows は署名済みインストーラーしかインストールしないため `build` は macOS・Windows 用の appcast を出力せず、Linux と Android アプリは未署名の appcast を読むとパッケージをインストールする代わりにリリースページを開きます。

`-release-notes notes.md` を指定すると、チェンジログの該当セクションなどのリリースノート用 Markdown ファイルが各 appcast に含められます（ファイル内の生 HTML は除いた上で HTML としてレンダリングされます）。Sparkle と WinSparkle はアップデートダイアログ内にこれを表示し、Linux と Android のプロンプトではバージョン名の下に最大 1,500 文字のテキストとして表示します。アプリ側では `core.UpdateCheck.Notes` として読み取れます。

| ターゲット | direct ビルドのアップデート方法 |
| --- | --- |
| macOS | `build` がアプリに組み込む Sparkle が毎日確認し、新バージョンを提案し、ディスクイメージをダウンロードして署名を検証し、インストールしてアプリを再起動します。デフォルトのアプリメニューには「アップデートを確認…」が含まれ、独自メニューを設定するアプリは `updater.Check` で追加できます |
| Windows | 実行ファイルの隣にある WinSparkle が、起動時にアプリが表示している言語（WinSparkle が対応している場合）で同じ処理を行い、インストーラーをサイレント実行して新バージョンを起動します |
| Linux, Android | アプリが appcast を読み込み、ユーザーがアップデートを選択すると署名済みパッケージを直接ディスクへストリーミングダウンロード・検証し、進捗（`updater.Status` およびプラットフォームのタスク進捗インジケーター）を報告した上で、`pkexec dpkg`、`pkexec pacman`（`.pkg.tar.gz`/`.pkg.tar.zst`）、アトミックな AppImage 置換（Linux では再起動）、または Android のパッケージインストーラーで導入します。これら以外の形式や未署名 appcast の場合は代わりにリリースページを開きます |
| iOS | アプリが App Store に問い合わせてアップデートを確認し、App Store 上の該当ページを案内します |

公開されたスタンドアロン Web アプリでは、`updater.Check(cx)` が実行中のリリースと最新の `nsgo.json` を比較し、確認後にリロードを提案します。同じバージョンラベルのままビルドファイルが変化した場合も検出します。appcast 鍵は不要ですが、明示的な `none`/`steam` チャンネルでは引き続きチェックが無効になり、組み込みホストではホスト側がリロードを管理します。ミニプログラムはプラットフォームのアップデートマネージャーを使用し、ダウンロードされたアップデートの準備が整った後にのみ再起動します。これらのターゲットはアプリがアップデーターを呼んだときにチェックを行い、ミニプログラムのダウンロード／チェックタイミングはホスト側に属します。また自動チェック設定のセッターは公開しません。カスタムの `cx.CheckForUpdates` ハンドラーでは、バージョンラベルが欠落している可能性のある準備済みアップデートに対して `UpdateCheck.Restart` を使用します。

### チャンネル

チャンネルは誰がアプリをアップデートするかを決定します。`-channel` は 1 回のビルドに対して `updates.channel` を上書きするため、1 つのプロジェクトからそれぞれ向けにビルドできます。

| チャンネル | 対象 | パッケージの振る舞い |
| --- | --- | --- |
| `direct` | GitHub、Web サイト、Homebrew cask、winget（リリース自身のファイルをインストールする経路） | 上記の方法で自己アップデートします |
| `store` | App Store、Mac App Store、Microsoft Store、Google Play、Flathub などのストア | [ストアパッケージ](stores.md)となり、自己アップデーターを持ちません。iOS と macOS は鍵なしで自身の App Store に問い合わせ、Google Play からのインストールでは Play のネイティブアップデートフローを使用できます |
| `steam` | Steam | Steam がアップデートする[デポディレクトリ](stores.md#steam-デポ)を生成します |
| `none` | Linux ディストリビューションやアプリを再パッケージ化する配布者 | 何もチェックしません |

ストアは自己アップデートするアプリをリジェクトするため、必ず direct ではなく `store` ビルドをアップロードしてください。macOS または Windows のインストーラーを含む各 direct リリースでは、Homebrew cask（`dist/releases/homebrew/<name>.rb`：ビルドされたディスクイメージの `auto_updates true`、チェックサム、ダウンロード URL、およびアプリの各[コマンド](installers.md#コマンド)への `binary` リンクを宣言）と winget マルチファイルマニフェスト（`dist/releases/winget/<id>.yaml`、`<id>.installer.yaml`、`<id>.locale.en-US.yaml`：ビルドされた NSIS インストーラー用）も書き出されます。システムがどこからインストールされたかを判別できる場合、アプリ側でもそれをチェックします。別ストアからの Android アプリ、Flatpak や Snap、TestFlight ビルドではアップデートをそのストアに委ねます。Google Play インストール版で手動の `updater.Check` を実行すると、許可されている場合に Play In-App Updates へ即時フローの提示を要求し、同意・ダウンロード・インストール・再起動は Play が処理します。開発ビルドではこのフローに入りません。スタンドアロン Android パッケージには SDK がバンドルされ、[組み込みホスト](../embedding.md#android)では Gradle 経由で提供します。

### アプリからの確認

`updater.Check(cx)` は *アップデートを確認…* メニュー項目と同様に確認を行い、見つかったものを表示します。`updater.CheckInBackground(cx)` はより新しいバージョンが見つかった場合のみ表示し、`updater.CheckDaily(cx)` はそれを 1 日最大 1 回まで行います。`updater.Status(cx)` は Linux と Android でダウンロードとインストールのライブ進捗を読み取ります。`automatic` が有効な間、Linux、direct Android ビルド、Apple App Store ビルドでは起動時とユーザーがアプリに戻ってきたときにその方法でチェックを行い、オフラインなどで失敗した場合は 1 時間後に再試行します。開発ビルドはアップデートしません。Steam ビルドではこれら 3 つの関数は何もしません。

`updater.CapabilityOf(cx)` はネットワークリクエストなしでこのコピーがどのようにアップデートされるかを報告します（`ManagedSelf`、`ManagedPage`、`ManagedDevelopment`、`ManagedChannel`、`Store` 名付きの `ManagedStore`、または `ManagedUnavailable`）。開発ビルド、無効化されたチャンネル、またはストア経由のインストールでは、チェック時に理由固有の説明が生成されます。`core.UpdateCheck.Err` は不正なフィードや読み込めないバンドルアップデーターなどの失敗専用です。

バインディング内で `updater.Status(cx)` を読み取ると、`Capability`、`AutomaticChecks`、`AutomaticDownloads`、`Available`、`Notes`、`LastCheck`、さらに Linux と Android ではアップデートの `Phase`、`Loaded`、`Total`（プログレスバー用の `Fraction()`）に追従できます。`updater.SetAutomaticChecks(cx, on)` はユーザーの選択を永続化し、実行時に日次スケジューラーを変更します。Sparkle と WinSparkle は独自に設定を保持し、Linux、Android、iOS はプライベートストレージパーティションに選択を保存します。`updater.SetAutomaticDownloads(cx, on)` は macOS のみでサポートされ、デフォルトは `updates.automatic_downloads` です。他のプラットフォームでは false を返し、セッターは無視されます。非対応および外部管理のビルドでは両設定とも false を報告します。WinSparkle は更新検出コールバック後に appcast を読み取って検出したアップデートのメタデータを報告しますが、インストールの制御は引き続き自身で行います。Linux は起動時に Debian または Arch パッケージの所有権と AppImage の識別を行い、それらは `ManagedSelf` を報告し、その他の未パッケージ化コピーはチェック前に `ManagedPage` を報告します。
