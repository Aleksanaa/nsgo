---
title: Cửa hàng ứng dụng
description: Build gói cửa hàng, phát hành lên Google Play và App Store Connect, viết trang giới thiệu, và cung cấp gói tài nguyên và depot Steam.
group: Xây dựng và phát hành
order: 85
---

## Gói cửa hàng

`-channel store` (hoặc `updates.channel: store`) build gói cho cửa hàng, nơi lo việc cập nhật, thay cho trình cài đặt:

| Target | Gói |
| --- | --- |
| macOS | Một `.pkg` trong sandbox cho Mac App Store |
| Windows | Một `.msix` cho Microsoft Store, nơi ký nó |
| Linux | Một `.flatpak`, cùng manifest cho Flathub |
| Android | Một App Bundle `.aab` cho Google Play, ký bằng khóa tải lên của bạn |

Mỗi cửa hàng cần vài cài đặt:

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

- Google Play yêu cầu API 36, là mặc định.
- Ký gói Mac bằng `sign.macos_profile`. Có widget thì thêm một `sign.widgets_profile` cho macOS dùng chung `apple.app_group`.
- `-target macos` ghi một `.pkg` universal; `-target android_arm64,android_x64` ghi một `.aab` universal.
- Tải `.msix` lên Partner Center và `.aab` lên Play Console, hoặc phát hành như bên dưới. Gửi `flatpak/<id>.yml` cho Flathub.

## Phát hành lên Google Play

Cấp cho một service account quyền phát hành trong Play Console ([thiết lập](https://developers.google.com/android-publisher/getting_started)), rồi:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Thông tin xác thực lấy từ `NSGO_PLAY_SERVICE_ACCOUNT`, một tệp khóa hoặc JSON của nó, nếu không thì từ Application Default Credentials của Google, như Workload Identity Federation trong CI.
- `-track` là `internal`, `production` hoặc một bài kiểm thử kín.
- `-rollout 0.1` bắt đầu phát hành theo giai đoạn:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Quản lý việc phát hành sau đó mà không cần tải lên lại:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Trang giới thiệu trên cửa hàng

Giữ tiêu đề, mô tả, ghi chú phát hành và ảnh chụp màn hình trong repository, dưới `store/`:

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

```sh
nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` kiểm tra độ dài, ngôn ngữ và đa phương tiện mà không tải lên. App Store Connect dùng `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` và `NSGO_APP_STORE_ISSUER`, hoặc khóa công chứng.

### Tuân thủ cửa hàng

Theo dõi bảng câu hỏi của từng cửa hàng; bản build cửa hàng nhắc bạn những mục vẫn là `false`:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Hoàn tất câu trả lời của Apple về [xếp hạng độ tuổi](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [quyền riêng tư](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) và [mã hóa](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), mục [An toàn dữ liệu](https://support.google.com/googleplay/android-developer/answer/10787469) của Google và [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) của Steam. `apple.info.ITSAppUsesNonExemptEncryption` trả lời câu hỏi mã hóa ngay trong bản build.

## App Store Connect

Ký IPA iOS bằng profile App Store, hoặc `.pkg` macOS bằng danh tính trình cài đặt của bạn, rồi tải lên:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

Công cụ kiểm tra số build và báo việc xử lý cho TestFlight. Tăng `build_number` mỗi lần tải lên. Gửi duyệt trong App Store Connect.

Nên biết:

- Mọi bundle Apple đều mang manifest quyền riêng tư; `apple.privacy` thêm các khai báo của ứng dụng bạn.
- Hiệu ứng mép khi cuộn và một số hiệu ứng làm mờ nền dùng API riêng của Core Animation, như chính các điều khiển của Apple; khâu duyệt App Store có thể phản đối.
- `apple.multiple_scenes: true` cho người dùng iPad mở nhiều cửa sổ của ứng dụng.

## Gói tài nguyên của cửa hàng

Tài nguyên lớn có thể tải riêng khỏi ứng dụng cơ bản, trên Android và iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` đến cùng ứng dụng; `fast-follow` đến ngay sau đó.
- Đọc chúng từ goroutine bằng `mobile.AssetPackReady` và `mobile.OpenAssetPackFile`.
- iOS cần Xcode 26, một App Group và `sign.asset_packs_profile`; tải các tệp `.aar` lên cùng IPA ([hướng dẫn của Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Depot Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Tải từng thư mục `dist/<name>-<version>-<target>` lên depot của nó. Steam lo việc cập nhật. Depot Linux x64 mang theo GTK 4 cho Steam Linux Runtime; giữ `nsgo-gtk/` cạnh launcher. Để kiểm thử cục bộ, đặt `steam: {app_id: 480}` với App ID của bạn.
