---
title: 앱 스토어
description: 스토어 패키지를 빌드하고, Google Play와 App Store Connect에 게시하고, 스토어 정보를 쓰고, 에셋 팩과 Steam 디포를 배포합니다.
group: 빌드와 배포
order: 85
---

## 스토어 패키지

`-channel store`(또는 `updates.channel: store`)는 설치 프로그램 대신 업데이트를 스토어에 맡기는 패키지를 만듭니다.

| 타깃 | 패키지 |
| --- | --- |
| macOS | Mac App Store용 샌드박스 `.pkg` |
| Windows | Microsoft Store용 `.msix`. 스토어가 서명합니다 |
| Linux | `.flatpak`과 Flathub용 매니페스트 |
| Android | Google Play용 `.aab` App Bundle. 업로드 키로 서명합니다 |

스토어마다 몇 가지 설정이 필요합니다.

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

- Google Play는 API 36을 요구하며, 이것이 기본값입니다.
- Mac 패키지는 `sign.macos_profile`로 서명합니다. 위젯이 있으면 `apple.app_group`을 공유하는 macOS `sign.widgets_profile`도 더합니다.
- `-target macos`는 유니버설 `.pkg` 하나를, `-target android_arm64,android_x64`는 유니버설 `.aab` 하나를 만듭니다.
- `.msix`는 Partner Center에, `.aab`는 Play Console에 올리거나 아래처럼 게시합니다. `flatpak/<id>.yml`은 Flathub에 제출합니다.

## Google Play에 게시

Play Console에서 서비스 계정에 게시 권한을 주고([설정](https://developers.google.com/android-publisher/getting_started)) 다음을 실행합니다.

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- 자격 증명은 `NSGO_PLAY_SERVICE_ACCOUNT`(키 파일이나 그 JSON)에서, 없으면 CI의 Workload Identity Federation 같은 Google 애플리케이션 기본 자격 증명에서 옵니다.
- `-track`은 `internal`, `production`, 또는 비공개 테스트입니다.
- `-rollout 0.1`은 단계적 출시를 시작합니다.

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

나중에 다시 올리지 않고 출시 진행을 관리합니다.

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## 스토어 정보

제목, 설명, 릴리스 노트, 스크린샷을 저장소의 `store/` 아래에 둡니다.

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

`-dry-run`은 올리지 않고 길이, 언어, 미디어를 확인합니다. App Store Connect는 `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID`, `NSGO_APP_STORE_ISSUER`나 공증용 키를 씁니다.

### 스토어 규정 준수

각 스토어 설문의 진행 상황을 기록합니다. 스토어 빌드는 아직 `false`인 것을 알려 줍니다.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Apple의 [연령 등급](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [개인정보](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy), [암호화](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), Google의 [데이터 보안](https://support.google.com/googleplay/android-developer/answer/10787469), Steam의 [콘텐츠 설문](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)을 마치세요. `apple.info.ITSAppUsesNonExemptEncryption`은 빌드 안에서 암호화 질문에 답합니다.

## App Store Connect

iOS IPA는 App Store 프로필로, macOS `.pkg`는 설치 프로그램 ID로 서명하고 올립니다.

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

도구는 빌드 번호를 확인하고 TestFlight 처리 결과를 보고합니다. 올릴 때마다 `build_number`를 높이세요. 심사는 App Store Connect에서 제출합니다.

알아둘 점:

- 모든 Apple 번들에는 개인정보 매니페스트가 있으며, `apple.privacy`로 앱의 선언을 더합니다.
- 스크롤 가장자리 효과와 일부 배경 흐림은 Apple 자체 컨트롤처럼 Core Animation의 비공개 API를 씁니다. App Review가 이의를 제기할 수 있습니다.
- `apple.multiple_scenes: true`로 iPad 사용자가 앱 창을 여러 개 열 수 있습니다.

## 스토어 에셋 팩

큰 에셋은 Android와 iOS에서 기본 앱과 따로 내려받을 수 있습니다.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time`은 앱과 함께, `fast-follow`는 바로 뒤에 옵니다.
- 고루틴에서 `mobile.AssetPackReady`와 `mobile.OpenAssetPackFile`로 읽습니다.
- iOS에는 Xcode 26, App Group, `sign.asset_packs_profile`이 필요하며, `.aar` 파일을 IPA와 함께 올립니다([Apple 안내](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Steam 디포

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

각 `dist/<name>-<version>-<target>` 폴더를 해당 디포에 올립니다. 업데이트는 Steam이 합니다. Linux x64 디포는 Steam Linux Runtime용 GTK 4를 담으므로 `nsgo-gtk/`를 런처 옆에 두세요. 로컬에서 시험하려면 `steam: {app_id: 480}`을 자신의 App ID로 바꿉니다.
