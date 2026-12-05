---
title: ビルド
description: すべてのターゲット向けにアプリのリリースパッケージをビルドし、配布するファイルを見つける。
group: ビルドとリリース
order: 30
---

```sh
go tool nsgo build
```

`build` は、`nsgo.yaml` に記載された各ターゲット向けにシンボルを strip したリリース用パッケージを `dist/<name>-<version>-<target>` に書き出します。出力物は `.app`、`.ipa`、`.apk`、Windows や Linux 向けのディレクトリ、または Web サイトになります。`-target` フラグでターゲット一覧を上書きでき、`all` を指定すると Go と Xcode だけでビルドできるすべてのターゲットが対象になります。Android NDK がインストールされている場合は `android_x64` を、[ミニプログラム](../extensions.md)向けには `miniprogram` または `miniprogram_wechat`・`miniprogram_qq`・`miniprogram_alipay`・`miniprogram_douyin` を個別に、[ミニゲーム](../extensions.md)向けには `minigame` または `minigame_wechat`・`minigame_douyin` を個別に、[HarmonyOS](../extensions.md) 向けには `harmonyos` を指定してください（いずれも実験的）。`-run` を付けると、現在のマシン向けにビルドされたパッケージを起動するか、`-device` で選んだ iPhone、シミュレーター、または Android デバイスにインストールします。

配布用の成果物はすべて `dist/releases` にまとめられます。確認すべきディレクトリはここだけです。

| `dist/releases` 内のファイル | 内容 |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | macOS、Windows、Linux 用の[インストーラー](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate および互換ランチャー向けの差分更新制御ファイル |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | ストアまたは実機配布向けの iOS、tvOS、Android パッケージ |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz`, `flatpak/` | `store` ビルドの[ストアパッケージ](stores.md) |
| `install.sh`, `install.ps1` | [GitHub リリース](publishing.md#github-での公開)からアプリをインストールするスクリプト |
| `appcast-<target>.xml` | アプリの[アップデート](publishing.md#アップデート)が読み込むフィード |
| `homebrew/<name>.rb`, `winget/` | 直接配信用の [Homebrew cask および winget マニフェスト](publishing.md#チャンネル) |
| `*-web.zip` | 展開してそのまま配信できる Web サイト |
| `miniprogram/<platform>/` | 各プラットフォームの開発者ツールからアップロードするミニプログラムプロジェクト |

各ファイルは `hello-1.2.0-windows-x64-setup.exe` のように `<name>-<version>-<system>-<arch>` の形式で命名されるため、ユーザーはリリースページで自分の環境に合ったファイルをすぐに見つけられ、隣には `.sha256` チェックサムも置かれます。別バージョンのビルドを実行するとこのディレクトリはいったん空になり、同じバージョンのビルドは別マシンで実行したものも含めて同じディレクトリに追加されます。シミュレーターや watchOS のパッケージはそれぞれの `dist/<name>-<version>-<target>` ディレクトリに留まります。

Web サイトには、元のモジュールより小さい場合に `.wasm.br` と `.wasm.gz` も含まれます。事前圧縮ファイルをサポートするホストでは有効化してください。元の `.wasm` URL に対して `Content-Type: application/wasm`、対応する `Content-Encoding`、および `Vary: Accept-Encoding` ヘッダー付きで配信します。元のモジュール自体は任意の静的ホストで動作します。セマンティック見出し、ブラウザーリンク、ページごとのメタデータ、CDN 読み込みについては[Web での公開](../web.md)で解説しています。

## ターミナル

`go tool nsgo dev -target tui` でインタラクティブなターミナル上でアプリを実行できます。`go tool nsgo test -target tui` は 1 テストプロセスにつき 1 アプリとして `nsgotest.Main` 経由でテストを実行します。サイズはターミナル側が決めるため、1 セルは 8 × 16 レイアウトポイントに相当します。アプリケーションのスタイルは明示的に指定してください。各コンポーネントは通常の形式とサイズを保ちます。`examples/tui` にフィールド、ボタン、ショートカット、リサイズの例があります。

コンソール実行ファイルをビルドするには、`go tool nsgo build -target tui_macos_arm64`、または対応する `tui_macos_x64`、`tui_windows_arm64`、`tui_windows_x64`、`tui_linux_arm64`、`tui_linux_x64` を指定します。`tui` ビルド／チェックグループにはこれら 6 つすべてが含まれ、`all` にも含まれます。各パッケージディレクトリには実行ファイルとリソースが収められ、GUI インストーラーは含まれません。6 つすべてが Go 単体でビルドできます。ただし、macOS のライブラリを宣言したパッケージをリンクする macOS 向けターミナルビルドは、Mac ではそれらにアドホック署名を行い、それ以外のホストでは公開されたまま同梱するため、arm64 のライブラリは署名済みである必要があります。

このバックエンドは、セル単位のテキスト、背景色、実線ボーダー、クリッピング、スクロール、フォーカス、テキスト編集をサポートします。フォントと色はターミナルの設定を使用し、Mac を含め `mod` は Control になります。Ctrl+C はエディター内ではコピーとして動作し、キーバインドやエディターが処理しない場合は終了します。ブラケットペースト（bracketed paste）はショートカットを発火させずにテキストを挿入し、クリップボードはプロセス内に限定されます。キャンバス、画像、メディア、ネイティブホストコンポーネント、システムメニュー／アラート、アニメーション、ズーム、双方向シェイピング（bidirectional shaping）、先頭／中央の省略記号、システムクリップボードとの連携はまだ実装されていません。GUI アプリケーションに組み込むターミナルコントロールは引き続き `base/terminal` です。

`nsgo dev` がターミナルを占有している間、ツールおよびアプリケーションの診断ログは `.nsgo/tui.log` に出力されます。終了するとシェルに戻る前に画面、カーソル、ターミナルモードが復元されます。ターミナルのテストスクリーンショットはエミュレーターをキャプチャするのではなく固定のポータブルフォントでセルをラスタライズするため、その書体にない Unicode グリフについてはテキストアサーションを使用してください。

## ライセンス表記

`nsgo build` はスタンドアロンパッケージのリソースに `THIRD_PARTY_NOTICES.txt` を出力します。これには、そのターゲットで使用されている Go モジュール、Go ランタイム、および NSGo にバンドルされた Java または JavaScript ランタイムのライセンステキストが含まれます。Web ビルドでは他のリソースと同様に内容ハッシュでファイル名が付けられます。アプリ内のクレジット画面に同じテキストを表示するには `core.ThirdPartyNotices()` を使用してください。この関数は開発時、テスト時、組み込みライブラリのビルド時には空文字列を返します。[ネイティブライブラリ宣言](../native-libraries.md)を使うと、その元のライセンステキストも同じ notices に追加されます。

デフォルトでは、不明または欠落したサードパーティライセンスがあるとビルドが失敗し、コピーレフトライセンスが検出されると警告が出ます。アプリの Go ワークスペース（`go.work`）に記載されたモジュールはアプリ自身のモジュールと並ぶファーストパーティコードとして扱われ、含まれるライセンスファイルは収録されますがサードパーティチェックの対象にはなりません。いずれのルールも `error` または `warn` に設定できます。`allow` リストは完全一致するモジュールパスを両方のルールから除外し、ビルドが見つけたライセンステキストは保持します。

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 他のアプリへの組み込み

`-embed` を指定すると、独自の iOS または Android アプリ向けにパッケージ化できます。出力は XCFramework（`-dynamic` 指定時は動的フレームワーク群）または AAR となり、それぞれの `NSGoView` または `NsgoView` で表示できます。Go デスクトッププログラムでは `nsgo.NewView` を、Web ページではサイトの `nsgo.js`（ホストはページ自身または `nsgo.yaml` の `web.host` で指定したもの）を使って表示します。リポジトリの `examples/embed-*` にそれぞれの例があり、ホスト側の詳細は[組み込み](../embedding.md)で解説しています。
