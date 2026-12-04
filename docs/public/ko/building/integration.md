---
title: 시스템 통합
description: 로그인 시 실행, 문서와 링크 열기, 공유 받기, QuickLook 미리보기, App Clip.
group: 빌드와 배포
order: 32
---

## 로그인 시 실행

`desktop.SetLaunchAtLogin(cx, on)`은 플랫폼의 로그인 메커니즘에 앱을 등록하고, `desktop.LaunchAtLogin(cx, done)`은 이를 읽습니다. 현재 도구로 빌드한 MSIX에는 기본적으로 비활성화된 시작 작업(startup task)이 자동으로 포함되며, 활성화할 때는 사용자의 시작 앱 스위치와 관리자 정책을 따릅니다. 일반 Windows 및 Linux 설치본은 Run 레지스트리 값과 XDG 자동 시작 엔트리를 사용합니다. macOS는 번들 앱의 네이티브 로그인 서비스를 사용합니다.

Flatpak은 호스트 설정 파일 접근 권한을 주지 않고 동의 여부를 물을 수 있는 Background 포털을 요청합니다. 이후 읽기는 네이티브 응답을 기다립니다. 이 포털에는 읽기 전용 시작 쿼리가 없기 때문에 Flatpak 읽기는 현재 실행에서 마지막으로 확인된 응답만 반환하고(확인 전에는 false), 앱 외부에서의 변경을 감지하거나 다음 실행에서 설정을 복원할 수 없습니다.

외부에서 패키징된 Snap은 앱에 자동 시작 파일명을 선언합니다:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo는 해당 파일명을 `$SNAP_USER_DATA/.config/autostart` 아래에 작성하며 snapd는 앱의 래퍼를 통해 이를 실행합니다. `desktop.LaunchedAtLogin(cx)`는 MSIX StartupTask 활성화를 포함해 앱이 빌드되기 전에 로그인 실행 여부를 구분합니다.

## 파일 형식

`file_types`는 앱이 여는 문서를 등록합니다. macOS의 Finder, Dock, '다음으로 열기', Windows의 Windows 인스톨러나 MSIX를 통한 탐색기 '연결 프로그램', Linux의 Debian, Arch, AppImage, Flatpak 패키지 데스크톱 엔트리, iOS의 '다음에서 열기'가 여기에 해당합니다:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

Windows 인스톨러는 사용자의 기본 연결 프로그램을 바꾸지 않고 '연결 프로그램' 목록에만 앱을 추가하며, 업그레이드와 제거 시 등록을 삭제합니다. Linux는 고정 테이블에서 흔한 확장자의 MIME 타입을 지정하고, 알 수 없는 앱 자체 타입의 확장자에는 공유 MIME-info 정의와 함께 `application/x-<type id>`를 부여합니다. `mime`은 기존 타입을 지정하며, 테이블에 없는 확장자를 가진 임포트된 타입에는 이를 설정해야 합니다. AppImage를 직접 실행하는 것만으로는 아무것도 등록되지 않으며 데스크톱 통합 도구가 엔트리와 정의를 설치합니다.

앱은 `desktop.OnOpenFiles`로 파일을 수신하며, 실행 중인 상태에서 Windows나 Linux로 새 실행이 들어오거나 iOS 씬 문서 열기가 발생할 때도 수신합니다. 앱을 실행시킨 파일들은 첫 번째 핸들러가 등록될 때까지 대기합니다:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

iOS에서는 일반 문서들이 원래 이름을 유지한 채 앱 소유의 임시 파일로 임포트됩니다. 파일 프로바이더 읽기는 UI 스레드 밖에서 조율되며 핸들러가 실행되기 전에 보안 스코프가 종료됩니다. 임포트된 파일을 보관하려면 `cx.DataDir()`로 옮기세요. 편집 내용은 복사본에 반영됩니다. iOS는 앱의 문서 아이콘을 사용하며 `icon`은 macOS에 적용됩니다. App Clip과 tvOS 패키지는 문서 타입을 등록하지 않습니다. 파일 열기는 `OnOpenLinks`와 분리되어 유지됩니다.

`desktop.AddRecentFile(cx, path)`는 사용자가 연 문서를 macOS의 Dock 메뉴와 파일 › 최근 항목 열기, Windows의 점프 목록 최근 항목 카테고리, Linux의 데스크톱 최근 사용 파일에 기록합니다. 목록에서 선택하면 같은 핸들러로 전달됩니다. `desktop.ClearRecentFiles`는 앱의 기록을 지우되 Linux에서 공유 파일에 대한 다른 앱의 기록은 유지하며, Linux는 GTK의 기록 설정도 따릅니다.

`desktop.SetDockMenu(cx, items)`는 앱 아이콘에 동작을 설정합니다. macOS의 Dock 메뉴, Windows의 점프 목록 작업, 그리고 퀵리스트가 지원되는 Linux의 Ubuntu dock, Plasma, Dash to Dock의 퀵리스트가 여기에 해당합니다. Linux에서는 앱의 `id`와 일치하는 설치된 데스크톱 엔트리가 필요하며 하위 메뉴, 구분선, 체크된 항목, 비활성화된 항목을 유지합니다. 메뉴는 이를 설정한 스코프에 속하며 앱의 창들 중 마지막으로 설정한 호출이 기존 메뉴를 대체합니다.

## 링크

`url_schemes`는 브라우저나 다른 앱, `open`, `start`, `xdg-open`에서 앱을 여는 `myapp://settings` 같은 앱 고유 링크를 등록합니다. macOS, iOS, Android 앱과 Windows 인스톨러 및 MSIX 패키지, 그리고 Debian, Arch, AppImage, Flatpak 패키지에 포함된 Linux 데스크톱 엔트리가 이를 등록하며 제거 시 삭제됩니다.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

앱은 `desktop.OnOpenLinks`로 링크를 수신하며 실행 중일 때도 작동합니다. Windows와 Linux에서는 두 번째 실행이 실행 중인 앱에 링크를 넘기고 종료됩니다. 앱을 실행시킨 링크는 첫 번째 핸들러를 기다립니다. 누구나 이런 링크를 만들 수 있고 Windows와 Linux에서는 앱이 시작될 때 전달된 어떤 URL이든 핸들러로 들어오므로, 스킴을 검사하고 링크가 상태를 변경하기 전에 사용자에게 확인을 받으세요:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

iOS와 Android에서는 `mobile.OnOpenLinks`가 시작 시와 실행 중에 링크를 수신합니다. iOS 시뮬레이터에서는 `xcrun simctl openurl booted myapp://settings`로, Android에서는 `adb shell am start -a android.intent.action.VIEW -d myapp://settings`로 열 수 있습니다. 테스트에서는 `app.OpenLinks("myapp://settings")`로 전달합니다.

iOS 유니버설 링크를 사용하려면 `app_links: [links.example.com]`으로 명시적인 HTTPS 호스트를 선언하세요. 각 호스트는 스킴, 경로, 포트, IP 주소, 와일드카드 없는 DNS 이름이어야 하며, 소문자로 변환되고 중복은 거부됩니다. 도구는 Xcode 관리 서명을 포함해 전체 앱의 Associated Domains entitlement에 `applinks:<host>`를 기록하며, IPA 프로필도 이를 승인해야 합니다. App Clip은 `app_clip.domains`에서 온 별도의 `appclips:` 클레임을 유지합니다.

각 호스트는 `https://<host>/.well-known/apple-app-site-association`에서 전체 앱을 지정하는 `apple-app-site-association` 파일을 제공해야 합니다. 패키지 메타데이터만으로는 유니버설 링크가 승인되지 않습니다. [Apple의 연관 도메인 요구사항](https://developer.apple.com/documentation/xcode/supporting-associated-domains)에서 서버 설정을 설명합니다. 애드혹 시뮬레이터 서명은 제한된 개발자 entitlement를 생략하므로 델리게이트 테스트만으로 서버 연관이 증명되지는 않습니다.

iOS에서 `mobile.OpenedURL(cx)`는 첫 번째 루트가 마운트되기 전의 초기값을 포함해 가장 최근의 App Clip 호출, 유니버설 링크 또는 커스텀 스킴 URL을 추적합니다. 커스텀 스킴 전달은 여전히 `mobile.OnOpenLinks`에도 도달하며 해당 핸들러가 실행될 때 호출 값이 최신 상태가 됩니다. 파일 열기는 `OnOpenFiles`에 머무르며 호출 URL을 덮어쓰지 않습니다. Android/Web 호출 지원은 #1475에서 별도로 추적 중입니다.

## Android App Links

`app_links`는 해당 링크가 전체 Android 앱을 열도록 할 명시적 HTTPS 호스트들을 지정합니다:

```yaml
app_links: [example.com, shop.example.com]
```

APK와 App Bundle은 각 호스트에 대해 `autoVerify`가 켜진 탐색 가능한(browsable) `ACTION_VIEW` 필터를 선언합니다. 스킴, 경로, 포트, 와일드카드, IP 주소가 없는 DNS 호스트만 사용하세요. 앱의 패키지 ID와 서명 인증서 지문이 담긴 `https://<host>/.well-known/assetlinks.json` 파일을 호스트에서 제공해야 Android가 링크를 앱으로 라우팅하기 전에 연관을 검증합니다. 도구는 연관 파일을 게시하지 않으며, 설정 방법은 [Android 검증 가이드](https://developer.android.com/training/app-links/verify-applinks)에 나와 있습니다. 임베드된 Android 호스트는 자체 인텐트 필터를 선언하고 수락된 링크를 `NsgoView`로 전달해야 합니다.

`mobile.OpenedURL(cx)`는 첫 번째 루트 렌더링 전에 수락된 호출 URL을 읽고, 실행 중인 앱을 다른 링크가 열면 변경됩니다. `mobile.OnOpenLinks` 역시 수락된 각 링크를 수신합니다. 전체 페이지 웹 앱은 브라우저 히스토리와 해시 변경을 포함해 현재 페이지 주소를 `mobile.OpenedURL`로 읽으며, 다른 페이지 안에 마운트된 앱은 상위 페이지의 주소를 읽지 않습니다. 앱이 주소를 직접 쓰기도 할 때는 [`cx.AppURL`](../addresses.md)을 사용하세요.

## Android에서 공유 받기

Android 공유 시트에서 앱이 처리할 MIME 타입을 선택하세요:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK와 App Bundle 빌드는 단일 항목과 다중 항목 모두에 대해 해당 타입을 등록합니다. 각 공유를 받으려면 [`mobile.OnShared`](../services.md#링크와-파일-열기)를 등록하세요.

경로 기반 주소를 사용하는 웹 앱은 `web.base`를 배포 디렉터리(`/` 또는 `/my-app/`)로 설정하고 프로덕션 서버가 애플리케이션 라우트에 대해 `index.html`을 서빙하도록 구성하세요. 개발 서버는 이미 HTML 내비게이션 요청에 대해 이 폴백을 제공합니다. 딥 링크가 새로 고침될 때도 애셋은 고정된 HTML base를 기준으로 상대 경로를 유지합니다. [애플리케이션 주소](../addresses.md)를 참고하세요.

## iOS에서 공유 받기

공유 확장(share extension)이 수락하는 Uniform Type Identifier를 URL과 텍스트 타입이 넓은 범위의 파일 타입보다 먼저 오도록 선언하세요:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build`와 `dev`는 앱과 함께 Go 공유 확장인 `<id>.share`를 패키징합니다. Xcode는 기기 실행 시 이에 서명하고 App Group을 등록합니다. IPA의 경우 `<id>`와 `<id>.share` 모두에 같은 App Group을 활성화해야 하며 `sign.profile`과 `sign.share_profile`이 이를 부여해야 합니다. App Clip, tvOS, watchOS에는 공유 확장이 없습니다.

확장은 최대 128개 항목과 512 MiB의 파일을 App Group에 복사한 뒤 공유 시트를 완료합니다. `mobile.OnShared`는 앱이 활성화되어 있는 동안 또는 사용자가 다음에 앱을 열 때 이 배치를 수신하며, 전달되기 전에 확장이나 앱이 종료되어도 유지됩니다. iOS는 Share 확장이 자신을 포함한 앱을 포그라운드로 올리거나 실행할 수 있는 지원 API를 제공하지 않으므로 이 핸드오프가 자동으로 앱을 열지는 않습니다.

## App Clip

App Clip은 앱을 설치하지 않고도 링크, 코드, NFC 태그를 통해 실행되는 iOS 앱의 작은 일부입니다. `app_clip`은 표시할 부분만 링크하도록 별도의 `main` 패키지에서 App Clip을 빌드해 iOS 패키지에 넣습니다:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

클립은 자신을 연 링크를 `mobile.OpenedURL`로 읽으며 다른 링크로 다시 열리면 값이 바뀝니다. `mobile.IsAppClip`은 코드가 App Clip으로 실행 중인지 여부를 반환합니다. 시스템은 최대 15 MB(링크로만 여는 경우 iOS 17부터 100 MB)까지의 클립을 다운로드하며 이를 초과하면 `build`가 거부합니다(`ui`를 링크한 클립은 약 11 MB입니다). `dev -target ios_simulator -clip https://example.com/order?table=12`는 시뮬레이터에서 해당 링크로 클립만 단독 실행하고, `-target ios`는 iPhone에서 실행하며 링크의 QR 코드를 출력합니다(설정 > 개발자 > Local Experiences에 링크를 추가한 뒤 카메라로 스캔하세요). 개발 심볼 때문에 클립이 QR 크기 제한을 넘으면 `-release`를 사용하세요. Apple은 개인 팀이 아닌 Apple Developer Program 유료 팀에 대해서만 App Clip 서명을 허용합니다.

`dev -target ios`와 `build -run -target ios`는 전체 앱 안에 클립을 함께 유지합니다. Xcode가 별도 타겟으로 클립에 서명하고 앱 서명 전에 임베드합니다. 자동 서명을 쓰려면 Xcode에 로그인된 유료 팀 계정과 앱·클립 양쪽의 프로비저닝이 필요합니다. App Store 배포 시에는 `<id>`에 App Clips를 활성화하고 `sign.clip_profile`로 클립에 서명하며 도메인의 `apple-app-site-association` 파일을 제공하세요. 저장소의 `examples/appclip`은 클립으로 테이블에서 주문하는 카페 예제입니다.

주문 정보나 기타 로컬 데이터를 전체 앱으로 넘기려면 `app_clip`과 함께 명시적인 그룹을 설정하세요:

```yaml
apple:
  app_group: group.dev.example.hello
```

그러면 클립과 전체 앱이 해당 그룹의 컨테이너에서 `cx.DataDir()`과 `cx.Storage()`를 공유합니다. 클립이 작성한 데이터 디렉터리 아래의 파일과 키-값 항목들은 전체 앱이 시작될 때 사용할 수 있습니다. `cx.LogsDir()`도 해당 디렉터리를 따르지만 각 번들은 자체 캐시를 유지합니다. Xcode 서명은 두 타겟 모두에 대해 그룹 권한을 요청하며, 프로필을 사용할 때는 두 App ID에 같은 그룹을 활성화하고 `sign.profile`과 `sign.clip_profile`에서 부여해야 합니다. 권한이 누락되면 서명이 거부되고, 접근할 수 없는 그룹은 시작을 중단시킵니다. 호스트의 명시적 데이터 디렉터리는 여전히 우선합니다.

`apple.app_group`이 없으면 각 번들은 자체 샌드박스 스토리지를 유지합니다. 이 설정을 켜더라도 이전에 각 샌드박스에 저장된 데이터가 마이그레이션되지는 않으며, 위젯만 있는 앱은 기존 스토리지 위치를 유지합니다. 공유 비밀 정보는 일반 스토리지 대신 키체인에 보관하세요. 카페 예제는 클립의 주문을 저장하고 전체 앱에서 표시합니다.

클립 내부에서 사용자의 명시적인 동작이 일어났을 때 `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)`을 호출해 StoreKit이 대응하는 전체 앱을 추천하도록 요청할 수 있습니다. `AppClipOverlayBottomRaised`는 하단 바 공간을 남겨 둡니다. 반환된 함수는 해당 요청을 닫으며, 스코프 정리 시에도 닫히고 이전 요청은 더 새로운 요청을 닫을 수 없습니다. 네이티브 iOS App Clip 외부에서의 호출은 아무것도 하지 않습니다. 추천을 로드해 표시할 수 있는지 여부는 App Store가 결정하므로 이 호출은 표시 성공이나 설치 여부를 반환하지 않습니다. 전체 앱을 설치하지 않아도 클립의 작업을 완료할 수 있도록 유지하세요. [Apple 오버레이 가이드](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## 위젯과 실시간 현황

`build`와 `dev`는 별도 단계 없이 Xcode의 Swift 컴파일러로 macOS 및 iOS 패키지에 앱의 위젯과 실시간 현황(Live Activities)을 그리는 확장을 함께 컴파일합니다. iOS에서는 앱과 위젯이 앱 그룹을 공유하므로, iPhone에서 `-run`을 실행하면 Xcode가 둘 다 서명하고 그룹을 등록하며, IPA의 경우에는 `<id>`와 `<id>.widgets` 모두에 그룹을 활성화하고 `sign.widgets_profile`로 확장에 서명하세요. Android 독립 실행형 APK와 AAB에는 `widgets`의 App Widget 프로바이더와 리소스가 포함되며, 앱 빌드에 SDK나 Java 컴파일러 없이도 사전 빌드된 Java 런타임이 타임라인을 그립니다. Android 16에서는 별도 확장이 필요 없는 Live Updates로 실시간 현황을 표시합니다. 구성과 API는 [위젯](../widgets.md) 및 [실시간 현황](../live-activities.md)에서 다룹니다.
