---
title: Cửa hàng ứng dụng
description: Xây dựng gói cho cửa hàng, phát hành lên Google Play và App Store Connect, viết trang giới thiệu, phân phối gói tài nguyên và depot Steam.
group: Xây dựng và phát hành
order: 35
---

`-channel store`, hoặc `updates.channel: store`, xây dựng các nền tảng đích máy tính để bàn và Android dành cho kho ứng dụng tương ứng (nơi đảm nhiệm việc cập nhật ứng dụng), thay thế cho các trình cài đặt và tập lệnh cài đặt:

| Nền tảng đích | Gói kho ứng dụng |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` cho Mac App Store: ứng dụng chạy trong App Sandbox, được ký bằng danh tính của hồ sơ cấp phép (provisioning profile) và đóng gói bằng danh tính trình cài đặt của nhóm bạn |
| Windows | `<name>-<version>-windows-<arch>.msix` cho Microsoft Store, vốn sẽ tự ký gói này khi xuất bản |
| Linux | Tệp cài đặt `<name>-<version>-linux-<arch>.flatpak`, kèm một tệp `.tar.gz` chứa AppStream và `flatpak/<id>.yml` cho Flathub hoặc `flatpak-builder` trên runtime của GNOME |
| Android | `<name>-<version>-android-<arch>.aab`, một App Bundle cho Google Play được ký bằng `sign.keystore` (khóa tải lên - upload key) |

MSIX đọc tên hiển thị của từng ngôn ngữ từ khóa `appName` trong các danh mục, lùi về ngôn ngữ nguồn nếu thiếu. Các biểu trưng ở Start, thanh tác vụ và Store bao gồm đầy đủ các biến thể 100%, 125%, 150%, 200% và 400%. Công cụ tự tạo chỉ mục tài nguyên ngay trên macOS; không cần Windows SDK.

`-target macos` chọn cả hai kiến trúc macOS trên kênh kho ứng dụng và xuất ra một tệp duy nhất `<name>-<version>-macos-universal.pkg`, tương tự `-target macos_universal`. Chọn `-target android_arm64,android_x64` để tạo một tệp `<name>-<version>-android-universal.aab` duy nhất chứa cả `arm64-v8a` và `x86_64`. Bản cắt `x86_64` yêu cầu phải có Android NDK.

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

Runtime nhắm mục tiêu API 36 khi không thiết lập `android.target_sdk`. Lệnh build Android App Bundle sẽ báo lỗi nếu dưới API 36 — mức mà [Google Play yêu cầu](https://support.google.com/googleplay/android-developer/answer/11926878) đối với ứng dụng di động mới và bản cập nhật từ ngày 31 tháng 8 năm 2026. Bản build APK độc lập chỉ cảnh báo và tiếp tục.

Thiết lập `sign.macos_profile` để ký gói Mac chuẩn bị tải lên. Khi không có tiện ích mở rộng widget, gói chưa ký vẫn chạy được trong sandbox, giúp bạn kiểm tra quyền truy cập vào container của ứng dụng, mạng và các tệp do người dùng chọn. Bản build kho ứng dụng có widget đòi hỏi cả `sign.macos_profile` cho `<id>` lẫn `sign.widgets_profile` bản macOS cho `<id>.widgets`, thuộc cùng một nhóm phát triển và cùng cấp quyền `apple.app_group` (mặc định là `group.<id>`). Cả hai gói đều sử dụng chung container đó; không thêm ngoại lệ truy cập thư mục cá nhân (home-directory exception). `-installers=false` giữ lại chữ ký sandbox và hồ sơ cấp phép trong khi bỏ qua bước tạo `.pkg` và danh tính trình cài đặt. Tải tệp `.msix` lên Partner Center và `.aab` lên Play Console. Gửi `flatpak/<id>.yml` lên Flathub sau khi bản phát hành đã chứa các tệp lưu trữ được nêu trong đó. `flatpak-builder` cũng xây dựng được gói này ở máy cục bộ. Cài đặt gói bằng `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; runtime tương ứng của GNOME phải được cài sẵn hoặc sẵn sàng từ một remote đã cấu hình. Quá trình build tự ghi gói hoàn toàn bằng Go mà không cần bộ công cụ Linux. Các gói kho ứng dụng dùng biểu tượng trong suốt khi thiếu hình ảnh và dùng danh mục Utility khi chưa đặt `linux.categories`. Để cài đặt bên ngoài Store, hãy thiết lập [`sign.certificate`](signing.md#ký-các-gói-windows) nhằm ký tệp MSIX; chủ thể (subject) của chứng chỉ phải khớp với `windows.store.publisher`, và máy đích phải tin cậy chứng chỉ đó. Khi không cấu hình ký số, Store sẽ tự ký gói được tải lên.

## Xuất bản lên Google Play

Bật Google Play Developer API và cấp quyền cho một tài khoản dịch vụ (service account) để phát hành ứng dụng lên kênh (track) đã chọn. Đặt `NSGO_PLAY_SERVICE_ACCOUNT` thành chuỗi JSON khóa của tài khoản hoặc đường dẫn tới tệp khóa đó. [Thiết lập Google Play API](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

Lệnh sẽ tìm App Bundle tương ứng với phiên bản của dự án trong `build.output/releases`. Truyền thêm đường dẫn `.aab` sau các cờ để chọn tệp cụ thể nếu có nhiều bản build. Dùng `internal`, `production`, hoặc ID của một kênh thử nghiệm kín. Lệnh đọc mã gói và version code từ bundle, yêu cầu một mã cao hơn mọi bản phát hành hiện có trên kênh đó, sau đó tải bundle lên và xác nhận phát hành.

## Thông tin trên kho ứng dụng

Siêu dữ liệu trên kho ứng dụng (tiêu đề, phụ đề, mô tả, từ khóa, ghi chú phát hành, URL, ảnh chụp màn hình và bản xem trước) được lưu trong kho mã nguồn dưới dạng YAML và Markdown thuần văn bản tại `store/` (hoặc `store.dir` trong `nsgo.yaml`):

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

Cả hai tệp `listing.yaml` đều bắt buộc có `version: 1` và từ chối các khóa lạ không xác định. Các thư mục ngôn ngữ chuẩn như `zh-Hans` tự động ánh xạ sang mã tương ứng của từng kho (`zh-Hans` trên App Store Connect, `zh-CN` trên Google Play) trừ khi được ghi đè riêng cho từng kho qua `app_store.locale` hoặc `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

Bước kiểm tra hợp lệ chạy trước khi đọc thông tin xác thực hoặc thực hiện bất kỳ yêu cầu HTTP nào, kiểm tra các trường bắt buộc, mã ngôn ngữ, lược đồ URL, tệp phương tiện và số lượng (tối đa 10 ảnh chụp màn hình và 3 video xem trước cho mỗi loại màn hình App Store; tối đa 8 ảnh chụp màn hình cho mỗi loại ảnh Google Play), cùng giới hạn ký tự (App Store: tiêu đề 30, phụ đề 30, từ khóa 100, văn bản quảng bá 170, mô tả 4000, ghi chú phát hành 4000; Google Play: tiêu đề 30, mô tả ngắn 80, mô tả 4000, ghi chú phát hành 500).

Thông tin xác thực tải lên chỉ lấy từ biến môi trường: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` và `NSGO_APP_STORE_ISSUER` (lùi về khóa công chứng `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` và `NSGO_NOTARY_ISSUER` nếu thiếu) cho App Store Connect, và `NSGO_PLAY_SERVICE_ACCOUNT` (đường dẫn tệp JSON tài khoản dịch vụ hoặc chính văn bản JSON) cho Google Play.

### Tuân thủ quy định kho ứng dụng

Sử dụng `nsgo.yaml` để theo dõi trạng thái của từng bảng câu hỏi phát hành.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Đổi giá trị một mục thành `true` sau khi đã hoàn thành bảng câu hỏi tương ứng. Bản build `-channel store` hoặc `-channel steam` tương ứng sẽ nhắc nhở bạn về những mục vẫn đang để `false`. Bạn có thể bỏ qua bất kỳ mục nào không muốn theo dõi trong YAML.

- Hoàn thành [bảng câu hỏi xếp hạng độ tuổi](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) và [chi tiết Quyền riêng tư Ứng dụng](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) trên App Store Connect.
- Đối với [bảng câu hỏi mã hóa](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) của Apple, đặt `apple.info.ITSAppUsesNonExemptEncryption` thành câu trả lời của ứng dụng dưới dạng giá trị boolean YAML. Nếu Apple cấp mã phê duyệt, hãy đặt nó vào `apple.info.ITSEncryptionExportComplianceCode` dưới dạng chuỗi. Bạn có thể bỏ trống các khóa này và trả lời khi tải lên. Các bản build cho kho Apple sẽ kiểm tra kiểu dữ liệu của các khóa này và cấu trúc tệp kê khai quyền riêng tư của gói.
- Hoàn thành mục [An toàn dữ liệu](https://support.google.com/googleplay/android-developer/answer/10787469) trong Play Console. Các ứng dụng chỉ phân phối trên kênh thử nghiệm nội bộ được miễn bước này.
- Hoàn thành [Khảo sát nội dung](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) trong Steamworks trước khi gửi trò chơi đi xét duyệt.

## App Store Connect

Tạo một ứng dụng trên App Store Connect và ký tệp IPA dành cho thiết bị iOS bằng hồ sơ phân phối App Store hoặc tệp PKG kho ứng dụng macOS bằng danh tính trình cài đặt của nhóm bạn. Trên máy Mac có Xcode, đặt `NSGO_APP_STORE_KEY` thành tệp `.p8` hoặc nội dung khóa của khóa nhóm App Store Connect, `NSGO_APP_STORE_KEY_ID` thành ID của khóa và `NSGO_APP_STORE_ISSUER` thành issuer ID của nó; nếu thiếu, khóa công chứng (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`) sẽ được dùng thay thế, giống như khi xuất bản thông tin kho ứng dụng. Hãy cấp cho khóa đó quyền truy cập ứng dụng và quyền tải lên bản build.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

Công cụ kiểm tra số bản dựng (build number) của gói trước khi tải lên, sau đó báo cáo kết quả xử lý của Apple cho TestFlight. Hãy tăng `build_number` cho lần tải lên tiếp theo. Số bản dựng macOS phải tăng liên tục qua mọi phiên bản ứng dụng, trong khi iOS có thể bắt đầu lại dãy số cho một phiên bản mới. Gửi bản build đã xử lý để App Review xét duyệt riêng trên App Store Connect. [Hướng dẫn phân phối của Apple](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

Trên macOS và iOS, hiệu ứng cạnh của khung cuộn (`Scroll.EdgeEffects`), hiệu ứng làm mờ nền trên macOS không dùng `IOS.BackdropMaterial`, và bộ lọc màu nền (dùng riêng hoặc chồng lên lớp mờ không có `IOS.BackdropMaterial`) được vẽ thông qua `CABackdropLayer` và `CAFilter` nội bộ của Core Animation — đúng như cách AppKit và UIKit tạo chất liệu và hiệu ứng cạnh của riêng chúng — vì không có API công khai nào cho phép làm mờ theo bán kính, thay đổi độ mờ qua một view hay áp dụng ma trận màu lên phần nền phía sau. Quy trình xét duyệt App Store có thể từ chối các ứng dụng sử dụng API riêng tư: NSGo chỉ gọi chúng cho các khung cuộn có thanh hiệu ứng cạnh và các bộ lọc nền nói trên, nhưng mọi bản build macOS và iOS đều có chứa tên của các API đó.

Mọi gói Apple mà `build` tạo ra — ứng dụng, tiện ích mở rộng widget, App Clip, ứng dụng Apple Watch và framework `-dynamic` `-embed` — đều mang theo một tệp kê khai quyền riêng tư `PrivacyInfo.xcprivacy`, khai báo các API bắt buộc nêu lý do mà NSGo và Go runtime sử dụng: tùy chọn người dùng (`CA92.1`), dấu thời gian tệp (`C617.1`) và thời gian khởi động hệ thống (`35F9.1`). `apple.privacy` bổ sung phần khai báo riêng của ứng dụng: `accessed_apis`, lý do cho từng danh mục, `tracking`, `tracking_domains` và `collected_data` (các mục thuộc `NSPrivacyCollectedDataTypes` theo đúng tên Apple quy định); một tệp `PrivacyInfo.xcprivacy` đặt trong `resources/` sẽ được trộn hợp cùng thay vì bị ghi đè.

Tệp Info.plist của mỗi gói iOS, tvOS và watchOS mà `build` tạo cho thiết bị thật — gồm ứng dụng, tiện ích mở rộng widget và App Clip — đều mang theo các khóa `DT` về SDK và Xcode mà App Store Connect kiểm tra (được đọc từ bản Xcode thực hiện build), cùng với `UIRequiredDeviceCapabilities: [arm64]`; các gói dành cho trình giả lập bỏ qua các khóa này, và bất kỳ khóa nào được đặt trong `apple.info` đều giữ nguyên giá trị của nó. `apple.multiple_scenes: true` đặt `UIApplicationSupportsMultipleScenes` trong scene manifest của ứng dụng iOS (mặc định là false): trên iPad, người dùng khi đó có thể mở nhiều cửa sổ cùng lúc của ứng dụng, mỗi cửa sổ hiển thị mới view chính với trạng thái riêng và dùng chung các signal cũng như bộ nhớ lưu trữ của ứng dụng cho đến khi người dùng đóng cửa sổ đó.

## Gói tài nguyên kho ứng dụng

Khai báo các thư mục tài nguyên lớn trong `mobile.asset_packs`. Các tệp bên trong những thư mục đó được phân phối tách biệt khỏi Android App Bundle và ứng dụng iOS nền. Tên gói bắt đầu bằng một chữ cái thường và có thể chứa chữ cái thường, chữ số và dấu gạch dưới.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Xây dựng các gói cho Android bằng `go tool nsgo build -channel store -target android_arm64`. Dùng `bundletool build-apks --local-testing` và `bundletool install-apks` để kiểm thử gói trên thiết bị. NSGo mở được các gói `install-time` đã cài đặt. Các module `fast-follow` đã được đóng gói để Play phân phối, còn việc đọc các gói đó từ Play Asset Delivery SDK hiện vẫn đang chờ hoàn thiện.

Trên iOS, `go tool nsgo build -target ios` ánh xạ `install-time` sang chính sách thiết yếu (essential) của Apple và `fast-follow` sang tải trước (prefetch), áp dụng cho cả lần cài đặt đầu tiên và các bản cập nhật. Xcode 26 trở lên biên dịch trình tải xuống Background Assets. Hãy dùng chung một `apple.app_group` hoặc giá trị mặc định `group.<id>`. Cả `sign.profile` của ứng dụng lẫn `sign.asset_packs_profile` của tiện ích mở rộng `<id>.assetdownloader` đều cần được cấp quyền nhóm này. Tải các tệp `.aar` từ `dist/releases` lên cùng với tệp IPA bằng quy trình tải lên asset-pack của App Store Connect. [Tạo các gói tài nguyên được quản lý](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Từ một goroutine, gọi `mobile.AssetPackReady(ctx, "levels")` để kiểm tra trạng thái sẵn sàng và `mobile.OpenAssetPackFile("levels", "intro.map")` để mở một tệp tính tương đối từ thư mục đã khai báo. Nhớ đóng reader trả về sau khi dùng xong. [Kiểm thử cục bộ gói tài nguyên Apple](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Kho lưu trữ Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Đặt `updates.channel: steam` để dùng kênh này theo mặc định. Chọn các nền tảng đích macOS, Windows và Linux. Tải từng thư mục `dist/<name>-<version>-<target>` lên Steam depot tương ứng của nó, cấu hình tùy chọn khởi chạy là gói ứng dụng trên macOS, tệp thực thi trên Windows và Linux arm64, và `steam-launch.sh` trên Linux x64. Steam tự đảm nhiệm việc cập nhật. Các thư mục này không chứa trình cài đặt, bộ tự cập nhật hay tệp `steam_appid.txt`.

Các depot Linux x64 đóng gói sẵn GTK 4 cùng các phần phụ thuộc cho Steam Linux Runtime 3.0 và 4.0. Trình khởi chạy chỉ dùng chúng khi hệ thống không có sẵn GTK 4.14 trở lên. Hãy giữ thư mục `nsgo-gtk/` nằm cạnh trình khởi chạy: `licenses/` bên trong chứa giấy phép của các thư viện, mã nguồn dùng để biên dịch chúng và tập lệnh build — điều mà giấy phép LGPL bắt buộc đối với GLib, Pango và GTK. Linux arm64 yêu cầu có sẵn GTK 4 trong runtime của nó.

Để kiểm thử cục bộ bên ngoài Steam client, đặt `steam: {app_id: 480}` trong `nsgo.yaml`, thay 480 bằng App ID Steamworks của bạn. `go tool nsgo dev` ghi ID đó vào tệp `steam_appid.txt` trong thư mục build gốc của nó và khởi chạy ứng dụng với thư mục làm việc đặt tại chính thư mục đó. [Steamworks API](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
