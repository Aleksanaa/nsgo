---
title: 他のフレームワークとの比較
description: NSH、MyGo などの UI フレームワークに対する NSGo の位置づけと、手放したもの。
order: 2
---

NSGo は 3 つの選択をしています。アプリは Go で書き、各プラットフォームが自分のビューで描き、1 つのコードベースでスマートフォン、デスクトップ、Web をカバーします。

## 一覧

| フレームワーク | 言語 | 描画方式 | ターゲット |
| --- | --- | --- | --- |
| NSGo | Go; TSX ([NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)) | 各プラットフォームのビュー | iOS, App Clips, tvOS, watchOS, Android, macOS, Windows, Linux, Web; HarmonyOS、ミニプログラム、ミニゲーム（実験的） |
| [NSH](https://nsh.dev) | Rust, TSX | 各プラットフォームのビュー | iOS, Android, macOS, Windows, Linux, Web, GPUI アプリ, ターミナル; コミュニティプラットフォーム経由で HarmonyOS と WeChat ミニプログラム |
| [MyGo](https://github.com/egoist/mygo) | Go, Web ページ | 独自の GPU レンダラ、またはシステム WebView | macOS, Windows, Linux, iOS, Android, Web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | 独自のレンダラ | デスクトップ, スマートフォン, Web |
| [Wails](https://wails.io) | Go, Web ページ | システム WebView | デスクトップ; v3 で iOS、Android、Web サーバービルドを実験的にサポート |
| [Flutter](https://flutter.dev) | Dart | 独自のレンダラ | スマートフォン, デスクトップ, Web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | 独自のレンダラ; Android では Compose | スマートフォン, デスクトップ, Web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | 各プラットフォームのビュー | iOS, Android; コミュニティプラットフォーム経由でその他 |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | 各プラットフォームのコントロール | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | 独自のレンダラ | デスクトップ, スマートフォン, Web |
| [Qt](https://www.qt.io) | C++, QML | 独自のレンダラ | デスクトップ, スマートフォン, Web (WebAssembly), 組み込みデバイス |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Web ページ; Tauri では Rust | 同梱の Chromium; Tauri ではシステム WebView | デスクトップ; Tauri ではスマートフォン |

## 強み

- **ネイティブのビュー**：テキスト、入力、選択、スクロール、アクセシビリティ、メニューはプラットフォームのものです。
- **小さく速い**：[ベンチマーク](https://nsgo.dev/benchmarks/)では、カウンターアプリはデスクトップで約 8 MB にまとまり、起動が最も速いです。
- **Go だけ**：C も cgo も JavaScript エンジンもありません。
- **1 台の Mac ですべてのプラットフォーム**：Go と Xcode で全ターゲットをビルドでき、Android SDK や Windows のツールチェーンは不要です。
- **1 つのコマンドですべてのリリースファイル**：署名済みインストーラ、ストア用パッケージ、[アップデート](building/publishing.md#アップデート)（[ビルド](building/index.md)）。
- 既存の iOS、Android、デスクトップ、Web アプリに**組み込める**（[埋め込み](embedding.md)）。
- **速い反復**：保存するとアプリが再ビルドされ再起動します（[実行とデバッグ](debugging.md)）。
- **1 組のテスト**がユーザーのように操作し、ウィンドウなしでも各プラットフォームでも動きます（[テスト](testing.md)）。
- **組み込み**：[ローカライズ](localization.md)、[Go で書くシェーダー](canvas.md#シェーダー)、[NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) による TSX。
- **2D・3D ゲーム**：[NSGo Game](https://nsgo.dev/game/) により、macOS、iOS、Windows、Linux、Android、Web、および WeChat・Douyin の[ミニゲーム](building/mini-games.md)向けに Go でマルチプラットフォームの 2D・3D ゲームを開発できます。
- **ミニプログラム**：WeChat、QQ、Alipay、Douyin 向けにビルドでき、大きな WebAssembly モジュールをサブパッケージへ自動分割して 2 MB のメインパッケージ制限内に収めます（[ミニプログラム](building/mini-programs.md)）。

## 弱み

- **エコシステムが小さい**：コンポーネント、サンプル、Q&A が少なめです。
- **プラットフォームごとに少し違う**のはネイティブのビューの性質なので、各プラットフォームで確認してください。
- **TSX はインタプリタで動く**ため、React Native や Electron のエンジンより遅くなります。

## NSH

NSGo は NSH の設計を移植したものです（[現状](index.md#現状)）。

- **NSGo を選ぶ**：Rust や TSX ではなく Go で書きたい、Mac 1 台ですべてをビルドしたい、または NSGo が加えたもの（Go のシェーダー、アイコン、ターミナル、ウィンドウ、トレイアイコン、スタイル付きの `ui`）が必要なとき。
- **NSH を選ぶ**：より成熟したプロジェクト、GPUI バックエンド、32 ビット Android が必要なとき。

## MyGo

どちらも cgo なしの Go で、デスクトップ、スマートフォン、Web に対応しています。MyGo は毎フレーム GPU で独自の UI を描画するか、システムの WebView で Web ページを表示します。NSGo は各プラットフォームのネイティブビューを更新します。

- **MyGo を選ぶ**：GPU 描画でどこでもまったく同じ見た目のアプリや、Go を呼び出す Web ページビューが欲しいとき。
- **NSGo を選ぶ**：システムのテキスト、入力、アクセシビリティを備えたネイティブのプラットフォームビュー、[ミニプログラム](building/mini-programs.md)と[ミニゲーム](building/mini-games.md)、または [NSGo Game](https://nsgo.dev/game/) によるマルチプラットフォームの 2D・3D ゲーム開発が必要なとき。

## その他

- **Fyne と Gio**（Go）はすべてを自前で描き、ネイティブには見えません。
- **Wails**（Go）はデスクトップのシステム Web ビューで Web ページを表示し、v3 では iOS、Android、Web サーバービルドを実験的にサポートします。
- **Flutter と Compose Multiplatform** はすべてのピクセルを描きます。成熟していてどこでも同じですが、ネイティブではありません。
- **React Native** もネイティブのビューを動かし、最大のエコシステムを持ちますが、スマートフォンと JavaScript が中心です。
- **.NET MAUI** はネイティブコントロールを C# で包み、Linux と Web には対応しません。**Avalonia** は自前で描きます。
- **Qt** は成熟しており、デスクトップ、スマートフォン、Web（WebAssembly）、組み込み機器まで届きます。C++ か QML で書きます。
- **Electron と Tauri** は Web ページを表示し、メモリと Web らしい操作感という代償があります。

## 選び方

1 つの Go コードベースでスマートフォン、デスクトップ、Web のネイティブアプリを作りたく、初期段階のプロジェクトでもよければ NSGo を選んでください。安定した API ですぐに出荷したいなら、成熟したフレームワークを選んでください。スマートフォンなら Flutter か React Native、デスクトップなら Wails か Tauri です。
