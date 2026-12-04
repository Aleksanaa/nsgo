---
title: インストーラー
description: デスクトップ向けのディスクイメージ、Windows セットアップ、Linux パッケージと、アプリと一緒に配布するコマンドラインプログラム。
group: ビルドとリリース
order: 33
---

デスクトップターゲット向けに、`build` はユーザーがアプリをインストールするためのファイルを `.sha256` チェックサム付きで `dist/releases` に出力します。

| ターゲット | インストーラー |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`。アプリ、矢印、ドラッグ先の Applications へのリンクを表示するディスクイメージで、`sign.identity` で署名され[公証](signing.md#公証notarize)されます |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`。ユーザー単位でインストールするネイティブ Windows インストーラーで、以前ユーザーが選択したフォルダーに再インストールし、起動中のアプリを終了し、スタートメニューショートカットと任意のデスクトップショートカットを作成し、自身がインストールしたものだけを削除するアンインストーラーを備えます（アプリで Windows パッケージに署名する場合は [`sign.certificate`](signing.md#windows-パッケージの署名) で署名）。`windows.command_line` を有効にすると `.com` コンパニオンもインストールしてアプリのフォルダーをユーザーの `Path` に追加するため、インストール後に開いたコンソールからアプリのコマンドを実行でき、コンパニオンを見つける Win+R でもアプリを起動して開いたコンソールを閉じます。アンインストーラーはインストーラー自身が追加したエントリのみ `Path` から削除し、ユーザーが元々持っていたエントリには触れません |
| Linux | Debian/Ubuntu 向けの `<name>-<version>-linux-<arch>.deb` と Arch Linux 向けの `<name>-<version>-linux-<arch>.pkg.tar.gz` は、アプリを `/opt/<slug>` にインストールし、コマンド本体、各[コマンド](#コマンド)へのリンク、デスクトップエントリ、アイコンを配置します（Arch パッケージには `pacman -Qkk` 用の `.MTREE` が含まれます）。また `<name>-<version>-linux-<arch>.AppImage` はインストール不要でどのディストリビューションでも実行できます |

Windows のセットアップとアンインストーラーはどのシステム上でも Go だけでビルドでき、Windows ネイティブのダイアログを使います。アプリのカタログにある言語のうち訳語を持つ言語（簡体字中国語・繁体字中国語を含む）で表示され、システムの UI 言語を選びます。`/LANG=<LCID>` を指定するとその実行に限って言語を選べます（簡体字中国語なら `/LANG=2052`）。`/S` はサイレントでインストールまたはアンインストールし、末尾の `/D=<folder>` はインストール先フォルダーを指定し（スペースを含んでも可）、`/RELAUNCH` はアップデート後にアプリを起動します。`/D` を指定しない場合、アップグレードは置き換える既存インストールのフォルダーにインストールします。`-installers=false` または `build.installers: false` を指定するとパッケージのみをビルドします。

インストーラーはアプリ独自の画像やアイコンも使用でき、指定しない場合はアプリのアイコンまたは組み込み画像が使われます。

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

背景 PNG に `DMGBackground@2x.png` のような 2 倍サイズのペアを用意すると Retina 画面でも鮮明に表示されます。アプリのアイコンは左から 4 分の 1、Applications は右から 4 分の 1 の位置に配置され、それぞれ名前は組み込み画像が矢印を描く高さの中央に揃えられるため、独自の背景画像を用意する際はその余白を空けてください。Linux パッケージには独自の画像はなく、アプリのアイコンをインストールします。

Linux パッケージはソフトウェアセンターがアプリを掲載するための AppStream メタデータ `/usr/share/metainfo/<id>.metainfo.xml` もインストールします。これは `linux.summary`、`linux.license`（設定時）、およびアプリ名から生成され、`linux.categories` に指定がない場合はカテゴリーが `Utility` になります。AppImage ではこれを AppDir の `usr/share` 内に保持し、メタデータが参照する `usr/share/applications` 内のデスクトップエントリへのリンクも並べます。より詳細なメタデータ、追加のデスクトップエントリ、シェル補完、マニュアルページなど、システムが `/usr/share` から読み込むファイルは `linux.share` で指定したディレクトリ（`nsgo.yaml` からの相対パス）に配置してください。`.deb` と Arch パッケージはそのツリーを `/usr/share` 配下に、AppImage は AppDir の `usr/share` 配下にインストールします。その中の `metainfo/<id>.metainfo.xml` は NSGo が生成するものを置き換え、アプリのデスクトップエントリやアイコンなどパッケージ自身が書き込むパスと衝突するファイルがあるとビルドは失敗します。`resources/` 内のファイルはどのような名前であっても `/opt/<slug>` 内の実行ファイルの隣に置かれ、ストアビルドの Flatpak では NSGo のメタデータのみが使われます。

AppImage はほとんどのディストリビューションに備わっている FUSE を必要とし、パッケージ版と同様にシステムの GTK 4 を利用します。ランタイムは初回時にユーザーキャッシュへダウンロードされます。

AppImage には、`release.github` または Git リモート `origin` を使って最新の安定リリースとこのアプリのアーキテクチャを指す `gh-releases-zsync` ロケーターが埋め込まれます。各 `.AppImage` は生成された `.AppImage.zsync` ファイルと一緒にアップロードしてください。別のホストを使う場合は、`linux.appimage_update` を HTTP Range リクエスト対応の固定 URL を使った `zsync|https://example.com/latest.AppImage.zsync` に設定します。プレリリースチャンネル向けに `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` も受け付けます。明示的に空文字列を設定すると埋め込みディスカバリーが無効になり、GitHub リポジトリやロケーターの設定がない場合も空になります。`.zsync` ファイルは署名済み appcast とは別に引き続き生成されます。

## コマンド

アプリのデータに対して動作する CLI など、デスクトップ実行ファイルの隣にコマンドラインプログラムを同梱できます。それぞれ Go の main パッケージからビルドし、`commands` の下に列挙します。

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

コマンド名には英数字、`-`、`_` が使え、アプリの実行ファイル名、Linux コマンド名、`Uninstall`、`AppRun`、および他のコマンド名（大文字・小文字を問わず）と重複してはなりません。`macos_universal` はアプリと同様に各コマンドの 2 つの macOS ビルドも結合します。

パッケージは `build.ldflags` と `-ldflags`、次に独自の `ldflags`（その `-X` の値が優先）、最後にアプリのアイデンティティ情報でリンクされるため、`core.App()` を呼ぶとアプリと同様に `nsgo.yaml` の名前・ID・バージョン・ビルド番号を取得できます。`core` をインポートしないコマンドは `build` の `-ldflags "-X main.version=1.2.0"` のように `-X` でバージョンを受け取り、これはアプリとコマンドの双方に適用されます。

| パッケージ | コマンドの扱い |
| --- | --- |
| macOS | `Contents/MacOS` に配置され、アプリ本体より前に `<id>.<command>` としてそのまま署名されます（アドホック署名、または `sign.identity`・Hardened Runtime・タイムスタンプ付きで署名されるため[公証](signing.md#公証notarize)を通過できますが、アプリのエンタイトルメントは付きません）。ディスクイメージ自体は `PATH` に何も追加しません。[Homebrew cask](publishing.md#チャンネル) が各コマンドをリンクし、ユーザー自身で `/Applications/<name>.app/Contents/MacOS/<command>` をリンクすることもできます |
| Windows | `<name>.exe` の隣に `<command>.exe` として配置され、本体と同様に[署名](signing.md#windows-パッケージの署名)され、インストーラーが導入しアンインストーラーが削除します。`windows.path` を設定すると、インストーラーは `windows.command_line` と同様にユーザーの `Path` にもフォルダーを追加するため、インストール後に開いたコンソールからコマンドを実行できます。アンインストーラーはそのバージョンがインストールしたものだけを削除するため、アップデートでリネームや削除されたコマンドは（アプリが配布しなくなった他ファイルと同様に）フォルダーに残ります |
| Linux | `/opt/<slug>` に配置され、`.deb` と Arch パッケージが所有する `/usr/bin/<command>` リンクが張られるため、パッケージ削除時に同時に削除され、dpkg と pacman は他パッケージのファイルへの上書きインストールを拒否します。AppImage はアプリ本体と同じ場所に保持し、`PATH` には追加しません |

インストーラー、チェックサム、および[アップデート](publishing.md#アップデート)の appcast にはアプリの他のファイルと同様にコマンドも含まれるため、アップデート時にはアプリと一緒に置き換わります。[ストアパッケージ](stores.md)では Mac App Store のサンドボックス、MSIX、Flatpak がアプリ自身の実行ファイルしか実行できないためコマンドは除外されます。
