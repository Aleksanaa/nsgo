---
title: nsgo.yaml
description: "Tệp dự án mà mọi lần xây dựng đều đọc: mục tiêu, cờ và thẻ xây dựng, phiên bản hệ thống tối thiểu, biểu tượng và màn hình khởi động."
group: Xây dựng và phát hành
order: 31
---

```yaml
name: Hello
id: dev.example.hello   # the bundle ID; without it, dev.nsgo. and the name's letters and digits
version: 0.1.0
build_number: 1         # CFBundleVersion and Android's versionCode; else from version
# copyright: © 2026 Example  # the Windows executable's details and installer, and the macOS About panel
# appearance: dark      # light or dark whatever the system's
# i18n: { dir: locales, source: en }  # the app's catalogs and the language they are written in
icon:
  apple: assets/AppIcon.icon  # macOS, iOS and watchOS, or an .icns for macOS
  windows: assets/IconWindows.png  # optional Windows artwork
  linux: assets/IconLinux.png      # optional Linux artwork
  png: assets/Icon.png        # every other target
  tvos: assets/AppIconTV.brandassets  # the Apple TV's layered icon and top shelf art, or a wide PNG
  watchos: assets/AppIconWatch.icon   # the Apple Watch's own, drawn in circles, or a square PNG
  android:
    png: assets/IconAndroid.png  # optional bitmap; valid without adaptive layers
    foreground: assets/IconForeground.png  # Android's adaptive icon: 432 px, the logo within the center 264 px
    background: "#1F1F1F"                 # a color or a square PNG
    monochrome: assets/IconMonochrome.png  # optional: the shape Android 13's themed icons tint
dev:
  target: native        # native, web, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android, harmonyos or miniprogram_<platform>
  hot_reload: true      # false builds once, watching no files
  # icon: { png: assets/Icon-dev.png }  # replaces icon's files in dev's builds; defaults to assets/*-dev.*
build:
  output: dist
  tags: []              # Go build tags every build, test and check of the app takes, such as timetzdata
  ldflags: []           # the app's own linker flags, such as -X main.releaseDate=2026-11-17
  open: false           # true opens the output directory after building
  installers: true      # false leaves out the disk image, the Windows installer and the Linux packages
  jobs: 0               # how many targets build at once; 0 is half the CPUs, 1 one after another
  targets: [macos_arm64, macos_x64, windows_arm64, windows_x64, linux_arm64, linux_x64, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android_arm64, web]
# apple: { sign_in_with_apple: true }  # the Sign in with Apple entitlement, for iOS, tvOS and Mac App Store builds
# apple: { purchases: true }  # StoreKit's library, which in-app purchases go through, in macOS, iOS and tvOS packages
# apple: { privacy: { accessed_apis: { NSPrivacyAccessedAPICategoryDiskSpace: [E174.1] }, tracking: false } }  # add required-reason APIs and tracking declarations to PrivacyInfo.xcprivacy
# apple: { requires_full_screen: false }  # let an iPad run the app in Split View, Slide Over and Stage Manager, in all four orientations
# apple: { orientations: [portrait, landscape_left] }  # the orientations a full-screen app takes on an iPad
# apple: { multiple_scenes: true }  # let an iPad open more than one window of the app, each showing the main view with its own state
# apple: { info: { UIBackgroundModes: [audio] } }  # background playback for iOS Picture in Picture
# android: { permissions: [REQUEST_INSTALL_PACKAGES] }  # manifest permissions beyond the runtime's
# android: { recording: true }  # the microphone service microphone.RecordWAV records in, with RECORD_AUDIO, the foreground-service permissions and POST_NOTIFICATIONS, which RecordWAV asks for so its notification shows from Android 13; a refusal still records
# android: { uses_cleartext_traffic: true }  # allow plain HTTP to any host in the APK and App Bundle
# android: { background_downloads: true }  # dataSync foreground service for cx.Download
# android: { background_motion: true }  # explicit finite motion shortService; streams also need a notification title
# android: { loopback_cleartext: true }  # allow plain HTTP to loopback in the APK and App Bundle
# commands: [{ name: hello-cli, package: ./cmd/hello-cli }]  # command-line programs the desktop packages ship beside the app: see Commands
# windows: { command_line: true }  # add <name>.com, a console companion that forwards arguments and streams to <name>.exe; not in store builds
# windows: { path: true }  # the installer puts the app's folder on the user's Path, so consoles find its commands
# windows: { publisher: Example Ltd }  # the company the Windows executable's details, its installer and the uninstall entry name; else windows.store.publisher_name
# linux: { maintainer: "Jane Doe <jane@example.com>" }  # the Linux packages' maintainer, else the app's name
# linux: { categories: [Office, Dictionary] }  # the freedesktop menu categories of the app's desktop entry, at least one a main category such as Office, Utility or Game, else menus file it under Other; your own start with X-
# linux: { share: packaging/share }  # files the .deb and Arch package install under /usr/share and the AppImage in its usr/share, such as metainfo/<id>.metainfo.xml or bash-completion/completions/<command>
# linux: { depends: { deb: [gstreamer1.0-plugins-good], arch: [gst-plugins-good] }, recommends: { deb: [gstreamer1.0-libav], arch: ["gst-libav: H.264 and AAC video"] } }  # packages the .deb and Arch package also depend on and recommend, after GTK 4 and WebKitGTK 6, each as dpkg or pacman writes it
# release: { github: me/hello }  # the GitHub repository the install scripts and updates install from, else the Git remote origin's; tag_prefix: v by default
# updates: { key: <public key> }  # how the app updates, by platform and channel: see Updates
# store: { dir: store }           # store listings directory (YAML and Markdown per language)
# miniprogram: { appid: { wechat: wx0123456789abcdef, alipay: "2021000000000000" }, custom_navigation: false }  # the mini programs'
```

## Mục tiêu

Một tên hệ điều hành trần trong `targets` — hoặc trong `nsgo build -target` và `nsgo check -target` — đại diện cho các kiến trúc của nó (`windows` là `windows_arm64` và `windows_x64`; `android` chỉ gồm `android_arm64`, vì bản dựng x86_64 cần có NDK). `macos_universal` (vốn không nằm trong `macos` và `all`) xây dựng cả hai kiến trúc macOS và gộp vào một ứng dụng duy nhất, bao gồm cả các thư viện và tiện ích mở rộng của nó. Kênh Steam sử dụng gói ứng dụng hợp nhất (universal) này. Các bản dựng trình cài đặt gói nó vào một ảnh đĩa duy nhất, kèm một nguồn cấp Sparkle duy nhất trên kênh phát hành trực tiếp. `nsgo test -target` cũng nhận tên kiến trúc mà bài kiểm thử chạy: với hệ điều hành máy tính để bàn thì theo kiến trúc của máy hiện tại, còn với Android thì trên `arm64`, chẳng hạn `windows_x64` chạy đích `windows` trên máy Windows x64, trong khi một kiến trúc không phù hợp sẽ bị từ chối kèm gợi ý tên đúng cần dùng.

## Cờ, thẻ và cờ trình liên kết

Các cờ dòng lệnh sẽ thay thế các giá trị cùng tên, chẳng hạn `-target`, `-version` hoặc `-output`; `-h` liệt kê tất cả.

`build.ldflags` lưu giữ các cờ trình liên kết (linker) riêng của ứng dụng, viết đúng theo cú pháp `-ldflags` của go build, ví dụ `-X main.releaseDate=2026-11-17` hoặc `-X 'main.channel=beta builds'`. Mọi lệnh build có liên kết ứng dụng đều nhận các cờ này: `dev` và các lần tải lại, `build` kể cả với `-embed`, và `test` kể cả với `-target`, trên mọi nền tảng đích. Cờ `-ldflags` truyền vào `build` và `test` sẽ nối thêm vào danh sách này thay vì thay thế, có thể lặp lại để truyền thêm. Chúng được đặt trước các cờ `-X` riêng của công cụ, và trình liên kết giữ lại giá trị cuối cùng của một biến, nhờ vậy tên, ID và phiên bản trong `core.App` luôn giữ nguyên theo `nsgo.yaml`. Công cụ truyền cho Go cờ `-ldflags` riêng của mình, ghi đè lên giá trị trong `GOFLAGS`, nên các cờ trình liên kết cần được khai báo tại đây; cờ `-ldflags` đứng sau thư mục trong lệnh `test` không giao diện là cờ của `go test` và sẽ thay thế toàn bộ.

Mọi lệnh Go mà công cụ chạy cho ứng dụng đều nhận `build.tags`, trong `dev` và các lần tải lại, `build` kể cả với `-embed`, `test` kể cả với `-target`, và `check`, trên mọi nền tảng đích. Các thẻ riêng của NSGo như `nsgodev` trong `dev` hay `nsgotest` trong kiểm thử theo nền tảng đích sẽ được thêm vào, cùng với các thẻ của `-tags` trong `GOFLAGS` (vốn sẽ bị ghi đè nếu không giữ lại); phần còn lại của `GOFLAGS` vẫn giữ nguyên hiệu lực.

Mọi bản build cũng nhận các cờ riêng của NSGo lúc khởi chạy, chẳng hạn `--nsgo-fps` ([Chạy và gỡ lỗi](../debugging.md#các-cờ-dùng-chung-cho-mọi-bản-build)). Trong `nsgo dev`, phím Command/Control+R tải lại từ mọi cửa sổ đang mở và vẫn khả dụng sau khi view chính đã đóng nếu còn cửa sổ khác đang giữ một hàm ứng dụng chạy.

## Phiên bản hệ thống tối thiểu

`apple.info.LSMinimumSystemVersion` nâng phiên bản hệ điều hành tối thiểu của gói macOS, còn `apple.info.MinimumOSVersion` nâng phiên bản tối thiểu của gói iOS, tvOS hoặc watchOS được chọn. Hãy viết chuỗi phiên bản trong dấu ngoặc kép, như `"14.2"` hoặc `"18.0"`, gồm một đến ba phần số. Mức sàn của runtime là macOS 13.0 (Go 1.27), iOS 15.0, tvOS 17.0 và watchOS 26.0; giá trị thấp hơn hoặc sai định dạng sẽ gây lỗi. Khóa dành cho di động phải đáp ứng mức sàn của mọi nền tảng di động được chọn. App Clip giữ riêng `app_clip.minimum`. Các giá trị này đi vào siêu dữ liệu gói, quá trình biên dịch tài nguyên, dự án ký số và trình liên kết của ứng dụng; các framework iOS nhúng cũng dùng chúng, với Mac Catalyst tối thiểu 16.0 cho runtime macOS 13 của Go.

## Biểu tượng

`icon.windows` và `icon.linux` chọn các tệp PNG hình vuông cho gói ứng dụng, hình ảnh trình cài đặt và biểu trưng trên kho ứng dụng. Mặc định chúng trỏ tới `assets/IconWindows.png` và `assets/IconLinux.png`, sau đó lùi về `icon.png`; `dev.icon` nhận các thiết lập tương tự cùng các tệp mặc định `-dev`. `icon.android.png` chọn riêng ảnh bitmap cho Android, kể cả khi không cấu hình các lớp thích ứng (adaptive layers). Các nền tảng đích khác vẫn giữ cơ chế lùi về `icon.png` dùng chung.

Biểu tượng của Apple TV là một thẻ phân lớp chứ không phải hình vuông: `tvos` nhận tệp `.brandassets` của Xcode với các lớp `App Icon` và ảnh top shelf, hoặc một ảnh ngang như 1280×768 mà công cụ tự căn vừa lên thẻ trên màu viền của nó và đặt chính giữa cho ảnh top shelf. Nếu thiếu cả hai, ảnh PNG sẽ nằm ở độ cao ba phần tư của thẻ. Apple Watch cắt biểu tượng theo hình tròn, nên `watchos` nhận một tệp `.icon` được vẽ cho vòng tròn của watchOS hoặc một ảnh PNG vuông; nếu thiếu, ứng dụng dùng `apple`, rồi tới `png`. Cả hai đều tự động tìm `assets/AppIconTV.*` và `assets/AppIconWatch.*`, giống như cách `apple` và `png` hoạt động.

Trên Android, `icon.android.foreground` và `background` tạo ra biểu tượng trình khởi chạy thích ứng (adaptive icon), cho phép các trình khởi chạy cắt theo hình dạng riêng và tạo hiệu ứng di chuyển thay vì thu nhỏ `png` đặt lên nền sẵn. Mỗi lớp là một hình vuông 108 dp, tương ứng PNG cỡ 432 px; trình khởi chạy hiển thị vùng trung tâm 72 dp (288 px) và cắt theo hình dạng có thể lẹm vào mọi thứ ngoài vòng 66 dp (264 px) ở giữa, nên hãy giữ biểu trưng gọn trong vòng tròn đó và để màu nền phủ kín toàn bộ hình vuông. `background` là một tệp PNG hoặc mã màu như `"#1F1F1F"`. `monochrome` là hình khối chỉ xét kênh alpha để Android 13 trở lên nhuộm màu khi người dùng bật biểu tượng theo chủ đề; nếu thiếu, biểu tượng sẽ giữ nguyên màu gốc tại đó. Gói ứng dụng giữ `icon.android.png` (hoặc `icon.png`) làm biểu tượng bitmap thông thường, vốn sẽ không được trình khởi chạy nào từ Android 9 trở lên (phiên bản cũ nhất NSGo hỗ trợ) ưu tiên hơn biểu tượng thích ứng; nếu thiếu `png`, công cụ tự vẽ nó bằng cách chồng foreground lên background. Khi không có các lớp thích ứng, trình khởi chạy hiển thị ảnh bitmap Android hoặc `png` dùng chung.

## Màn hình khởi chạy

Thiết lập `launch_screen` để hiển thị màu nền đặc, một ảnh PNG căn giữa hoặc cả hai trên iOS và Android 12 trở lên. Đường dẫn ảnh là tương đối so với `nsgo.yaml`. Ảnh tự co giãn theo tỉ lệ để nằm gọn trong 128 × 128 point hoặc dp. Một ảnh PNG nền trong suốt có cạnh dài nhất từ 512 pixel trở lên sẽ giữ được độ sắc nét trên các màn hình mật độ điểm ảnh cao.

```yaml
launch_screen:
  background: "#F5F1EA"
  image: assets/Launch.png
  dark:
    background: "#201C26"
    image: assets/LaunchDark.png
```

Hệ thống tự chọn giao diện sáng/tối trừ khi `appearance` ghim cố định một chế độ. Bỏ qua bất kỳ trường nào trong `dark` sẽ dùng lại giá trị tương ứng ở ngoài. Bỏ qua màu nền hoặc ảnh sẽ giữ nguyên mặc định của nền tảng. Các ứng dụng nhúng lấy màn hình khởi chạy từ ứng dụng chủ.

## HTTP không mã hóa trên Android

`android.uses_cleartext_traffic: true` cho phép APK hoặc App Bundle dùng HTTP thuần tới bất kỳ máy chủ nào, thiết lập cả cờ trong manifest lẫn chính sách bảo mật mạng. Nếu không bật tùy chọn đó, `android.loopback_cleartext: true` chỉ cho phép HTTP thuần tới `localhost`, `127.0.0.1` và `::1`, chẳng hạn khi ứng dụng tự phục vụ video cục bộ. Chính sách chỉ cho phép loopback sẽ chặn kết nối không mã hóa tới các máy chủ khác; tùy chọn cho phép mọi máy chủ được ưu tiên nếu cả hai cùng bật. Đối với AAR nhúng, hãy cấu hình chính sách bảo mật mạng Android ở ứng dụng chủ.

## Lớp gốc Android

Liệt kê các lớp Android đã biên dịch sẵn trong `nsgo.yaml` của ứng dụng để dùng một View tùy chỉnh từ `core.Native`.

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

Đường dẫn là tương đối so với `nsgo.yaml` trừ khi là đường dẫn tuyệt đối. Mỗi đường dẫn trỏ tới một tệp `.dex` hoặc một tệp JAR chứa `classes.dex`, `classes2.dex` và các phân đoạn tiếp theo ở thư mục gốc do D8 tạo ra. Hãy chuẩn bị các tệp đó bằng D8 với `--min-api 28`. Trên arm64, NSGo đóng gói APK hoặc App Bundle từ các tệp đã biên dịch sẵn này chỉ bằng Go. Phiên phát triển Android tự động build lại khi một tệp trong danh sách thay đổi. Đối với AAR nhúng, quy trình build Android của ứng dụng chủ cung cấp các phần phụ thuộc Java. [Tài liệu D8](https://developer.android.com/tools/d8)

[Ví dụ Android gốc](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) đăng ký một lớp có hàm khởi tạo `Context` công khai và cấu hình nó bằng một prop từ Go.
