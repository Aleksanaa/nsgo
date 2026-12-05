---
title: Building
description: Build an app’s release packages for every target and find what to hand out.
group: Build and release
order: 30
---

```sh
nsgo build
```

`build` writes a stripped release package for each target `nsgo.yaml` lists, into `dist/<name>-<version>-<target>`: an `.app`, an `.ipa`, an `.apk`, Windows' and Linux's directories, or a web site. `-target` replaces the list, and `all` means every target that needs only Go and Xcode; add `android_x64` when an Android NDK is installed, and `miniprogram`, or `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` or `miniprogram_douyin` alone, for [mini programs](../extensions.md), `minigame`, or `minigame_wechat` or `minigame_douyin` alone, for [mini games](../extensions.md), and `harmonyos` for [HarmonyOS](../extensions.md), all experimental. `-run` starts the package built for this machine, or installs it on the iPhone, simulator or Android device `-device` picks.

Everything to hand out lands in `dist/releases`, the only directory to look in:

| In `dist/releases` | What |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installers](installers.md) for macOS, Windows and Linux |
| `*.AppImage.zsync` | Delta update controls for AppImageUpdate and compatible launchers |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | The iOS, tvOS, watchOS and Android packages, for the stores or devices |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` and `flatpak/` | A `store` build's [store packages](stores.md) |
| `install.sh`, `install.ps1` | Scripts installing the app from [GitHub releases](publishing.md#publish-on-github) |
| `appcast-<target>.xml` | The feeds [updating](publishing.md#updates) apps read |
| `homebrew/<name>.rb`, `winget/` | Direct-release [Homebrew cask and winget manifests](publishing.md#channels) |
| `*-web.zip` | The site, to unpack and serve as it is |
| `miniprogram/<platform>/` | Each mini program's project, to upload from its developer tool |
| `minigame/<platform>/` | Each mini game's project, to upload from its developer tool |

Each file is named `<name>-<version>-<system>-<arch>`, such as `hello-1.2.0-windows-x64-setup.exe`, so users find their system's on a release page, and has its `.sha256` beside it. A build of another version empties the directory first; builds of the same version, on other machines too, add to it. Simulators' packages stay in their `dist/<name>-<version>-<target>` directories.

The web site includes `.wasm.br` and `.wasm.gz` when they are smaller than the original module. Enable precompressed files on hosts that support them. Serve them at the original `.wasm` URL with `Content-Type: application/wasm`, the matching `Content-Encoding`, and `Vary: Accept-Encoding`. The original module works on any static host. [Publishing on the web](../web.md) covers semantic headings, browser links, per-page metadata and CDN loading.

## Pinned packaging downloads

Run `nsgo fetch -target linux_x64,macos_arm64,windows_x64` to list the tool's pinned packaging downloads. It accepts the same target names and groups as `build` and prints one tab-separated row per distinct file: cache filename, URL and SHA-256. It does not need a project, write files or download anything. Targets with no built-in packaging pins produce no rows. The list includes optional downloads: Linux's AppImage runtime is used when building AppImages, and Sparkle and WinSparkle are used for macOS and Windows self-updates.

To seed the cache for offline CI, put the listed files under their cache filenames in a directory and set `NSGO_DOWNLOADS_DIR` to that directory. Otherwise NSGo uses `nsgo/downloads` under the OS user cache. NSGo checks the SHA-256 before using a cached file; a missing or invalid file is downloaded and replaced only after verification. Transient network failures are retried. This cache does not cover Go modules or [libraries from Go packages](../libraries.md#libraries-from-go-packages).

## Terminal

Run the app in an interactive terminal with `nsgo dev -target tui`. `nsgo test -target tui` runs its tests there through `nsgotest.Main`, one application per test process. The terminal controls the size: a cell represents 8 by 16 layout points. Choose your application's styles explicitly; components keep their ordinary forms and sizes. `examples/tui` demonstrates fields, buttons, shortcuts and resizing.

Build a console executable with `nsgo build -target tui_macos_arm64`, or the matching `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` or `tui_linux_x64`. The `tui` build/check group includes all six, and `all` includes them too. Each package directory contains the executable and resources; it has no GUI installer. All six build with Go alone, except that a macOS terminal build linking a package that declares macOS libraries signs them ad hoc on a Mac; elsewhere it ships them as published and needs an arm64 one signed already.

The backend supports cell text, backgrounds, solid borders, clipping, scrolling, focus and text editing. It uses the terminal's font and colors; Control is `mod`, including on a Mac. Ctrl+C copies inside an editor and exits when no binding or editor takes it. Bracketed paste inserts text without running shortcuts, and the clipboard is process-local. Canvas, images, media, native hosted components, system menus/alerts, animations, zoom, bidirectional shaping, head/middle ellipsis and a system clipboard bridge are not implemented yet. `base/terminal` remains the terminal control embedded in a GUI application.

While `nsgo dev` owns the terminal, tool and application diagnostics go to `.nsgo/tui.log`. Exit restores the screen, cursor and terminal modes before returning to the shell. Terminal test screenshots rasterize the cells with a fixed portable font rather than capturing the emulator; use text assertions for Unicode glyphs missing from that face.

## License notices

`nsgo build` puts `THIRD_PARTY_NOTICES.txt` in the standalone package's resources. It includes the license texts of the Go modules used by that target, the Go runtime and NSGo's bundled Java or JavaScript runtime. Web builds name the file by its content, as for other resources. Use `core.ThirdPartyNotices()` to show the same text in an in-app credits screen. The function returns an empty string in development, tests and builds of embedded libraries. [Native-library declarations](../native-libraries.md) add their original license texts to the same notices.

By default an unknown or missing third-party license fails the build and a detected copyleft license warns. Modules listed in the app's Go workspace (`go.work`) are treated as first-party code alongside the app's own module: any license files they contain are included, and they do not trigger third-party checks. Set either rule to `error` or `warn`. The `allow` list exempts exact module paths from both rules and keeps any license text the build found.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Embed in another app

`-embed` packages the app for an iOS or Android app of your own: an XCFramework, of dynamic frameworks with `-dynamic`, or an AAR whose `NSGoView` or `NsgoView` shows it. Go desktop programs show apps with `nsgo.NewView`, and web pages with the site's `nsgo.js`, whose host is the page's or the one `web.host` in `nsgo.yaml` names. The repository's `examples/embed-*` show each; [Embedding](../embedding.md) covers the host side.
