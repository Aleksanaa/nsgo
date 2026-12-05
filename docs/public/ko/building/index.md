---
title: 빌드
description: 모든 대상에 맞는 앱 릴리스 패키지를 빌드하고 배포할 파일을 찾습니다.
group: 빌드와 배포
order: 30
---

```sh
go tool nsgo build
```

`build`는 `nsgo.yaml`에 나열된 각 타겟에 대해 디버그 심볼을 제거한 릴리스 패키지를 `dist/<name>-<version>-<target>`에 생성합니다. 결과물은 `.app`, `.ipa`, `.apk`, Windows 및 Linux 디렉터리, 또는 웹 사이트입니다. `-target`을 지정하면 타겟 목록을 대체하며, `all`은 Go와 Xcode만으로 빌드할 수 있는 모든 타겟을 뜻합니다. Android NDK가 설치되어 있으면 `android_x64`를 추가할 수 있고, [미니 프로그램](../extensions.md)용으로는 `miniprogram` 또는 `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay`, `miniprogram_douyin` 중 하나를, [미니 게임](../extensions.md)용으로는 `minigame` 또는 `minigame_wechat`, `minigame_douyin` 중 하나를, [HarmonyOS](../extensions.md)용으로는 `harmonyos`를 추가합니다(모두 실험적). `-run`은 현재 머신용으로 빌드된 패키지를 실행하거나, `-device`로 지정한 iPhone, 시뮬레이터, Android 기기에 설치합니다.

배포할 모든 파일은 `dist/releases`에 모이므로 이 디렉터리만 확인하면 됩니다:

| `dist/releases` 내부 | 내용 |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | macOS, Windows, Linux용 [인스톨러](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate 및 호환 런처용 델타 업데이트 제어 파일 |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | 스토어 또는 기기 배포용 iOS, tvOS, Android 패키지 |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` 및 `flatpak/` | `store` 빌드의 [스토어 패키지](stores.md) |
| `install.sh`, `install.ps1` | [GitHub 릴리스](publishing.md#github에-게시)에서 앱을 설치하는 스크립트 |
| `appcast-<target>.xml` | 앱이 [업데이트](publishing.md#업데이트)를 확인하는 피드 |
| `homebrew/<name>.rb`, `winget/` | 직접 배포(direct)용 [Homebrew cask 및 winget 매니페스트](publishing.md#채널) |
| `*-web.zip` | 압축 해제 후 그대로 서빙할 수 있는 웹 사이트 |
| `miniprogram/<platform>/` | 각 플랫폼 개발자 도구에서 업로드할 미니 프로그램 프로젝트 |

각 파일은 `hello-1.2.0-windows-x64-setup.exe`처럼 `<name>-<version>-<system>-<arch>` 형식으로 이름이 지어져 릴리스 페이지에서 사용자가 자신의 시스템에 맞는 파일을 쉽게 찾을 수 있으며, 옆에 `.sha256` 파일이 함께 생성됩니다. 다른 버전을 빌드하면 먼저 디렉터리를 비우고, 다른 머신에서 같은 버전을 빌드할 때는 기존 디렉터리에 추가됩니다. 시뮬레이터와 watchOS 패키지는 각각의 `dist/<name>-<version>-<target>` 디렉터리에 남습니다.

웹 사이트에는 원본 모듈보다 크기가 작을 경우 `.wasm.br`과 `.wasm.gz` 파일도 포함됩니다. 사전 압축 파일을 지원하는 호스트에서는 이를 활성화하고, 원래 `.wasm` URL에서 `Content-Type: application/wasm`, 일치하는 `Content-Encoding`, `Vary: Accept-Encoding` 헤더와 함께 서빙하세요. 원본 모듈 자체는 어떤 정적 호스트에서도 동작합니다. [웹에 게시하기](../web.md)에서는 시맨틱 헤딩, 브라우저 링크, 페이지별 메타데이터, CDN 로딩을 다룹니다.

## 터미널

`go tool nsgo dev -target tui`로 대화형 터미널에서 앱을 실행할 수 있습니다. `go tool nsgo test -target tui`는 `nsgotest.Main`을 통해 터미널에서 테스트를 실행하며, 테스트 프로세스당 하나의 애플리케이션이 실행됩니다. 크기는 터미널이 결정하며 셀 하나는 8×16 레이아웃 포인트에 해당합니다. 애플리케이션의 스타일을 명시적으로 선택하세요. 컴포넌트들은 일반적인 형태와 크기를 유지합니다. `examples/tui`에서 필드, 버튼, 단축키, 크기 조정을 확인할 수 있습니다.

콘솔 실행 파일을 빌드하려면 `go tool nsgo build -target tui_macos_arm64` 또는 `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64`, `tui_linux_x64`를 사용하세요. `tui` 빌드/체크 그룹에는 이 6개가 모두 포함되며 `all`에도 포함됩니다. 각 패키지 디렉터리에는 실행 파일과 리소스가 들어가며 GUI 인스톨러는 생성되지 않습니다. 6개 모두 Go만으로 빌드됩니다. 단, macOS 라이브러리를 선언한 패키지를 링크하는 macOS 터미널 빌드는 Mac에서는 그 라이브러리에 애드혹 서명을 하고, 다른 호스트에서는 배포된 그대로 포함하므로 arm64 라이브러리는 이미 서명되어 있어야 합니다.

이 백엔드는 셀 텍스트, 배경, 실선 테두리, 클리핑, 스크롤, 포커스, 텍스트 편집을 지원합니다. 터미널의 글꼴과 색상을 사용하며 Mac을 포함해 `mod`는 Control입니다. Ctrl+C는 에디터 안에서는 복사로 동작하고, 바인딩이나 에디터가 처리하지 않으면 종료합니다. Bracketed paste는 단축키를 실행하지 않고 텍스트를 삽입하며, 클립보드는 프로세스 내부 전용입니다. 캔버스, 이미지, 미디어, 네이티브 호스팅 컴포넌트, 시스템 메뉴/알림창, 애니메이션, 확대/축소, 양방향 셰이핑, 앞/중간 생략 부호, 시스템 클립보드 브리지는 아직 구현되지 않았습니다. `base/terminal`은 GUI 애플리케이션에 임베드되는 터미널 컨트롤을 가리킵니다.

`nsgo dev`가 터미널을 점유하는 동안 도구와 애플리케이션 진단은 `.nsgo/tui.log`에 기록됩니다. 종료 시에는 셸로 돌아가기 전에 화면, 커서, 터미널 모드를 복원합니다. 터미널 테스트 스크린샷은 에뮬레이터를 캡처하는 대신 고정된 포터블 글꼴로 셀을 래스터화하므로, 해당 글꼴에 없는 유니코드 글리프는 텍스트 단언문(assertion)으로 검증하세요.

## 라이선스 고지

`nsgo build`는 독립 패키지 리소스에 `THIRD_PARTY_NOTICES.txt`를 포함합니다. 여기에는 해당 타겟이 사용한 Go 모듈, Go 런타임, NSGo에 번들된 Java 또는 JavaScript 런타임의 라이선스 전문이 들어갑니다. 웹 빌드는 다른 리소스와 마찬가지로 콘텐츠 해시로 파일 이름을 정합니다. 앱 내 크레딧 화면에 같은 텍스트를 표시하려면 `core.ThirdPartyNotices()`를 사용하세요. 이 함수는 개발 모드, 테스트, 임베드된 라이브러리 빌드에서는 빈 문자열을 반환합니다. [네이티브 라이브러리 선언](../native-libraries.md)은 해당 라이브러리의 원래 라이선스 전문을 이 고지에 추가합니다.

기본적으로 알 수 없거나 누락된 서드파티 라이선스는 빌드를 실패시키고, 카피레프트(copyleft) 라이선스가 감지되면 경고를 출력합니다. 앱의 Go 워크스페이스(`go.work`)에 나열된 모듈은 앱 자체 모듈과 함께 퍼스트파티 코드로 취급되므로, 포함된 라이선스 파일이 수집되긴 하지만 서드파티 검사를 유발하지는 않습니다. 두 규칙 모두 `error` 또는 `warn`으로 설정할 수 있습니다. `allow` 목록에 정확한 모듈 경로를 적으면 두 규칙 모두에서 면제되며 빌드가 찾은 라이선스 텍스트는 그대로 유지됩니다.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 다른 앱에 임베드

`-embed`는 직접 만든 iOS 또는 Android 앱에 넣을 수 있도록 앱을 패키징합니다. `-dynamic`을 주면 동적 프레임워크로 된 XCFramework를, Android용으로는 `NSGoView` 또는 `NsgoView`로 표시할 수 있는 AAR을 생성합니다. Go 데스크톱 프로그램은 `nsgo.NewView`로 앱을 표시하고, 웹 페이지는 사이트의 `nsgo.js`를 사용하며 이때 호스트는 해당 페이지 또는 `nsgo.yaml`의 `web.host`가 지정한 주소가 됩니다. 저장소의 `examples/embed-*`에서 각 예제를 볼 수 있으며, 호스트 측 구현은 [임베딩](../embedding.md)에서 다룹니다.
