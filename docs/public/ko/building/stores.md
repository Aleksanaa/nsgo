---
title: 앱 스토어
description: 스토어 패키지를 빌드하고, Google Play와 App Store Connect에 게시하고, 스토어 정보를 작성하고, 에셋 팩과 Steam 디포를 배포합니다.
group: 빌드와 배포
order: 35
---

`-channel store` 또는 `updates.channel: store`를 설정하면 인스톨러와 설치 스크립트 대신 자체적으로 업데이트를 제공하는 스토어용으로 데스크톱 및 Android 타겟을 빌드합니다:

| 타겟 | 스토어 패키지 |
| --- | --- |
| macOS | Mac App Store용 `<name>-<version>-macos-<arch>.pkg`: App Sandbox 내의 앱으로, 프로비저닝 프로필의 인증서로 서명하고 팀의 인스톨러 인증서로 패키징합니다 |
| Windows | Microsoft Store용 `<name>-<version>-windows-<arch>.msix`: 게시 시 스토어가 서명합니다 |
| Linux | 설치 가능한 `<name>-<version>-linux-<arch>.flatpak`과 함께, GNOME 런타임 기반 Flathub 또는 `flatpak-builder`용 AppStream이 포함된 `.tar.gz` 및 `flatpak/<id>.yml` |
| Android | `sign.keystore`(업로드 키)로 서명된 Google Play용 App Bundle `<name>-<version>-android-<arch>.aab` |

MSIX는 각 언어의 표시 이름을 카탈로그의 `appName`에서 읽고 없으면 소스 언어로 폴백합니다. 시작 메뉴, 작업 표시줄, 스토어 로고에는 100%, 125%, 150%, 200%, 400% 배율이 포함됩니다. 도구가 macOS에서 리소스 인덱스를 직접 작성하므로 Windows SDK가 필요하지 않습니다.

스토어 채널에서 `-target macos`를 지정하면 `-target macos_universal`과 마찬가지로 두 macOS 아키텍처를 모두 선택해 하나의 `<name>-<version>-macos-universal.pkg`를 생성합니다. `arm64-v8a`와 `x86_64`를 모두 담은 하나의 `<name>-<version>-android-universal.aab`를 만들려면 `-target android_arm64,android_x64`를 선택하세요. x86_64 슬라이스에는 Android NDK가 필요합니다.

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

`android.target_sdk`가 설정되지 않으면 런타임은 API 36을 타겟팅합니다. 2026년 8월 31일부터 [Google Play가 요구](https://support.google.com/googleplay/android-developer/answer/11926878)하는 신규 모바일 앱 및 업데이트 기준인 API 36 미만에서는 Android App Bundle 빌드가 실패합니다. 독립 실행형 APK 빌드는 경고만 출력하고 계속 진행합니다.

Mac 패키지를 업로드용으로 서명하려면 `sign.macos_profile`을 설정하세요. 위젯이 없다면 서명되지 않은 패키지도 샌드박스 안에서 실행되므로 앱 컨테이너, 네트워크, 사용자가 선택한 파일에 대한 접근을 테스트할 수 있습니다. 위젯이 포함된 스토어 빌드에서는 `<id>`용 `sign.macos_profile`과 같은 팀 소속이며 `apple.app_group`(기본값 `group.<id>`)을 부여하는 `<id>.widgets`용 macOS `sign.widgets_profile`이 모두 필요합니다. 두 번들 모두 해당 공유 컨테이너를 사용하며 홈 디렉터리 예외는 추가되지 않습니다. `-installers=false`를 주면 `.pkg`와 인스톨러 인증서는 생략하되 샌드박스와 프로필 서명은 유지합니다. `.msix`는 Partner Center에, `.aab`는 Play Console에 업로드하세요. 릴리스에 명시된 아카이브가 올라가면 `flatpak/<id>.yml`을 Flathub에 제출하세요. 로컬에서도 `flatpak-builder`로 빌드할 수 있으며, `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`으로 번들을 설치할 수 있습니다(일치하는 GNOME 런타임이 설치되어 있거나 설정된 리모트에서 받을 수 있어야 함). 빌드는 Linux 툴체인 없이 Go로 번들을 작성합니다. 스토어 패키지는 아트워크가 없을 때 투명 아이콘을 사용하고 `linux.categories`가 없으면 Utility를 사용합니다. 스토어 외부에서 설치하도록 MSIX에 서명하려면 [`sign.certificate`](signing.md#windows-패키지-서명)를 설정하세요. 인증서 주체가 `windows.store.publisher`와 일치해야 하며 설치 대상 머신이 인증서를 신뢰해야 합니다. 서명 설정을 비워 두면 업로드된 패키지에 스토어가 서명합니다.

## Google Play에 게시

Google Play Developer API를 활성화하고 선택한 트랙에 앱을 릴리스할 권한을 서비스 계정에 부여하세요. 계정의 JSON 키 또는 키 파일 경로를 `NSGO_PLAY_SERVICE_ACCOUNT`에 설정합니다. [Google Play API 설정](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

이 명령은 `build.output/releases`에서 프로젝트 버전에 맞는 App Bundle을 찾습니다. 빌드가 여러 개일 때는 플래그 뒤에 `.aab` 경로를 넘겨 파일을 선택하세요. 트랙에는 `internal`, `production` 또는 비공개 테스트의 트랙 ID를 지정합니다. 명령은 번들에서 패키지와 버전 코드를 읽어 해당 트랙의 모든 기존 릴리스보다 높은 코드인지 확인한 뒤 번들을 업로드하고 릴리스를 커밋합니다.

## 스토어 등록정보

스토어 메타데이터(제목, 부제, 설명, 키워드, 릴리스 노트, URL, 스크린샷, 미리보기)는 저장소의 `store/`(또는 `nsgo.yaml`의 `store.dir`) 아래에 평문 YAML과 Markdown으로 저장됩니다:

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

두 `listing.yaml` 파일 모두 `version: 1`이 필수이며 알 수 없는 키를 거부합니다. `zh-Hans` 같은 표준 로케일 디렉터리는 `app_store.locale`이나 `google_play.locale`로 스토어별로 재정의하지 않는 한 각 스토어의 코드(App Store Connect에서는 `zh-Hans`, Google Play에서는 `zh-CN`)로 자동 매핑됩니다.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

유효성 검사는 자격 증명을 읽거나 HTTP 요청을 보내기 전에 먼저 실행되어 필수 필드, 로케일 코드, URL 스킴, 미디어 파일과 개수(App Store 디스플레이 유형당 스크린샷 최대 10개 및 미리보기 최대 3개, Google Play 이미지 유형당 스크린샷 최대 8개), 글자 수 제한(App Store: 제목 30, 부제 30, 키워드 100, 프로모션 텍스트 170, 설명 4000, 릴리스 노트 4000 / Google Play: 제목 30, 간단한 설명 80, 설명 4000, 릴리스 노트 500)을 확인합니다.

업로드 자격 증명은 오직 환경 변수에서만 읽어옵니다. App Store Connect에는 `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID`, `NSGO_APP_STORE_ISSUER`(없으면 공증 키 `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`로 폴백)를, Google Play에는 `NSGO_PLAY_SERVICE_ACCOUNT`(서비스 계정 JSON 파일 경로 또는 JSON 텍스트)를 사용합니다.

### 스토어 컴플라이언스

`nsgo.yaml`을 사용해 각 릴리스 설문지의 완료 상태를 추적할 수 있습니다.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

설문지를 완료한 뒤 해당 항목을 `true`로 설정하세요. 일치하는 `-channel store` 또는 `-channel steam` 빌드는 `false`로 남아 있는 항목에 대해 알림을 출력합니다. YAML에서 추적하지 않을 항목은 생략해도 됩니다.

- App Store Connect에서 [연령 등급 설문지](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)와 [앱 개인정보 보호 세부 정보](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)를 작성하세요.
- Apple의 [암호화 설문지](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)의 경우 `apple.info.ITSAppUsesNonExemptEncryption`을 YAML 불리언으로 설정하세요. Apple에서 승인 코드를 발급받았다면 `apple.info.ITSEncryptionExportComplianceCode`에 문자열로 넣으세요. 키를 생략하고 업로드 시 직접 답변할 수도 있습니다. Apple 스토어 빌드는 이 키들의 타입과 번들의 개인정보 보호 매니페스트 구조를 검사합니다.
- Play Console에서 [데이터 보안](https://support.google.com/googleplay/android-developer/answer/10787469) 섹션을 작성하세요. 내부 테스트 트랙으로만 배포되는 앱은 면제됩니다.
- 심사를 위해 게임을 제출하기 전에 Steamworks에서 [콘텐츠 설문조사](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)를 완료하세요.

## App Store Connect

App Store Connect에서 앱을 생성하고, App Store 배포 프로필로 iOS 기기 IPA를 서명하거나 팀의 인스톨러 인증서로 macOS 스토어 PKG를 서명하세요. Xcode가 있는 Mac에서 `NSGO_APP_STORE_KEY`에 App Store Connect 팀 키 `.p8` 파일 경로 또는 내용을, `NSGO_APP_STORE_KEY_ID`에 키 ID를, `NSGO_APP_STORE_ISSUER`에 발급자 ID를 설정하세요. 이 값들이 없으면 스토어 등록정보와 마찬가지로 공증 키(`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`)를 사용합니다. 해당 키에 앱 접근 권한과 빌드 업로드 권한을 부여하세요.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

이 명령은 업로드 전 번들의 빌드 번호를 확인한 뒤 TestFlight에 대한 Apple의 처리 결과를 보고합니다. 다음 업로드를 위해서는 `build_number`를 올려야 합니다. macOS 빌드 번호는 모든 앱 버전에 걸쳐 계속 증가해야 하지만, iOS는 새 버전마다 번호를 다시 시작할 수 있습니다. 처리가 끝난 빌드는 App Store Connect에서 별도로 앱 심사에 제출하세요. [Apple의 배포 가이드](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

macOS와 iOS에서 스크롤 뷰의 가장자리 효과(`Scroll.EdgeEffects`), `IOS.BackdropMaterial`이 없는 macOS 배경 블러, 그리고 배경 컬러 필터(단독 사용 또는 `IOS.BackdropMaterial`이 없는 블러 위에 사용)는 반경을 지정해 블러를 주거나 뷰 전체에서 블러를 변화시키거나 배경 컬러 행렬을 적용하는 공개 API가 없기 때문에 AppKit과 UIKit의 머티리얼·가장자리 효과와 마찬가지로 Core Animation의 비공개 `CABackdropLayer` 및 `CAFilter`를 통해 그립니다. App Store 심사에서 비공개 API 사용을 이유로 앱을 거부할 가능성이 있습니다. NSGo는 가장자리 바가 있는 스크롤 뷰와 해당 배경 필터에만 이를 호출하지만, 모든 macOS 및 iOS 빌드 바이너리에는 해당 심볼 이름이 포함됩니다.

`build`가 작성하는 모든 Apple 번들(앱, 위젯 확장, App Clip, Apple Watch 앱, `-dynamic` `-embed` 프레임워크)에는 개인정보 보호 매니페스트인 `PrivacyInfo.xcprivacy`가 포함되어 NSGo와 Go 런타임이 사용하는 필수 사유 API(user defaults `CA92.1`, file timestamps `C617.1`, system boot time `35F9.1`)를 선언합니다. `apple.privacy`에는 앱 자체의 `accessed_apis`(카테고리별 사유), `tracking`, `tracking_domains`, `collected_data`(Apple이 정한 `NSPrivacyCollectedDataTypes` 항목)를 추가할 수 있으며, `resources/`에 있는 `PrivacyInfo.xcprivacy`는 덮어쓰이지 않고 병합됩니다.

`build`가 기기용으로 작성하는 각 iOS, tvOS, watchOS 번들(앱, 위젯 확장, App Clip)의 `Info.plist`에는 빌드에 사용된 Xcode에서 읽어 온 SDK 및 Xcode `DT` 키(App Store Connect가 확인함)와 `UIRequiredDeviceCapabilities: [arm64]`가 들어갑니다. 시뮬레이터 번들에서는 제외되며 `apple.info`가 설정한 키는 기존 값을 유지합니다. `apple.multiple_scenes: true`는 iOS 앱의 씬 매니페스트에서 기본값이 false인 `UIApplicationSupportsMultipleScenes`를 활성화합니다. 그러면 사용자가 iPad에서 앱 창을 여러 개 열 수 있고, 각 창은 닫을 때까지 앱의 메인 뷰를 새로 표시하며 독립된 상태와 앱의 공유 시그널 및 스토리지를 사용합니다.

## 스토어 애셋 팩

`mobile.asset_packs`에 대용량 애셋 디렉터리를 선언하세요. 해당 디렉터리 안의 파일은 기본 Android App Bundle 및 iOS 앱과 분리되어 전송됩니다. 팩 이름은 소문자로 시작해야 하며 소문자, 숫자, 밑줄을 포함할 수 있습니다.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

`go tool nsgo build -channel store -target android_arm64`로 Android 팩을 빌드하세요. 기기에서 번들을 테스트하려면 `bundletool build-apks --local-testing`과 `bundletool install-apks`를 사용하세요. NSGo는 설치된 `install-time` 팩을 열 수 있습니다. `fast-follow` 모듈은 Play 배포용으로 포함되지만 Play Asset Delivery SDK에서 해당 팩을 읽는 기능은 아직 구현 중입니다.

iOS에서는 `go tool nsgo build -target ios`가 `install-time`을 Apple의 essential 정책으로, `fast-follow`를 prefetch로 매핑하여 첫 설치와 업데이트 모두에 적용합니다. Xcode 26 이상이 Background Assets 다운로더를 빌드합니다. 공유 `apple.app_group` 또는 기본 `group.<id>`를 사용하세요. 앱의 `sign.profile`과 `<id>.assetdownloader` 확장의 `sign.asset_packs_profile` 모두 해당 그룹이 필요합니다. `dist/releases`의 `.aar` 파일들을 App Store Connect의 애셋 팩 업로드 워크플로를 통해 IPA와 함께 업로드하세요. [관리형 애셋 팩 만들기](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

고루틴에서 `mobile.AssetPackReady(ctx, "levels")`를 호출해 준비 여부를 확인하고 `mobile.OpenAssetPackFile("levels", "intro.map")`으로 선언된 디렉터리 기준 상대 경로의 파일을 여세요. 사용 후 반환된 리더를 닫아야 합니다. [Apple 애셋 팩 로컬 테스트](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Steam 디포

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

기본으로 이 채널을 사용하려면 `updates.channel: steam`을 설정하세요. macOS, Windows, Linux 타겟을 선택합니다. 각 `dist/<name>-<version>-<target>` 디렉터리를 해당하는 Steam 디포(depot)에 업로드하고, 실행 옵션으로 macOS에서는 앱 번들을, Windows와 Linux arm64에서는 실행 파일을, Linux x64에서는 `steam-launch.sh`를 지정하세요. 업데이트는 Steam이 처리합니다. 디렉터리에는 인스톨러, 자체 업데이터, `steam_appid.txt`가 포함되지 않습니다.

Linux x64 디포에는 Steam Linux Runtime 3.0 및 4.0용 GTK 4와 의존 라이브러리가 포함되며, 런처는 시스템에 GTK 4.14 이상이 없을 때만 이를 사용합니다. 런처 옆에 `nsgo-gtk/`을 그대로 두세요. 그 안의 `licenses/`에는 GLib, Pango, GTK에 대한 LGPL 요구사항인 라이브러리 라이선스, 빌드된 소스 코드, 빌드 스크립트가 들어 있습니다. Linux arm64는 런타임에 GTK 4가 설치되어 있어야 합니다.

Steam 클라이언트 외부에서 로컬로 테스트하려면 `nsgo.yaml`에 `steam: {app_id: 480}`을 설정하되 480 대신 여러분의 Steamworks App ID를 넣으세요. `go tool nsgo dev`는 네이티브 빌드 디렉터리의 `steam_appid.txt`에 이 ID를 기록하고 해당 디렉터리를 작업 디렉터리로 삼아 앱을 실행합니다. [Steamworks API](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
